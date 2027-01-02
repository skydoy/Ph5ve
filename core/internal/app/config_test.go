package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ph5ve/internal/dns"
)

func TestDefaultConfigIsValid(t *testing.T) {
	cfg := DefaultConfig()
	if err := Validate(cfg); err != nil {
		t.Fatalf("invalid DefaultConfig: %v", err)
	}
	if cfg.Mode != "offline" || cfg.DNSPort != 53 || cfg.HTTPSPort != 443 || cfg.AdminPort != 8080 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if len(cfg.Blocklists) != 1 || cfg.Blocklists[0] != "updates" {
		t.Fatalf("default blocklists = %v", cfg.Blocklists)
	}
}

func TestValidate(t *testing.T) {
	base := DefaultConfig()

	bad := []struct {
		name string
		mod  func(c *Config)
		want string
	}{
		{"mode", func(c *Config) { c.Mode = "turbo" }, "invalid mode"},
		{"ip", func(c *Config) { c.IP = "999.1.1.1" }, "invalid IP"},
		{"ipv6", func(c *Config) { c.IP = "::1" }, "invalid IP"},
		{"high port", func(c *Config) { c.DNSPort = 70000 }, "invalid dns port"},
		{"negative port", func(c *Config) { c.HTTPSPort = -1 }, "invalid https port"},
		{"same ports", func(c *Config) { c.AdminPort = c.HTTPSPort }, "are both set to"},
		{"nothing enabled", func(c *Config) { c.DNSPort = 0; c.HTTPSPort = 0 }, "both off"},
		{"list", func(c *Config) { c.Blocklists = []string{"updates", "xyz"} }, "unknown list"},
	}
	for _, tc := range bad {
		cfg := base
		cfg.Upstream = append([]string(nil), base.Upstream...)
		cfg.Blocklists = append([]string(nil), base.Blocklists...)
		tc.mod(&cfg)
		err := Validate(cfg)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want it to contain %q", tc.name, err, tc.want)
		}
	}

	// Valid variations.
	cfg := base
	cfg.Mode = "firewall"
	cfg.IP = "192.168.1.10"
	cfg.AdminPort = 0
	cfg.HTTPPort = 0
	cfg.Blocklists = []string{"updates", "all", "lg-tv"}
	if err := Validate(cfg); err != nil {
		t.Errorf("valid configuration rejected: %v", err)
	}
	cfg = base
	cfg.HTTPPort = 0
	cfg.AdminPort = 8081
	cfg.Blocklists = []string{"none"}
	if err := Validate(cfg); err != nil {
		t.Errorf("configuration with blocklists none rejected: %v", err)
	}
}

func TestParseArgsFlags(t *testing.T) {
	cfg, showVersion, err := ParseArgs([]string{
		"-mode", "firewall",
		"-ip", "10.0.0.9",
		"-dns-port", "5353",
		"-https-port", "8443",
		"-http-port", "0",
		"-admin-port", "8081",
		"-upstream", "1.1.1.1, 8.8.8.8:5353",
		"-block", "updates, lg-tv",
		"-null-ip",
	})
	if err != nil {
		t.Fatalf("ParseArgs: %v", err)
	}
	if showVersion {
		t.Fatal("showVersion should not be true")
	}
	if cfg.Mode != "firewall" || cfg.IP != "10.0.0.9" || cfg.DNSPort != 5353 || cfg.HTTPSPort != 8443 ||
		cfg.HTTPPort != 0 || cfg.AdminPort != 8081 || !cfg.NullIP {
		t.Fatalf("unexpected cfg: %+v", cfg)
	}
	if len(cfg.Upstream) != 2 || cfg.Upstream[0] != "1.1.1.1" || cfg.Upstream[1] != "8.8.8.8:5353" {
		t.Fatalf("upstream = %v", cfg.Upstream)
	}
	if len(cfg.Blocklists) != 2 || cfg.Blocklists[0] != "updates" || cfg.Blocklists[1] != "lg-tv" {
		t.Fatalf("blocklists = %v", cfg.Blocklists)
	}

	// -version short-circuits validation.
	_, showVersion, err = ParseArgs([]string{"-version"})
	if err != nil || !showVersion {
		t.Fatalf("ParseArgs(-version) = showVersion %v, err %v", showVersion, err)
	}

	// Unknown flag.
	if _, _, err := ParseArgs([]string{"-missing"}); err == nil {
		t.Fatal("unknown flag should fail")
	}
}

func TestParseArgsConfigFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "testkit.json")
	content := `{"mode":"firewall","ip":"192.168.50.10","dns_port":5353,"https_port":8443,"http_port":8088,"admin_port":8090,"proxy_port":8091,"blocklists":["updates","all"],"upstream":["1.1.1.1:53"]}`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, _, err := ParseArgs([]string{"-config", path})
	if err != nil {
		t.Fatalf("ParseArgs: %v", err)
	}
	if cfg.Mode != "firewall" || cfg.IP != "192.168.50.10" || cfg.DNSPort != 5353 || cfg.HTTPSPort != 8443 ||
		cfg.HTTPPort != 8088 || cfg.AdminPort != 8090 {
		t.Fatalf("cfg from the file: %+v", cfg)
	}
	if got := cfg.HTTPPort; got != 8088 {
		t.Fatalf("http_port from the file = %d, want 8088", got)
	}
	if cfg.ProxyPort != 8091 || cfg.ProxyMode != "closed" {
		t.Fatalf("proxy from the file = %d/%q, want 8091/closed", cfg.ProxyPort, cfg.ProxyMode)
	}
	if len(cfg.Blocklists) != 2 || cfg.Blocklists[1] != "all" || len(cfg.Upstream) != 1 {
		t.Fatalf("lists from the file: %+v", cfg)
	}

	// Flags override the file.
	cfg, _, err = ParseArgs([]string{"-config", path, "-mode", "offline", "-admin-port", "9000"})
	if err != nil {
		t.Fatalf("ParseArgs with override: %v", err)
	}
	if cfg.Mode != "offline" || cfg.AdminPort != 9000 || cfg.HTTPSPort != 8443 {
		t.Fatalf("unexpected override: %+v", cfg)
	}

	// Missing file.
	if _, _, err := ParseArgs([]string{"-config", filepath.Join(dir, "missing.json")}); err == nil {
		t.Fatal("missing file should fail")
	}
}

func TestBuildRules(t *testing.T) {
	cfg := DefaultConfig()
	rules, lists := buildRules(cfg, "192.168.1.77", "block")
	if len(lists) != 1 || lists[0] != "updates" {
		t.Fatalf("lists = %v", lists)
	}
	if !rules.HijackIP.Equal([]byte{192, 168, 1, 77}) {
		t.Fatalf("HijackIP = %v", rules.HijackIP)
	}
	if len(rules.Hijack) != 1 || rules.Hijack[0] != "manuals.playstation.net" {
		t.Fatalf("hijack = %v", rules.Hijack)
	}
	if len(rules.Block) < 20 {
		t.Fatalf("block = %d entries", len(rules.Block))
	}
	if rules.Classify("manuals.playstation.net") != dns.VerdictHijack {
		t.Error("manuals.playstation.net should be hijack")
	}
	if rules.Classify("dus01.ps5.update.playstation.net") != dns.VerdictBlock {
		t.Error("update server should be blocked")
	}
	if rules.Classify("fus01.ps5.update.playstation.net") != dns.VerdictForward {
		t.Error("update list server should not be blocked")
	}
	if rules.Classify("www.google.com") != dns.VerdictForward {
		t.Error("google should be forward")
	}

	cfg.Blocklists = []string{"all", "lg-tv"}
	rules, lists = buildRules(cfg, "192.168.1.77", "block")
	if len(lists) != 2 || lists[0] != "all" || lists[1] != "lg-tv" {
		t.Fatalf("lists = %v", lists)
	}
	if rules.Classify("playstation.net") != dns.VerdictBlock {
		t.Error("playstation.net should be blocked with the all list")
	}
	if rules.Classify("ota.lge.com") != dns.VerdictBlock {
		t.Error("ota.lge.com should be blocked with the lg-tv list")
	}
	if rules.Classify("manuals.playstation.net") != dns.VerdictHijack {
		t.Error("hijack must win over the full block")
	}

	cfg.Blocklists = []string{"none"}
	_, lists = buildRules(cfg, "192.168.1.77", "block")
	if len(lists) != 1 || lists[0] != "none" {
		t.Fatalf("lists = %v", lists)
	}
}

func TestResolveAdvertiseIP(t *testing.T) {
	cands := []Candidate{
		{IP: "192.168.43.1", Name: "wlan1", Score: 190},
		{IP: "192.168.1.50", Name: "Wi-Fi", Score: 40},
	}
	if got := ResolveAdvertiseIP("auto", cands); got != "192.168.43.1" {
		t.Errorf("auto = %q", got)
	}
	if got := ResolveAdvertiseIP("", cands); got != "192.168.43.1" {
		t.Errorf("empty = %q", got)
	}
	if got := ResolveAdvertiseIP("10.1.2.3", cands); got != "10.1.2.3" {
		t.Errorf("explicit = %q", got)
	}
	if got := ResolveAdvertiseIP("auto", nil); got != "127.0.0.1" {
		t.Errorf("no candidates = %q", got)
	}
	if got := ResolveAdvertiseIP("lixo", nil); got != "127.0.0.1" {
		t.Errorf("invalid = %q", got)
	}
}

func TestDetectIPs(t *testing.T) {
	cands := DetectIPs()
	// The test machine should have at least one non-loopback IPv4 address.
	if len(cands) == 0 {
		t.Skip("no non-loopback IPv4 address in this environment")
	}
	for i, c := range cands {
		if c.IP == "" || c.Name == "" {
			t.Errorf("empty candidate: %+v", c)
		}
		if i > 0 && cands[i-1].Score < c.Score {
			t.Errorf("candidates not sorted by score: %+v", cands)
		}
	}
}
