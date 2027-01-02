// Package updater checks GitHub for a newer Ph5ve release and, on request,
// downloads it and restarts into the new binary. "Check" is safe and network
// only; "Install" replaces the running executable, keeping the previous one as
// <exe>.old so a bad update can be rolled back by hand.
package updater

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// maxDownload caps the release asset (128 MiB).
const maxDownload = 128 << 20

// Updater checks and installs Ph5ve releases from a GitHub repo.
type Updater struct {
	repo    string // "owner/name"
	current string // running version, e.g. "0.1.1"
	client  *http.Client
	logf    func(level, format string, args ...any)
	// apply replaces the running binary with newBinary and restarts. It is a
	// field so tests can stub it; the default swaps and re-launches.
	apply func(newBinary []byte) error
}

// New builds an Updater for repo (owner/name) and the running version.
func New(repo, current string, logf func(level, format string, args ...any)) *Updater {
	u := &Updater{
		repo:    repo,
		current: strings.TrimPrefix(current, "v"),
		client:  &http.Client{Timeout: 90 * time.Second},
		logf:    logf,
	}
	u.apply = u.applyDefault
	return u
}

func (u *Updater) log(level, format string, args ...any) {
	if u.logf != nil {
		u.logf(level, format, args...)
	}
}

type ghRelease struct {
	Tag    string `json:"tag_name"`
	Body   string `json:"body"`
	Assets []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

// assetToken is the "<goos>-<goarch>" this build looks for in an asset name.
func assetToken() string { return runtime.GOOS + "-" + runtime.GOARCH }

// pickAsset returns the download URL and name of the asset for this platform.
func pickAsset(r ghRelease) (url, name string) {
	tok := assetToken()
	for _, a := range r.Assets {
		if strings.Contains(strings.ToLower(a.Name), tok) {
			return a.URL, a.Name
		}
	}
	return "", ""
}

// Check queries the latest release and reports whether an update is available.
// The result is the shape the panel expects at /api/update.
func (u *Updater) Check() (map[string]any, error) {
	r, err := u.latest(context.Background())
	if err != nil {
		return nil, err
	}
	latest := strings.TrimPrefix(r.Tag, "v")
	state := "latest"
	if latest != "" && semverLess(u.current, latest) {
		state = "available"
	}
	out := map[string]any{"state": state, "current": u.current, "latest": latest}
	if r.Body != "" {
		out["notes"] = strings.TrimSpace(r.Body)
	}
	return out, nil
}

// Install downloads the latest release for this platform and restarts into it.
// It returns quickly with {state:"downloading"}; the swap happens in the
// background and ends with the process restarting (the panel reconnects).
func (u *Updater) Install() (map[string]any, error) {
	r, err := u.latest(context.Background())
	if err != nil {
		return nil, err
	}
	latest := strings.TrimPrefix(r.Tag, "v")
	if latest == "" || !semverLess(u.current, latest) {
		return nil, fmt.Errorf("Ph5ve is already up to date")
	}
	url, name := pickAsset(r)
	if url == "" {
		return nil, fmt.Errorf("the release has no build for your system (%s)", assetToken())
	}
	go func() {
		bin, err := u.download(url, name)
		if err != nil {
			u.log("error", "update download failed: %v", err)
			return
		}
		u.log("info", "update %s downloaded (%d bytes); swapping and restarting", latest, len(bin))
		if err := u.apply(bin); err != nil {
			u.log("error", "update swap failed: %v", err)
		}
	}()
	return map[string]any{"state": "downloading", "current": u.current, "latest": latest}, nil
}

// latest fetches the latest release; a repo with no releases is reported as a
// clean "no newer version" by returning an empty tag.
func (u *Updater) latest(ctx context.Context) (ghRelease, error) {
	var r ghRelease
	if u.repo == "" {
		return r, fmt.Errorf("no update repository configured")
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://api.github.com/repos/"+u.repo+"/releases/latest", nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Ph5ve-updater")
	resp, err := u.client.Do(req)
	if err != nil {
		return r, fmt.Errorf("could not reach GitHub: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return r, nil // no releases yet: empty tag => "up to date"
	}
	if resp.StatusCode != http.StatusOK {
		return r, fmt.Errorf("GitHub returned HTTP %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&r); err != nil {
		return r, fmt.Errorf("could not read the release: %w", err)
	}
	return r, nil
}

// download fetches the asset and, if it is a .zip, returns the ph5ve binary
// inside it; otherwise it returns the bytes as-is.
func (u *Updater) download(url, name string) ([]byte, error) {
	resp, err := u.client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxDownload+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxDownload {
		return nil, fmt.Errorf("asset is larger than %d MiB", maxDownload>>20)
	}
	if strings.HasSuffix(strings.ToLower(name), ".zip") {
		return binaryFromZip(raw)
	}
	return raw, nil
}

// binaryFromZip returns the ph5ve (or ph5ve.exe) entry from a zip archive.
func binaryFromZip(raw []byte) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, fmt.Errorf("bad zip: %w", err)
	}
	for _, f := range zr.File {
		base := strings.ToLower(filepath.Base(f.Name))
		if base == "ph5ve" || base == "ph5ve.exe" {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()
			return io.ReadAll(io.LimitReader(rc, maxDownload+1))
		}
	}
	return nil, fmt.Errorf("the zip has no ph5ve binary")
}

// applyDefault writes the new binary next to the running one, swaps them
// (keeping <exe>.old as a backup) and restarts.
func (u *Updater) applyDefault(newBinary []byte) error {
	if len(newBinary) == 0 {
		return fmt.Errorf("empty update")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	newPath := exe + ".new"
	if err := os.WriteFile(newPath, newBinary, 0o755); err != nil {
		return err
	}
	oldPath := exe + ".old"
	_ = os.Remove(oldPath)
	if err := os.Rename(exe, oldPath); err != nil {
		_ = os.Remove(newPath)
		return fmt.Errorf("could not move the current binary aside: %w", err)
	}
	if err := os.Rename(newPath, exe); err != nil {
		// Roll back so the program is still runnable.
		_ = os.Rename(oldPath, exe)
		_ = os.Remove(newPath)
		return fmt.Errorf("could not put the new binary in place: %w", err)
	}
	return restart(exe)
}

// semverLess reports whether a < b for dotted numeric versions ("0.1.1").
// Non-numeric parts compare as 0; a shorter version pads with zeros.
func semverLess(a, b string) bool {
	as := strings.Split(a, ".")
	bs := strings.Split(b, ".")
	n := len(as)
	if len(bs) > n {
		n = len(bs)
	}
	for i := 0; i < n; i++ {
		av, bv := 0, 0
		if i < len(as) {
			av, _ = strconv.Atoi(strings.TrimSpace(as[i]))
		}
		if i < len(bs) {
			bv, _ = strconv.Atoi(strings.TrimSpace(bs[i]))
		}
		if av != bv {
			return av < bv
		}
	}
	return false
}
