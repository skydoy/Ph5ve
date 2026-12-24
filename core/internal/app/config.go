package app

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
)

// Config is the full configuration of an Ph5ve host.
type Config struct {
	// Mode is "offline" (no internet for the PS5) or "firewall"
	// (internet allowed, update servers blocked).
	Mode string `json:"mode"`
	// IP is the IPv4 address advertised to the PS5 ("auto" picks the best
	// local address, preferring hotspot interfaces on Android).
	IP string `json:"ip"`
	// DNSPort is the UDP+TCP DNS port (53 by default, 0 disables DNS).
	DNSPort int `json:"dns_port"`
	// HTTPSPort serves the jailbreak page over TLS (443 by default).
	HTTPSPort int `json:"https_port"`
	// HTTPPort only redirects to HTTPS (80 by default, 0 disables).
	HTTPPort int `json:"http_port"`
	// AdminPort serves the local control panel (8080 by default, 0 disables).
	AdminPort int `json:"admin_port"`
	// Upstream resolvers used in firewall mode.
	Upstream []string `json:"upstream"`
	// Blocklists to load: "updates", "all", "lg-tv" or "none".
	Blocklists []string `json:"blocklists"`
	// NullIP answers 0.0.0.0 / :: for blocked names instead of NXDOMAIN.
	NullIP bool `json:"null_ip"`
	// NP mounts the OpenNP mini-hub (community network, lobbies, signaling)
	// on the admin server at /np/. Needs AdminPort > 0.
	NP bool `json:"np"`
	// NPAllowGuest lets guests create a lobby without an account.
	NPAllowGuest bool `json:"np_guest"`
	// NPStateDir keeps the federation journal (federation.jsonl) in this
	// folder. Empty means memory-only (no journal).
	NPStateDir string `json:"np_state_dir"`
	// ProxyPort is the Hive Proxy port (HTTP/CONNECT/TLS-SNI, default 8088,
	// 0 disables). PS5: Network > Advanced > Proxy Server = <hive IP>:8088.
	ProxyPort int `json:"proxy_port"`
	// ProxyMode is "closed" (closed hive: block everything, allow hive/OpenNP
	// + allowlist) or "open" (allow everything except the blocklists).
	ProxyMode string `json:"proxy_mode"`
	// ProxyAllow seeds the allowlist of the closed hive.
	ProxyAllow []string `json:"proxy_allow"`
	// JBDir serves an external jailbreak page folder instead of the embedded
	// HenKatio site (for example a 13.60 host page). With per-firmware
	// subfolders (<dir>/<version>/index.html) the right folder is chosen from
	// the PS5 User-Agent.
	JBDir string `json:"jb_dir"`
	// JBUrl reverse-proxies an external jailbreak host URL through the hive
	// (alternative to JBDir; mutually exclusive).
	JBUrl string `json:"jb_url"`
}

// DefaultConfig returns the recommended defaults for a first run.
func DefaultConfig() Config {
	return Config{
		Mode:         "offline",
		IP:           "auto",
		DNSPort:      53,
		HTTPSPort:    443,
		HTTPPort:     80,
		AdminPort:    8080,
		Upstream:     []string{"9.9.9.9:53", "1.1.1.1:53", "8.8.8.8:53"},
		Blocklists:   []string{"updates"},
		NP:           true,
		NPAllowGuest: true,
		ProxyPort:    8088,
		ProxyMode:    "closed",
	}
}

// Usage is the one-line flag summary printed on errors.
const Usage = "ph5ve [-mode offline|firewall] [-ip auto|<IPv4>] [-dns-port 53] [-https-port 443] [-http-port 80] [-admin-port 8080] [-upstream 9.9.9.9:53,1.1.1.1:53] [-block updates,all,lg-tv] [-null-ip] [-np=true|false] [-np-guest=true|false] [-np-state dir] [-proxy-port 8088] [-proxy-mode closed|open] [-proxy-allow host1,host2] [-jb-dir dir] [-jb-url url] [-config file.json] [-version]"

func loadConfigFile(path string, cfg *Config) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("não foi possível ler o ficheiro de configuração %q: %w", path, err)
	}
	if err := json.Unmarshal(b, cfg); err != nil {
		return fmt.Errorf("ficheiro de configuração inválido %q: %w", path, err)
	}
	return nil
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		p = strings.ToLower(strings.TrimSpace(p))
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// ParseArgs parses command-line flags, optionally pre-loading a JSON config
// file given with -config. Flags override values from the file.
func ParseArgs(args []string) (Config, bool, error) {
	cfg := DefaultConfig()

	// First pass: find -config so that the file is the base for the flags.
	for i := 0; i < len(args); i++ {
		a := args[i]
		var path string
		switch {
		case a == "-config" || a == "--config":
			if i+1 < len(args) {
				path = args[i+1]
				i++
			}
		case strings.HasPrefix(a, "-config="):
			path = strings.TrimPrefix(a, "-config=")
		case strings.HasPrefix(a, "--config="):
			path = strings.TrimPrefix(a, "--config=")
		}
		if path != "" {
			if err := loadConfigFile(path, &cfg); err != nil {
				return cfg, false, err
			}
		}
	}

	fs := flag.NewFlagSet("ph5ve", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	_ = fs.String("config", "", "ficheiro de configuração JSON (opcional)")
	mode := fs.String("mode", cfg.Mode, "modo: offline | firewall")
	ip := fs.String("ip", cfg.IP, "IP desta máquina na rede da PS5 (ou 'auto')")
	dnsPort := fs.Int("dns-port", cfg.DNSPort, "porta DNS (0 desliga)")
	httpsPort := fs.Int("https-port", cfg.HTTPSPort, "porta HTTPS do jailbreak (0 desliga)")
	httpPort := fs.Int("http-port", cfg.HTTPPort, "porta HTTP que reencaminha para HTTPS (0 desliga)")
	adminPort := fs.Int("admin-port", cfg.AdminPort, "porta do painel local (0 desliga)")
	upstream := fs.String("upstream", strings.Join(cfg.Upstream, ","), "servidores DNS upstream separados por vírgula (modo firewall)")
	block := fs.String("block", strings.Join(cfg.Blocklists, ","), "listas a bloquear: updates, all, lg-tv, none")
	nullIP := fs.Bool("null-ip", cfg.NullIP, "responder 0.0.0.0 em vez de NXDOMAIN aos domínios bloqueados")
	npOn := fs.Bool("np", cfg.NP, "ligar o mini-hub OpenNP em /np/ no painel (0/admin-port desliga)")
	npGuest := fs.Bool("np-guest", cfg.NPAllowGuest, "permitir salas de convidado no OpenNP")
	npState := fs.String("np-state", cfg.NPStateDir, "pasta para o diário de federação do OpenNP (vazio = só memória)")
	proxyPort := fs.Int("proxy-port", cfg.ProxyPort, "porta do Hive Proxy (0 desliga)")
	proxyMode := fs.String("proxy-mode", cfg.ProxyMode, "política do Hive Proxy: closed (colmeia fechada) | open")
	proxyAllow := fs.String("proxy-allow", strings.Join(cfg.ProxyAllow, ","), "destinos permitidos na colmeia fechada, separados por vírgula")
	jbDir := fs.String("jb-dir", cfg.JBDir, "pasta com uma página de jailbreak externa; aceita subpastas por versão (<pasta>/14.22/index.html)")
	jbURL := fs.String("jb-url", cfg.JBUrl, "URL de um host de jailbreak externo (reverse proxy; ex.: host 13.60)")
	showVersion := fs.Bool("version", false, "mostrar a versão e sair")

	if err := fs.Parse(args); err != nil {
		return cfg, false, err
	}
	if *showVersion {
		return cfg, true, nil
	}

	cfg.Mode = strings.ToLower(strings.TrimSpace(*mode))
	cfg.IP = strings.TrimSpace(*ip)
	cfg.DNSPort = *dnsPort
	cfg.HTTPSPort = *httpsPort
	cfg.HTTPPort = *httpPort
	cfg.AdminPort = *adminPort
	cfg.Upstream = splitList(*upstream)
	cfg.Blocklists = splitList(*block)
	cfg.NullIP = *nullIP
	cfg.NP = *npOn
	cfg.NPAllowGuest = *npGuest
	cfg.NPStateDir = strings.TrimSpace(*npState)
	cfg.ProxyPort = *proxyPort
	cfg.ProxyMode = strings.ToLower(strings.TrimSpace(*proxyMode))
	cfg.ProxyAllow = splitList(*proxyAllow)
	cfg.JBDir = strings.TrimSpace(*jbDir)
	cfg.JBUrl = strings.TrimSpace(*jbURL)

	return cfg, false, Validate(cfg)
}

// Validate checks the configuration and returns a human-friendly error.
func Validate(c Config) error {
	switch c.Mode {
	case "offline", "firewall":
	default:
		return fmt.Errorf("modo inválido: %q (usa offline ou firewall)", c.Mode)
	}
	if c.IP != "" && c.IP != "auto" {
		ip := net.ParseIP(c.IP)
		if ip == nil || ip.To4() == nil {
			return fmt.Errorf("IP inválido: %q (tem de ser um IPv4 desta máquina, por exemplo 192.168.1.50)", c.IP)
		}
	}
	if c.JBDir != "" && c.JBUrl != "" {
		return errors.New("usa -jb-dir ou -jb-url, não os dois ao mesmo tempo")
	}
	if c.ProxyMode != "" && c.ProxyMode != "closed" && c.ProxyMode != "open" {
		return fmt.Errorf("política do proxy inválida: %q (usa closed ou open)", c.ProxyMode)
	}
	ports := []struct {
		name string
		val  int
	}{
		{"dns", c.DNSPort}, {"https", c.HTTPSPort}, {"http", c.HTTPPort}, {"admin", c.AdminPort}, {"proxy", c.ProxyPort},
	}
	seen := map[int]string{}
	for _, p := range ports {
		if p.val < 0 || p.val > 65535 {
			return fmt.Errorf("porta %s inválida: %d", p.name, p.val)
		}
		if p.val == 0 {
			continue
		}
		if other, dup := seen[p.val]; dup {
			return fmt.Errorf("as portas %s e %s estão ambas em %d; escolhe portas diferentes", other, p.name, p.val)
		}
		seen[p.val] = p.name
	}
	if c.DNSPort == 0 && c.HTTPSPort == 0 {
		return errors.New("nada para fazer: o DNS e o HTTPS estão ambos desligados")
	}
	for _, b := range c.Blocklists {
		switch b {
		case "updates", "all", "lg-tv", "none":
		default:
			return fmt.Errorf("lista desconhecida: %q (usa updates, all, lg-tv ou none)", b)
		}
	}
	return nil
}
