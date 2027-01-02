package payloadmanager

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

var testPayload = []byte("\x7fELF-fake-payload-contents-for-tests")

func newTestManager(t *testing.T) (*PayloadManager, *http.ServeMux, string) {
	t.Helper()
	dir := t.TempDir()
	pm := New(dir)
	pm.Remove(builtinOpenNPName) // start tests from a clean slate (no bundled payload)
	mux := http.NewServeMux()
	pm.Handler(mux)
	return pm, mux, dir
}

// uploadViaHTTP faz upload multipart real (httptest + multipart.Writer).
func uploadViaHTTP(t *testing.T, mux http.Handler, filename string, content []byte) string {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("payload", filename)
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := fw.Write(content); err != nil {
		t.Fatalf("write form file: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/payloads", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("upload status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		OK   bool   `json:"ok"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode upload response %q: %v", rec.Body.String(), err)
	}
	if !resp.OK || resp.Name == "" {
		t.Fatalf("unexpected upload response: %+v", resp)
	}
	return resp.Name
}

func TestUploadListSnapshotAndServing(t *testing.T) {
	pm, mux, dir := newTestManager(t)

	name := uploadViaHTTP(t, mux, "test.elf", testPayload)
	if name != "test" {
		t.Fatalf("upload name = %q, want %q", name, "test")
	}

	// File on disk with the exact content.
	data, err := os.ReadFile(filepath.Join(dir, "test.elf"))
	if err != nil {
		t.Fatalf("read uploaded file: %v", err)
	}
	if !bytes.Equal(data, testPayload) {
		t.Fatalf("uploaded content mismatch: %q", data)
	}

	// List / Get / Snapshot.
	list := pm.List()
	if len(list) != 1 || list[0].Name != "test" || list[0].File != "test.elf" || list[0].Size != int64(len(testPayload)) {
		t.Fatalf("unexpected List: %+v", list)
	}
	if pm.Get("test") == nil {
		t.Fatal("Get(test) = nil")
	}
	snap := pm.Snapshot()
	if snap["total"] != 1 {
		t.Fatalf("Snapshot total = %v, want 1", snap["total"])
	}
	payloads, ok := snap["payloads"].([]map[string]any)
	if !ok || len(payloads) != 1 || payloads[0]["name"] != "test" {
		t.Fatalf("unexpected Snapshot payloads: %v", snap["payloads"])
	}

	// GET /api/payloads returns the snapshot as JSON.
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/payloads", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"test"`) {
		t.Fatalf("GET /api/payloads = %d %s", rec.Code, rec.Body.String())
	}

	// Serving the file.
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/payloads/test.elf", nil))
	if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), testPayload) {
		t.Fatalf("serving test.elf = %d %q", rec.Code, rec.Body.Bytes())
	}
}

// startFakeConsole accepts one TCP connection on 127.0.0.1:0 (ephemeral port,
// never 9021) and delivers the received bytes on a channel.
func startFakeConsole(t *testing.T) (port int, received <-chan []byte) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	ch := make(chan []byte, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			ch <- nil
			return
		}
		defer conn.Close()
		data, _ := io.ReadAll(conn)
		ch <- data
	}()
	host, portStr, err := net.SplitHostPort(ln.Addr().String())
	if err != nil || host != "127.0.0.1" {
		t.Fatalf("unexpected listener addr %q (err=%v)", ln.Addr().String(), err)
	}
	port, err = strconv.Atoi(portStr)
	if err != nil {
		t.Fatalf("parse listener port %q: %v", portStr, err)
	}
	return port, ch
}

func awaitReceived(t *testing.T, ch <-chan []byte) []byte {
	t.Helper()
	select {
	case data := <-ch:
		return data
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for payload on fake console")
		return nil
	}
}

func TestSendToConsoleListener(t *testing.T) {
	pm, mux, _ := newTestManager(t)
	uploadViaHTTP(t, mux, "test.elf", testPayload)

	// Configurable port: no 9021 in the tests.
	port, received := startFakeConsole(t)
	pm.SetSendPort(port)
	pm.SetSendTimeout(5 * time.Second)

	if err := pm.Send("test", "127.0.0.1"); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if got := awaitReceived(t, received); !bytes.Equal(got, testPayload) {
		t.Fatalf("console received %q, want %q", got, testPayload)
	}

	// SendWithPort returns the byte count and accepts the file name.
	port, received = startFakeConsole(t)
	n, err := pm.SendWithPort("test.elf", "127.0.0.1", port)
	if err != nil {
		t.Fatalf("SendWithPort: %v", err)
	}
	if n != int64(len(testPayload)) {
		t.Fatalf("SendWithPort bytes = %d, want %d", n, len(testPayload))
	}
	if got := awaitReceived(t, received); !bytes.Equal(got, testPayload) {
		t.Fatalf("console received %q, want %q", got, testPayload)
	}
}

func TestSendValidationAndEndpoint(t *testing.T) {
	pm, mux, _ := newTestManager(t)
	uploadViaHTTP(t, mux, "test.elf", testPayload)
	port, received := startFakeConsole(t)
	pm.SetSendPort(port)
	pm.SetSendTimeout(5 * time.Second)

	postSend := func(body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/payloads/send", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		mux.ServeHTTP(rec, req)
		return rec
	}

	// Success: 200 {"ok":true,"bytes":N} and bytes delivered.
	rec := postSend(`{"name":"test","ip":"127.0.0.1"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /send = %d %s", rec.Code, rec.Body.String())
	}
	var okResp struct {
		OK    bool  `json:"ok"`
		Bytes int64 `json:"bytes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &okResp); err != nil {
		t.Fatalf("decode /send response: %v", err)
	}
	if !okResp.OK || okResp.Bytes != int64(len(testPayload)) {
		t.Fatalf("unexpected /send response: %+v", okResp)
	}
	if got := awaitReceived(t, received); !bytes.Equal(got, testPayload) {
		t.Fatalf("console received %q", got)
	}

	// Invalid IP, traversal and missing payload → readable 400.
	for _, body := range []string{
		`{"name":"test","ip":"not-an-ip"}`,
		`{"name":"test","ip":""}`,
		`{"name":"../secret","ip":"127.0.0.1"}`,
		`{"name":"..\\secret","ip":"127.0.0.1"}`,
		`{"name":"missing","ip":"127.0.0.1"}`,
		`{"name":"","ip":"127.0.0.1"}`,
		`{"ip":"127.0.0.1"}`,
	} {
		rec := postSend(body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("POST /send %s = %d %s, want 400", body, rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "error") {
			t.Fatalf("POST /send %s response without a readable error: %s", body, rec.Body.String())
		}
	}

	// Malformed JSON → 400; wrong method → 405.
	if rec := postSend(`{bad json`); rec.Code != http.StatusBadRequest {
		t.Fatalf("POST /send bad json = %d, want 400", rec.Code)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/payloads/send", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /send = %d, want 405", rec.Code)
	}

	// Connection error (closed port) → 502 through the endpoint, error through Send.
	freePort := unusedTCPPort(t)
	if _, err := pm.SendWithPort("test", "127.0.0.1", freePort); err == nil {
		t.Fatal("SendWithPort to a closed port should fail")
	}
	pm.SetSendPort(freePort)
	if rec := postSend(`{"name":"test","ip":"127.0.0.1"}`); rec.Code != http.StatusBadGateway {
		t.Fatalf("POST /send closed port = %d %s, want 502", rec.Code, rec.Body.String())
	}
}

func unusedTCPPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	port, err := strconv.Atoi(ln.Addr().String()[strings.LastIndex(ln.Addr().String(), ":")+1:])
	ln.Close()
	if err != nil {
		t.Fatalf("port: %v", err)
	}
	return port
}

func TestRemoveByQueryAndByBody(t *testing.T) {
	pm, mux, dir := newTestManager(t)
	uploadViaHTTP(t, mux, "alpha.elf", testPayload)
	uploadViaHTTP(t, mux, "beta.elf", testPayload)
	if len(pm.List()) != 2 {
		t.Fatalf("List len = %d, want 2", len(pm.List()))
	}

	// Por query string.
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/payloads?name=alpha", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Fatalf("DELETE ?name=alpha = %d %s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "alpha.elf")); !os.IsNotExist(err) {
		t.Fatalf("alpha.elf should have been removed (stat err=%v)", err)
	}

	// Por body JSON.
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/api/payloads", strings.NewReader(`{"name":"beta"}`))
	req.Header.Set("Content-Type", "application/json")
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Fatalf("DELETE body beta = %d %s", rec.Code, rec.Body.String())
	}
	if len(pm.List()) != 0 {
		t.Fatalf("List after the removes = %d, want 0", len(pm.List()))
	}

	// No name (query or body) → 400. Missing → 200 {"ok":false}.
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/payloads", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("DELETE without name = %d %s, want 400", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/payloads?name=nope", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok":false`) {
		t.Fatalf("DELETE missing = %d %s", rec.Code, rec.Body.String())
	}
}

func TestServingPathTraversalRefused(t *testing.T) {
	_, mux, dir := newTestManager(t)
	uploadViaHTTP(t, mux, "test.elf", testPayload)

	// Secret outside filesDir (in the parent directory).
	secret := []byte("TOP-SECRET")
	if err := os.WriteFile(filepath.Join(filepath.Dir(dir), "secret.txt"), secret, 0644); err != nil {
		t.Fatalf("write secret: %v", err)
	}

	for _, path := range []string{
		"/api/payloads/../secret.txt",
		"/api/payloads/%2e%2e/secret.txt",
		"/api/payloads/..%2fsecret.txt",
		"/api/payloads/%2e%2e%5csecret.txt",
		"/api/payloads/sub/test.elf",
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code == http.StatusOK || bytes.Contains(rec.Body.Bytes(), secret) {
			t.Fatalf("GET %s = %d %q (traversal should be refused)", path, rec.Code, rec.Body.Bytes())
		}
	}
}

func TestUploadEmptyNameUsesFilenameAndAcceptsNote(t *testing.T) {
	_, mux, _ := newTestManager(t)

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("payload", "hello.elf")
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := fw.Write(testPayload); err != nil {
		t.Fatalf("write: %v", err)
	}
	// empty name -> falls back to the file name; note is accepted.
	if err := mw.WriteField("name", "   "); err != nil {
		t.Fatalf("write name: %v", err)
	}
	if err := mw.WriteField("note", "test note"); err != nil {
		t.Fatalf("write note: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/payloads", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("upload status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp struct {
		OK   bool   `json:"ok"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.OK || resp.Name != "hello" {
		t.Fatalf("unexpected response: %+v (want name=hello)", resp)
	}
}

func TestSendRejectsInvalidIPDirect(t *testing.T) {
	pm, mux, _ := newTestManager(t)
	uploadViaHTTP(t, mux, "test.elf", testPayload)

	if _, err := pm.SendWithPort("test", "999.999.999.999", 1); err == nil {
		t.Fatal("expected error for invalid IP")
	} else if !strings.Contains(err.Error(), "invalid console IP") {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestManifestMetadata checks that payloads.json adds version/date/folder.
func TestManifestMetadata(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "opennp-app-install.elf"), testPayload, 0644); err != nil {
		t.Fatal(err)
	}
	manifest := `{"opennp-app-install":{"version":"0.5.0","date":"2027-01-01","folder":"OpenNP","note":"app"}}`
	if err := os.WriteFile(filepath.Join(dir, manifestName), []byte(manifest), 0644); err != nil {
		t.Fatal(err)
	}
	pm := New(dir)
	p := pm.Get("opennp-app-install")
	if p == nil {
		t.Fatal("payload not found")
	}
	if p.Version != "0.5.0" || p.Date != "2027-01-01" || p.Folder != "OpenNP" || p.Note != "app" {
		t.Fatalf("metadata not applied: %+v", p)
	}
	// The manifest file itself must not be listed as a payload.
	if pm.Get(strings.TrimSuffix(manifestName, ".json")) != nil {
		t.Fatalf("manifest listed as payload")
	}
}
