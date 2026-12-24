package admin

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"ph5ve/internal/dns"
	"ph5ve/internal/exports"
	"ph5ve/internal/logbus"
	"ph5ve/internal/np"
	"ph5ve/internal/web"
)

func testNP(t *testing.T) *np.Hub {
	t.Helper()
	h, err := np.New(np.Config{AllowGuest: true})
	if err != nil {
		t.Fatalf("np.New: %v", err)
	}
	return h
}

func dnsQuery(name string) []byte {
	b := []byte{0x12, 0x34, 0x01, 0x00, 0, 1, 0, 0, 0, 0, 0, 0}
	for _, label := range strings.Split(name, ".") {
		b = append(b, byte(len(label)))
		b = append(b, label...)
	}
	b = append(b, 0, 0, 1, 0, 1)
	return b
}

func TestAdminEndpoints(t *testing.T) {
	bus := logbus.New(50, nil)
	bus.Add("APP", "info", "teste de arranque")

	dnsSrv := dns.NewServer(dns.ModeOffline, &dns.Rules{
		HijackIP: net.ParseIP("192.168.1.50"),
		Hijack:   []string{"manuals.playstation.net"},
		Block:    []string{"dus01.ps5.update.playstation.net"},
	}, nil, time.Second, bus)
	if resp := dnsSrv.Handle(dnsQuery("manuals.playstation.net")); resp == nil {
		t.Fatal("DNS não respondeu")
	}

	site := web.NewSite(fstest.MapFS{
		"index.html": {Data: []byte("<html>HenKatio</html>")},
	}, bus)
	rec := httptest.NewRecorder()
	site.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / no site = %d", rec.Code)
	}

	opts := Options{
		Version:    "0.1.0",
		Mode:       "offline",
		ModeLabel:  "Offline",
		IP:         "192.168.1.50",
		IPs:        []string{"192.168.1.50"},
		Started:    time.Now().Add(-5 * time.Second),
		DNSAddr:    "0.0.0.0:53",
		HTTPSAddr:  "0.0.0.0:443",
		HTTPAddr:   "0.0.0.0:80",
		AdminAddr:  "0.0.0.0:8080",
		Upstream:   []string{"9.9.9.9:53"},
		Blocklists: []string{"updates"},
		Bus:        bus,
		DNS:        dnsSrv,
		Web:        site,
		Exports:    exports.Default("192.168.1.50"),
		NP:         testNP(t),
	}
	h := Handler(opts)

	// Dashboard HTML.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Ph5ve") || !strings.Contains(rec.Body.String(), "/api/status") {
		t.Fatalf("dashboard = %d", rec.Code)
	}

	// Status JSON.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/status", nil))
	if rec.Code != 200 {
		t.Fatalf("/api/status = %d", rec.Code)
	}
	var st Status
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatalf("json status: %v", err)
	}
	if st.App != "Ph5ve" || st.Version != "0.1.0" || st.Mode != "offline" || st.IP != "192.168.1.50" {
		t.Errorf("status inesperado: %+v", st)
	}
	if !st.PS5Seen || st.DNS.Hijacked != 1 || st.DNS.Queries != 1 {
		t.Errorf("DNS stats inesperadas: %+v", st.DNS)
	}
	if st.NP == nil || st.NP.Hub != "OpenNP "+np.Version {
		t.Errorf("NP stats inesperadas: %+v", st.NP)
	}
	// OpenNP endpoints are mounted under /np/.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/np/api/stats", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "OpenNP") {
		t.Errorf("GET /np/api/stats = %d %s", rec.Code, rec.Body.String())
	}
	if !st.JBServed || st.Web.OK != 1 {
		t.Errorf("Web stats inesperadas: %+v", st.Web)
	}
	if st.UptimeSeconds < 4 {
		t.Errorf("uptime = %d", st.UptimeSeconds)
	}

	// Logs with a limit.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/logs?n=1", nil))
	var logs struct {
		Entries []logbus.Entry `json:"entries"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &logs); err != nil {
		t.Fatalf("json logs: %v", err)
	}
	if len(logs.Entries) != 1 {
		t.Fatalf("logs = %d entradas, quero 1", len(logs.Entries))
	}

	// Exports.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/export/dnsmasq.conf", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "address=/manuals.playstation.net/192.168.1.50") {
		t.Fatalf("export dnsmasq = %d", rec.Code)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "dnsmasq.conf") {
		t.Errorf("Content-Disposition = %q", cd)
	}
	for name := range exports.Files(exports.Default("x")) {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/export/"+name, nil))
		if rec.Code != 200 || rec.Body.Len() == 0 {
			t.Errorf("export %s = %d (%d bytes)", name, rec.Code, rec.Body.Len())
		}
	}

	// Unknown export and unknown path.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/export/nao-existe", nil))
	if rec.Code != 404 {
		t.Errorf("export inexistente = %d, quero 404", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/outra-coisa", nil))
	if rec.Code != 404 {
		t.Errorf("caminho desconhecido = %d, quero 404", rec.Code)
	}
}
