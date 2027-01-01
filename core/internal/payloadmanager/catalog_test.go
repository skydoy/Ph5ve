package payloadmanager

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestCatalogAddAndSubmit(t *testing.T) {
	dir := t.TempDir()
	body := []byte("\x7fELF-approved-payload")
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(body)
	}))
	defer srv.Close()
	sum := sha256.Sum256(body)

	entries := []CatalogEntry{{
		ID: "demo", Name: "demo-tool", Title: "Demo tool", Source: "github.com/example/demo",
		Version: "1.0", Folder: "Tools", File: "demo-tool.elf",
		URL: srv.URL, SHA256: hex.EncodeToString(sum[:]),
	}}
	raw, _ := json.Marshal(entries)
	if err := os.WriteFile(filepath.Join(dir, catalogFileName), raw, 0o644); err != nil {
		t.Fatal(err)
	}

	pm := New(dir)
	// Use the test server's TLS client so the self-signed cert is trusted.
	pm.httpClient = srv.Client()

	if v := pm.CatalogView(); len(v) != 1 || v[0]["title"] != "Demo tool" {
		t.Fatalf("catalog view wrong: %v", v)
	}
	name, err := pm.AddFromCatalog("demo")
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	p := pm.Get(name)
	if p == nil || p.Version != "1.0" || p.Folder != "Tools" {
		t.Fatalf("added payload wrong: %+v", p)
	}
	if _, err := os.Stat(filepath.Join(dir, "demo-tool.elf")); err != nil {
		t.Fatalf("file not saved: %v", err)
	}

	if _, err := pm.SubmitURL("https://github.com/someone/repo"); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if _, err := pm.SubmitURL("http://evil.example/x"); err == nil {
		t.Fatal("expected rejection of non-github link")
	}
}
