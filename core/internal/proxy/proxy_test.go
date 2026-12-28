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
		{"closed desconhecido", "unknown.example", 443, false},
		{"closed desconhecido www", "www.google.com", 80, false},
		{"local IP do LocalIP", "192.168.1.50", 443, true},
		{"outro IP do LocalIP", "10.0.0.7", 8080, true},
		{"outro IP local nao listado", "10.0.0.8", 443, false},
		{"loopback", "127.0.0.1", 8080, true},
		{"localhost", "localhost", 80, true},
		{"sub.localhost", "app.localhost", 80, true},
		{"ph5ve", "ph5ve", 80, true},
		{"hive", "hive", 80, true},
		{"allowlist exato", "allowed.example", 443, true},
		{"allowlist subdominio", "sub.allowed.example", 443, true},
		{"allowlist subdominio profundo", "a.b.allowed.example", 443, true},
		{"allowlist nao cobre sufixo parecido", "notallowed.example", 443, false},
		{"allowlist exacto = so o host", "exact.example", 443, true},
		{"allowlist exacto = nao cobre sub", "sub.exact.example", 443, false},
		{"allowlist com porta certa", "port.example", 8443, true},
		{"allowlist com porta errada", "port.example", 443, false},
		{"bloqueado", "blocked.example", 443, false},
		{"bloqueado subdominio", "sub.blocked.example", 443, false},
		{"bloqueado updates", "dus01.ps5.update.playstation.net", 443, false},
		{"bloqueio exacto = cobre o host", "only.example", 443, false},
		{"bloqueio exacto = nao cobre sub", "sub.only.example", 443, false},
		{"host vazio", "", 443, false},
		{"host so espacos", "   ", 443, false},
		{"host com maiusculas e ponto final", "ALLOWED.EXAMPLE.", 443, true},
	}
	for _, tc := range cases {
		got, reason := srv.decide(tc.host, tc.port)
		if got != tc.want {
			t.Errorf("%s: decide(%q, %d) = %v (%s), quero %v", tc.name, tc.host, tc.port, got, reason, tc.want)
		}
	}

	// A allowlist entry that is also on the blocklist is refused.
	if err := srv.AddAllow("blocked.example"); err != nil {
		t.Fatalf("AddAllow: %v", err)
	}
	if ok, reason := srv.decide("blocked.example", 443); ok || reason != "lista de bloqueio" {
		t.Errorf("bloqueio devia ganhar a allowlist: ok=%v reason=%q", ok, reason)
	}

	// Open mode: everything except the blocklist (and the empty host).
	if err := srv.SetMode(ModeOpen); err != nil {
		t.Fatalf("SetMode(open): %v", err)
	}
	if ok, _ := srv.decide("unknown.example", 443); !ok {
		t.Error("modo aberto devia permitir host desconhecido")
	}
	if ok, _ := srv.decide("www.google.com", 80); !ok {
		t.Error("modo aberto devia permitir www.google.com")
	}
	if ok, reason := srv.decide("blocked.example", 443); ok || reason != "lista de bloqueio" {
		t.Errorf("modo aberto: bloqueio devia ganhar: ok=%v reason=%q", ok, reason)
	}
	if ok, reason := srv.decide("sub.blocked.example", 443); ok || reason != "lista de bloqueio" {
		t.Errorf("modo aberto: bloqueio de subdominio devia ganhar: ok=%v reason=%q", ok, reason)
	}
	if ok, reason := srv.decide("dus01.ps5.update.playstation.net", 443); ok || reason != "lista de bloqueio" {
		t.Errorf("modo aberto: updates devia continuar bloqueado: ok=%v reason=%q", ok, reason)
	}
	if ok, _ := srv.decide("", 443); ok {
		t.Error("host vazio devia ser negado mesmo em modo aberto")
	}

	// Back to closed: unknown is denied again.
	if err := srv.SetMode(ModeClosed); err != nil {
		t.Fatalf("SetMode(closed): %v", err)
	}
	if ok, reason := srv.decide("unknown.example", 443); ok || reason != "colmeia fechada" {
		t.Errorf("closed: ok=%v reason=%q", ok, reason)
	}
}

func TestAllowlistAndMode(t *testing.T) {
	if _, err := New(Config{Mode: "turbo"}); err == nil {
		t.Fatal("New devia rejeitar modo inválido")
	}
	srv, err := New(Config{Mode: ""}) // empty mode -> closed
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if srv.Mode() != ModeClosed {
		t.Fatalf("modo por omissão = %q, quero closed", srv.Mode())
	}

	for _, raw := range []string{"", "   ", "com espaco.example", "com/slash.example", "a\tb", strings.Repeat("a", 254)} {
		if err := srv.AddAllow(raw); err == nil {
			t.Errorf("AddAllow(%q) devia falhar", raw)
		}
	}
	if got := srv.Allowlist(); len(got) != 0 {
		t.Fatalf("allowlist devia estar vazia: %v", got)
	}

	if err := srv.AddAllow("  Example.COM. "); err != nil {
		t.Fatalf("AddAllow: %v", err)
	}
	if err := srv.AddAllow("*.example.com"); err != nil {
		t.Fatalf("AddAllow duplicado: %v", err)
	}
	got := srv.Allowlist()
	if len(got) != 1 || got[0] != "example.com" {
		t.Fatalf("allowlist = %v, quero [example.com]", got)
	}
	if ok, _ := srv.decide("example.com", 443); !ok {
		t.Error("example.com devia estar permitido")
	}
	if ok, _ := srv.decide("cdn.example.com", 443); !ok {
		t.Error("sub.exemplo devia estar permitido")
	}

	// The snapshot's allowlist is a copy.
	got[0] = "mutado.example"
	if again := srv.Allowlist(); len(again) != 1 || again[0] != "example.com" {
		t.Fatalf("Allowlist devolveu slice interno: %v", again)
	}

	if !srv.RemoveAllow("EXAMPLE.COM") {
		t.Error("RemoveAllow devia encontrar example.com")
	}
	if srv.RemoveAllow("example.com") {
		t.Error("RemoveAllow repetido devia devolver false")
	}
	if ok, _ := srv.decide("example.com", 443); ok {
		t.Error("example.com não devia estar permitido depois de removido")
	}

	if err := srv.SetMode("OPEN"); err != nil {
		t.Fatalf("SetMode(OPEN): %v", err)
	}
	if srv.Mode() != ModeOpen {
		t.Errorf("Mode() = %q, quero open", srv.Mode())
	}
	if err := srv.SetMode("bogus"); err == nil {
		t.Error("SetMode(bogus) devia falhar")
	}
	if srv.Mode() != ModeOpen {
		t.Errorf("modo mudou após SetMode inválido: %q", srv.Mode())
	}
	if err := srv.SetMode("closed"); err != nil {
		t.Fatalf("SetMode(closed): %v", err)
	}

	snap := srv.Snapshot(10)
	if snap.Stats.Mode != ModeClosed || snap.Stats.Total != 0 {
		t.Errorf("snapshot inesperado: %+v", snap.Stats)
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
		t.Errorf("parseSNI(Example.COM com extensão extra) = %q, %v", got, ok)
	}

	// Negative cases.
	for _, tc := range []struct {
		name string
		rec  []byte
	}{
		{"vazio", nil},
		{"curto", []byte{0x16, 0x03}},
		{"nao handshake", []byte{0x17, 0x03, 0x03, 0x00, 0x05, 1, 2, 3, 4, 5}},
		{"application data", append([]byte{0x17, 0x03, 0x03, 0x00, 0x04}, buildClientHello("example.com", false)[5:]...)},
		{"truncado", buildClientHello("example.com", false)[:20]},
		{"sem server_name", []byte{0x16, 0x03, 0x01, 0x00, 0x04, 0x01, 0x00, 0x00, 0x00}},
	} {
		if got, ok := parseSNI(tc.rec); ok {
			t.Errorf("%s: parseSNI = %q, %v; quero falha", tc.name, got, ok)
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
		t.Fatalf("ler cabeçalho TLS: %v", err)
	}
	rec := make([]byte, 5+int(binary.BigEndian.Uint16(hdr[3:5])))
	copy(rec, hdr)
	if _, err := io.ReadFull(s, rec[5:]); err != nil {
		s.Close()
		t.Fatalf("ler ClientHello: %v", err)
	}
	s.Close()
	<-done
	if got, ok := parseSNI(rec); !ok || got != "example.com" {
		t.Errorf("parseSNI(ClientHello real) = %q, %v", got, ok)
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
			t.Fatalf("fluxo não encontrado a tempo (%s); fluxos=%+v", what, srv.Snapshot(50).Flows)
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
	resp, err := client.Get(backend.URL + "/teste")
	if err != nil {
		t.Fatalf("GET via proxy: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || string(body) != "ola-hive" {
		t.Fatalf("GET via proxy = %d %q", resp.StatusCode, body)
	}
	f := waitFlow(t, srv, "http permitido", func(f Flow) bool {
		return f.Proto == "http" && f.Verdict == "allowed" && f.Host == "127.0.0.1" &&
			f.State == "done" && f.BytesDown >= int64(len("ola-hive"))
	})
	if f.State != "done" || f.BytesDown < int64(len("ola-hive")) {
		t.Errorf("fluxo http inesperado: %+v", f)
	}
	if snap := srv.Snapshot(10); snap.Stats.Allowed < 1 || snap.Stats.Total < 1 {
		t.Errorf("contadores inesperados: %+v", snap.Stats)
	}

	// A blocked/unknown host over plain HTTP is refused with 403, no dial.
	resp, err = client.Get("http://unknown.example/")
	if err != nil {
		t.Fatalf("GET bloqueado via proxy: %v", err)
	}
	body, _ = io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden || !strings.Contains(string(body), "Bloqueado") {
		t.Fatalf("GET bloqueado = %d %q", resp.StatusCode, body)
	}
	waitFlow(t, srv, "http bloqueado", func(f Flow) bool {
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
		t.Fatalf("escrever CONNECT: %v", err)
	}
	br := bufio.NewReader(conn)
	resp, err := http.ReadResponse(br, &http.Request{Method: http.MethodConnect})
	if err != nil {
		conn.Close()
		t.Fatalf("ler resposta CONNECT: %v", err)
	}
	return conn, br, resp
}

func TestProxyConnect(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "tunel-ok")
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
	if resp.StatusCode != http.StatusForbidden || !strings.Contains(string(body), "Bloqueado") {
		t.Fatalf("CONNECT %s = %d %q, quero 403", updateHost, resp.StatusCode, body)
	}
	waitFlow(t, srv, "connect bloqueado (closed)", func(f Flow) bool {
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
		t.Fatalf("CONNECT %s em modo aberto = %d, quero 403", updateHost, resp.StatusCode)
	}
	f := waitFlow(t, srv, "connect bloqueado (open)", func(f Flow) bool {
		return f.Proto == "connect" && f.Verdict == "blocked" && f.Host == updateHost && f.Reason == "lista de bloqueio"
	})
	if f.Reason != "lista de bloqueio" {
		t.Errorf("razão = %q, quero lista de bloqueio", f.Reason)
	}
	if err := srv.SetMode(ModeClosed); err != nil {
		t.Fatalf("SetMode(closed): %v", err)
	}

	// Unknown host in closed mode: 403 without dialing.
	conn, _, resp = rawConnect(t, proxyAddr, "desconhecido.example:443")
	resp.Body.Close()
	conn.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("CONNECT desconhecido = %d, quero 403", resp.StatusCode)
	}

	// (c) Allowed CONNECT to the local backend: 200 then tunnel data.
	bu, err := url.Parse(backend.URL)
	if err != nil {
		t.Fatal(err)
	}
	conn, br, resp := rawConnect(t, proxyAddr, bu.Host)
	if resp.StatusCode != 200 {
		conn.Close()
		t.Fatalf("CONNECT %s = %d, quero 200", bu.Host, resp.StatusCode)
	}
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := io.WriteString(conn, "GET / HTTP/1.1\r\nHost: "+bu.Host+"\r\nConnection: close\r\n\r\n"); err != nil {
		conn.Close()
		t.Fatalf("escrever pedido no túnel: %v", err)
	}
	inner, err := http.ReadResponse(br, &http.Request{Method: http.MethodGet})
	if err != nil {
		conn.Close()
		t.Fatalf("ler resposta no túnel: %v", err)
	}
	body, _ = io.ReadAll(inner.Body)
	inner.Body.Close()
	if inner.StatusCode != 200 || string(body) != "tunel-ok" {
		conn.Close()
		t.Fatalf("resposta no túnel = %d %q", inner.StatusCode, body)
	}
	// Close the client side so the splice finishes and the flow is marked done.
	conn.Close()
	f = waitFlow(t, srv, "connect permitido", func(f Flow) bool {
		return f.Proto == "connect" && f.Verdict == "allowed" && f.Host == "127.0.0.1" && f.State == "done"
	})
	if f.BytesDown < int64(len("tunel-ok")) {
		t.Errorf("bytes_down = %d, quero >= %d", f.BytesDown, len("tunel-ok"))
	}
}
