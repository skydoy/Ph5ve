// Package proxy implements the Ph5ve "Hive Proxy": one TCP listener on :8088
// that handles HTTP proxy requests (CONNECT and absolute-URI HTTP), plain HTTP
// (origin form, for transparent gateway redirects) and transparent TLS
// (SNI sniffing, no decryption, for the Linux gateway).
//
// Default policy is the "closed hive": everything from the PS5 is refused
// except traffic to the hive itself (OpenNP) and entries in the allowlist.
// "open" mode allows everything except the blocklist (firmware updates etc.).
package proxy

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"ph5ve/internal/logbus"
)

// Modes.
const (
	ModeClosed = "closed"
	ModeOpen   = "open"
)

// Flow is one recorded connection through the proxy.
type Flow struct {
	ID         int64  `json:"id"`
	Start      string `json:"start"`
	Client     string `json:"client"`
	Host       string `json:"host"`
	Port       int    `json:"port"`
	Proto      string `json:"proto"` // connect | http | tls | http-plain
	Verdict    string `json:"verdict"`
	Reason     string `json:"reason"`
	BytesUp    int64  `json:"bytes_up"`
	BytesDown  int64  `json:"bytes_down"`
	DurationMS int64  `json:"duration_ms"`
	State      string `json:"state"` // active | done | error
}

// Stats is a plain snapshot of the counters.
type Stats struct {
	Total      uint64 `json:"total"`
	Allowed    uint64 `json:"allowed"`
	Blocked    uint64 `json:"blocked"`
	Active     uint64 `json:"active"`
	BytesUp    uint64 `json:"bytes_up"`
	BytesDown  uint64 `json:"bytes_down"`
	Mode       string `json:"mode"`
	ListenAddr string `json:"listen_addr"`
}

// Snapshot is everything the panel needs from the proxy.
type Snapshot struct {
	Stats     Stats    `json:"stats"`
	Allowlist []string `json:"allowlist"`
	Flows     []Flow   `json:"flows"`
}

// Config is what the server needs at creation.
type Config struct {
	Mode    string
	Allow   []string
	Block   []string
	LocalIP func() []net.IP
	Log     *logbus.Bus
	Timeout time.Duration
	// MaxFlows is the flow history size (default 200).
	MaxFlows int
}

type counters struct {
	total, allowed, blocked atomic.Uint64
	up, down                atomic.Uint64
}

// Server is the proxy. Safe for concurrent use.
type Server struct {
	mu      sync.Mutex
	mode    string
	allow   []string
	block   []string
	localIP func() []net.IP
	log     *logbus.Bus
	timeout time.Duration
	max     int

	ctr       counters
	nextID    atomic.Int64
	flows     []Flow
	active    map[int64]activeFlow
	addr      string
	transport *http.Transport
}

type activeFlow struct {
	idx   int
	start time.Time
}

// New validates the config and builds a Server.
func New(cfg Config) (*Server, error) {
	mode := strings.ToLower(strings.TrimSpace(cfg.Mode))
	if mode == "" {
		mode = ModeClosed
	}
	if mode != ModeClosed && mode != ModeOpen {
		return nil, fmt.Errorf("invalid proxy mode: %q (use closed or open)", cfg.Mode)
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 15 * time.Second
	}
	if cfg.MaxFlows <= 0 {
		cfg.MaxFlows = 200
	}
	s := &Server{
		mode:    mode,
		localIP: cfg.LocalIP,
		log:     cfg.Log,
		timeout: cfg.Timeout,
		max:     cfg.MaxFlows,
		active:  make(map[int64]activeFlow),
		block:   normalizeList(cfg.Block),
	}
	for _, a := range cfg.Allow {
		a = normalizeEntry(a)
		if a != "" && !contains(s.allow, a) {
			s.allow = append(s.allow, a)
		}
	}
	s.transport = &http.Transport{
		Proxy:               nil,
		DialContext:         (&net.Dialer{Timeout: s.timeout}).DialContext,
		DisableKeepAlives:   true,
		MaxIdleConns:        16,
		TLSHandshakeTimeout: s.timeout,
	}
	return s, nil
}

func normalizeList(in []string) []string {
	out := make([]string, 0, len(in))
	for _, v := range in {
		if n := normalizeEntry(v); n != "" {
			out = append(out, n)
		}
	}
	return out
}

// normalizeEntry lower-cases, trims, removes a leading "*." or "=" markers are
// kept for exact matching.
func normalizeEntry(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	v = strings.TrimSuffix(v, ".")
	v = strings.TrimPrefix(v, "*.")
	return v
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// matchDomain matches domain and all subdomains. An entry "=host" is exact and
// "host:port" also requires the same port.
func matchDomain(entries []string, host string, port int) bool {
	for _, raw := range entries {
		e := raw
		exact := false
		if strings.HasPrefix(e, "=") {
			exact = true
			e = e[1:]
		}
		if h, p, err := net.SplitHostPort(e); err == nil {
			ep, _ := strconv.Atoi(p)
			if port != 0 && ep != port {
				continue
			}
			e = h
		}
		if e == "" {
			continue
		}
		if exact {
			if host == e {
				return true
			}
			continue
		}
		if host == e || strings.HasSuffix(host, "."+e) {
			return true
		}
	}
	return false
}

func isLocalHost(host string, local func() []net.IP) bool {
	h := net.ParseIP(strings.Trim(host, "[]"))
	if h != nil {
		if h.IsLoopback() {
			return true
		}
		if local != nil {
			for _, ip := range local() {
				if ip != nil && ip.Equal(h) {
					return true
				}
			}
		}
		return false
	}
	return host == "localhost" || strings.HasSuffix(host, ".localhost") || host == "ph5ve" || host == "hive"
}

func normalizeHost(host string) string {
	host = strings.ToLower(strings.TrimSpace(host))
	host = strings.Trim(host, "[]")
	return strings.TrimSuffix(host, ".")
}

// decide returns allow and a human reason.
func (s *Server) decide(host string, port int) (bool, string) {
	host = normalizeHost(host)
	s.mu.Lock()
	mode := s.mode
	allow := s.allow
	block := s.block
	s.mu.Unlock()

	if host == "" {
		return false, "unknown destination"
	}
	if isLocalHost(host, s.localIP) {
		return true, "hive / OpenNP"
	}
	if matchDomain(block, host, port) {
		return false, "blocklist"
	}
	if mode == ModeOpen {
		return true, "open mode"
	}
	if matchDomain(allow, host, port) {
		return true, "allowlist"
	}
	return false, "closed hive"
}

func (s *Server) logf(level, format string, args ...any) {
	if s.log != nil {
		s.log.Add("PROXY", level, format, args...)
	}
}

// --- policy management (panel) ----------------------------------------------

// Mode returns the current mode.
func (s *Server) Mode() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.mode
}

// SetMode changes closed/open.
func (s *Server) SetMode(mode string) error {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode != ModeClosed && mode != ModeOpen {
		return fmt.Errorf("invalid mode: %q", mode)
	}
	s.mu.Lock()
	s.mode = mode
	s.mu.Unlock()
	s.logf("info", "proxy mode: %s", mode)
	return nil
}

// Allowlist returns a copy of the allowlist.
func (s *Server) Allowlist() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.allow...)
}

// AddAllow adds a host/domain entry to the allowlist.
func (s *Server) AddAllow(raw string) error {
	e := normalizeEntry(raw)
	if e == "" || strings.ContainsAny(e, " \t\r\n/\\") {
		return errors.New("invalid destination")
	}
	if len(e) > 253 {
		return errors.New("destination too long")
	}
	s.mu.Lock()
	if !contains(s.allow, e) {
		s.allow = append(s.allow, e)
	}
	s.mu.Unlock()
	s.logf("info", "allowlist: + %s", e)
	return nil
}

// SetBlock replaces the blocklist at runtime (panel settings). The list is
// copied so the caller may reuse its slice.
func (s *Server) SetBlock(list []string) {
	cp := append([]string(nil), list...)
	s.mu.Lock()
	s.block = cp
	s.mu.Unlock()
}

// RemoveAllow removes an allowlist entry.
func (s *Server) RemoveAllow(raw string) bool {
	e := normalizeEntry(raw)
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, v := range s.allow {
		if v == e {
			s.allow = append(s.allow[:i], s.allow[i+1:]...)
			s.logf("info", "allowlist: - %s", e)
			return true
		}
	}
	return false
}

// Snapshot returns stats, allowlist and the latest flows.
func (s *Server) Snapshot(nFlows int) Snapshot {
	s.mu.Lock()
	mode := s.mode
	allow := append([]string{}, s.allow...)
	if nFlows <= 0 || nFlows > len(s.flows) {
		nFlows = len(s.flows)
	}
	flows := make([]Flow, 0, nFlows)
	for i := len(s.flows) - 1; i >= len(s.flows)-nFlows; i-- {
		flows = append(flows, s.flows[i])
	}
	active := len(s.active)
	addr := s.addr
	s.mu.Unlock()

	return Snapshot{
		Stats: Stats{
			Total:      s.ctr.total.Load(),
			Allowed:    s.ctr.allowed.Load(),
			Blocked:    s.ctr.blocked.Load(),
			Active:     uint64(active),
			BytesUp:    s.ctr.up.Load(),
			BytesDown:  s.ctr.down.Load(),
			Mode:       mode,
			ListenAddr: addr,
		},
		Allowlist: allow,
		Flows:     flows,
	}
}

// --- flow recording -----------------------------------------------------------

func (s *Server) begin(client, host string, port int, proto string) (int64, bool) {
	ok, reason := s.decide(host, port)
	id := s.nextID.Add(1)
	now := time.Now()
	f := Flow{
		ID:      id,
		Start:   now.Format("15:04:05"),
		Client:  client,
		Host:    host,
		Port:    port,
		Proto:   proto,
		Verdict: "blocked",
		Reason:  reason,
		State:   "done",
	}
	if ok {
		f.Verdict = "allowed"
		f.State = "active"
	}
	s.ctr.total.Add(1)
	if ok {
		s.ctr.allowed.Add(1)
	} else {
		s.ctr.blocked.Add(1)
	}
	s.mu.Lock()
	if len(s.flows) >= s.max {
		// drop the oldest; rebuild the active index
		s.flows = s.flows[1:]
		reindexed := make(map[int64]activeFlow, len(s.active))
		for fid, af := range s.active {
			if af.idx > 0 {
				af.idx--
				reindexed[fid] = af
			}
		}
		s.active = reindexed
	}
	s.flows = append(s.flows, f)
	idx := len(s.flows) - 1
	if ok {
		s.active[id] = activeFlow{idx: idx, start: now}
	}
	s.mu.Unlock()

	if ok {
		s.logf("info", "%s → %s:%d (%s) allowed (%s)", client, host, port, proto, reason)
	} else {
		s.logf("warn", "%s → %s:%d (%s) BLOCKED (%s)", client, host, port, proto, reason)
	}
	return id, ok
}

func (s *Server) finish(id int64, up, down int64, state string) {
	s.ctr.up.Add(uint64(up))
	s.ctr.down.Add(uint64(down))
	s.mu.Lock()
	if af, ok := s.active[id]; ok {
		if af.idx >= 0 && af.idx < len(s.flows) && s.flows[af.idx].ID == id {
			f := &s.flows[af.idx]
			f.BytesUp = up
			f.BytesDown = down
			f.State = state
			f.DurationMS = time.Since(af.start).Milliseconds()
		}
		delete(s.active, id)
	}
	s.mu.Unlock()
}

// --- listener -----------------------------------------------------------------

// Handler serves connections on an existing listener until ctx is done.
func (s *Server) Serve(ctx context.Context, ln net.Listener) {
	s.mu.Lock()
	s.addr = ln.Addr().String()
	s.mu.Unlock()
	go func() {
		<-ctx.Done()
		_ = ln.Close()
	}()
	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				continue
			}
			return
		}
		go s.handleConn(conn)
	}
}

// Start listens on addr and serves in the background.
func (s *Server) Start(ctx context.Context, addr string) (net.Addr, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("Hive Proxy: could not open port %s: %w", addr, err)
	}
	s.mu.Lock()
	s.addr = ln.Addr().String()
	s.mu.Unlock()
	lnCtx, cancel := context.WithCancel(ctx)
	go func() {
		<-ctx.Done()
		cancel()
	}()
	go s.Serve(lnCtx, ln)
	return ln.Addr(), nil
}

func clientIP(c net.Conn) string {
	if c == nil || c.RemoteAddr() == nil {
		return ""
	}
	h, _, err := net.SplitHostPort(c.RemoteAddr().String())
	if err != nil {
		return c.RemoteAddr().String()
	}
	return h
}

func (s *Server) handleConn(c net.Conn) {
	defer c.Close()
	_ = c.SetReadDeadline(time.Now().Add(15 * time.Second))
	br := bufio.NewReaderSize(c, 16<<10)
	first, err := br.Peek(1)
	if err != nil {
		return
	}
	_ = c.SetReadDeadline(time.Time{})

	if first[0] == 0x16 { // TLS handshake record: transparent TLS (SNI)
		s.handleTLS(c, br, clientIP(c))
		return
	}
	req, err := http.ReadRequest(br)
	if err != nil {
		return
	}
	if req.Method == http.MethodConnect {
		s.handleConnect(c, br, req, clientIP(c))
		return
	}
	s.handleHTTP(c, req, clientIP(c))
}

type countingConn struct {
	net.Conn
	n atomic.Int64
}

func (cc *countingConn) Read(p []byte) (int, error) {
	n, err := cc.Conn.Read(p)
	cc.n.Add(int64(n))
	return n, err
}

func (s *Server) splice(client net.Conn, clientR io.Reader, upstream net.Conn, upPrefix []byte, start time.Time, id int64) {
	if len(upPrefix) > 0 {
		if _, err := upstream.Write(upPrefix); err != nil {
			s.finish(id, 0, 0, "error")
			return
		}
	}
	var up, down atomic.Int64
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { // client -> upstream
		defer wg.Done()
		n, _ := io.Copy(upstream, clientR)
		up.Store(n)
		if tc, ok := upstream.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()
	go func() { // upstream -> client
		defer wg.Done()
		n, _ := io.Copy(client, upstream)
		down.Store(n)
		if tc, ok := client.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()
	wg.Wait()
	_ = time.Since(start)
	s.finish(id, up.Load(), down.Load(), "done")
}

func (s *Server) dial(host string, port int) (net.Conn, error) {
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	return net.DialTimeout("tcp", addr, s.timeout)
}

func (s *Server) handleConnect(c net.Conn, br *bufio.Reader, req *http.Request, client string) {
	host, port := splitHostPort(req.Host, 443)
	id, ok := s.begin(client, host, port, "connect")
	if !ok {
		_, _ = io.WriteString(c, "HTTP/1.1 403 Forbidden\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Length: 33\r\nConnection: close\r\n\r\nBlocked by Ph5ve (closed hive).\r\n")
		return
	}
	start := time.Now()
	up, err := s.dial(host, port)
	if err != nil {
		_, _ = io.WriteString(c, "HTTP/1.1 502 Bad Gateway\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
		s.finish(id, 0, 0, "error")
		return
	}
	defer up.Close()
	_, _ = io.WriteString(c, "HTTP/1.1 200 Connection Established\r\n\r\n")
	s.splice(c, br, up, nil, start, id)
}

func (s *Server) handleHTTP(c net.Conn, req *http.Request, client string) {
	host, port := splitHostPort(req.Host, 80)
	if req.URL != nil && req.URL.Host != "" {
		host, port = splitHostPort(req.URL.Host, 80)
	}
	id, ok := s.begin(client, host, port, "http")
	if !ok {
		body := "Blocked by Ph5ve (closed hive).\n"
		_, _ = fmt.Fprintf(c, "HTTP/1.1 403 Forbidden\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", len(body), body)
		return
	}
	start := time.Now()
	outReq := req.Clone(context.Background())
	outReq.RequestURI = ""
	outReq.URL.Scheme = "http"
	outReq.URL.Host = net.JoinHostPort(host, strconv.Itoa(port))
	outReq.Header.Del("Proxy-Connection")
	outReq.Header.Del("Proxy-Authorization")
	if outReq.Host == "" {
		outReq.Host = req.Host
	}
	resp, err := s.transport.RoundTrip(outReq)
	if err != nil {
		_, _ = io.WriteString(c, "HTTP/1.1 502 Bad Gateway\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
		s.finish(id, 0, 0, "error")
		return
	}
	defer resp.Body.Close()
	resp.Close = true
	body := &countingReadCloser{rc: resp.Body}
	resp.Body = body
	upBytes := req.ContentLength
	if upBytes < 0 {
		upBytes = 0
	}
	_ = time.Since(start)
	err = resp.Write(c)
	state := "done"
	if err != nil {
		state = "error"
	}
	s.finish(id, upBytes, body.n.Load(), state)
}

type countingReadCloser struct {
	rc io.ReadCloser
	n  atomic.Int64
}

func (cr *countingReadCloser) Read(p []byte) (int, error) {
	n, err := cr.rc.Read(p)
	cr.n.Add(int64(n))
	return n, err
}

func (cr *countingReadCloser) Close() error { return cr.rc.Close() }

// --- transparent TLS (SNI) -----------------------------------------------------

// parseSNI extracts the server name from a TLS ClientHello record (including
// the 5-byte record header). No decryption happens.
func parseSNI(rec []byte) (string, bool) {
	if len(rec) < 5+4 || rec[0] != 0x16 {
		return "", false
	}
	rl := int(binary.BigEndian.Uint16(rec[3:5]))
	if 5+rl > len(rec) {
		rl = len(rec) - 5
	}
	p := rec[5 : 5+rl]
	if len(p) < 4 || p[0] != 0x01 { // ClientHello
		return "", false
	}
	hl := int(p[1])<<16 | int(p[2])<<8 | int(p[3])
	if 4+hl < len(p) {
		p = p[:4+hl]
	}
	i := 4 + 2 + 32 // handshake header + version + random
	if i >= len(p) {
		return "", false
	}
	if i+1+int(p[i]) > len(p) {
		return "", false
	}
	i += 1 + int(p[i]) // session id
	if i+2 > len(p) {
		return "", false
	}
	cs := int(binary.BigEndian.Uint16(p[i : i+2]))
	i += 2 + cs
	if i+1 > len(p) {
		return "", false
	}
	i += 1 + int(p[i]) // compression methods
	if i+2 > len(p) {
		return "", false
	}
	extLen := int(binary.BigEndian.Uint16(p[i : i+2]))
	i += 2
	end := i + extLen
	if end > len(p) {
		end = len(p)
	}
	for i+4 <= end {
		et := binary.BigEndian.Uint16(p[i : i+2])
		el := int(binary.BigEndian.Uint16(p[i+2 : i+4]))
		i += 4
		if i+el > end {
			return "", false
		}
		if et == 0 && el >= 5 { // server_name
			d := p[i : i+el]
			listLen := int(binary.BigEndian.Uint16(d[0:2]))
			if listLen+2 <= len(d) && d[2] == 0 {
				nl := int(binary.BigEndian.Uint16(d[3:5]))
				if 5+nl <= len(d) {
					name := strings.ToLower(string(d[5 : 5+nl]))
					if name != "" {
						return name, true
					}
				}
			}
		}
		i += el
	}
	return "", false
}

func (s *Server) handleTLS(c net.Conn, br *bufio.Reader, client string) {
	_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
	hdr := make([]byte, 5)
	if _, err := io.ReadFull(br, hdr); err != nil {
		return
	}
	recLen := int(binary.BigEndian.Uint16(hdr[3:5]))
	if recLen <= 0 || recLen > 16<<10 {
		return
	}
	rec := make([]byte, 5+recLen)
	copy(rec, hdr)
	if _, err := io.ReadFull(br, rec[5:]); err != nil {
		return
	}
	_ = c.SetReadDeadline(time.Time{})

	sni, _ := parseSNI(rec)
	// Without SNI we cannot know the destination: closed hive refuses.
	id, ok := s.begin(client, sni, 443, "tls")
	if !ok || sni == "" {
		s.finish(id, 0, 0, "done")
		return
	}
	start := time.Now()
	up, err := s.dial(sni, 443)
	if err != nil {
		s.finish(id, 0, 0, "error")
		return
	}
	defer up.Close()
	s.splice(c, br, up, rec, start, id)
}

func splitHostPort(hostport string, defaultPort int) (string, int) {
	hostport = strings.TrimSpace(hostport)
	if hostport == "" {
		return "", defaultPort
	}
	if h, p, err := net.SplitHostPort(hostport); err == nil {
		port, err := strconv.Atoi(p)
		if err == nil && port > 0 && port <= 65535 {
			return normalizeHost(h), port
		}
		return normalizeHost(h), defaultPort
	}
	return normalizeHost(hostport), defaultPort
}
