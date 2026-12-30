package app

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"ph5ve/internal/webroot"
)

func freeTCPPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("freeTCPPort: %v", err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

func freeUDPPort(t *testing.T) int {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("freeUDPPort: %v", err)
	}
	defer pc.Close()
	return pc.LocalAddr().(*net.UDPAddr).Port
}

func dnsQuery(name string) []byte {
	b := []byte{0xbe, 0xef, 0x01, 0x00, 0, 1, 0, 0, 0, 0, 0, 0}
	for _, label := range strings.Split(name, ".") {
		b = append(b, byte(len(label)))
		b = append(b, label...)
	}
	b = append(b, 0, 0, 1, 0, 1)
	return b
}

// TestRunLifecycle starts the full host on free ports, talks to it over DNS,
// HTTPS and the admin panel, and shuts it down again.
func TestRunLifecycle(t *testing.T) {
	if len(webroot.CertPEM()) == 0 || len(webroot.KeyPEM()) == 0 {
		t.Skip("embedded assets not generated; run build/build.ps1 (or build.sh) before the tests")
	}
	if _, err := webroot.JB(); err != nil {
		t.Skipf("built-in jailbreak page is missing: %v", err)
	}

	dnsPort := freeUDPPort(t)
	httpsPort := freeTCPPort(t)
	adminPort := freeTCPPort(t)
	proxyPort := freeTCPPort(t)

	cfg := DefaultConfig()
	cfg.Mode = "offline"
	cfg.IP = "10.11.12.13" // advertised to the PS5, does not need to exist locally
	cfg.DNSPort = dnsPort
	cfg.HTTPSPort = httpsPort
	cfg.HTTPPort = 0
	cfg.AdminPort = adminPort
	cfg.ProxyPort = proxyPort

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() { errCh <- Run(ctx, cfg, "test") }()

	// Wait until the admin panel answers.
	statusURL := "http://127.0.0.1:" + itoa(adminPort) + "/api/status"
	client := &http.Client{Timeout: 500 * time.Millisecond}
	var status map[string]any
	deadline := time.Now().Add(5 * time.Second)
	for {
		resp, err := client.Get(statusURL)
		if err == nil {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if err := json.Unmarshal(body, &status); err == nil {
				break
			}
		}
		if time.Now().After(deadline) {
			cancel()
			t.Fatalf("admin panel did not answer in time: %v", err)
		}
		time.Sleep(50 * time.Millisecond)
	}

	// --- DNS: manuals.playstation.net -> advertised IP ---
	uc, err := net.Dial("udp", "127.0.0.1:"+itoa(dnsPort))
	if err != nil {
		t.Fatalf("dial dns: %v", err)
	}
	_ = uc.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := uc.Write(dnsQuery("manuals.playstation.net")); err != nil {
		t.Fatalf("write dns: %v", err)
	}
	buf := make([]byte, 4096)
	n, err := uc.Read(buf)
	if err != nil {
		t.Fatalf("read dns: %v", err)
	}
	resp := buf[:n]
	if resp[3]&0x0f != 0 || int(resp[7]) != 1 {
		t.Fatalf("unexpected DNS response: rcode=%d ancount=%d", resp[3]&0x0f, resp[7])
	}
	if !strings.Contains(string(resp), string([]byte{10, 11, 12, 13})) {
		t.Fatalf("DNS response does not contain the advertised IP 10.11.12.13: %x", resp)
	}
	uc.Close()

	// Blocked update server -> NXDOMAIN.
	uc, err = net.Dial("udp", "127.0.0.1:"+itoa(dnsPort))
	if err != nil {
		t.Fatalf("dial dns 2: %v", err)
	}
	_ = uc.SetDeadline(time.Now().Add(2 * time.Second))
	_, _ = uc.Write(dnsQuery("dus01.ps5.update.playstation.net"))
	n, err = uc.Read(buf)
	if err != nil {
		t.Fatalf("read dns 2: %v", err)
	}
	if got := buf[3] & 0x0f; got != 3 {
		t.Fatalf("update server: rcode=%d, want NXDOMAIN (3)", got)
	}
	uc.Close()

	// --- HTTPS jailbreak site ---
	tlsClient := &http.Client{
		Timeout:   3 * time.Second,
		Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
	}
	base := "https://127.0.0.1:" + itoa(httpsPort)

	hresp, err := tlsClient.Get(base + "/")
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	body, _ := io.ReadAll(hresp.Body)
	hresp.Body.Close()
	if hresp.StatusCode != 200 || !strings.Contains(string(body), "HenKatio") {
		t.Fatalf("GET / = %d (len %d)", hresp.StatusCode, len(body))
	}
	if cc := hresp.Header.Get("Cache-Control"); cc != "no-store, max-age=0" {
		t.Errorf("Cache-Control = %q", cc)
	}

	// The TLS key must never be downloadable.
	hresp, err = tlsClient.Get(base + "/cert.pem")
	if err != nil {
		t.Fatalf("GET /cert.pem: %v", err)
	}
	body, _ = io.ReadAll(hresp.Body)
	hresp.Body.Close()
	if hresp.StatusCode == 200 || strings.Contains(string(body), "PRIVATE KEY") || strings.Contains(string(body), "BEGIN CERTIFICATE") {
		t.Fatalf("GET /cert.pem = %d, TLS material exposed!", hresp.StatusCode)
	}

	// User's Guide paths redirect to /.
	tlsClient.CheckRedirect = func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }
	hresp, err = tlsClient.Get(base + "/document/pt/ps5/")
	if err != nil {
		t.Fatalf("GET /document/pt/ps5/: %v", err)
	}
	hresp.Body.Close()
	if hresp.StatusCode != http.StatusFound || hresp.Header.Get("Location") != "/" {
		t.Errorf("GET /document/pt/ps5/ = %d Location=%q", hresp.StatusCode, hresp.Header.Get("Location"))
	}

	// --- Admin status reflects the traffic ---
	hresp, err = client.Get(statusURL)
	if err != nil {
		t.Fatalf("GET status: %v", err)
	}
	body, _ = io.ReadAll(hresp.Body)
	hresp.Body.Close()
	var st struct {
		IP       string `json:"ip"`
		Mode     string `json:"mode"`
		PS5Seen  bool   `json:"ps5_seen"`
		JBServed bool   `json:"jb_served"`
		DNS      struct {
			Queries  uint64 `json:"queries"`
			Hijacked uint64 `json:"hijacked"`
			Blocked  uint64 `json:"blocked"`
		} `json:"dns"`
		Web struct {
			OK uint64 `json:"ok"`
		} `json:"web"`
	}
	if err := json.Unmarshal(body, &st); err != nil {
		t.Fatalf("status json: %v (%s)", err, body)
	}
	if st.IP != "10.11.12.13" || st.Mode != "offline" || !st.PS5Seen || !st.JBServed {
		t.Errorf("unexpected status: %+v", st)
	}
	if st.DNS.Hijacked != 1 || st.DNS.Blocked != 1 || st.DNS.Queries != 2 {
		t.Errorf("unexpected dns stats: %+v", st.DNS)
	}
	if st.Web.OK < 1 {
		t.Errorf("unexpected web stats: %+v", st.Web)
	}

	// --- Hive Proxy: endpoint + listener + banner ---
	proxyBase := "http://127.0.0.1:" + itoa(adminPort) + "/api/proxy"
	hresp, err = client.Get(proxyBase)
	if err != nil {
		t.Fatalf("GET /api/proxy: %v", err)
	}
	body, _ = io.ReadAll(hresp.Body)
	hresp.Body.Close()
	if hresp.StatusCode != 200 || !strings.Contains(string(body), "allowlist") {
		t.Fatalf("GET /api/proxy = %d %s", hresp.StatusCode, body)
	}
	// The proxy listener must be accepting connections.
	pc, err := net.DialTimeout("tcp", "127.0.0.1:"+itoa(proxyPort), time.Second)
	if err != nil {
		t.Fatalf("Hive Proxy does not accept connections on 127.0.0.1:%d: %v", proxyPort, err)
	}
	_ = pc.Close()
	// /api/status exposes the proxy address advertised to the PS5.
	hresp, err = client.Get(statusURL)
	if err != nil {
		t.Fatalf("GET status (proxy): %v", err)
	}
	body, _ = io.ReadAll(hresp.Body)
	hresp.Body.Close()
	var pst struct {
		ProxyAddr string `json:"proxy_addr"`
		Proxy     *struct {
			Stats struct {
				Mode string `json:"mode"`
			} `json:"stats"`
		} `json:"proxy"`
	}
	if err := json.Unmarshal(body, &pst); err != nil {
		t.Fatalf("status json (proxy): %v (%s)", err, body)
	}
	if pst.ProxyAddr != "10.11.12.13:"+itoa(proxyPort) {
		t.Errorf("proxy_addr = %q, want 10.11.12.13:%d", pst.ProxyAddr, proxyPort)
	}
	if pst.Proxy == nil || pst.Proxy.Stats.Mode != "closed" {
		t.Errorf("proxy missing from the status: %+v", pst.Proxy)
	}
	// The banner tells the user how to configure the proxy on the PS5.
	if b := banner(cfg, "test", cfg.IP, nil, "dns", "https", "http", "admin", "", "0.0.0.0:"+itoa(proxyPort), "site"); !strings.Contains(b, "Proxy Server = 10.11.12.13 : "+itoa(proxyPort)) {
		t.Errorf("banner without the proxy instruction:\n%s", b)
	}

	// --- OpenNP mini-hub mounted on the admin server ---
	npBase := "http://127.0.0.1:" + itoa(adminPort) + "/np"
	hresp, err = client.Get(npBase + "/api/stats")
	if err != nil {
		t.Fatalf("GET /np/api/stats: %v", err)
	}
	body, _ = io.ReadAll(hresp.Body)
	hresp.Body.Close()
	if hresp.StatusCode != 200 || !strings.Contains(string(body), "OpenNP") {
		t.Fatalf("GET /np/api/stats = %d %s", hresp.StatusCode, body)
	}
	hresp, err = client.Get(npBase + "/")
	if err != nil {
		t.Fatalf("GET /np/: %v", err)
	}
	body, _ = io.ReadAll(hresp.Body)
	hresp.Body.Close()
	if hresp.StatusCode != 200 || !strings.Contains(string(body), "Play-Mesh") {
		t.Fatalf("GET /np/ = %d", hresp.StatusCode)
	}

	// --- Clean shutdown ---
	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Run returned an error on shutdown: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not stop after the context was cancelled")
	}

	// DNS must be closed after shutdown.
	uc, err = net.Dial("udp", "127.0.0.1:"+itoa(dnsPort))
	if err == nil {
		_ = uc.SetDeadline(time.Now().Add(300 * time.Millisecond))
		_, _ = uc.Write(dnsQuery("manuals.playstation.net"))
		if _, err := uc.Read(buf); err == nil {
			t.Error("DNS still answers after the shutdown")
		}
		uc.Close()
	}
}

// TestRunPortInUse ensures a clear error is returned when a required port is
// already taken.
func TestRunPortInUse(t *testing.T) {
	if len(webroot.CertPEM()) == 0 {
		t.Skip("embedded assets not generated")
	}
	blocker, err := net.ListenPacket("udp", "0.0.0.0:0")
	if err != nil {
		t.Fatal(err)
	}
	defer blocker.Close()
	busyPort := blocker.LocalAddr().(*net.UDPAddr).Port

	cfg := DefaultConfig()
	cfg.DNSPort = busyPort
	cfg.HTTPSPort = freeTCPPort(t)
	cfg.HTTPPort = 0
	cfg.AdminPort = freeTCPPort(t)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	err = Run(ctx, cfg, "test")
	if err == nil || !strings.Contains(err.Error(), "open the DNS server") {
		t.Fatalf("error = %v, want a clear message about the busy DNS port", err)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
