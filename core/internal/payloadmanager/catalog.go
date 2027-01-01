package payloadmanager

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// defaultCatalog is the approved-payload list shipped with Ph5ve. The team
// curates it in the repo; users may extend it with a files/catalog.json.
//
//go:embed catalog.json
var defaultCatalog []byte

// catalogFileName is the optional user/team catalog next to the payloads.
const catalogFileName = "catalog.json"

// maxCatalogDownload caps a downloaded approved payload (64 MiB).
const maxCatalogDownload = 64 << 20

// CatalogEntry is one approved payload the panel can add with a click. url and
// sha256 are used to download/verify it and are not sent to the panel.
type CatalogEntry struct {
	ID      string `json:"id"`
	Name    string `json:"name"`  // logical name shown in the payload list
	Title   string `json:"title"` // display name in the catalog
	Source  string `json:"source"`
	Version string `json:"version,omitempty"`
	Date    string `json:"date,omitempty"`
	Folder  string `json:"folder,omitempty"`
	File    string `json:"file"`   // target filename in files/
	URL     string `json:"url"`    // https download (e.g. a GitHub release asset)
	SHA256  string `json:"sha256"` // optional hex digest, verified when present
}

// catalog loads the embedded catalog and merges files/catalog.json over it
// (entries with the same id from the user file win).
func (pm *PayloadManager) catalog() []CatalogEntry {
	var list []CatalogEntry
	_ = json.Unmarshal(defaultCatalog, &list)
	if raw, err := os.ReadFile(filepath.Join(pm.filesDir, catalogFileName)); err == nil {
		var extra []CatalogEntry
		if err := json.Unmarshal(raw, &extra); err == nil {
			byID := map[string]int{}
			for i, e := range list {
				byID[e.ID] = i
			}
			for _, e := range extra {
				if i, ok := byID[e.ID]; ok {
					list[i] = e
				} else {
					byID[e.ID] = len(list)
					list = append(list, e)
				}
			}
		} else {
			pm.log.Add("PAYLOAD", "warn", "ignoring malformed %s: %v", catalogFileName, err)
		}
	}
	return list
}

// CatalogView returns the approved payloads for the panel, without the
// download url or digest.
func (pm *PayloadManager) CatalogView() []map[string]any {
	list := pm.catalog()
	out := make([]map[string]any, 0, len(list))
	for _, e := range list {
		out = append(out, map[string]any{
			"id": e.ID, "name": e.Name, "title": e.Title,
			"source": e.Source, "version": e.Version, "date": e.Date, "folder": e.Folder,
		})
	}
	return out
}

// AddFromCatalog downloads an approved payload by id into files/ and records
// its version/date/folder in the manifest. It verifies the sha256 if the entry
// has one.
func (pm *PayloadManager) AddFromCatalog(id string) (string, error) {
	var entry *CatalogEntry
	for _, e := range pm.catalog() {
		if e.ID == id {
			ce := e
			entry = &ce
			break
		}
	}
	if entry == nil {
		return "", fmt.Errorf("%w: no approved payload %q", ErrInvalidSend, id)
	}
	u, err := url.Parse(entry.URL)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return "", fmt.Errorf("approved payload %q has an invalid https url", id)
	}

	safeFile := sanitizeFilename(entry.File)
	if safeFile == "" || safeFile == "." {
		return "", fmt.Errorf("approved payload %q has an invalid file name", id)
	}
	base := strings.TrimSuffix(safeFile, filepath.Ext(safeFile))
	if entry.Name != "" {
		base = sanitizeFilename(entry.Name)
	}
	if base == "" {
		return "", fmt.Errorf("approved payload %q has an invalid name", id)
	}

	client := pm.httpClient
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}
	resp, err := client.Get(entry.URL)
	if err != nil {
		return "", fmt.Errorf("download of %q failed: %w", id, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download of %q failed: HTTP %d", id, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxCatalogDownload+1))
	if err != nil {
		return "", fmt.Errorf("download of %q failed: %w", id, err)
	}
	if len(data) > maxCatalogDownload {
		return "", fmt.Errorf("approved payload %q is larger than %d MiB", id, maxCatalogDownload>>20)
	}
	if entry.SHA256 != "" {
		sum := sha256.Sum256(data)
		if !strings.EqualFold(hex.EncodeToString(sum[:]), strings.TrimSpace(entry.SHA256)) {
			return "", fmt.Errorf("approved payload %q failed its checksum; not saved", id)
		}
	}

	pm.mu.Lock()
	defer pm.mu.Unlock()
	dst := filepath.Join(pm.filesDir, safeFile)
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		return "", fmt.Errorf("saving %q failed: %w", id, err)
	}
	pm.payloads[base] = &Payload{
		Name:    base,
		File:    safeFile,
		Size:    int64(len(data)),
		Created: time.Now().Format("2006-01-02 15:04:05"),
		Version: entry.Version,
		Date:    entry.Date,
		Folder:  entry.Folder,
	}
	pm.log.Add("PAYLOAD", "info", "added approved payload %s (%d bytes) from %s", base, len(data), entry.Source)
	return base, nil
}

// SubmitURL records a GitHub link a user wants reviewed for the approved list.
// It does not trust or download it; the team reviews pending entries and adds
// the safe ones to the catalog. It returns a short title (owner/repo).
func (pm *PayloadManager) SubmitURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, "github.com") {
		return "", errors.New("paste an https github.com link")
	}
	title := strings.Trim(u.Path, "/")
	if title == "" {
		return "", errors.New("paste a link to a repository or release")
	}
	line, _ := json.Marshal(map[string]string{"url": raw, "at": time.Now().Format(time.RFC3339)})
	pm.mu.Lock()
	defer pm.mu.Unlock()
	f, err := os.OpenFile(filepath.Join(pm.filesDir, "catalog-pending.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err == nil {
		_, _ = f.Write(append(line, '\n'))
		_ = f.Close()
	}
	pm.log.Add("PAYLOAD", "info", "catalog submission for review: %s", raw)
	return title, nil
}
