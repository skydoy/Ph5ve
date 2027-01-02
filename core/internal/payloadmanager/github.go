package payloadmanager

import (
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

// ghTarget is a resolved GitHub link. Either assetURL (a direct .elf asset) or
// apiURL (a release to resolve) is set, never both.
type ghTarget struct {
	source    string // owner/repo, shown next to the payload
	assetURL  string // direct https download of an .elf asset
	assetName string
	apiURL    string // GitHub API release endpoint to resolve
}

// parseGitHubTarget turns a github.com repo, release or direct-asset link into
// a ghTarget. It is pure (no network) so it can be tested on its own.
func parseGitHubTarget(raw string) (ghTarget, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ghTarget{}, fmt.Errorf("%w: paste a github.com link", ErrInvalidSend)
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, "github.com") {
		return ghTarget{}, fmt.Errorf("%w: paste an https github.com link", ErrInvalidSend)
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return ghTarget{}, fmt.Errorf("%w: the link needs owner/repo", ErrInvalidSend)
	}
	owner, repo := parts[0], parts[1]
	t := ghTarget{source: owner + "/" + repo}

	switch {
	// .../releases/download/<tag>/<file>.elf — a direct asset.
	case len(parts) >= 6 && parts[2] == "releases" && parts[3] == "download" &&
		strings.HasSuffix(strings.ToLower(parts[len(parts)-1]), ".elf"):
		t.assetURL = raw
		t.assetName = parts[len(parts)-1]
	// .../releases/tag/<tag> — a specific release.
	case len(parts) >= 5 && parts[2] == "releases" && parts[3] == "tag":
		t.apiURL = "https://api.github.com/repos/" + owner + "/" + repo + "/releases/tags/" + parts[4]
	// owner/repo (or anything else under it) — the latest release.
	default:
		t.apiURL = "https://api.github.com/repos/" + owner + "/" + repo + "/releases/latest"
	}
	return t, nil
}

// pickELFAsset returns the download url and name of the first .elf asset in a
// GitHub release JSON body. Pure, so it is unit-tested directly.
func pickELFAsset(body []byte) (string, string, error) {
	var rel struct {
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(body, &rel); err != nil {
		return "", "", fmt.Errorf("could not read the GitHub release: %w", err)
	}
	for _, a := range rel.Assets {
		if a.URL != "" && strings.HasSuffix(strings.ToLower(a.Name), ".elf") {
			return a.URL, a.Name, nil
		}
	}
	return "", "", fmt.Errorf("%w: no .elf asset in that release", ErrInvalidSend)
}

// isELF reports whether b starts with the ELF magic (\x7fELF).
func isELF(b []byte) bool {
	return len(b) >= 4 && b[0] == 0x7f && b[1] == 'E' && b[2] == 'L' && b[3] == 'F'
}

// allowedDownloadHost reports whether h is a GitHub host we download from.
func allowedDownloadHost(h string) bool {
	h = strings.ToLower(h)
	return h == "github.com" || h == "api.github.com" || h == "codeload.github.com" ||
		strings.HasSuffix(h, ".githubusercontent.com")
}

// AddFromGitHub downloads an ELF payload straight from a github.com link and
// adds it to the list in one step, with no team review (panel option B).
// "Verify" here means the download is from a GitHub host over https, under the
// size cap, and begins with the ELF magic — it is not a safety audit of what
// the payload does. It returns the logical name of the added payload.
func (pm *PayloadManager) AddFromGitHub(raw string) (string, error) {
	t, err := parseGitHubTarget(raw)
	if err != nil {
		return "", err
	}
	if t.assetURL == "" {
		body, err := pm.getGitHub(t.apiURL, "application/vnd.github+json", 1<<20)
		if err != nil {
			return "", err
		}
		t.assetURL, t.assetName, err = pickELFAsset(body)
		if err != nil {
			return "", err
		}
	}

	data, err := pm.getGitHub(t.assetURL, "application/octet-stream", maxCatalogDownload+1)
	if err != nil {
		return "", err
	}
	if len(data) > maxCatalogDownload {
		return "", fmt.Errorf("that payload is larger than %d MiB", maxCatalogDownload>>20)
	}
	if !isELF(data) {
		return "", fmt.Errorf("%w: %s is not an ELF payload", ErrInvalidSend, t.assetName)
	}

	safeFile := sanitizeFilename(filepath.Base(t.assetName))
	if safeFile == "" || !strings.HasSuffix(strings.ToLower(safeFile), ".elf") {
		safeFile = sanitizeFilename(strings.ReplaceAll(t.source, "/", "-")) + ".elf"
	}
	base := strings.TrimSuffix(safeFile, filepath.Ext(safeFile))
	if base == "" {
		base = "payload"
	}

	pm.mu.Lock()
	defer pm.mu.Unlock()
	dst := filepath.Join(pm.filesDir, safeFile)
	if err := os.WriteFile(dst, data, 0o644); err != nil {
		return "", fmt.Errorf("saving %s failed: %w", safeFile, err)
	}
	pm.payloads[base] = &Payload{
		Name:    base,
		File:    safeFile,
		Size:    int64(len(data)),
		Created: time.Now().Format("2006-01-02 15:04:05"),
		Date:    time.Now().Format("2006-01-02"),
		Source:  t.source,
	}
	pm.log.Add("PAYLOAD", "info", "added payload %s (%d bytes) from github.com/%s", base, len(data), t.source)
	return base, nil
}

// getGitHub fetches url, allowing redirects only between GitHub hosts, and
// returns up to limit bytes.
func (pm *PayloadManager) getGitHub(rawURL, accept string, limit int64) ([]byte, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" || !allowedDownloadHost(u.Host) {
		return nil, fmt.Errorf("%w: refusing a non-GitHub url", ErrInvalidSend)
	}
	base := pm.httpClient
	if base == nil {
		base = &http.Client{Timeout: 60 * time.Second}
	}
	c := &http.Client{
		Timeout:   base.Timeout,
		Transport: base.Transport,
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("too many redirects")
			}
			if !allowedDownloadHost(r.URL.Host) {
				return fmt.Errorf("refusing a redirect to %s", r.URL.Host)
			}
			return nil
		},
	}
	req, _ := http.NewRequest(http.MethodGet, rawURL, nil)
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "Ph5ve")
	resp, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GitHub request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub request failed: HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, limit))
}
