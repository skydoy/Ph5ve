package fwrouter

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"ph5ve/internal/logbus"
)

func TestParseFirmware(t *testing.T) {
	cases := []struct {
		name string
		ua   string
		want string
	}{
		{
			name: "PS5 14.22",
			ua:   "Mozilla/5.0 (PlayStation 5/14.22) AppleWebKit/605.1.15 (KHTML, like Gecko)",
			want: "14.22",
		},
		{name: "PS5 13.60", ua: "PlayStation 5/13.60", want: "13.60"},
		{name: "PS5 short form", ua: "PS5/14.10", want: "14.10"},
		{name: "PS5 lower case", ua: "mozilla/5.0 (playstation 5/14.00)", want: "14.00"},
		{name: "missing UA", ua: "", want: ""},
		{name: "generic browser UA", ua: "Mozilla/5.0 (Windows NT 10.0; Win64; x64)", want: ""},
		{name: "PS4 must not match", ua: "Mozilla/5.0 (PlayStation 4/11.00) AppleWebKit/605.1.15", want: ""},
		{name: "PS4 short form must not match", ua: "PlayStation 4/11.00", want: ""},
		{name: "version without dot", ua: "PlayStation 5/1422", want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ParseFirmware(tc.ua); got != tc.want {
				t.Fatalf("ParseFirmware(%q) = %q, want %q", tc.ua, got, tc.want)
			}
		})
	}
}

func writeIndex(t *testing.T, root, version, body string) {
	t.Helper()
	dir := filepath.Join(root, version)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func newTestRouter(t *testing.T) (*Router, *logbus.Bus) {
	t.Helper()
	root := t.TempDir()
	writeIndex(t, root, "14.22", "JB1422")
	writeIndex(t, root, "13.60", "JB1360")
	bus := logbus.New(50, nil)
	fallback := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "EMBEDDED")
	})
	return New(root, fallback, bus), bus
}

func do(t *testing.T, rt *Router, ua, target, remoteAddr string) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	if ua == "" {
		req.Header.Del("User-Agent")
	} else {
		req.Header.Set("User-Agent", ua)
	}
	if remoteAddr != "" {
		req.RemoteAddr = remoteAddr
	}
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s (UA %q) status = %d, want 200", target, ua, rec.Code)
	}
	return rec.Body.String()
}

func TestRouterRouting(t *testing.T) {
	rt, _ := newTestRouter(t)

	if got := do(t, rt, "Mozilla/5.0 (PlayStation 5/14.22) AppleWebKit/605.1.15", "/", ""); got != "JB1422" {
		t.Fatalf("UA 14.22 -> %q, want JB1422", got)
	}
	if got := do(t, rt, "PlayStation 5/13.60", "/", ""); got != "JB1360" {
		t.Fatalf("UA 13.60 -> %q, want JB1360", got)
	}
	if got := do(t, rt, "Mozilla/5.0 (PlayStation 5/11.00) AppleWebKit/605.1.15", "/", ""); got != "EMBEDDED" {
		t.Fatalf("UA 11.00 (no folder) -> %q, want EMBEDDED", got)
	}
	if got := do(t, rt, "", "/", ""); got != "EMBEDDED" {
		t.Fatalf("no UA -> %q, want EMBEDDED", got)
	}
}

func TestRouterLoopbackOverride(t *testing.T) {
	rt, _ := newTestRouter(t)

	// Loopback with ?fw=13.60 picks the 13.60 folder even with UA 11.00.
	got := do(t, rt, "PlayStation 5/11.00", "/?fw=13.60", "127.0.0.1:52344")
	if got != "JB1360" {
		t.Fatalf("loopback ?fw=13.60 -> %q, want JB1360", got)
	}
	// IPv6 loopback counts too.
	got = do(t, rt, "", "/?fw=14.22", "[::1]:52344")
	if got != "JB1422" {
		t.Fatalf("loopback IPv6 ?fw=14.22 -> %q, want JB1422", got)
	}
}

func TestRouterNonLoopbackOverrideIgnored(t *testing.T) {
	rt, _ := newTestRouter(t)

	got := do(t, rt, "PlayStation 5/11.00", "/?fw=13.60", "192.168.1.50:1234")
	if got != "EMBEDDED" {
		t.Fatalf("non-loopback ?fw=13.60 -> %q, want EMBEDDED", got)
	}
}

func TestRouterTraversalRejected(t *testing.T) {
	rt, _ := newTestRouter(t)

	got := do(t, rt, "", "/?fw=../../etc", "127.0.0.1:1234")
	if got != "EMBEDDED" {
		t.Fatalf("traversal ?fw=../../etc -> %q, want EMBEDDED", got)
	}
	// A forged UA with traversal must not leave root either.
	got = do(t, rt, "PlayStation 5/../../etc", "/", "127.0.0.1:1234")
	if got != "EMBEDDED" {
		t.Fatalf("traversal UA -> %q, want EMBEDDED", got)
	}
}

func TestRouterVersions(t *testing.T) {
	rt, _ := newTestRouter(t)
	// A folder without index.html and a folder with an invalid name are not listed.
	if err := os.MkdirAll(filepath.Join(rt.root, "12.00"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(rt.root, "not-a-version"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rt.root, "not-a-version", "index.html"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	want := []string{"13.60", "14.22"}
	if got := rt.Versions(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Versions() = %v, want %v", got, want)
	}
}

func TestRouterFallbacks(t *testing.T) {
	// empty root -> fallback.
	rt := New("", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "EMBEDDED")
	}), nil)
	if got := do(t, rt, "PlayStation 5/14.22", "/", ""); got != "EMBEDDED" {
		t.Fatalf("empty root -> %q, want EMBEDDED", got)
	}
	if v := rt.Versions(); len(v) != 0 {
		t.Fatalf("empty root Versions() = %v, want empty", v)
	}

	// missing root -> fallback.
	rt = New(filepath.Join(t.TempDir(), "missing"), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "EMBEDDED")
	}), nil)
	if got := do(t, rt, "PlayStation 5/14.22", "/", ""); got != "EMBEDDED" {
		t.Fatalf("missing root -> %q, want EMBEDDED", got)
	}

	// fallback nil -> 404.
	rt = New(t.TempDir(), nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("User-Agent", "PlayStation 5/14.22")
	rec := httptest.NewRecorder()
	rt.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("fallback nil status = %d, want 404", rec.Code)
	}
}

func TestRouterCachesHandlerAndLogs(t *testing.T) {
	rt, bus := newTestRouter(t)

	if h := rt.handlerFor("14.22"); h == nil {
		t.Fatalf("handlerFor(14.22) returned nil")
	}
	rt.handlerFor("14.22")
	rt.mu.RLock()
	n := len(rt.handlers)
	_, cached := rt.handlers["14.22"]
	rt.mu.RUnlock()
	if n != 1 || !cached {
		t.Fatalf("handlerFor(14.22) was not cached (handlers=%d, cached=%v)", n, cached)
	}
	// Repeated requests do not duplicate the "info" line about the picked folder.
	for i := 0; i < 3; i++ {
		do(t, rt, "PlayStation 5/14.22", "/", "")
	}
	info := 0
	for _, e := range bus.Tail(0) {
		if e.Source == "FW" && e.Level == "info" {
			info++
		}
	}
	if info != 1 {
		t.Fatalf("info log about the picked folder = %d entries, want 1", info)
	}
}
