package proxy

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func localIPs() []net.IP {
	return []net.IP{net.ParseIP("192.168.1.50"), net.ParseIP("10.0.0.7")}
}

func TestPolicyDecisions(t *testing.T) {
	srv, err := New(Config{
		Mode:    ModeClosed,
		Allow:   []string{"allowed.example", "=exact.example", "port.example:8443"},
		Block:   []string{"blocked.example", "dus01.ps5.update.playstation.net", "=only.example"},
		LocalIP: localIPs,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	cases := []struct {
		name string
		host string
		port int
		want bool
	}{
		{"closed unknown", "unknown.example", 443, false},
		{"closed unknown www", "www.google.com", 80, false},
		{"local IP from LocalIP", "192.168.1.50", 443, true},
		{"other IP from LocalIP", "10.0.0.7", 8080, true},
		{"other local IP not listed", "10.0.0.8", 443, false},
		{"loopback", "127.0.0.1", 8080, true},
		{"localhost", "localhost", 80, true},
		{"sub.localhost", "app.localhost", 80, true},
		{"ph5ve", "ph5ve", 80, true},
		{"hive", "hive", 80, true},
		{"allowlist exato", "allowed.example", 443, true},
		{"allowlist subdominio", "sub.allowed.example", 443, true},
		{"allowlist subdominio profundo", "a.b.allowed.example", 443, true},
		{"allowlist does not cover a similar suffix", "notallowed.example", 443, false},
		{"allowlist exacto = so o host", "exact.example", 443, true},
		{"exact = allowlist does not cover sub", "sub.exact.example", 443, false},
		{"allowlist with right port", "port.example", 8443, true},
		{"allowlist with wrong port", "port.example", 443, false},
		{"blocked", "blocked.example", 443, false},
		{"blocked subdomain", "sub.blocked.example", 443, false},
		{"blocked updates", "dus01.ps5.update.playstation.net", 443, false},
		{"exact = block covers the host", "only.example", 443, false},
		{"exact = block does not cover sub", "sub.only.example", 443, false},
		{"empty host", "", 443, false},
		{"host so espacos", "   ", 443, false},
		{"host with capitals and trailing dot", "ALLOWED.EXAMPLE.", 443, true},
	}
	for _, tc := range cases {
		got, reason := srv.decide(tc.host, tc.port)
		if got != tc.want {
			t.Errorf("%s: decide(%q, %d) = %v (%s), want %v", tc.name, tc.host, tc.port, got, reason, tc.want)
		}
	}

	// A allowlist entry that is also on the blocklist is refused.
	if err := srv.AddAllow("blocked.example"); err != nil {
		t.Fatalf("AddAllow: %v", err)
	}
	if ok, reason := srv.decide("blocked.example", 443); ok || reason != "blocklist" {
		t.Errorf("block should win over the allowlist: ok=%v reason=%q", ok, reason)
	}

	// Open mode: everything except the blocklist (and the empty host).
	if err := srv.SetMode(ModeOpen); err != nil {
		t.Fatalf("SetMode(open): %v", err)
	}
	if ok, _ := srv.decide("unknown.example", 443); !ok {
		t.Error("open mode should allow an unknown host")
	}
	if ok, _ := srv.decide("www.google.com", 80); !ok {
		t.Error("open mode should allow www.google.com")
	}
	if ok, reason := srv.decide("blocked.example", 443); ok || reason != "blocklist" {
		t.Errorf("open mode: block should win: ok=%v reason=%q", ok, reason)
	}
	if ok, reason := srv.decide("sub.blocked.example", 443); ok || reason != "blocklist" {
		t.Errorf("open mode: subdomain block should win: ok=%v reason=%q", ok, reason)
	}
	if ok, reason := srv.decide("dus01.ps5.update.playstation.net", 443); ok || reason != "blocklist" {
		t.Errorf("open mode: updates should stay blocked: ok=%v reason=%q", ok, reason)
	}
	if ok, _ := srv.decide("", 443); ok {
		t.Error("empty host should be denied even in open mode")
	}

	// Back to closed: unknown is denied again.
	if err := srv.SetMode(ModeClosed); err != nil {
		t.Fatalf("SetMode(closed): %v", err)
	}
	if ok, reason := srv.decide("unknown.example", 443); ok || reason != "closed hive" {
		t.Errorf("closed: ok=%v reason=%q", ok, reason)
	}
}

func TestAllowlistAndMode(t *testing.T) {
	if _, err := New(Config{Mode: "turbo"}); err == nil {
		t.Fatal("New should reject an invalid mode")
	}
	srv, err := New(Config{Mode: ""}) // empty mode -> closed
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if srv.Mode() != ModeClosed {
		t.Fatalf("default mode = %q, want closed", srv.Mode())
	}

	for _, raw := range []string{"", "   ", "with space.example", "with/slash.example", "a\tb", strings.Repeat("a", 254)} {
		if err := srv.AddAllow(raw); err == nil {
			t.Errorf("AddAllow(%q) should fail", raw)
		}
	}
	if got := srv.Allowlist(); len(got) != 0 {
		t.Fatalf("allowlist should be empty: %v", got)
	}

	if err := srv.AddAllow("  Example.COM. "); err != nil {
		t.Fatalf("AddAllow: %v", err)
	}
	if err := srv.AddAllow("*.example.com"); err != nil {
		t.Fatalf("duplicate AddAllow: %v", err)
	}
	got := srv.Allowlist()
	if len(got) != 1 || got[0] != "example.com" {
		t.Fatalf("allowlist = %v, want [example.com]", got)
	}
	if ok, _ := srv.decide("example.com", 443); !ok {
		t.Error("example.com should be allowed")
	}
	if ok, _ := srv.decide("cdn.example.com", 443); !ok {
		t.Error("sub.example should be allowed")
	}

	// The snapshot's allowlist is a copy.
	got[0] = "mutado.example"
	if again := srv.Allowlist(); len(again) != 1 || again[0] != "example.com" {
		t.Fatalf("Allowlist returned its internal slice: %v", again)
	}

	if !srv.RemoveAllow("EXAMPLE.COM") {
		t.Error("RemoveAllow should find example.com")
	}
	if srv.RemoveAllow("example.com") {
		t.Error("repeated RemoveAllow should return false")
	}
	if ok, _ := srv.decide("example.com", 443); ok {
		t.Error("example.com should not be allowed after removal")
	}

	if err := srv.SetMode("OPEN"); err != nil {
		t.Fatalf("SetMode(OPEN): %v", err)
	}
	if srv.Mode() != ModeOpen {
		t.Errorf("Mode() = %q, want open", srv.Mode())
	}
	if err := srv.SetMode("bogus"); err == nil {
		t.Error("SetMode(bogus) should fail")
	}
	if srv.Mode() != ModeOpen {
		t.Errorf("mode changed after an invalid SetMode: %q", srv.Mode())
	}
	if err := srv.SetMode("closed"); err != nil {
		t.Fatalf("SetMode(closed): %v", err)
	}

	snap := srv.Snapshot(10)
	if snap.Stats.Mode != ModeClosed || snap.Stats.Total != 0 {
		t.Errorf("unexpected snapshot: %+v", snap.Stats)
	}
}

func buildClientHello(sni string, extraExt bool) []byte {
	var body []byte
	body = append(body, 0x03, 0x03) // legacy version TLS 1.2
	body = append(body, bytes.Repeat([]byte{0xab}, 32)...)
	body = append(body, 0x00)                   // session id length
	body = append(body, 0x00, 0x02, 0x13, 0x01) // cipher suites
	body = append(body, 0x01, 0x00)             // compression methods

	var exts []byte
	if extraExt {
		// supported_groups: x25519
		exts = append(exts, 0x00, 0x0a, 0x00, 0x02, 0x00, 0x02)
	}
	name := []byte(sni)
	listLen := 1 + 2 + len(name)
	sn := []byte{byte(listLen >> 8), byte(listLen), 0x00, byte(len(name) >> 8), byte(len(name))}
	sn = append(sn, name...)
	exts = append(exts, 0x00, 0x00, byte(len(sn)>>8), byte(len(sn)))
	exts = append(exts, sn...)
	body = append(body, byte(len(exts)>>8), byte(len(exts)))
	body = append(body, exts...)

	hs := []byte{0x01, byte(len(body) >> 16), byte(len(body) >> 8), byte(len(body))}
	hs = append(hs, body...)
	rec := []byte{0x16, 0x03, 0x01, byte(len(hs) >> 8), byte(len(hs))}
	return append(rec, hs...)
}

func TestParseSNI(t *testing.T) {
	if got, ok := parseSNI(buildClientHello("example.com", false)); !ok || got != "example.com" {
		t.Errorf("parseSNI(example.com) = %q, %v", got, ok)
	}
	if got, ok := parseSNI(buildClientHello("Example.COM", true)); !ok || got != "example.com" {
		t.Errorf("parseSNI(Example.COM with extra extension) = %q, %v", got, ok)
	}

	// Negative cases.
	for _, tc := range []struct {
		name string
		rec  []byte
	}{
		{"empty", nil},
		{"short", []byte{0x16, 0x03}},
		{"not a handshake", []byte{0x17, 0x03, 0x03, 0x00, 0x05, 1, 2, 3, 4, 5}},
		{"application data", append([]byte{0x17, 0x03, 0x03, 0x00, 0x04}, buildClientHello("example.com", false)[5:]...)},
		{"truncated", buildClientHello("example.com", false)[:20]},
		{"no server_name", []byte{0x16, 0x03, 0x01, 0x00, 0x04, 0x01, 0x00, 0x00, 0x00}},
	} {
		if got, ok := parseSNI(tc.rec); ok {
			t.Errorf("%s: parseSNI = %q, %v; want failure", tc.name, got, ok)
		}
	}

	// A real crypto/tls ClientHello must also be understood.
	c, s := net.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = tls.Client(c, &tls.Config{ServerName: "example.com", InsecureSkipVerify: true}).Handshake()
		c.Close()
	}()
	_ = s.SetDeadline(time.Now().Add(2 * time.Second))
	hdr := make([]byte, 5)
	if _, err := io.ReadFull(s, hdr); err != nil {
		s.Close()
		t.Fatalf("read TLS header: %v", err)
	}
	rec := make([]byte, 5+int(binary.BigEndian.Uint16(hdr[3:5])))
	copy(rec, hdr)
	if _, err := io.ReadFull(s, rec[5:]); err != nil {
		s.Close()
		t.Fatalf("read ClientHello: %v", err)
	}
	s.Close()
	<-done
	if got, ok := parseSNI(rec); !ok || got != "example.com" {
		t.Errorf("parseSNI(real ClientHello) = %q, %v", got, ok)
	}
}

func startProxy(t *testing.T, cfg Config) (*Server, string) {
	t.Helper()
	if cfg.Timeout == 0 {
		cfg.Timeout = 2 * time.Second
	}
	srv, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	addr, err := srv.Start(ctx, "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	return srv, addr.String()
}

// waitFlow polls the snapshot until pred matches a recorded flow or 2s pass.
func waitFlow(t *testing.T, srv *Server, what string, pred func(Flow) bool) Flow {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		for _, f := range srv.Snapshot(50).Flows {
			if pred(f) {
				return f
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("flow not found in time (%s); flows=%+v", what, srv.Snapshot(50).Flows)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestProxyPlainHTTP(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "ola-hive")
	}))
	defer backend.Close()

	srv, proxyAddr := startProxy(t, Config{Mode: ModeClosed})
	pu, err := url.Parse("http://" + proxyAddr)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{
		Timeout:   2 * time.Second,
		Transport: &http.Transport{Proxy: http.ProxyURL(pu), DisableKeepAlives: true},
	}

	// 127.0.0.1 is local => allowed even in closed mode.
	resp, err := client.Get(backend.URL + "/test")
	if err != nil {
		t.Fatalf("GET via proxy: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || string(body) != "ola-hive" {
		t.Fatalf("GET via proxy = %d %q", resp.StatusCode, body)
	}
	f := waitFlow(t, srv, "http allowed", func(f Flow) bool {
		return f.Proto == "http" && f.Verdict == "allowed" && f.Host == "127.0.0.1" &&
			f.State == "done" && f.BytesDown >= int64(len("ola-hive"))
	})
	if f.State != "done" || f.BytesDown < int64(len("ola-hive")) {
		t.Errorf("unexpected http flow: %+v", f)
	}
	if snap := srv.Snapshot(10); snap.Stats.Allowed < 1 || snap.Stats.Total < 1 {
		t.Errorf("unexpected counters: %+v", snap.Stats)
	}

	// A blocked/unknown host over plain HTTP is refused with 403, no dial.
	resp, err = client.Get("http://unknown.example/")
	if err != nil {
		t.Fatalf("blocked GET via proxy: %v", err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden || !strings.Contains(string(body), "Blocked") {
		t.Fatalf("blocked GET = %d %q", resp.StatusCode, body)
	}
	waitFlow(t, srv, "http blocked", func(f Flow) bool {
		return f.Proto == "http" && f.Verdict == "blocked" && f.Host == "unknown.example"
	})
}

func rawConnect(t *testing.T, proxyAddr, target string) (net.Conn, *bufio.Reader, *http.Response) {
	t.Helper()
	conn, err := net.DialTimeout("tcp", proxyAddr, 2*time.Second)
	if err != nil {
		t.Fatalf("dial proxy: %v", err)
	}
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := io.WriteString(conn, "CONNECT "+target+" HTTP/1.1\r\nHost: "+target+"\r\n\r\n"); err != nil {
		conn.Close()
		t.Fatalf("write CONNECT: %v", err)
	}
	br := bufio.NewReader(conn)
	resp, err := http.ReadResponse(br, &http.Request{Method: http.MethodConnect})
	if err != nil {
		conn.Close()
		t.Fatalf("read CONNECT response: %v", err)
	}
	return conn, br, resp
}

func TestProxyConnect(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "tunnel-ok")
	}))
	defer backend.Close()

	const updateHost = "dus01.ps5.update.playstation.net"
	srv, proxyAddr := startProxy(t, Config{
		Mode:  ModeClosed,
		Block: []string{updateHost},
	})

	// (b) Blocked update host: 403 in closed mode...
	conn, _, resp := rawConnect(t, proxyAddr, updateHost+":443")
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	conn.Close()
	if resp.StatusCode != http.StatusForbidden || !strings.Contains(string(body), "Blocked") {
		t.Fatalf("CONNECT %s = %d %q, want 403", updateHost, resp.StatusCode, body)
	}
	waitFlow(t, srv, "connect blocked (closed)", func(f Flow) bool {
		return f.Proto == "connect" && f.Verdict == "blocked" && f.Host == updateHost && f.Port == 443
	})

	// ...and still 403 in open mode (blocklist wins).
	if err := srv.SetMode(ModeOpen); err != nil {
		t.Fatalf("SetMode(open): %v", err)
	}
	conn, _, resp = rawConnect(t, proxyAddr, updateHost+":443")
	resp.Body.Close()
	conn.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("CONNECT %s in open mode = %d, want 403", updateHost, resp.StatusCode)
	}
	f := waitFlow(t, srv, "connect blocked (open)", func(f Flow) bool {
		return f.Proto == "connect" && f.Verdict == "blocked" && f.Host == updateHost && f.Reason == "blocklist"
	})
	if f.Reason != "blocklist" {
		t.Errorf("reason = %q, want blocklist", f.Reason)
	}
	if err := srv.SetMode(ModeClosed); err != nil {
		t.Fatalf("SetMode(closed): %v", err)
	}

	// Unknown host in closed mode: 403 without dialing.
	conn, _, resp = rawConnect(t, proxyAddr, "unknown.example:443")
	resp.Body.Close()
	conn.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("unknown CONNECT = %d, want 403", resp.StatusCode)
	}

	// (c) Allowed CONNECT to the local backend: 200 then tunnel data.
	bu, err := url.Parse(backend.URL)
	if err != nil {
		t.Fatal(err)
	}
	conn, br, resp := rawConnect(t, proxyAddr, bu.Host)
	if resp.StatusCode != 200 {
		conn.Close()
		t.Fatalf("CONNECT %s = %d, want 200", bu.Host, resp.StatusCode)
	}
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := io.WriteString(conn, "GET / HTTP/1.1\r\nHost: "+bu.Host+"\r\nConnection: close\r\n\r\n"); err != nil {
		conn.Close()
		t.Fatalf("write request in the tunnel: %v", err)
	}
	inner, err := http.ReadResponse(br, &http.Request{Method: http.MethodGet})
	if err != nil {
		conn.Close()
		t.Fatalf("read response in the tunnel: %v", err)
	}
	body, _ = io.ReadAll(inner.Body)
	inner.Body.Close()
	if inner.StatusCode != 200 || string(body) != "tunnel-ok" {
		conn.Close()
		t.Fatalf("response in the tunnel = %d %q", inner.StatusCode, body)
	}
	// Close the client side so the splice finishes and the flow is marked done.
	conn.Close()
	f = waitFlow(t, srv, "connect allowed", func(f Flow) bool {
		return f.Proto == "connect" && f.Verdict == "allowed" && f.Host == "127.0.0.1" && f.State == "done"
	})
	if f.BytesDown < int64(len("tunnel-ok")) {
		t.Errorf("bytes_down = %d, want >= %d", f.BytesDown, len("tunnel-ok"))
	}
}
