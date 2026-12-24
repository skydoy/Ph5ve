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
		t.Fatalf("DefaultConfig inválida: %v", err)
	}
	if cfg.Mode != "offline" || cfg.DNSPort != 53 || cfg.HTTPSPort != 443 || cfg.AdminPort != 8080 {
		t.Fatalf("defaults inesperados: %+v", cfg)
	}
	if len(cfg.Blocklists) != 1 || cfg.Blocklists[0] != "updates" {
		t.Fatalf("blocklists por omissão = %v", cfg.Blocklists)
	}
}

func TestValidate(t *testing.T) {
	base := DefaultConfig()

	bad := []struct {
		name string
		mod  func(c *Config)
		want string
	}{
		{"modo", func(c *Config) { c.Mode = "turbo" }, "modo inválido"},
		{"ip", func(c *Config) { c.IP = "999.1.1.1" }, "IP inválido"},
		{"ipv6", func(c *Config) { c.IP = "::1" }, "IP inválido"},
		{"porta alta", func(c *Config) { c.DNSPort = 70000 }, "porta dns inválida"},
		{"porta negativa", func(c *Config) { c.HTTPSPort = -1 }, "porta https inválida"},
		{"portas iguais", func(c *Config) { c.AdminPort = c.HTTPSPort }, "ambas em"},
		{"nada ligado", func(c *Config) { c.DNSPort = 0; c.HTTPSPort = 0 }, "ambos desligados"},
		{"lista", func(c *Config) { c.Blocklists = []string{"updates", "xyz"} }, "lista desconhecida"},
	}
	for _, tc := range bad {
		cfg := base
		cfg.Upstream = append([]string(nil), base.Upstream...)
		cfg.Blocklists = append([]string(nil), base.Blocklists...)
		tc.mod(&cfg)
		err := Validate(cfg)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, quero conter %q", tc.name, err, tc.want)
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
		t.Errorf("configuração válida rejeitada: %v", err)
	}
	cfg = base
	cfg.HTTPPort = 0
	cfg.AdminPort = 8081
	cfg.Blocklists = []string{"none"}
	if err := Validate(cfg); err != nil {
		t.Errorf("configuração com blocklists none rejeitada: %v", err)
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
		t.Fatal("showVersion não devia ser true")
	}
	if cfg.Mode != "firewall" || cfg.IP != "10.0.0.9" || cfg.DNSPort != 5353 || cfg.HTTPSPort != 8443 ||
		cfg.HTTPPort != 0 || cfg.AdminPort != 8081 || !cfg.NullIP {
		t.Fatalf("cfg inesperada: %+v", cfg)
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
	if _, _, err := ParseArgs([]string{"-nao-existe"}); err == nil {
		t.Fatal("flag desconhecida devia dar erro")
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
		t.Fatalf("cfg do ficheiro: %+v", cfg)
	}
	if got := cfg.HTTPPort; got != 8088 {
		t.Fatalf("http_port do ficheiro = %d, quero 8088", got)
	}
	if cfg.ProxyPort != 8091 || cfg.ProxyMode != "closed" {
		t.Fatalf("proxy do ficheiro = %d/%q, quero 8091/closed", cfg.ProxyPort, cfg.ProxyMode)
	}
	if len(cfg.Blocklists) != 2 || cfg.Blocklists[1] != "all" || len(cfg.Upstream) != 1 {
		t.Fatalf("listas do ficheiro: %+v", cfg)
	}

	// Flags override the file.
	cfg, _, err = ParseArgs([]string{"-config", path, "-mode", "offline", "-admin-port", "9000"})
	if err != nil {
		t.Fatalf("ParseArgs com override: %v", err)
	}
	if cfg.Mode != "offline" || cfg.AdminPort != 9000 || cfg.HTTPSPort != 8443 {
		t.Fatalf("override inesperado: %+v", cfg)
	}

	// Missing file.
	if _, _, err := ParseArgs([]string{"-config", filepath.Join(dir, "nao-existe.json")}); err == nil {
		t.Fatal("ficheiro inexistente devia dar erro")
	}
}

func TestBuildRules(t *testing.T) {
	cfg := DefaultConfig()
	rules, lists := buildRules(cfg, "192.168.1.77")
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
		t.Fatalf("block = %d entradas", len(rules.Block))
	}
	if rules.Classify("manuals.playstation.net") != dns.VerdictHijack {
		t.Error("manuals.playstation.net devia ser hijack")
	}
	if rules.Classify("dus01.ps5.update.playstation.net") != dns.VerdictBlock {
		t.Error("servidor de update devia ser bloqueado")
	}
	if rules.Classify("fus01.ps5.update.playstation.net") != dns.VerdictForward {
		t.Error("servidor de lista de updates não devia ser bloqueado")
	}
	if rules.Classify("www.google.com") != dns.VerdictForward {
		t.Error("google devia ser forward")
	}

	cfg.Blocklists = []string{"all", "lg-tv"}
	rules, lists = buildRules(cfg, "192.168.1.77")
	if len(lists) != 2 || lists[0] != "all" || lists[1] != "lg-tv" {
		t.Fatalf("lists = %v", lists)
	}
	if rules.Classify("playstation.net") != dns.VerdictBlock {
		t.Error("playstation.net devia ser bloqueado com a lista all")
	}
	if rules.Classify("ota.lge.com") != dns.VerdictBlock {
		t.Error("ota.lge.com devia ser bloqueado com a lista lg-tv")
	}
	if rules.Classify("manuals.playstation.net") != dns.VerdictHijack {
		t.Error("hijack tem de ganhar ao bloqueio total")
	}

	cfg.Blocklists = []string{"none"}
	_, lists = buildRules(cfg, "192.168.1.77")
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
		t.Errorf("vazio = %q", got)
	}
	if got := ResolveAdvertiseIP("10.1.2.3", cands); got != "10.1.2.3" {
		t.Errorf("explícito = %q", got)
	}
	if got := ResolveAdvertiseIP("auto", nil); got != "127.0.0.1" {
		t.Errorf("sem candidatos = %q", got)
	}
	if got := ResolveAdvertiseIP("lixo", nil); got != "127.0.0.1" {
		t.Errorf("inválido = %q", got)
	}
}

func TestDetectIPs(t *testing.T) {
	cands := DetectIPs()
	// The test machine should have at least one non-loopback IPv4 address.
	if len(cands) == 0 {
		t.Skip("sem endereço IPv4 não-loopback neste ambiente")
	}
	for i, c := range cands {
		if c.IP == "" || c.Name == "" {
			t.Errorf("candidato vazio: %+v", c)
		}
		if i > 0 && cands[i-1].Score < c.Score {
			t.Errorf("candidatos não ordenados por score: %+v", cands)
		}
	}
}
