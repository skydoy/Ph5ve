// Package payloadmanager manages payloads (ELF, binaries, etc.) for Ph5ve.
// It supports upload through the API, listing and serving over the HTTPS jailbreak site.
// Works with firmware 14.x (built-in HenKatio) and 13.60+ (through -jb-dir).
package payloadmanager

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"ph5ve/internal/logbus"
)

// DefaultSendPort is the classic TCP port of the PS5 ELF loader.
const DefaultSendPort = 9021

// DefaultSendTimeout is the timeout (dial + write) used to send a payload.
const DefaultSendTimeout = 15 * time.Second

// Sentinel errors of Send/SendWithPort, which the HTTP handler maps to
// 400 (invalid request/missing payload) or 502 (delivery failure).
var (
	// ErrInvalidSend means an invalid name/IP or a malformed request.
	ErrInvalidSend = errors.New("invalid send request")
	// ErrPayloadNotFound means there is no payload/file with that name.
	ErrPayloadNotFound = errors.New("payload not found")
)

// Payload is a loaded payload.
type Payload struct {
	Name    string `json:"name"`
	File    string `json:"file"` // relative to files/
	Note    string `json:"note,omitempty"`
	Size    int64  `json:"size,omitempty"`
	Created string `json:"created,omitempty"`
	// Version, Date (release date) and Folder come from the optional
	// payloads.json manifest next to the files; the panel shows them.
	Version string `json:"version,omitempty"`
	Date    string `json:"date,omitempty"`
	Folder  string `json:"folder,omitempty"`
	// Source is where the payload came from (e.g. owner/repo on GitHub); the
	// panel shows it next to the payload.
	Source string `json:"source,omitempty"`
}

// meta holds the manifest fields for one payload (payloads.json).
type meta struct {
	Version string `json:"version,omitempty"`
	Date    string `json:"date,omitempty"`
	Folder  string `json:"folder,omitempty"`
	Note    string `json:"note,omitempty"`
	Source  string `json:"source,omitempty"`
}

// manifestName is the optional file, in filesDir, that adds version/date/
// folder/note to payloads by their logical name.
const manifestName = "payloads.json"

// PayloadManager manages the in-memory payload list and its files on disk.
type PayloadManager struct {
	filesDir string // files/ folder relative to the working directory
	mu       sync.RWMutex
	payloads map[string]*Payload // name -> Payload
	log      *logbus.Bus

	// sendPort/sendTimeout configure the delivery to the console (Send). sendPort
	// defaults to DefaultSendPort (9021); both can be set with SetSendPort /
	// SetSendTimeout (and SendWithPort) so tests can use other ports.
	sendPort    int
	sendTimeout time.Duration

	// httpClient downloads approved payloads (AddFromCatalog). Tests override it.
	httpClient *http.Client
}

// New creates a PayloadManager for the files/ folder.
// The folder is created if it does not exist.
func New(filesDir string) *PayloadManager {
	pm := &PayloadManager{
		filesDir:    filesDir,
		payloads:    make(map[string]*Payload),
		log:         logbus.New(0, io.Discard),
		sendPort:    DefaultSendPort,
		sendTimeout: DefaultSendTimeout,
		httpClient:  &http.Client{Timeout: 60 * time.Second},
	}
	pm.ensureDir()
	pm.installBuiltin()
	pm.scanDir()
	return pm
}

// SetSendPort sets the TCP port used by Send (0 restores DefaultSendPort).
func (pm *PayloadManager) SetSendPort(port int) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	if port <= 0 {
		port = DefaultSendPort
	}
	pm.sendPort = port
}

// SetSendTimeout sets the timeout used by Send (<=0 restores the default).
func (pm *PayloadManager) SetSendTimeout(d time.Duration) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	if d <= 0 {
		d = DefaultSendTimeout
	}
	pm.sendTimeout = d
}

func (pm *PayloadManager) sendPortOrDefault() int {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	if pm.sendPort > 0 {
		return pm.sendPort
	}
	return DefaultSendPort
}

func (pm *PayloadManager) sendTimeoutOrDefault() time.Duration {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	if pm.sendTimeout > 0 {
		return pm.sendTimeout
	}
	return DefaultSendTimeout
}

// ensureDir makes sure the files/ folder exists.
func (pm *PayloadManager) ensureDir() {
	if err := os.MkdirAll(pm.filesDir, 0755); err != nil {
		pm.log.Add("PAYLOAD", "error", "cannot create folder %s: %v", pm.filesDir, err)
	}
}

// scanDir scans the files/ folder and fills the internal list.
func (pm *PayloadManager) scanDir() {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	pm.payloads = make(map[string]*Payload)
	entries, err := os.ReadDir(pm.filesDir)
	if err != nil {
		pm.log.Add("PAYLOAD", "warn", "cannot read folder %s: %v", pm.filesDir, err)
		return
	}
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if entry.Name() == manifestName {
			continue
		}
		p := &Payload{
			Name:    strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name())),
			File:    entry.Name(),
			Size:    info.Size(),
			Created: info.ModTime().Format("2006-01-02 15:04:05"),
		}
		pm.payloads[p.Name] = p
		pm.log.Add("PAYLOAD", "info", "payload scanned: %s (%d bytes)", p.Name, p.Size)
	}
	pm.applyManifestLocked()
	pm.stampBuiltinLocked()
}

// applyManifestLocked reads the optional payloads.json manifest and copies
// version/date/folder/note onto matching payloads. Missing or malformed
// manifest is ignored (the panel just shows no version/date). Caller holds mu.
func (pm *PayloadManager) applyManifestLocked() {
	raw, err := os.ReadFile(filepath.Join(pm.filesDir, manifestName))
	if err != nil {
		return
	}
	var m map[string]meta
	if err := json.Unmarshal(raw, &m); err != nil {
		pm.log.Add("PAYLOAD", "warn", "ignoring malformed %s: %v", manifestName, err)
		return
	}
	for name, md := range m {
		p, ok := pm.payloads[name]
		if !ok {
			continue
		}
		p.Version, p.Date, p.Folder = md.Version, md.Date, md.Folder
		if md.Source != "" {
			p.Source = md.Source
		}
		if md.Note != "" && p.Note == "" {
			p.Note = md.Note
		}
	}
}

// List returns all known payloads.
func (pm *PayloadManager) List() []*Payload {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	list := make([]*Payload, 0, len(pm.payloads))
	for _, p := range pm.payloads {
		list = append(list, p)
	}
	return list
}

// Get returns a payload by name, or nil if it is not found.
func (pm *PayloadManager) Get(name string) *Payload {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return pm.payloads[name]
}

// Upload takes a multipart/form-data body with the file and, optionally,
// the "name" and "note" fields. If "name" is empty, the file name is used.
// "note" is kept if given. It returns the logical name of the payload.
func (pm *PayloadManager) Upload(r *http.Request) (string, error) {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	// Parse multipart with max 32MB memory
	err := r.ParseMultipartForm(32 << 20)
	if err != nil {
		return "", fmt.Errorf("error parsing form: %w", err)
	}

	file, handler, err := r.FormFile("payload")
	if err != nil {
		return "", fmt.Errorf("error reading upload: %w", err)
	}
	defer file.Close()

	uploadName := filepath.Base(handler.Filename)
	base := strings.TrimSpace(strings.TrimSuffix(uploadName, filepath.Ext(uploadName)))
	if v := strings.TrimSpace(r.FormValue("name")); v != "" {
		base = v
	}
	note := strings.TrimSpace(r.FormValue("note"))

	// Safe filename: remove path separators, limit chars. The logical name uses
	// the same sanitized base, so no key with traversal or unexpected characters
	// is stored (keys are exposed in List/Snapshot/Delete/Send).
	safeBase := sanitizeFilename(base)
	if safeBase == "" {
		safeBase = "payload"
	}
	ext := filepath.Ext(handler.Filename)
	safeName := sanitizeFilename(safeBase + ext)
	if safeName == "" || safeName == "." {
		safeName = "payload.bin"
	}
	dstPath := filepath.Join(pm.filesDir, safeName)

	out, err := os.Create(dstPath)
	if err != nil {
		return "", fmt.Errorf("error creating file %s: %w", dstPath, err)
	}

	n, copyErr := io.Copy(out, file)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(dstPath)
		return "", fmt.Errorf("error writing file: %w", copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(dstPath)
		return "", fmt.Errorf("error closing file: %w", closeErr)
	}

	// Update info
	p := &Payload{
		Name:    safeBase,
		File:    safeName,
		Note:    note,
		Size:    n,
		Created: time.Now().Format("2006-01-02 15:04:05"),
	}
	pm.payloads[safeBase] = p
	pm.applyManifestLocked()

	pm.log.Add("PAYLOAD", "info", "payload uploaded: %s (%d bytes) -> %s", safeBase, n, safeName)
	return safeBase, nil
}

// Remove deletes a payload by name.
func (pm *PayloadManager) Remove(name string) bool {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	p, ok := pm.payloads[name]
	if !ok {
		return false
	}
	pm.log.Add("PAYLOAD", "info", "payload remove: %s", name)

	// Remove the file from disk
	filePath := filepath.Join(pm.filesDir, p.File)
	os.Remove(filePath)

	delete(pm.payloads, name)
	return true
}

// Send delivers a payload (ELF) to the console by opening a TCP connection to
// consoleIP:port (9021 by default, or the one set with SetSendPort) and
// writing the whole file. It returns an error if the name/IP is invalid
// (ErrInvalidSend), if the payload does not exist (ErrPayloadNotFound) or if
// the delivery fails. The delivery is logged through pm.log.
func (pm *PayloadManager) Send(name, consoleIP string) error {
	_, err := pm.send(name, consoleIP, 0)
	return err
}

// SendWithPort is like Send, but uses the given port
// (<=0 uses the configured/default port) and returns the number of bytes sent.
func (pm *PayloadManager) SendWithPort(name, consoleIP string, port int) (int64, error) {
	return pm.send(name, consoleIP, port)
}

func (pm *PayloadManager) send(name, consoleIP string, port int) (int64, error) {
	file, err := pm.resolvePayloadFile(name)
	if err != nil {
		pm.log.Add("PAYLOAD", "warn", "send payload %q refused: %v", name, err)
		return 0, err
	}

	ip := net.ParseIP(strings.TrimSpace(consoleIP))
	if ip == nil {
		err := fmt.Errorf("%w: invalid console IP %q", ErrInvalidSend, consoleIP)
		pm.log.Add("PAYLOAD", "warn", "send payload %s refused: %v", name, err)
		return 0, err
	}

	if port <= 0 {
		port = pm.sendPortOrDefault()
	}
	timeout := pm.sendTimeoutOrDefault()
	addr := net.JoinHostPort(ip.String(), strconv.Itoa(port))

	fh, err := os.Open(file)
	if err != nil {
		if os.IsNotExist(err) {
			err = fmt.Errorf("%w: %s", ErrPayloadNotFound, name)
		} else {
			err = fmt.Errorf("error opening payload %s: %w", name, err)
		}
		pm.log.Add("PAYLOAD", "error", "send payload %s failed: %v", name, err)
		return 0, err
	}
	defer fh.Close()

	pm.log.Add("PAYLOAD", "info", "sending payload %s to %s", name, addr)
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		pm.log.Add("PAYLOAD", "error", "send payload %s to %s failed: %v", name, addr, err)
		return 0, fmt.Errorf("error connecting to console at %s: %w", addr, err)
	}
	defer conn.Close()

	if timeout > 0 {
		if err := conn.SetWriteDeadline(time.Now().Add(timeout)); err != nil {
			pm.log.Add("PAYLOAD", "error", "send payload %s to %s failed: %v", name, addr, err)
			return 0, fmt.Errorf("error setting deadline for %s: %w", addr, err)
		}
	}
	n, err := io.Copy(conn, fh)
	if err != nil {
		pm.log.Add("PAYLOAD", "error", "send payload %s to %s failed after %d bytes: %v", name, addr, n, err)
		return n, fmt.Errorf("error sending payload %s to %s: %w", name, addr, err)
	}
	pm.log.Add("PAYLOAD", "info", "payload %s sent to %s (%d bytes)", name, addr, n)
	return n, nil
}

// resolvePayloadFile validates name (no path traversal) and returns the full
// path of the file on disk. It accepts the logical name of the payload
// ("test") or the file name ("test.elf").
func (pm *PayloadManager) resolvePayloadFile(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("%w: payload name required", ErrInvalidSend)
	}
	if strings.Contains(name, "/") || strings.Contains(name, `\`) || strings.Contains(name, "..") || filepath.Base(name) != name {
		return "", fmt.Errorf("%w: payload name %q contains path traversal", ErrInvalidSend, name)
	}

	file := name
	if p := pm.Get(name); p != nil {
		file = p.File
	} else if p := pm.Get(strings.TrimSuffix(name, filepath.Ext(name))); p != nil {
		file = p.File
	}
	if strings.Contains(file, "/") || strings.Contains(file, `\`) || strings.Contains(file, "..") {
		return "", fmt.Errorf("%w: payload name %q contains path traversal", ErrInvalidSend, name)
	}

	fullPath := filepath.Join(pm.filesDir, file)
	rel, err := filepath.Rel(pm.filesDir, fullPath)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%w: payload name %q escapes payloads directory", ErrInvalidSend, name)
	}
	if _, err := os.Stat(fullPath); err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("%w: %s", ErrPayloadNotFound, name)
		}
		return "", fmt.Errorf("error checking payload %s: %w", name, err)
	}
	return fullPath, nil
}

// sanitizeFilename removes dangerous characters from a filename.
func sanitizeFilename(f string) string {
	f = strings.ReplaceAll(f, "/", "")
	f = strings.ReplaceAll(f, "\\", "")
	f = strings.ReplaceAll(f, "..", "")
	f = strings.ReplaceAll(f, ":", "")
	var safe strings.Builder
	for _, ch := range f {
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_' || ch == '.' {
			safe.WriteRune(ch)
		}
	}
	return safe.String()
}

// Snapshot returns a JSON-serializable summary of the manager.
func (pm *PayloadManager) Snapshot() map[string]any {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	result := map[string]any{
		"total":    len(pm.payloads),
		"payloads": make([]map[string]any, 0, len(pm.payloads)),
	}
	for _, p := range pm.payloads {
		item := map[string]any{
			"name":    p.Name,
			"file":    p.File,
			"size":    p.Size,
			"created": p.Created,
		}
		if p.Version != "" {
			item["version"] = p.Version
		}
		if p.Date != "" {
			item["date"] = p.Date
		}
		if p.Folder != "" {
			item["folder"] = p.Folder
		}
		if p.Source != "" {
			item["source"] = p.Source
		}
		if p.Note != "" {
			item["note"] = p.Note
		}
		result["payloads"] = append(result["payloads"].([]map[string]any), item)
	}
	return result
}

// Handler registers routes on the given http.ServeMux.
func (pm *PayloadManager) Handler(mux *http.ServeMux) {
	mux.HandleFunc("/api/payloads", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, pm.Snapshot())
		case http.MethodPost:
			name, err := pm.Upload(r)
			if err != nil {
				writeJSONStatus(w, 400, map[string]string{"error": err.Error()})
				return
			}
			writeJSONStatus(w, 200, map[string]any{"ok": true, "name": name})
		case http.MethodDelete:
			// Accepts the name as a query (?name=) or as a JSON body {"name":"..."}.
			name := strings.TrimSpace(r.URL.Query().Get("name"))
			if name == "" && r.Body != nil {
				var body struct {
					Name string `json:"name"`
				}
				if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
					writeJSONStatus(w, 400, map[string]string{"error": "invalid JSON body: " + err.Error()})
					return
				}
				name = strings.TrimSpace(body.Name)
			}
			if name == "" {
				writeJSONStatus(w, 400, map[string]string{"error": "parameter 'name' required"})
				return
			}
			ok := pm.Remove(name)
			writeJSONStatus(w, 200, map[string]any{"ok": ok})
		default:
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		}
	})

	// Delivers a payload to the console: POST /api/payloads/send {"name":"...","ip":"..."}
	mux.HandleFunc("/api/payloads/send", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var req struct {
			Name string `json:"name"`
			IP   string `json:"ip"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			writeJSONStatus(w, 400, map[string]string{"error": "invalid JSON body: " + err.Error()})
			return
		}
		n, err := pm.send(req.Name, req.IP, 0)
		if err != nil {
			status := http.StatusBadGateway
			if errors.Is(err, ErrInvalidSend) || errors.Is(err, ErrPayloadNotFound) {
				status = http.StatusBadRequest
			}
			writeJSONStatus(w, status, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSONStatus(w, 200, map[string]any{"ok": true, "bytes": n})
	})

	// Approved payloads (curated GitHub list).
	mux.HandleFunc("/api/payloads/catalog", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, map[string]any{"catalog": pm.CatalogView()})
		case http.MethodPost:
			var in struct {
				URL string `json:"url"`
			}
			if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&in) != nil {
				writeJSONStatus(w, 400, map[string]string{"error": "use POST {\"url\":\"github.com/...\"}"})
				return
			}
			title, err := pm.SubmitURL(in.URL)
			if err != nil {
				writeJSONStatus(w, 400, map[string]string{"error": err.Error()})
				return
			}
			writeJSONStatus(w, 200, map[string]any{"ok": true, "title": title})
		default:
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		}
	})
	mux.HandleFunc("/api/payloads/catalog/add", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var in struct {
			ID string `json:"id"`
		}
		if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&in) != nil {
			writeJSONStatus(w, 400, map[string]string{"error": "use POST {\"id\":\"...\"}"})
			return
		}
		name, err := pm.AddFromCatalog(in.ID)
		if err != nil {
			status := 502
			if errors.Is(err, ErrInvalidSend) {
				status = 400
			}
			writeJSONStatus(w, status, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSONStatus(w, 200, map[string]any{"ok": true, "name": name})
	})

	// Add straight from a GitHub link (fetch + verify + add, no review).
	mux.HandleFunc("/api/payloads/github", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSONStatus(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var in struct {
			URL string `json:"url"`
		}
		if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&in) != nil {
			writeJSONStatus(w, 400, map[string]string{"error": "use POST {\"url\":\"github.com/...\"}"})
			return
		}
		name, err := pm.AddFromGitHub(in.URL)
		if err != nil {
			status := 502
			if errors.Is(err, ErrInvalidSend) {
				status = 400
			}
			writeJSONStatus(w, status, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSONStatus(w, 200, map[string]any{"ok": true, "name": name})
	})

	mux.HandleFunc("/api/payloads/", func(w http.ResponseWriter, r *http.Request) {
		filename := strings.TrimPrefix(r.URL.Path, "/api/payloads/")
		if filename == "" || filename == "." || filename == "/" {
			http.NotFound(w, r)
			return
		}
		// Security: prevent path traversal
		if strings.Contains(filename, "..") || strings.Contains(filename, "/") || strings.Contains(filename, `\`) {
			http.Error(w, "path traversal denied", http.StatusForbidden)
			return
		}
		fullPath := filepath.Join(pm.filesDir, filename)
		rel, err := filepath.Rel(pm.filesDir, fullPath)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			http.Error(w, "path traversal denied", http.StatusForbidden)
			return
		}
		data, err := os.ReadFile(fullPath)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		// Determine content type
		ext := strings.ToLower(filepath.Ext(filename))
		switch ext {
		case ".elf":
			w.Header().Set("Content-Type", "application/octet-stream")
		case ".bin":
			w.Header().Set("Content-Type", "application/octet-stream")
		case ".dat":
			w.Header().Set("Content-Type", "application/octet-stream")
		case ".txt":
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		case ".json":
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
		case ".png":
			w.Header().Set("Content-Type", "image/png")
		case ".jpg", ".jpeg":
			w.Header().Set("Content-Type", "image/jpeg")
		case ".svg":
			w.Header().Set("Content-Type", "image/svg+xml")
		case ".css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		case ".js", ".mjs":
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		default:
			w.Header().Set("Content-Type", "application/octet-stream")
		}
		w.Header().Set("Content-Disposition", `inline; filename="`+filename+`"`)
		w.Header().Set("Cache-Control", "no-store, max-age=0")
		_, _ = w.Write(data)
	})
}

// writeJSON is a helper identical to the one in the admin package.
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store, max-age=0")
	_ = json.NewEncoder(w).Encode(v)
}

// writeJSONStatus writes with specified HTTP status code.
func writeJSONStatus(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store, max-age=0")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
