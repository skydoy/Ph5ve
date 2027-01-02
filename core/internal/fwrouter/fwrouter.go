// Package fwrouter serves a different static jailbreak folder depending on
// the PS5 firmware found in the HTTP User-Agent.
//
// The idea is simple: every firmware has its own offsets and exploits,
// so the built-in HenKatio covers 14.00/14.10/14.20/14.22/14.23/14.40/14.42. For
// another firmware (for example 13.60) the user puts their own folder in
// <root>/<version>/index.html and this router serves that folder when the
// User-Agent says "PlayStation 5/<version>". Without a matching folder (or
// User-Agent, or with an unknown firmware) the fallback handler answers
// (normally the built-in HenKatio site).
package fwrouter

import (
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"

	"ph5ve/internal/logbus"
	"ph5ve/internal/web"
)

var (
	// versionRE validates folder/version names: numeric "major.minor" only.
	// This prevents path traversal (e.g. "../../etc") in ?fw= or in names of
	// subfolders of root.
	versionRE = regexp.MustCompile(`^\d+\.\d+$`)
	// uaRE extracts the version from the PS5 User-Agent. Accepts "PlayStation 5/14.22"
	// and also "PS5/14.22", case-insensitively.
	uaRE = regexp.MustCompile(`(?i)(?:PlayStation\s*5|PS5)\s*/\s*(\d+\.\d+)`)
)

// ParseFirmware returns the PS5 firmware version present in the User-Agent
// (e.g. "14.22"), or "" if there is no recognizable PS5 User-Agent.
// PS4 User-Agents ("PlayStation 4/11.00") return "".
func ParseFirmware(ua string) string {
	m := uaRE.FindStringSubmatch(ua)
	if len(m) < 2 {
		return ""
	}
	if !versionRE.MatchString(m[1]) {
		return ""
	}
	return m[1]
}

// Router picks the jailbreak folder by firmware and uses the fallback when
// there is no folder for the detected version.
type Router struct {
	root     string
	fallback http.Handler
	log      *logbus.Bus

	mu       sync.RWMutex
	handlers map[string]http.Handler
	logged   map[string]bool
}

// New creates a Router that looks for <version>/index.html subfolders in root.
// fallback is served when no folder matches (it may be nil, in which case
// the router answers 404).
func New(root string, fallback http.Handler, log *logbus.Bus) *Router {
	return &Router{
		root:     root,
		fallback: fallback,
		log:      log,
		handlers: make(map[string]http.Handler),
		logged:   make(map[string]bool),
	}
}

func (rt *Router) logf(level, format string, args ...any) {
	if rt.log != nil {
		rt.log.Add("FW", level, format, args...)
	}
}

// logOnce writes to the log only once per key.
func (rt *Router) logOnce(key, level, format string, args ...any) {
	rt.mu.Lock()
	if rt.logged[key] {
		rt.mu.Unlock()
		return
	}
	rt.logged[key] = true
	rt.mu.Unlock()
	rt.logf(level, format, args...)
}

// isLoopback tells whether RemoteAddr is this machine (127.0.0.0/8 or ::1).
func isLoopback(remoteAddr string) bool {
	host := remoteAddr
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = h
	}
	host = trimBrackets(host)
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func trimBrackets(s string) string {
	if len(s) >= 2 && s[0] == '[' && s[len(s)-1] == ']' {
		return s[1 : len(s)-1]
	}
	return s
}

// firmwareFor returns the effective firmware of the request. The ?fw=<version>
// override is only accepted from loopback (local debugging); versions that do
// not match versionRE are ignored.
func (rt *Router) firmwareFor(r *http.Request) string {
	fw := ParseFirmware(r.UserAgent())
	if q := r.URL.Query().Get("fw"); q != "" && isLoopback(r.RemoteAddr) {
		if versionRE.MatchString(q) {
			fw = q
		} else {
			rt.logOnce("badfw:"+q, "debug", "override ?fw=%q ignored (invalid version)", q)
		}
	}
	return fw
}

// handlerFor returns (and caches) the handler of the <root>/<fw> folder.
// It returns nil if the folder or index.html does not exist.
func (rt *Router) handlerFor(fw string) http.Handler {
	rt.mu.RLock()
	h := rt.handlers[fw]
	rt.mu.RUnlock()
	if h != nil {
		return h
	}

	rt.mu.Lock()
	defer rt.mu.Unlock()
	if h := rt.handlers[fw]; h != nil {
		return h
	}
	dir := filepath.Join(rt.root, fw)
	info, err := os.Stat(filepath.Join(dir, "index.html"))
	if err != nil || info.IsDir() {
		return nil
	}
	h = web.NewSite(os.DirFS(dir), rt.log).Handler()
	rt.handlers[fw] = h
	if !rt.logged["serve:"+fw] {
		rt.logged["serve:"+fw] = true
		rt.logf("info", "firmware %s -> folder %s picked by the User-Agent", fw, dir)
	}
	return h
}

func (rt *Router) serveFallback(w http.ResponseWriter, r *http.Request, fw string) {
	if fw == "" {
		rt.logOnce("fb:", "debug", "no PS5 firmware in the User-Agent; using the fallback")
	} else {
		rt.logOnce("fb:"+fw, "debug", "firmware %s has no folder in %q; using the fallback", fw, rt.root)
	}
	if rt.fallback == nil {
		http.NotFound(w, r)
		return
	}
	rt.fallback.ServeHTTP(w, r)
}

// ServeHTTP answers according to the firmware found in the User-Agent.
func (rt *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fw := rt.firmwareFor(r)
	if fw == "" || rt.root == "" {
		rt.serveFallback(w, r, fw)
		return
	}
	if info, err := os.Stat(rt.root); err != nil || !info.IsDir() {
		rt.logOnce("badroot:"+rt.root, "debug", "root %q is not a folder; using the fallback", rt.root)
		rt.serveFallback(w, r, fw)
		return
	}
	h := rt.handlerFor(fw)
	if h == nil {
		rt.serveFallback(w, r, fw)
		return
	}
	h.ServeHTTP(w, r)
}

// Versions lists, in order, the subfolders of root with a valid version name
// ("major.minor") that contain index.html.
func (rt *Router) Versions() []string {
	if rt.root == "" {
		return nil
	}
	info, err := os.Stat(rt.root)
	if err != nil || !info.IsDir() {
		return nil
	}
	entries, err := os.ReadDir(rt.root)
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if !versionRE.MatchString(name) {
			continue
		}
		idx, err := os.Stat(filepath.Join(rt.root, name, "index.html"))
		if err != nil || idx.IsDir() {
			continue
		}
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
