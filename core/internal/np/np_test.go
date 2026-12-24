package np

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

type testClient struct {
	t     *testing.T
	base  string
	token string
	nick  string
}

func (c *testClient) do(method, path string, body any) (int, map[string]any) {
	c.t.Helper()
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.base+path, rdr)
	if err != nil {
		c.t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		out = map[string]any{"_raw": string(raw)}
	}
	return resp.StatusCode, out
}

func newTestHub(t *testing.T) (*Hub, *httptest.Server, *testClient) {
	t.Helper()
	dir := t.TempDir()
	h, err := New(Config{StateDir: dir, AllowGuest: true, PublicURL: "http://test.local"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	mux := http.NewServeMux()
	h.Routes(mux, "/np/")
	ts := httptest.NewServer(mux)
	t.Cleanup(func() { ts.Close(); _ = h.Close() })
	return h, ts, &testClient{t: t, base: ts.URL + "/np/"}
}

func TestNPRegisterLoginAndAuth(t *testing.T) {
	_, _, c := newTestHub(t)

	// Invalid registrations.
	if code, _ := c.do(http.MethodPost, "api/register", map[string]any{"nick": "a", "password": "123456"}); code != 400 {
		t.Errorf("nick curto = %d, quero 400", code)
	}
	if code, _ := c.do(http.MethodPost, "api/register", map[string]any{"nick": "skydoy", "password": "123"}); code != 400 {
		t.Errorf("pass curta = %d, quero 400", code)
	}
	if code, _ := c.do(http.MethodPost, "api/register", map[string]any{"nick": "a<b>", "password": "123456"}); code != 400 {
		t.Errorf("nick com < = %d, quero 400", code)
	}

	// Register.
	code, out := c.do(http.MethodPost, "api/register", map[string]any{"nick": "Skydoy", "password": "segredo1"})
	if code != 201 {
		t.Fatalf("register = %d %v", code, out)
	}
	tok, _ := out["token"].(string)
	nick, _ := out["nick"].(string)
	if tok == "" || nick != "Skydoy" {
		t.Fatalf("sessão inesperada: %v", out)
	}

	// Duplicate nick (case-insensitive).
	if code, _ := c.do(http.MethodPost, "api/register", map[string]any{"nick": "skydoy", "password": "outra123"}); code != 409 {
		t.Errorf("nick duplicado = %d, quero 409", code)
	}

	// Wrong password.
	if code, _ := c.do(http.MethodPost, "api/login", map[string]any{"nick": "Skydoy", "password": "errada"}); code != 401 {
		t.Errorf("login errado = %d, quero 401", code)
	}
	// Unknown user.
	if code, _ := c.do(http.MethodPost, "api/login", map[string]any{"nick": "ninguem", "password": "segredo1"}); code != 401 {
		t.Errorf("login desconhecido = %d, quero 401", code)
	}
	// Correct login (case-insensitive nick).
	code, out = c.do(http.MethodPost, "api/login", map[string]any{"nick": "skydoy", "password": "segredo1"})
	if code != 200 || out["token"] == "" || out["nick"] != "Skydoy" {
		t.Fatalf("login = %d %v", code, out)
	}

	// Heartbeat requires a valid token.
	if code, _ := c.do(http.MethodPost, "api/heartbeat", nil); code != 401 {
		t.Errorf("heartbeat sem token = %d, quero 401", code)
	}
	authed := &testClient{t: t, base: c.base, token: tok}
	if code, out := authed.do(http.MethodPost, "api/heartbeat", nil); code != 200 || out["nick"] != "Skydoy" {
		t.Errorf("heartbeat = %d %v", code, out)
	}
	bad := &testClient{t: t, base: c.base, token: "inventado"}
	if code, _ := bad.do(http.MethodPost, "api/heartbeat", nil); code != 401 {
		t.Errorf("heartbeat token inválido = %d, quero 401", code)
	}

	// Public directory never leaks hashes or salts.
	code, raw := c.do(http.MethodGet, "api/users", nil)
	if code != 200 {
		t.Fatalf("users = %d", code)
	}
	b, _ := json.Marshal(raw)
	if strings.Contains(string(b), "hash") || strings.Contains(string(b), "salt") || strings.Contains(string(b), "segredo1") {
		t.Fatalf("users expôs credenciais: %s", b)
	}
	users := raw["users"].([]any)
	if len(users) != 1 {
		t.Fatalf("users = %d, quero 1", len(users))
	}
}

func TestNPRoomsLifecycle(t *testing.T) {
	_, _, c := newTestHub(t)

	// Two accounts.
	_, out1 := c.do(http.MethodPost, "api/register", map[string]any{"nick": "hoster", "password": "segredo1"})
	u1 := &testClient{t: t, base: c.base, token: out1["token"].(string)}
	_, out2 := c.do(http.MethodPost, "api/register", map[string]any{"nick": "player2", "password": "segredo2"})
	u2 := &testClient{t: t, base: c.base, token: out2["token"].(string)}

	// Guest room without account is allowed (AllowGuest).
	code, guestRoom := c.do(http.MethodPost, "api/rooms", map[string]any{"name": "Convidados", "game": "qualquer LAN", "max": 2})
	if code != 201 {
		t.Fatalf("sala de convidado = %d %v", code, guestRoom)
	}

	// Authenticated room.
	code, out := u1.do(http.MethodPost, "api/rooms", map[string]any{"name": "EA FC", "game": "EA FC 26", "max": 2})
	if code != 201 {
		t.Fatalf("create room = %d %v", code, out)
	}
	room := out["room"].(map[string]any)
	roomID := room["id"].(string)
	if room["name"] != "EA FC" || room["host_nick"] != "hoster" || room["player_count"].(float64) != 1 {
		t.Fatalf("sala inesperada: %v", room)
	}

	// List.
	code, list := c.do(http.MethodGet, "api/rooms", nil)
	if code != 200 || len(list["rooms"].([]any)) != 2 {
		t.Fatalf("list rooms = %d %v", code, list)
	}

	// Get one.
	code, one := u2.do(http.MethodGet, "api/rooms/"+roomID, nil)
	if code != 200 || one["room"].(map[string]any)["name"] != "EA FC" {
		t.Fatalf("get room = %d %v", code, one)
	}

	// Join needs auth.
	if code, _ := c.do(http.MethodPost, "api/rooms/"+roomID+"/join", nil); code != 401 {
		t.Errorf("join sem auth = %d, quero 401", code)
	}
	// Join u2.
	code, joined := u2.do(http.MethodPost, "api/rooms/"+roomID+"/join", nil)
	if code != 200 || joined["room"].(map[string]any)["player_count"].(float64) != 2 {
		t.Fatalf("join = %d %v", code, joined)
	}
	// Join again is idempotent.
	code, again := u2.do(http.MethodPost, "api/rooms/"+roomID+"/join", nil)
	if code != 200 || again["room"].(map[string]any)["player_count"].(float64) != 2 {
		t.Fatalf("re-join = %d %v", code, again)
	}

	// A third player cannot join a full room.
	_, out3 := c.do(http.MethodPost, "api/register", map[string]any{"nick": "player3", "password": "segredo3"})
	u3 := &testClient{t: t, base: c.base, token: out3["token"].(string)}
	if code, _ := u3.do(http.MethodPost, "api/rooms/"+roomID+"/join", nil); code != 409 {
		t.Errorf("join sala cheia = %d, quero 409", code)
	}

	// Only the host can kick.
	if code, _ := u2.do(http.MethodPost, "api/rooms/"+roomID+"/kick", map[string]any{"user_id": out1["user_id"]}); code != 403 {
		t.Errorf("kick por não-anfitrião = %d, quero 403", code)
	}
	code, kicked := u1.do(http.MethodPost, "api/rooms/"+roomID+"/kick", map[string]any{"user_id": out2["user_id"]})
	if code != 200 || kicked["room"].(map[string]any)["player_count"].(float64) != 1 {
		t.Fatalf("kick = %d %v", code, kicked)
	}

	// Leave.
	code, left := u2.do(http.MethodPost, "api/rooms/"+roomID+"/leave", nil)
	if code != 200 || left["room"].(map[string]any)["player_count"].(float64) != 1 {
		t.Fatalf("leave = %d %v", code, left)
	}

	// Unknown room and unknown action.
	if code, _ := u1.do(http.MethodGet, "api/rooms/nao-existe", nil); code != 404 {
		t.Errorf("sala inexistente = %d, quero 404", code)
	}
	if code, _ := u1.do(http.MethodPost, "api/rooms/"+roomID+"/dancar", nil); code != 404 {
		t.Errorf("ação desconhecida = %d, quero 404", code)
	}
	if code, _ := u1.do(http.MethodGet, "api/rooms", nil); code != 200 {
		t.Errorf("GET rooms = %d", code)
	}

	// Stats.
	code, stats := c.do(http.MethodGet, "api/stats", nil)
	if code != 200 || stats["users"].(float64) != 3 || stats["rooms"].(float64) != 2 || stats["public_url"] != "http://test.local" {
		t.Fatalf("stats = %d %v", code, stats)
	}
}

func TestNPWebSocketSignaling(t *testing.T) {
	h, ts, c := newTestHub(t)
	wsBase := "ws" + strings.TrimPrefix(ts.URL, "http") + "/np/ws"

	_, out1 := c.do(http.MethodPost, "api/register", map[string]any{"nick": "peerA", "password": "segredo1"})
	tokA := out1["token"].(string)
	_, out2 := c.do(http.MethodPost, "api/register", map[string]any{"nick": "peerB", "password": "segredo2"})
	tokB := out2["token"].(string)
	_, roomOut := (&testClient{t: t, base: c.base, token: tokA}).do(http.MethodPost, "api/rooms", map[string]any{"name": "Signal", "max": 4})
	roomID := roomOut["room"].(map[string]any)["id"].(string)

	// Missing room -> 400.
	if _, resp, err := websocket.DefaultDialer.Dial(wsBase, nil); err == nil || resp.StatusCode != 400 {
		t.Errorf("ws sem room = %v (%v), quero 400", err, resp)
	}
	// Unknown room -> 404.
	if _, resp, err := websocket.DefaultDialer.Dial(wsBase+"?room=nao-existe", nil); err == nil || resp.StatusCode != 404 {
		t.Errorf("ws room inexistente = %v (%v), quero 404", err, resp)
	}

	connA, _, err := websocket.DefaultDialer.Dial(wsBase+"?room="+roomID+"&token="+tokA, nil)
	if err != nil {
		t.Fatalf("dial A: %v", err)
	}
	defer connA.Close()

	connB, _, err := websocket.DefaultDialer.Dial(wsBase+"?room="+roomID+"&token="+tokB, nil)
	if err != nil {
		t.Fatalf("dial B: %v", err)
	}
	defer connB.Close()

	// A sees B join.
	var env wsEnvelope
	_ = connA.SetReadDeadline(time.Now().Add(2 * time.Second))
	if err := connA.ReadJSON(&env); err != nil {
		t.Fatalf("A read joined: %v", err)
	}
	if env.Type != "joined" || env.Nick != "peerB" || env.Room != roomID {
		t.Fatalf("joined inesperado: %+v", env)
	}
	joinedID := env.UserID

	// B sends a signal to A specifically.
	signal := wsEnvelope{Type: "signal", To: out1["user_id"].(string), Data: json.RawMessage(`{"sdp":"offer"}`)}
	if err := connB.WriteJSON(signal); err != nil {
		t.Fatalf("B write signal: %v", err)
	}
	_ = connA.SetReadDeadline(time.Now().Add(2 * time.Second))
	if err := connA.ReadJSON(&env); err != nil {
		t.Fatalf("A read signal: %v", err)
	}
	if env.Type != "signal" || env.Nick != "peerB" || env.UserID != out2["user_id"].(string) || !strings.Contains(string(env.Data), "offer") {
		t.Fatalf("signal para A inesperado: %+v", env)
	}

	// A broadcasts (no To): B receives it, A does not get its own echo.
	_ = connB.SetReadDeadline(time.Now().Add(2 * time.Second))
	if err := connA.WriteJSON(wsEnvelope{Type: "signal", Data: json.RawMessage(`{"ice":"candidate"}`)}); err != nil {
		t.Fatalf("A write broadcast: %v", err)
	}
	if err := connB.ReadJSON(&env); err != nil {
		t.Fatalf("B read broadcast: %v", err)
	}
	if env.Type != "signal" || env.Nick != "peerA" || !strings.Contains(string(env.Data), "candidate") {
		t.Fatalf("broadcast inesperado: %+v", env)
	}

	// Non-signal messages are ignored.
	_ = connB.WriteJSON(wsEnvelope{Type: "chat", Data: json.RawMessage(`"oi"`)})

	// Closing B makes A see "left".
	connB.Close()
	gotLeft := false
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		_ = connA.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
		if err := connA.ReadJSON(&env); err != nil {
			break
		}
		if env.Type == "left" && env.UserID == joinedID {
			gotLeft = true
			break
		}
	}
	if !gotLeft {
		t.Error("A não recebeu o evento left de B")
	}

	// Journal recorded the events.
	if h.journal != nil {
		b, err := os.ReadFile(filepath.Join(filepath.Dir(h.journal.Name()), "federation.jsonl"))
		if err != nil {
			t.Fatalf("ler diário: %v", err)
		}
		for _, want := range []string{"room.create", "user.register", "ws.joined", "ws.left"} {
			if !strings.Contains(string(b), want) {
				t.Errorf("diário sem evento %q", want)
			}
		}
	}
}

func TestNPPageAndClosedHub(t *testing.T) {
	h, ts, _ := newTestHub(t)
	resp, err := http.Get(ts.URL + "/np/")
	if err != nil {
		t.Fatalf("GET /np/: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(body), "Open") || !strings.Contains(string(body), "Play-Mesh") {
		t.Fatalf("página OpenNP = %d", resp.StatusCode)
	}
	st := h.Stats()
	if st.Version != Version || st.Hub != "OpenNP "+Version {
		t.Errorf("stats = %+v", st)
	}
	if err := h.Close(); err != nil {
		t.Errorf("Close: %v", err)
	}
}
