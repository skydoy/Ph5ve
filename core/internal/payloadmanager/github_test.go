package payloadmanager

import "testing"

func TestParseGitHubTarget(t *testing.T) {
	cases := []struct {
		raw       string
		wantAsset bool
		wantAPI   string
		wantSrc   string
		wantErr   bool
	}{
		{raw: "github.com/skydoy/OpenNP", wantAPI: "https://api.github.com/repos/skydoy/OpenNP/releases/latest", wantSrc: "skydoy/OpenNP"},
		{raw: "https://github.com/skydoy/OpenNP/", wantAPI: "https://api.github.com/repos/skydoy/OpenNP/releases/latest", wantSrc: "skydoy/OpenNP"},
		{raw: "https://github.com/a/b/releases/tag/v1.2", wantAPI: "https://api.github.com/repos/a/b/releases/tags/v1.2", wantSrc: "a/b"},
		{raw: "https://github.com/a/b/releases/download/v1/tool.elf", wantAsset: true, wantSrc: "a/b"},
		{raw: "https://gitlab.com/a/b", wantErr: true},
		{raw: "http://github.com/a/b", wantErr: true},
		{raw: "github.com/onlyowner", wantErr: true},
		{raw: "", wantErr: true},
	}
	for _, c := range cases {
		got, err := parseGitHubTarget(c.raw)
		if c.wantErr {
			if err == nil {
				t.Errorf("%q: expected error, got %+v", c.raw, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("%q: unexpected error %v", c.raw, err)
			continue
		}
		if got.source != c.wantSrc {
			t.Errorf("%q: source = %q, want %q", c.raw, got.source, c.wantSrc)
		}
		if c.wantAsset {
			if got.assetURL == "" || got.apiURL != "" {
				t.Errorf("%q: expected a direct asset, got %+v", c.raw, got)
			}
		} else if got.apiURL != c.wantAPI {
			t.Errorf("%q: apiURL = %q, want %q", c.raw, got.apiURL, c.wantAPI)
		}
	}
}

func TestPickELFAsset(t *testing.T) {
	body := []byte(`{"assets":[` +
		`{"name":"notes.txt","browser_download_url":"https://x/notes.txt"},` +
		`{"name":"goldhen.elf","browser_download_url":"https://objects.githubusercontent.com/goldhen.elf"}` +
		`]}`)
	url, name, err := pickELFAsset(body)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "goldhen.elf" || url != "https://objects.githubusercontent.com/goldhen.elf" {
		t.Fatalf("picked %q %q", name, url)
	}
	if _, _, err := pickELFAsset([]byte(`{"assets":[{"name":"readme.md"}]}`)); err == nil {
		t.Fatal("expected error when no .elf asset is present")
	}
}

func TestIsELF(t *testing.T) {
	if !isELF([]byte{0x7f, 'E', 'L', 'F', 0, 0}) {
		t.Error("valid ELF magic rejected")
	}
	if isELF([]byte("MZ\x90\x00")) || isELF([]byte{0x7f}) {
		t.Error("non-ELF accepted")
	}
}

func TestAllowedDownloadHost(t *testing.T) {
	for _, h := range []string{"github.com", "api.github.com", "objects.githubusercontent.com", "release-assets.githubusercontent.com"} {
		if !allowedDownloadHost(h) {
			t.Errorf("%s should be allowed", h)
		}
	}
	for _, h := range []string{"evil.com", "github.com.evil.com", "localhost"} {
		if allowedDownloadHost(h) {
			t.Errorf("%s should be refused", h)
		}
	}
}
