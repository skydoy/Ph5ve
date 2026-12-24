// Package web serves the HenKatio jailbreak page over HTTPS to the PS5.
package web

import (
	"crypto/tls"
	"fmt"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"ph5ve/internal/logbus"
)

// Stats counts what the HTTPS jailbreak host served.
type Stats struct {
	Requests  atomic.Uint64
	OK        atomic.Uint64
	Redirects atomic.Uint64
	Bytes     atomic.Uint64

	mu       sync.Mutex
	lastPath string
	lastTime time.Time
}

// StatsSnapshot is a plain copy of Stats for JSON.
type StatsSnapshot struct {
	Requests  uint64 `json:"requests"`
	OK        uint64 `json:"ok"`
	Redirects uint64 `json:"redirects"`
	Bytes     uint64 `json:"bytes"`
	LastPath  string `json:"last_path"`
	LastTime  string `json:"last_time"`
}

// Snapshot returns a copy of the counters.
func (s *Stats) Snapshot() StatsSnapshot {
	s.mu.Lock()
	lastPath, lastTime := s.lastPath, s.lastTime
	s.mu.Unlock()
	out := StatsSnapshot{
		Requests:  s.Requests.Load(),
		OK:        s.OK.Load(),
		Redirects: s.Redirects.Load(),
		Bytes:     s.Bytes.Load(),
		LastPath:  lastPath,
	}
	if !lastTime.IsZero() {
		out.LastTime = lastTime.Format("15:04:05")
	}
	return out
}

func (s *Stats) record(p string) {
	s.mu.Lock()
	s.lastPath = p
	s.lastTime = time.Now()
	s.mu.Unlock()
}

// Site is the static jailbreak page source.
type Site struct {
	FS    fs.FS
	Log   *logbus.Bus
	Stats *Stats
}

// NewSite wraps a filesystem (normally the embedded copy of JB-Henkatio/V1.0).
func NewSite(fsys fs.FS, log *logbus.Bus) *Site {
	return &Site{FS: fsys, Log: log, Stats: &Stats{}}
}

func (s *Site) logf(format string, args ...any) {
	if s.Log != nil {
		s.Log.Add("HTTPS", "info", format, args...)
	}
}

// Handler returns the HTTP handler for the jailbreak site. Unknown paths are
// redirected to "/" because the PS5 User's Guide asks for paths such as
// /document/pt/ps5/ that do not exist on disk.
func (s *Site) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		s.Stats.Requests.Add(1)

		rel := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if rel == "" || rel == "." {
			rel = "index.html"
		}
		if isDenied(rel) {
			s.Stats.record(r.URL.Path)
			s.logf("%s %s → 404 (protegido)", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}

		info, err := fs.Stat(s.FS, rel)
		if err != nil || info.IsDir() {
			s.Stats.Redirects.Add(1)
			s.Stats.record(r.URL.Path)
			w.Header().Set("Cache-Control", "no-store, max-age=0")
			w.Header().Set("Location", "/")
			w.WriteHeader(http.StatusFound)
			s.logf("%s %s → 302 /", r.Method, r.URL.Path)
			return
		}

		content, err := fs.ReadFile(s.FS, rel)
		if err != nil {
			s.Stats.record(r.URL.Path)
			http.NotFound(w, r)
			return
		}

		h := w.Header()
		h.Set("Content-Type", contentType(rel))
		h.Set("Content-Length", strconv.Itoa(len(content)))
		h.Set("Cache-Control", "no-store, max-age=0")
		h.Set("X-Content-Type-Options", "nosniff")
		s.Stats.OK.Add(1)
		s.Stats.Bytes.Add(uint64(len(content)))
		s.Stats.record(r.URL.Path)
		w.WriteHeader(http.StatusOK)
		if r.Method != http.MethodHead {
			_, _ = w.Write(content)
		}
		s.logf("%s %s → 200 (%d bytes)", r.Method, r.URL.Path, len(content))
	})
}

// isDenied protects TLS keys and packaging/development files even if they are
// accidentally copied into the web root.
func isDenied(rel string) bool {
	lower := strings.ToLower(rel)
	for _, seg := range strings.Split(lower, "/") {
		if strings.HasPrefix(seg, ".") || seg == "logs" {
			return true
		}
	}
	switch path.Base(lower) {
	case "cert.pem", "key.pem", "serve.py", "readme.md",
		"install-service.ps1", "run-forever.ps1", "start.ps1":
		return true
	}
	return false
}

// contentType maps file extensions to the MIME types the PS5 browser expects.
func contentType(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".html", ".htm":
		return "text/html; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".png":
		return "image/png"
	case ".svg":
		return "image/svg+xml"
	case ".elf":
		return "application/octet-stream"
	case ".wasm":
		return "application/wasm"
	}
	if t := mime.TypeByExtension(path.Ext(name)); t != "" {
		return t
	}
	return "application/octet-stream"
}

// TLSConfig builds the TLS configuration from PEM cert/key bytes.
func TLSConfig(certPEM, keyPEM []byte) (*tls.Config, error) {
	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return nil, fmt.Errorf("certificado TLS inválido: %w", err)
	}
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	}, nil
}

// RedirectHandler redirects plain HTTP requests to the HTTPS site. httpsPort
// is the HTTPS port this host listens on; 0 or 443 is omitted from the URL.
func RedirectHandler(log *logbus.Bus, httpsPort int) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if host == "" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		// IPv6 literals need brackets again after removing the port.
		if ip := net.ParseIP(host); ip != nil && ip.To4() == nil {
			host = "[" + host + "]"
		}
		authority := host
		if httpsPort > 0 && httpsPort != 443 {
			authority = net.JoinHostPort(strings.Trim(host, "[]"), strconv.Itoa(httpsPort))
		}
		target := "https://" + authority + r.URL.RequestURI()
		if log != nil {
			log.Add("HTTP", "info", "%s %s → 302 %s", r.Method, r.URL.Path, target)
		}
		http.Redirect(w, r, target, http.StatusFound)
	})
}
