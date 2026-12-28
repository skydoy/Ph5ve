// Package payloadmanager gerencia payloads (ELF, binários, etc.) para o Ph5ve.
// Suporta upload via API, listagem e serving sobre o HTTPS jailbreak site.
// Compatível com firmware 14.x (via HenKatio embed) e 13.60+ (via -jb-dir).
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

// DefaultSendPort é a porta TCP clássica do elf loader da PS5.
const DefaultSendPort = 9021

// DefaultSendTimeout é o timeout (dial + escrita) usado ao enviar um payload.
const DefaultSendTimeout = 15 * time.Second

// Erros sentinela de Send/SendWithPort, para o handler HTTP mapear para
// 400 (pedido inválido/payload inexistente) vs 502 (falha de entrega).
var (
	// ErrInvalidSend indica nome/IP inválidos ou pedido malformado.
	ErrInvalidSend = errors.New("invalid send request")
	// ErrPayloadNotFound indica que não existe payload/ficheiro com esse nome.
	ErrPayloadNotFound = errors.New("payload not found")
)

// Payload representa um payload carregado.
type Payload struct {
	Name    string `json:"name"`
	File    string `json:"file"` // relative to files/
	Note    string `json:"note,omitempty"`
	Size    int64  `json:"size,omitempty"`
	Created string `json:"created,omitempty"`
}

// PayloadManager gerencia a lista de payloads em memória + persistência em disco.
type PayloadManager struct {
	filesDir string // pasta files/ relativa ao working directory
	mu       sync.RWMutex
	payloads map[string]*Payload // name -> Payload
	log      *logbus.Bus

	// sendPort/sendTimeout configuram a entrega à consola (Send). sendPort
	// tem default DefaultSendPort (9021); são injetáveis via SetSendPort /
	// SetSendTimeout (e SendWithPort) para permitir portas de teste.
	sendPort    int
	sendTimeout time.Duration
}

// New cria um novo PayloadManager apontando para a pasta files/.
// Se a pasta não existir, é criada automaticamente.
func New(filesDir string) *PayloadManager {
	pm := &PayloadManager{
		filesDir:    filesDir,
		payloads:    make(map[string]*Payload),
		log:         logbus.New(0, io.Discard),
		sendPort:    DefaultSendPort,
		sendTimeout: DefaultSendTimeout,
	}
	pm.ensureDir()
	pm.scanDir()
	return pm
}

// SetSendPort define a porta TCP usada por Send (0 repõe DefaultSendPort).
func (pm *PayloadManager) SetSendPort(port int) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	if port <= 0 {
		port = DefaultSendPort
	}
	pm.sendPort = port
}

// SetSendTimeout define o timeout de envio usado por Send (<=0 repõe o default).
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

// ensureDir garante que a pasta files/ existe.
func (pm *PayloadManager) ensureDir() {
	if err := os.MkdirAll(pm.filesDir, 0755); err != nil {
		pm.log.Add("PAYLOAD", "error", "cannot create folder %s: %v", pm.filesDir, err)
	}
}

// scanDir escaneia a pasta files/ e popula a lista interna.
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
		p := &Payload{
			Name:    strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name())),
			File:    entry.Name(),
			Size:    info.Size(),
			Created: info.ModTime().Format("2006-01-02 15:04:05"),
		}
		pm.payloads[p.Name] = p
		pm.log.Add("PAYLOAD", "info", "payload scanned: %s (%d bytes)", p.Name, p.Size)
	}
}

// List retorna todos os payloads conhecidos.
func (pm *PayloadManager) List() []*Payload {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	list := make([]*Payload, 0, len(pm.payloads))
	for _, p := range pm.payloads {
		list = append(list, p)
	}
	return list
}

// Get retorna um payload pelo nome, ou nil se não encontrado.
func (pm *PayloadManager) Get(name string) *Payload {
	pm.mu.RLock()
	defer pm.mu.RUnlock()
	return pm.payloads[name]
}

// Upload recebe um corpo multipart/form-data com o ficheiro e opcionalmente
// campos "name" e "note". Se "name" vier vazio, usa o nome do ficheiro.
// "note" é aceite (persistido se fornecido). Retorna o nome lógico do payload.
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

	// Safe filename: remove path separators, limit chars. Logical name usa a
	// mesma base saneada para não guardar chaves com traversal/caracteres fora
	// do esperado (expostos em List/Snapshot/Delete/Send).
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

	pm.log.Add("PAYLOAD", "info", "payload uploaded: %s (%d bytes) -> %s", safeBase, n, safeName)
	return safeBase, nil
}

// Remove remove um payload pelo nome.
func (pm *PayloadManager) Remove(name string) bool {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	p, ok := pm.payloads[name]
	if !ok {
		return false
	}
	pm.log.Add("PAYLOAD", "info", "payload remove: %s", name)

	// Remove ficheiro do disco
	filePath := filepath.Join(pm.filesDir, p.File)
	os.Remove(filePath)

	delete(pm.payloads, name)
	return true
}

// Send entrega um payload (ELF) à consola, abrindo uma ligação TCP para
// consoleIP:porta (9021 por defeito, ou a definida com SetSendPort) e
// escrevendo o ficheiro completo. Devolve erro se o nome/IP forem inválidos
// (ErrInvalidSend), se o payload não existir (ErrPayloadNotFound) ou se a
// entrega falhar. O envio é registado via pm.log.
func (pm *PayloadManager) Send(name, consoleIP string) error {
	_, err := pm.send(name, consoleIP, 0)
	return err
}

// SendWithPort é como Send, mas usa explicitamente a porta indicada
// (<=0 usa a porta configurada/default) e devolve o nº de bytes enviados.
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

// resolvePayloadFile valida name (sem path traversal) e devolve o caminho
// completo do ficheiro em disco. Aceita o nome lógico do payload
// ("test") ou o nome do ficheiro ("test.elf").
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
		result["payloads"] = append(result["payloads"].([]map[string]any), map[string]any{
			"name":    p.Name,
			"file":    p.File,
			"size":    p.Size,
			"created": p.Created,
		})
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
			// Aceita o nome por query (?name=) ou por body JSON {"name":"..."}.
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

	// Entrega um payload à consola: POST /api/payloads/send {"name":"...","ip":"..."}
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
