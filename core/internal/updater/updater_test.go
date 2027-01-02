package updater

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSemverLess(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"0.1.0", "0.1.1", true},
		{"0.1.1", "0.1.1", false},
		{"0.2.0", "0.1.9", false},
		{"1.0", "1.0.1", true},
		{"0.10.0", "0.9.0", false}, // numeric, not lexical
		{"", "0.1.0", true},
	}
	for _, c := range cases {
		if got := semverLess(c.a, c.b); got != c.want {
			t.Errorf("semverLess(%q,%q)=%v want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestBinaryFromZip(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("windows-amd64/ph5ve.exe")
	w.Write([]byte("BINARY"))
	other, _ := zw.Create("windows-amd64/README.txt")
	other.Write([]byte("hi"))
	zw.Close()

	got, err := binaryFromZip(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "BINARY" {
		t.Fatalf("got %q", got)
	}
}

// TestCheckAndInstall exercises the GitHub parse, version compare, asset pick
// and download path with a stubbed apply (no real binary swap).
func TestCheckAndInstall(t *testing.T) {
	rel := ghRelease{Tag: "v9.9.9", Body: "new stuff"}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/owner/repo/releases/latest":
			// Inject the download URL now that the server address is known.
			rel.Assets = []struct {
				Name string `json:"name"`
				URL  string `json:"browser_download_url"`
			}{{Name: "ph5ve-" + assetToken() + ".bin", URL: "http://" + r.Host + "/dl"}}
			json.NewEncoder(w).Encode(rel)
		case "/dl":
			w.Write([]byte("NEWBINARY"))
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()

	u := New("owner/repo", "0.1.0", nil)
	u.client = srv.Client()
	// Point the updater at the test server instead of api.github.com.
	u.client.Transport = rewriteHost{srv.URL, srv.Client().Transport}

	st, err := u.Check()
	if err != nil {
		t.Fatal(err)
	}
	if st["state"] != "available" || st["latest"] != "9.9.9" || st["notes"] != "new stuff" {
		t.Fatalf("check = %#v", st)
	}

	got := make(chan []byte, 1)
	u.apply = func(b []byte) error { got <- b; return nil }
	if _, err := u.Install(); err != nil {
		t.Fatal(err)
	}
	if b := <-got; string(b) != "NEWBINARY" {
		t.Fatalf("installed %q", b)
	}
}

// rewriteHost sends api.github.com requests to the test server.
type rewriteHost struct {
	base string
	next http.RoundTripper
}

func (rh rewriteHost) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Host == "api.github.com" {
		r.URL.Scheme = "http"
		r.URL.Host = rh.base[len("http://"):]
	}
	next := rh.next
	if next == nil {
		next = http.DefaultTransport
	}
	return next.RoundTrip(r)
}
