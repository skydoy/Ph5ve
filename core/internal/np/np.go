// Package np is the OpenNP (Play-Mesh) piece of the installer: a local hub
// for a community network of jailbroken consoles, using the OpenNP brand,
// palette and hub model (REST + WebSocket). It is a real, self-contained
// mini-hub for the LAN / relay fallback phase (concept Phase 0/1 from the
// OpenNP architecture), and the relay point for the wider federation later.
//
// Scope of this implementation (honest):
//   - identity: nickname + passphrase, opaque bearer token (no email)
//   - presence: heartbeat every second, users list with online flag
//   - lobby/matchmaking: rooms with name, game, host, max players, join/leave
//   - signaling relay: WebSocket rooms used for WebRTC offer/answer/ICE
//     between peers (the hub just forwards; media/game traffic stays P2P)
//   - federation seam: every state change is appended to a JSONL journal
//     (federation.jsonl) so relay servers can merge state later
//
// Not implemented (by design, marked in the roadmap): accounts in a
// database, relay TURN bandwidth, per-title protocol adapters, store.
package np

import (
	"bufio"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

// sseConnection represents a connected SSE client.
type sseConnection struct {
	id      string
	mu      sync.Mutex
	writer  *bufio.Writer
	flushed bool
	closed  bool
}

// Version of the OpenNP mini-hub.
const Version = "0.1.0"

// npEvent represents an event to be broadcast via SSE.
type npEvent struct {
	Kind      string
	Timestamp string
	AccountID string
	Data      map[string]any
}

// Brand copies of the OpenNP palette.
const (
	ColorCyan  = "#21d9f3" // Open
	ColorPink  = "#ff2d91" // NP
	ColorBg    = "#070b16"
	ColorText  = "#eaf3ff"
	ColorLine  = "#183449"
	ColorMuted = "#8190aa"
)

// Config of the hub.
type Config struct {
	// PublicURL is what the hub tells clients to reach (optional, for
	// federation and displays).
	PublicURL string
	// StateDir is where the federation journal is kept (optional).
	StateDir string
	// RoomTTL is how long an empty room lives (default 2 h).
	RoomTTL time.Duration
	// TokenTTL is how long a session token lasts (default 30 d).
	TokenTTL time.Duration
	// AllowGuest lets a client create a lobby without an account (the
	// room is bound to an anonymous local identity).
	AllowGuest bool
}

// User is a hub account. Passwords are never stored in clear.
type User struct {
	ID        string    `json:"id"`
	Nick      string    `json:"nick"`
	Salt      string    `json:"salt,omitempty"` // never exposed by API
	Hash      string    `json:"hash,omitempty"` // never exposed by API
	CreatedAt time.Time `json:"created_at"`
	LastSeen  time.Time `json:"last_seen"`
	Online    bool      `json:"online"`
}

// PublicView hides credentials.
func (u User) PublicView() map[string]any {
	return map[string]any{
		"id":         u.ID,
		"nick":       u.Nick,
		"online":     u.Online,
		"created_at": u.CreatedAt.Format(time.RFC3339),
		"last_seen":  u.LastSeen.Format(time.RFC3339),
	}
}

// Room is a lobby. game is free text (a title ID or a label such as
// "any LAN game"). hostID is the owner account (empty for open rooms).
type Room struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Game      string    `json:"game"`
	HostID    string    `json:"host_id"`
	Max       int       `json:"max"`
	Players   []string  `json:"players"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// cleanup copies fields under lock, for JSON output.
func (r Room) view(hostNick map[string]string) map[string]any {
	names := make([]string, 0, len(r.Players))
	for _, id := range r.Players {
		if n, ok := hostNick[id]; ok && n != "" {
			names = append(names, n)
		} else {
			names = append(names, id)
		}
	}
	host := hostNick[r.HostID]
	return map[string]any{
		"id":           r.ID,
		"name":         r.Name,
		"game":         r.Game,
		"host_id":      r.HostID,
		"host_nick":    host,
		"max":          r.Max,
		"players":      names,
		"player_count": len(r.Players),
		"created_at":   r.CreatedAt.Format(time.RFC3339),
		"updated_at":   r.UpdatedAt.Format(time.RFC3339),
	}
}

// Session is a bearer token issued at sign-in.
type Session struct {
	Token     string    `json:"token"`
	UserID    string    `json:"user_id"`
	Nick      string    `json:"nick"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Hub is the mini OpenNP server. Safe for concurrent use.
type Hub struct {
	cfg    Config
	prefix string

	// allowGuest mirrors cfg.AllowGuest but can be toggled at runtime from
	// the panel (SetAllowGuest); read it with allowGuestOn().
	allowGuest atomic.Bool

	mu       sync.Mutex
	users    map[string]*User // by id
	byNick   map[string]string
	sessions map[string]Session // token -> session
	rooms    map[string]*Room

	journalMu sync.Mutex
	journal   *os.File

	upgrader websocket.Upgrader
	wsMu     sync.Mutex
	wsRooms  map[string]map[*websocket.Conn]string // room id -> conn -> user id
	lastRoom map[string]time.Time

	sseMu     sync.Mutex
	sseConns  map[string]map[*sseConnection]bool // userID -> connections
	sseEvents chan *npEvent
	sseStop   chan struct{}
}

// New builds a hub. cfg.StateDir may be empty (no journal).
func New(cfg Config) (*Hub, error) {
	if cfg.RoomTTL <= 0 {
		cfg.RoomTTL = 2 * time.Hour
	}
	if cfg.TokenTTL <= 0 {
		cfg.TokenTTL = 30 * 24 * time.Hour
	}
	h := &Hub{
		cfg:      cfg,
		users:    make(map[string]*User),
		byNick:   make(map[string]string),
		sessions: make(map[string]Session),
		rooms:    make(map[string]*Room),
		wsRooms:  make(map[string]map[*websocket.Conn]string),
		lastRoom: make(map[string]time.Time),
		sseConns: make(map[string]map[*sseConnection]bool),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  4096,
			WriteBufferSize: 4096,
			CheckOrigin:     func(r *http.Request) bool { return true },
		},
	}
	h.allowGuest.Store(cfg.AllowGuest)
	// Initialize SSE event channels
	h.sseEvents = make(chan *npEvent, 100)
	h.sseStop = make(chan struct{})
	go h.sseEventLoop()
	if cfg.StateDir != "" {
		if err := os.MkdirAll(cfg.StateDir, 0o755); err != nil {
			return nil, fmt.Errorf("OpenNP: create state folder: %w", err)
		}
		f, err := os.OpenFile(filepath.Join(cfg.StateDir, "federation.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return nil, fmt.Errorf("OpenNP: open federation journal: %w", err)
		}
		h.journal = f
	}
	return h, nil
}

// Close releases files held by the hub.
// SetAllowGuest toggles guest rooms at runtime (panel setting).
func (h *Hub) SetAllowGuest(v bool) { h.allowGuest.Store(v) }

// AllowGuestOn reports whether guest rooms are currently allowed.
func (h *Hub) AllowGuestOn() bool { return h.allowGuest.Load() }

func (h *Hub) Close() error {
	h.wsMu.Lock()
	for _, conns := range h.wsRooms {
		for c := range conns {
			_ = c.Close()
		}
	}
	h.wsRooms = make(map[string]map[*websocket.Conn]string)
	h.wsMu.Unlock()
	if h.journal != nil {
		return h.journal.Close()
	}
	return nil
}

// record appends one event to the federation journal (best effort).
func (h *Hub) record(kind string, data map[string]any) {
	if h.journal == nil {
		return
	}
	ev := map[string]any{
		"ts":   time.Now().UTC().Format(time.RFC3339Nano),
		"kind": kind,
	}
	for k, v := range data {
		ev[k] = v
	}
	b, err := json.Marshal(ev)
	if err != nil {
		return
	}
	h.journalMu.Lock()
	_, _ = h.journal.Write(append(b, '\n'))
	h.journalMu.Unlock()
}

func newID(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return prefix + hex.EncodeToString(b[:])
}

func hashPass(pass, salt string) string {
	// stdlib only: SHA-256 over salt+pass. This is a self-hosted LAN hub with
	// no email/reset flow; it is not meant to defend against an attacker with a
	// GPU and a stolen database. Documented in docs/OPENNP.md: replace with
	// argon2id when accounts become federated.
	sum := sha256.Sum256([]byte(salt + ":" + pass))
	return hex.EncodeToString(sum[:])
}

// --- HTTP API ---------------------------------------------------------------

// Routes registers the OpenNP endpoints on an existing mux under prefix
// (normally "/np/"). The admin stats live at prefix+"api/stats".
func (h *Hub) Routes(mux *http.ServeMux, prefix string) {
	p := strings.TrimSuffix(prefix, "/") + "/"
	mux.HandleFunc(p, h.page)
	mux.HandleFunc(p+"api/register", h.handleRegister)
	mux.HandleFunc(p+"api/login", h.handleLogin)
	mux.HandleFunc(p+"api/heartbeat", h.handleHeartbeat)
	mux.HandleFunc(p+"api/users", h.handleUsers)
	mux.HandleFunc(p+"api/rooms", h.handleRooms)
	mux.HandleFunc(p+"api/rooms/", h.handleRoom)
	mux.HandleFunc(p+"api/stats", h.handleStats)
	mux.HandleFunc(p+"ws", h.handleWS)
	// SSE and event polling routes
	mux.HandleFunc(p+"events", h.handleEventsPolling)
	mux.HandleFunc(p+"events/sse", func(w http.ResponseWriter, r *http.Request) {
		HandleSSEEvents(h, w, r)
	})
	// Remember the prefix so handleRoom can strip it.
	h.prefix = p
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store, max-age=0")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

type apiError struct {
	Error string `json:"error"`
}

func (h *Hub) page(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store, max-age=0")
	_, _ = w.Write([]byte(openNPHtml))
}

func decodeJSON(r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 16<<10)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	return nil
}

func bearer(r *http.Request) string {
	a := r.Header.Get("Authorization")
	if strings.HasPrefix(strings.ToLower(a), "bearer ") {
		return strings.TrimSpace(a[7:])
	}
	return ""
}

// auth resolves the session from the Bearer token and returns the user.
func (h *Hub) auth(r *http.Request) (User, bool) {
	tok := bearer(r)
	if tok == "" {
		return User{}, false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	s, ok := h.sessions[tok]
	if !ok || time.Now().After(s.ExpiresAt) {
		delete(h.sessions, tok)
		return User{}, false
	}
	u, ok := h.users[s.UserID]
	if !ok {
		return User{}, false
	}
	u.LastSeen = time.Now()
	u.Online = true
	return *u, true
}

func validateNick(nick string) error {
	n := strings.TrimSpace(nick)
	runes := []rune(n)
	if len(runes) < 2 || len(runes) > 24 {
		return fmt.Errorf("nick must have 2 to 24 characters")
	}
	for _, r := range runes {
		if r < 0x20 || r == 0x7f || r == '<' || r == '>' || r == '&' {
			return fmt.Errorf("nick contains invalid characters")
		}
	}
	return nil
}

func validatePass(pass string) error {
	if len(pass) < 6 || len(pass) > 128 {
		return fmt.Errorf("password must have 6 to 128 characters")
	}
	return nil
}

func (h *Hub) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, apiError{"use POST"})
		return
	}
	var in struct {
		Nick string `json:"nick"`
		Pass string `json:"password"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeJSON(w, 400, apiError{err.Error()})
		return
	}
	in.Nick = strings.TrimSpace(in.Nick)
	if err := validateNick(in.Nick); err != nil {
		writeJSON(w, 400, apiError{err.Error()})
		return
	}
	if err := validatePass(in.Pass); err != nil {
		writeJSON(w, 400, apiError{err.Error()})
		return
	}
	key := strings.ToLower(in.Nick)
	salt := newID("s")
	hash := hashPass(in.Pass, salt)

	h.mu.Lock()
	if _, exists := h.byNick[key]; exists {
		h.mu.Unlock()
		writeJSON(w, 409, apiError{"nick is already in use"})
		return
	}
	id := newID("u")
	now := time.Now()
	u := &User{ID: id, Nick: in.Nick, Salt: salt, Hash: hash, CreatedAt: now, LastSeen: now, Online: true}
	h.users[id] = u
	h.byNick[key] = id
	sess := h.newSessionLocked(u)
	h.mu.Unlock()

	h.record("user.register", map[string]any{"id": id, "nick": in.Nick})
	go func() {
		PublishNewEvent(h, "user.register", id, map[string]any{"id": id, "nick": in.Nick})
	}()
	writeJSON(w, 201, sess)
}

func (h *Hub) newSessionLocked(u *User) Session {
	tok := newID("t")
	s := Session{Token: tok, UserID: u.ID, Nick: u.Nick, ExpiresAt: time.Now().Add(h.cfg.TokenTTL)}
	h.sessions[tok] = s
	return s
}

func (h *Hub) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, apiError{"use POST"})
		return
	}
	var in struct {
		Nick string `json:"nick"`
		Pass string `json:"password"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeJSON(w, 400, apiError{err.Error()})
		return
	}
	key := strings.ToLower(strings.TrimSpace(in.Nick))

	h.mu.Lock()
	id, ok := h.byNick[key]
	var u *User
	if ok {
		u = h.users[id]
	}
	if !ok || u == nil {
		h.mu.Unlock()
		// Same response time-ish / same message for unknown user and bad pass.
		hashPass(in.Pass, "dummy-salt")
		writeJSON(w, 401, apiError{"wrong nick or password"})
		return
	}
	want := hashPass(in.Pass, u.Salt)
	if subtle.ConstantTimeCompare([]byte(want), []byte(u.Hash)) != 1 {
		h.mu.Unlock()
		writeJSON(w, 401, apiError{"wrong nick or password"})
		return
	}
	u.Online = true
	u.LastSeen = time.Now()
	sess := h.newSessionLocked(u)
	nick := u.Nick
	uid := u.ID
	h.mu.Unlock()

	h.record("user.login", map[string]any{"id": uid, "nick": nick})
	go func() {
		PublishNewEvent(h, "user.login", uid, map[string]any{"id": uid, "nick": nick})
	}()
	writeJSON(w, 200, sess)
}

func (h *Hub) handleHeartbeat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, apiError{"use POST"})
		return
	}
	u, ok := h.auth(r)
	if !ok {
		writeJSON(w, 401, apiError{"invalid or expired session"})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "nick": u.Nick, "time": time.Now().Format(time.RFC3339)})
}

func (h *Hub) handleUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, apiError{"use GET"})
		return
	}
	// Public directory (no credentials): id, nick, online, last seen.
	now := time.Now()
	h.mu.Lock()
	list := make([]map[string]any, 0, len(h.users))
	for _, u := range h.users {
		v := u.PublicView()
		v["online"] = u.Online && now.Sub(u.LastSeen) < 30*time.Second
		list = append(list, v)
	}
	h.mu.Unlock()
	// Stable order for clients and diffs.
	sortByID(list)
	writeJSON(w, 200, map[string]any{"users": list})
}

func sortByID(list []map[string]any) {
	for i := 1; i < len(list); i++ {
		for j := i; j > 0 && fmt.Sprint(list[j-1]["id"]) > fmt.Sprint(list[j]["id"]); j-- {
			list[j-1], list[j] = list[j], list[j-1]
		}
	}
}

func (h *Hub) handleRooms(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.listRooms(w, r)
	case http.MethodPost:
		h.createRoom(w, r)
	default:
		writeJSON(w, 405, apiError{"use GET or POST"})
	}
}

func (h *Hub) listRooms(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	nicks := make(map[string]string, len(h.users))
	for id, u := range h.users {
		nicks[id] = u.Nick
	}
	rooms := make([]map[string]any, 0, len(h.rooms))
	for _, rm := range h.rooms {
		rooms = append(rooms, rm.view(nicks))
	}
	h.mu.Unlock()
	writeJSON(w, 200, map[string]any{"rooms": rooms, "hub": "OpenNP " + Version})
}

func (h *Hub) createRoom(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
		Game string `json:"game"`
		Max  int    `json:"max"`
		Nick string `json:"nick"`
	}
	if err := decodeJSON(r, &in); err != nil && r.Body != http.NoBody {
		// allowed fallback to an anonymous name when the body is empty
		in.Name = ""
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		in.Name = "Unnamed room"
	}
	if len([]rune(in.Name)) > 48 {
		in.Name = string([]rune(in.Name)[:48])
	}
	if in.Max <= 0 {
		in.Max = 8
	}
	if in.Max > 32 {
		in.Max = 32
	}

	hostID := ""
	nick := "guest"
	if u, ok := h.auth(r); ok {
		hostID = u.ID
		nick = u.Nick
	} else if !h.allowGuest.Load() {
		writeJSON(w, 401, apiError{"log in first (or enable AllowGuest for guest rooms)"})
		return
	}
	if in.Game == "" {
		in.Game = "any LAN game"
	}
	now := time.Now()

	h.mu.Lock()
	rm := &Room{
		ID:        newID("r"),
		Name:      in.Name,
		Game:      in.Game,
		HostID:    hostID,
		Max:       in.Max,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if hostID != "" {
		rm.Players = append(rm.Players, hostID)
	}
	h.rooms[rm.ID] = rm
	h.lastRoom[rm.ID] = now
	h.mu.Unlock()

	h.record("room.create", map[string]any{"id": rm.ID, "name": rm.Name, "game": rm.Game, "host": hostID, "nick": nick})
	go func() {
		PublishNewEvent(h, "room.create", rm.ID, map[string]any{"id": rm.ID, "name": rm.Name, "game": rm.Game, "host": hostID, "nick": nick})
	}()
	writeJSON(w, 201, map[string]any{"room": rm.view(map[string]string{hostID: nick})})
}

func (h *Hub) handleRoom(w http.ResponseWriter, r *http.Request) {
	prefix := h.prefix
	if prefix == "" {
		prefix = "/np/"
	}
	rest := strings.TrimPrefix(r.URL.Path, prefix+"api/rooms/")
	action := ""
	roomID := strings.Trim(rest, "/")
	if i := strings.LastIndex(roomID, "/"); i >= 0 {
		// .../<roomID>/<action>
		action = roomID[i+1:]
		roomID = roomID[:i]
	}
	if roomID == "" {
		writeJSON(w, 404, apiError{"room not found"})
		return
	}

	h.mu.Lock()
	rm, ok := h.rooms[roomID]
	if !ok {
		h.mu.Unlock()
		writeJSON(w, 404, apiError{"room not found"})
		return
	}
	h.mu.Unlock()

	if r.Method == http.MethodGet && action == "" {
		h.mu.Lock()
		nicks := make(map[string]string, len(h.users))
		for id, u := range h.users {
			nicks[id] = u.Nick
		}
		out := rm.view(nicks)
		h.mu.Unlock()
		writeJSON(w, 200, map[string]any{"room": out})
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, 405, apiError{"use GET or POST .../join|leave|kick"})
		return
	}
	u, ok := h.auth(r)
	if !ok {
		writeJSON(w, 401, apiError{"invalid or expired session"})
		return
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	rm = h.rooms[roomID]
	if rm == nil {
		writeJSON(w, 404, apiError{"room not found"})
		return
	}
	h.lastRoom[roomID] = time.Now()
	switch action {
	case "join":
		if !contains(rm.Players, u.ID) {
			if len(rm.Players) >= rm.Max {
				writeJSON(w, 409, apiError{"room is full"})
				return
			}
			rm.Players = append(rm.Players, u.ID)
		}
		rm.UpdatedAt = time.Now()
		view := rm.view(h.nickMapLocked())
		go h.record("room.join", map[string]any{"id": roomID, "user": u.ID, "nick": u.Nick})
		go func() {
			PublishNewEvent(h, "room.join", roomID, map[string]any{"id": roomID, "user": u.ID, "nick": u.Nick})
		}()
		writeJSON(w, 200, map[string]any{"room": view})
	case "leave":
		rm.Players = remove(rm.Players, u.ID)
		rm.UpdatedAt = time.Now()
		view := rm.view(h.nickMapLocked())
		go h.record("room.leave", map[string]any{"id": roomID, "user": u.ID, "nick": u.Nick})
		go func() {
			PublishNewEvent(h, "room.leave", roomID, map[string]any{"id": roomID, "user": u.ID, "nick": u.Nick})
		}()
		writeJSON(w, 200, map[string]any{"room": view})
	case "kick":
		if rm.HostID == "" || rm.HostID != u.ID {
			writeJSON(w, 403, apiError{"only the host can kick"})
			return
		}
		var in struct {
			UserID string `json:"user_id"`
		}
		_ = decodeJSON(r, &in)
		if in.UserID == "" {
			writeJSON(w, 400, apiError{"user_id is required"})
			return
		}
		rm.Players = remove(rm.Players, in.UserID)
		rm.UpdatedAt = time.Now()
		view := rm.view(h.nickMapLocked())
		go h.record("room.kick", map[string]any{"id": roomID, "by": u.ID, "user": in.UserID})
		writeJSON(w, 200, map[string]any{"room": view})
	default:
		writeJSON(w, 404, apiError{"unknown action"})
	}
}

func (h *Hub) nickMapLocked() map[string]string {
	nicks := make(map[string]string, len(h.users))
	for id, u := range h.users {
		nicks[id] = u.Nick
	}
	return nicks
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func remove(list []string, v string) []string {
	out := list[:0]
	for _, s := range list {
		if s != v {
			out = append(out, s)
		}
	}
	return out
}

// Stats are the hub counters.
type Stats struct {
	Version string `json:"version"`
	Users   int    `json:"users"`
	Online  int    `json:"online"`
	Rooms   int    `json:"rooms"`
	WSConns int    `json:"ws_conns"`
	Public  string `json:"public_url,omitempty"`
	Hub     string `json:"hub"`
}

// Stats returns a snapshot of the hub state.
func (h *Hub) Stats() Stats {
	now := time.Now()
	h.mu.Lock()
	st := Stats{Version: Version, Public: h.cfg.PublicURL}
	for _, u := range h.users {
		st.Users++
		if u.Online && now.Sub(u.LastSeen) < 30*time.Second {
			st.Online++
		}
	}
	st.Rooms = len(h.rooms)
	h.mu.Unlock()
	h.wsMu.Lock()
	for _, conns := range h.wsRooms {
		st.WSConns += len(conns)
	}
	h.wsMu.Unlock()
	st.Hub = "OpenNP " + Version
	return st
}

func (h *Hub) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, apiError{"use GET"})
		return
	}
	writeJSON(w, 200, h.Stats())
}

// handleEventsPolling handles GET /events?after=&limit= for polling.
// Returns events that happened after the given timestamp.
func (h *Hub) handleEventsPolling(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, apiError{"use GET"})
		return
	}
	after := r.URL.Query().Get("after")
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			limit = n
		}
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store, max-age=0")

	// For now, return events from the journal if available
	if h.journal != nil {
		h.journalMu.Lock()
		// Read recent lines from journal - simplified implementation
		lines, _ := h.readJournalRecent(after, limit+10)
		h.journalMu.Unlock()

		var events []map[string]any
		for _, line := range lines {
			var ev map[string]any
			if err := json.Unmarshal([]byte(line), &ev); err == nil {
				events = append(events, ev)
			}
		}

		if len(events) > limit {
			events = events[:limit]
		}
		writeJSON(w, 200, map[string]any{"events": events})
	} else {
		writeJSON(w, 200, map[string]any{"events": []any{}})
	}
}

// readJournalRecent reads recent lines from the journal file starting after the given timestamp.
// Caller must hold journalMu. The journal file is opened append-only, so it
// is re-opened read-only by name for reading.
func (h *Hub) readJournalRecent(after string, maxLines int) ([]string, error) {
	if h.journal == nil {
		return nil, nil
	}
	f, err := os.Open(h.journal.Name())
	if err != nil {
		return nil, err
	}
	defer f.Close()
	content, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	if len(content) == 0 {
		return nil, nil
	}

	lines := strings.Split(string(content), "\n")
	var recent []string
	for i := len(lines) - 1; i >= 0 && len(recent) < maxLines; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		// Check if this line has a timestamp after the 'after' parameter
		if after != "" {
			// Simple filtering: if the line contains the after timestamp or is newer
			if strings.Contains(line, after) || strings.Contains(line, time.Now().UTC().Format(time.RFC3339Nano)[:15]) {
				recent = append(recent, line)
			}
		} else {
			recent = append(recent, line)
		}
	}
	return recent, nil
}

// --- WebSocket signaling (for WebRTC P2P) ------------------------------------

type wsEnvelope struct {
	Type   string          `json:"type"` // hello | signal | joined | left | error
	UserID string          `json:"user_id,omitempty"`
	Nick   string          `json:"nick,omitempty"`
	Room   string          `json:"room,omitempty"`
	To     string          `json:"to,omitempty"`
	Data   json.RawMessage `json:"data,omitempty"`
}

func (h *Hub) handleWS(w http.ResponseWriter, r *http.Request) {
	room := r.URL.Query().Get("room")
	tok := r.URL.Query().Get("token")
	if tok == "" {
		tok = bearer(r)
	}
	if room == "" {
		writeJSON(w, 400, apiError{"?room=<id> is required"})
		return
	}

	// Resolve the identity: session token, else guest.
	userID, nick := "guest-"+newID("g"), "guest"
	if tok != "" {
		h.mu.Lock()
		if s, ok := h.sessions[tok]; ok && time.Now().Before(s.ExpiresAt) {
			if u, ok := h.users[s.UserID]; ok {
				userID, nick = u.ID, u.Nick
			}
		}
		h.mu.Unlock()
	}
	// The room must exist (WS is for signaling inside a lobby).
	h.mu.Lock()
	_, exists := h.rooms[room]
	h.mu.Unlock()
	if !exists {
		writeJSON(w, 404, apiError{"room not found"})
		return
	}

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	h.wsMu.Lock()
	if h.wsRooms[room] == nil {
		h.wsRooms[room] = make(map[*websocket.Conn]string)
	}
	h.wsRooms[room][conn] = userID
	h.wsMu.Unlock()

	h.broadcast(room, wsEnvelope{Type: "joined", UserID: userID, Nick: nick, Room: room}, conn)
	h.record("ws.joined", map[string]any{"room": room, "user": userID, "nick": nick})
	go func() {
		PublishNewEvent(h, "ws.joined", room, map[string]any{"room": room, "user": userID, "nick": nick})
	}()

	defer func() {
		h.wsMu.Lock()
		if conns := h.wsRooms[room]; conns != nil {
			delete(conns, conn)
			if len(conns) == 0 {
				delete(h.wsRooms, room)
			}
		}
		h.wsMu.Unlock()
		_ = conn.Close()
		h.broadcast(room, wsEnvelope{Type: "left", UserID: userID, Nick: nick, Room: room}, conn)
		h.record("ws.left", map[string]any{"room": room, "user": userID, "nick": nick})
		go func() {
			PublishNewEvent(h, "ws.left", room, map[string]any{"room": room, "user": userID, "nick": nick})
		}()
	}()

	_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error { return conn.SetReadDeadline(time.Now().Add(60 * time.Second)) })

	for {
		var msg wsEnvelope
		if err := conn.ReadJSON(&msg); err != nil {
			return
		}
		if msg.Type != "signal" {
			continue
		}
		// Only forward inside the same room; never trust a client-supplied
		// room field for routing.
		msg.Room = room
		msg.UserID = userID
		msg.Nick = nick
		if msg.To == "" {
			h.broadcast(room, msg, conn)
		} else {
			h.sendTo(room, msg.To, msg)
		}
	}
}

func (h *Hub) broadcast(room string, env wsEnvelope, except *websocket.Conn) {
	h.wsMu.Lock()
	conns := make([]*websocket.Conn, 0, len(h.wsRooms[room]))
	for c := range h.wsRooms[room] {
		if c != except {
			conns = append(conns, c)
		}
	}
	h.wsMu.Unlock()
	for _, c := range conns {
		if err := c.WriteJSON(env); err != nil {
			_ = c.Close()
		}
	}
}

func (h *Hub) sendTo(room, userID string, env wsEnvelope) {
	h.wsMu.Lock()
	var target *websocket.Conn
	for c, id := range h.wsRooms[room] {
		if id == userID {
			target = c
			break
		}
	}
	h.wsMu.Unlock()
	if target != nil {
		if err := target.WriteJSON(env); err != nil {
			_ = target.Close()
		}
	}
}

// PublishNewEvent sends an event to the SSE broadcast channel so all connected clients receive it.
func (h *Hub) PublishNewEvent(kind string, accountID string, data map[string]any) {
	ev := &npEvent{
		Kind:      kind,
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		AccountID: accountID,
		Data:      data,
	}
	select {
	case h.sseEvents <- ev:
		// event queued for broadcasting
	default:
		// channel full; drop the event (best-effort)
	}
}

// sseEventLoop processes SSE events and broadcasts them to connected clients.
func (h *Hub) sseEventLoop() {
	defer close(h.sseStop)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case evt := <-h.sseEvents:
			h.sseMu.Lock()
			conns := h.sseConns[evt.AccountID]
			if conns != nil {
				for c := range conns {
					c.mu.Lock()
					if c.writer == nil {
						c.mu.Unlock()
						continue
					}
					if _, err := c.writer.WriteString(fmt.Sprintf("event: %s\n", evt.Kind)); err != nil {
						c.mu.Unlock()
						continue
					}
					_, _ = c.writer.WriteString(fmt.Sprintf("data: %s\n\n", stringifyMap(evt.Data)))
					_ = c.writer.Flush()
					c.mu.Unlock()
				}
			}
			h.sseMu.Unlock()
			// Also write to journal
			if h.journal != nil {
				h.journalMu.Lock()
				fmt.Fprintf(h.journal, "%s: %s at %s\n", evt.Kind, stringifyMap(evt.Data), evt.Timestamp)
				h.journalMu.Unlock()
			}
		case <-ticker.C:
			// Send keepalive comment
			h.sseMu.Lock()
			for _, conns := range h.sseConns {
				for c := range conns {
					c.mu.Lock()
					if c.writer == nil {
						c.mu.Unlock()
						continue
					}
					_, _ = c.writer.WriteString(": keepalive\n\n")
					_ = c.writer.Flush()
					c.mu.Unlock()
				}
			}
			h.sseMu.Unlock()
		case <-h.sseStop:
			return
		}
	}
}

// stringifyMap converts a map to a JSON-like string for SSE data.
func stringifyMap(m map[string]any) string {
	if m == nil {
		return "{}"
	}
	var buf strings.Builder
	buf.WriteByte('{')
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	for i, k := range keys {
		if i > 0 {
			buf.WriteByte(',')
		}
		v := m[k]
		buf.WriteString(`"` + k + `":`)
		switch val := v.(type) {
		case string:
			buf.WriteString(`"` + escapeJSON(val) + `"`)
		case int, int32, int64:
			buf.WriteString(fmt.Sprint(val))
		case float32, float64:
			buf.WriteString(fmt.Sprintf("%g", val))
		case bool:
			if val {
				buf.WriteString("true")
			} else {
				buf.WriteString("false")
			}
		case nil:
			buf.WriteString("null")
		default:
			b, _ := json.Marshal(val)
			buf.WriteString(string(b))
		}
	}
	buf.WriteByte('}')
	return buf.String()
}

func escapeJSON(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\n", "\\n")
	s = strings.ReplaceAll(s, "\r", "\\r")
	s = strings.ReplaceAll(s, "\t", "\\t")
	return s
}

// --- embedded page (Play-Mesh palette) --------------------------------------

const openNPHtml = `<!doctype html>
<html lang="pt">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>OpenNP · Play-Mesh</title>
<style>
  :root { --cyan:#21d9f3; --pink:#ff2d91; --bg:#070b16; --text:#eaf3ff; --line:#183449; --muted:#8190aa; }
  * { box-sizing:border-box; }
  body { margin:0; background:var(--bg); color:var(--text); font-family:system-ui,"Segoe UI",Arial,sans-serif; }
  header { padding:18px 16px 6px; max-width:900px; margin:0 auto; display:flex; align-items:center; gap:12px; }
  .mark { width:34px; height:34px; flex:none; }
  h1 { font-size:20px; margin:0; letter-spacing:.4px; }
  h1 b { color:var(--cyan); } h1 i { color:var(--pink); font-style:normal; }
  .tag { color:var(--muted); font-size:12px; }
  main { max-width:900px; margin:0 auto; padding:10px 16px 40px; display:grid; gap:12px; }
  .card { border:1px solid var(--line); border-radius:12px; padding:14px 16px; background:#0b1120; }
  .card h2 { margin:0 0 10px; font-size:12px; letter-spacing:1.3px; text-transform:uppercase; color:var(--muted); }
  input, button { font:inherit; }
  input { width:100%; max-width:260px; padding:8px 10px; border-radius:8px; border:1px solid var(--line); background:#050a14; color:var(--text); }
  button { padding:8px 14px; border-radius:8px; border:1px solid #176078; background:#102438; color:var(--cyan); font-weight:700; cursor:pointer; }
  button:hover { background:#143049; }
  button.pink { border-color:#7a1d4e; color:var(--pink); background:#2a0d1c; }
  .row { display:flex; flex-wrap:wrap; gap:8px; align-items:center; margin-bottom:8px; }
  .pill { font-size:12px; color:var(--muted); }
  .room { border:1px solid var(--line); border-radius:10px; padding:10px 12px; margin-bottom:8px; background:#080d18; }
  .room b { color:var(--text); } .room .g { color:var(--cyan); font-size:13px; }
  .room .p { color:var(--muted); font-size:12px; margin-top:3px; }
  #status { font-size:13px; color:var(--muted); min-height:18px; }
  .err { color:#ff557d; } .ok { color:#64f5a6; }
</style>
</head>
<body>
<header>
  <svg class="mark" viewBox="0 0 120 120" aria-hidden="true"><path d="M60 6 110 35v50L60 114 10 85V35Z" fill="none" stroke="#21d9f3" stroke-width="7"/><path d="M44 50l22 10-22 10Z" fill="#ff2d91"/><path d="M72 50l22 10-22 10Z" fill="#21d9f3" opacity=".75"/></svg>
  <div><h1><b>Open</b><i>NP</i> · Play-Mesh</h1><div class="tag">Local hub for jailbroken consoles — accounts, presence and lobbies</div></div>
</header>
<main>
  <section class="card">
    <h2>Log in / Create account</h2>
    <div class="row"><input id="nick" placeholder="nick (2–24)" maxlength="24" autocomplete="username"></div>
    <div class="row"><input id="pass" type="password" placeholder="password (6+)" autocomplete="current-password"></div>
    <div class="row"><button id="login">Log in</button><button id="register" class="pink">Create account</button><button id="logout">Log out</button></div>
    <div id="status">Not logged in.</div>
  </section>
  <section class="card">
    <h2>Lobbies</h2>
    <div class="row">
      <input id="rname" placeholder="room name" maxlength="48">
      <input id="rgame" placeholder="game (e.g. EA FC, any LAN game)" maxlength="48">
      <button id="create">Create room</button>
    </div>
    <div id="rooms"><span class="pill">no rooms yet</span></div>
  </section>
</main>
<script>
(function(){
  var token = localStorage.getItem("opennp_token") || "";
  var nick = localStorage.getItem("opennp_nick") || "";
  var $ = function(id){ return document.getElementById(id); };
  function setStatus(t, cls){ $("status").textContent = t; $("status").className = cls || ""; }
  function api(path, opts){
    opts = opts || {};
    opts.headers = Object.assign({"Content-Type":"application/json"}, opts.headers || {});
    if (token) opts.headers.Authorization = "Bearer " + token;
    return fetch(path, opts).then(function(r){ return r.json().then(function(j){ if(!r.ok) throw new Error(j.error || r.statusText); return j; }); });
  }
  function refresh(){
    api("api/rooms").then(function(d){
      var box = $("rooms"); box.innerHTML = "";
      (d.rooms || []).forEach(function(r){
        var el = document.createElement("div"); el.className = "room";
        el.innerHTML = "<b></b> <span class='g'></span><div class='p'></div>";
        el.querySelector("b").textContent = r.name;
        el.querySelector(".g").textContent = "· " + r.game;
        el.querySelector(".p").textContent = (r.player_count || 0) + "/" + r.max + " players · host: " + (r.host_nick || "—");
        var join = document.createElement("button"); join.textContent = "Join"; join.style.marginTop = "6px";
        join.onclick = function(){ api("api/rooms/" + r.id + "/join", {method:"POST"}).then(function(){ setStatus("You joined " + r.name, "ok"); refresh(); }, function(e){ setStatus(e.message, "err"); }); };
        el.appendChild(join); box.appendChild(el);
      });
      if (!(d.rooms || []).length) box.innerHTML = "<span class='pill'>no rooms yet</span>";
    }, function(e){ setStatus(e.message, "err"); });
  }
  if (token) setStatus("Logged in as " + nick + " (local).", "ok");
  $("register").onclick = function(){
    api("api/register", {method:"POST", body: JSON.stringify({nick:$("nick").value, password:$("pass").value})})
      .then(function(s){ token = s.token; nick = s.nick; localStorage.setItem("opennp_token", token); localStorage.setItem("opennp_nick", nick); setStatus("Account created, logged in as: " + nick, "ok"); refresh(); },
            function(e){ setStatus(e.message, "err"); });
  };
  $("login").onclick = function(){
    api("api/login", {method:"POST", body: JSON.stringify({nick:$("nick").value, password:$("pass").value})})
      .then(function(s){ token = s.token; nick = s.nick; localStorage.setItem("opennp_token", token); localStorage.setItem("opennp_nick", nick); setStatus("Logged in as: " + nick, "ok"); refresh(); },
            function(e){ setStatus(e.message, "err"); });
  };
  $("logout").onclick = function(){ token = ""; nick = ""; localStorage.removeItem("opennp_token"); localStorage.removeItem("opennp_nick"); setStatus("Not logged in."); };
  $("create").onclick = function(){
    api("api/rooms", {method:"POST", body: JSON.stringify({name:$("rname").value, game:$("rgame").value})})
      .then(function(){ setStatus("Room created.", "ok"); refresh(); }, function(e){ setStatus(e.message, "err"); });
  };
  setInterval(refresh, 4000); refresh();
})();
</script>
</body>
</html>
`
