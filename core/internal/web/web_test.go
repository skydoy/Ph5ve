package web

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func testFS() fstest.MapFS {
	return fstest.MapFS{
		"index.html":       {Data: []byte("<!doctype html><title>HenKatio</title>")},
		"styles.css":       {Data: []byte("body{color:red}")},
		"src/main.js":      {Data: []byte("console.log('jb')")},
		"elfldr.elf":       {Data: []byte{0x7f, 'E', 'L', 'F'}},
		"project-logo.png": {Data: []byte{0x89, 'P', 'N', 'G'}},
		"cert.pem":         {Data: []byte("-----BEGIN CERTIFICATE-----SEGREDO")},
		"key.pem":          {Data: []byte("-----BEGIN PRIVATE KEY-----SEGREDO")},
		"logs/server.log":  {Data: []byte("log")},
		".git/config":      {Data: []byte("git")},
	}
}

func TestServeSite(t *testing.T) {
	site := NewSite(testFS(), nil)
	h := site.Handler()

	get := func(method, path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// Root serves index.html.
	rec := get(http.MethodGet, "/")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "HenKatio") {
		t.Fatalf("GET / = %d %q", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store, max-age=0" {
		t.Errorf("Cache-Control = %q", cc)
	}
	if n := rec.Header().Get("X-Content-Type-Options"); n != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q", n)
	}

	// Static files keep the right MIME type.
	for path, want := range map[string]string{
		"/styles.css":       "text/css; charset=utf-8",
		"/src/main.js":      "text/javascript; charset=utf-8",
		"/elfldr.elf":       "application/octet-stream",
		"/project-logo.png": "image/png",
	} {
		rec := get(http.MethodGet, path)
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s = %d", path, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != want {
			t.Errorf("GET %s Content-Type = %q, quero %q", path, ct, want)
		}
	}

	// Unknown paths (e.g. the User's Guide /document/pt/ps5/) redirect to /.
	for _, path := range []string{"/document/pt/ps5/", "/document/en/ps5", "/nao-existe"} {
		rec := get(http.MethodGet, path)
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/" {
			t.Errorf("GET %s = %d Location=%q, quero 302 /", path, rec.Code, rec.Header().Get("Location"))
		}
	}

	// Secrets and development files are never served.
	for _, path := range []string{"/cert.pem", "/key.pem", "/logs/server.log", "/.git/config", "/../cert.pem", "/src/../../cert.pem"} {
		rec := get(http.MethodGet, path)
		if rec.Code == http.StatusOK {
			t.Errorf("GET %s devia ser negado, veio 200", path)
		}
		if strings.Contains(rec.Body.String(), "SEGREDO") {
			t.Errorf("GET %s expôs material secreto", path)
		}
	}

	// HEAD has no body.
	rec = get(http.MethodHead, "/")
	if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
		t.Errorf("HEAD / = %d com %d bytes no corpo", rec.Code, rec.Body.Len())
	}
	if rec.Header().Get("Content-Length") == "" {
		t.Error("HEAD / sem Content-Length")
	}

	// POST is refused.
	if rec := get(http.MethodPost, "/"); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST / = %d, quero 405", rec.Code)
	}

	st := site.Stats.Snapshot()
	if st.Requests == 0 || st.OK == 0 || st.Redirects != 3 {
		t.Errorf("stats inesperadas: %+v", st)
	}
}

func TestTLSConfig(t *testing.T) {
	certPEM, keyPEM := selfSigned(t)

	cfg, err := TLSConfig(certPEM, keyPEM)
	if err != nil {
		t.Fatalf("TLSConfig: %v", err)
	}
	if cfg.MinVersion != tls.VersionTLS12 {
		t.Errorf("MinVersion = %x, quero TLS 1.2", cfg.MinVersion)
	}
	if len(cfg.Certificates) != 1 {
		t.Fatalf("certificados = %d", len(cfg.Certificates))
	}

	// A real TLS handshake using the config.
	srv := httptest.NewUnstartedServer(NewSite(testFS(), nil).Handler())
	srv.TLS = cfg
	srv.StartTLS()
	defer srv.Close()
	client := srv.Client()
	resp, err := client.Get(srv.URL + "/")
	if err != nil {
		t.Fatalf("GET TLS: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || !strings.Contains(string(body), "HenKatio") {
		t.Fatalf("TLS GET = %d %q", resp.StatusCode, body)
	}

	if _, err := TLSConfig([]byte("lixo"), []byte("lixo")); err == nil {
		t.Error("TLSConfig devia falhar com PEM inválido")
	}
}

func TestRedirectHandler(t *testing.T) {
	h := RedirectHandler(nil, 443)

	req := httptest.NewRequest(http.MethodGet, "http://192.168.1.50:80/document/pt/ps5/?a=1", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound {
		t.Fatalf("code = %d", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "https://192.168.1.50/document/pt/ps5/?a=1" {
		t.Fatalf("Location = %q", loc)
	}

	req = httptest.NewRequest(http.MethodGet, "http://[::1]:8080/", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if loc := rec.Header().Get("Location"); loc != "https://[::1]/" {
		t.Fatalf("Location IPv6 = %q", loc)
	}

	// Non-standard HTTPS port is kept in the redirect.
	h2 := RedirectHandler(nil, 8443)
	req = httptest.NewRequest(http.MethodGet, "http://192.168.1.50:8080/document/pt/ps5/", nil)
	rec = httptest.NewRecorder()
	h2.ServeHTTP(rec, req)
	if loc := rec.Header().Get("Location"); loc != "https://192.168.1.50:8443/document/pt/ps5/" {
		t.Fatalf("Location porta 8443 = %q", loc)
	}
	req = httptest.NewRequest(http.MethodGet, "http://[::1]:8080/x", nil)
	rec = httptest.NewRecorder()
	h2.ServeHTTP(rec, req)
	if loc := rec.Header().Get("Location"); loc != "https://[::1]:8443/x" {
		t.Fatalf("Location IPv6 porta 8443 = %q", loc)
	}
}

func selfSigned(t *testing.T) (certPEM, keyPEM []byte) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "manuals.playstation.net"},
		DNSNames:              []string{"manuals.playstation.net"},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create cert: %v", err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatalf("marshal key: %v", err)
	}
	certPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	return certPEM, keyPEM
}
