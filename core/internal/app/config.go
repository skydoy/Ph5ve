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
		return fmt.Errorf("could not read the configuration file %q: %w", path, err)
	}
	if err := json.Unmarshal(b, cfg); err != nil {
		return fmt.Errorf("invalid configuration file %q: %w", path, err)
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

	_ = fs.String("config", "", "JSON configuration file (optional)")
	mode := fs.String("mode", cfg.Mode, "mode: offline | firewall")
	ip := fs.String("ip", cfg.IP, "IP of this machine on the PS5 network (or 'auto')")
	dnsPort := fs.Int("dns-port", cfg.DNSPort, "DNS port (0 = off)")
	httpsPort := fs.Int("https-port", cfg.HTTPSPort, "jailbreak HTTPS port (0 = off)")
	httpPort := fs.Int("http-port", cfg.HTTPPort, "HTTP port that redirects to HTTPS (0 = off)")
	adminPort := fs.Int("admin-port", cfg.AdminPort, "local panel port (0 = off)")
	upstream := fs.String("upstream", strings.Join(cfg.Upstream, ","), "comma-separated upstream DNS servers (firewall mode)")
	block := fs.String("block", strings.Join(cfg.Blocklists, ","), "lists to block: updates, all, lg-tv, none")
	nullIP := fs.Bool("null-ip", cfg.NullIP, "answer 0.0.0.0 instead of NXDOMAIN for blocked domains")
	npOn := fs.Bool("np", cfg.NP, "enable the OpenNP mini-hub at /np/ on the panel (also off when -admin-port is 0)")
	npGuest := fs.Bool("np-guest", cfg.NPAllowGuest, "allow guest rooms in OpenNP")
	npState := fs.String("np-state", cfg.NPStateDir, "folder for the OpenNP federation journal (empty = memory only)")
	proxyPort := fs.Int("proxy-port", cfg.ProxyPort, "Hive Proxy port (0 = off)")
	proxyMode := fs.String("proxy-mode", cfg.ProxyMode, "Hive Proxy policy: closed (closed hive) | open")
	proxyAllow := fs.String("proxy-allow", strings.Join(cfg.ProxyAllow, ","), "comma-separated destinations allowed in the closed hive")
	jbDir := fs.String("jb-dir", cfg.JBDir, "folder with an external jailbreak page; accepts one subfolder per version (<folder>/14.22/index.html)")
	jbURL := fs.String("jb-url", cfg.JBUrl, "URL of an external jailbreak host (reverse proxy; e.g. a 13.60 host)")
	showVersion := fs.Bool("version", false, "show the version and exit")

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
		return fmt.Errorf("invalid mode: %q (use offline or firewall)", c.Mode)
	}
	if c.IP != "" && c.IP != "auto" {
		ip := net.ParseIP(c.IP)
		if ip == nil || ip.To4() == nil {
			return fmt.Errorf("invalid IP: %q (must be an IPv4 of this machine, for example 192.168.1.50)", c.IP)
		}
	}
	if c.JBDir != "" && c.JBUrl != "" {
		return errors.New("use -jb-dir or -jb-url, not both at the same time")
	}
	if c.ProxyMode != "" && c.ProxyMode != "closed" && c.ProxyMode != "open" {
		return fmt.Errorf("invalid proxy policy: %q (use closed or open)", c.ProxyMode)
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
			return fmt.Errorf("invalid %s port: %d", p.name, p.val)
		}
		if p.val == 0 {
			continue
		}
		if other, dup := seen[p.val]; dup {
			return fmt.Errorf("ports %s and %s are both set to %d; choose different ports", other, p.name, p.val)
		}
		seen[p.val] = p.name
	}
	if c.DNSPort == 0 && c.HTTPSPort == 0 {
		return errors.New("nothing to do: DNS and HTTPS are both off")
	}
	for _, b := range c.Blocklists {
		switch b {
		case "updates", "all", "lg-tv", "none":
		default:
			return fmt.Errorf("unknown list: %q (use updates, all, lg-tv or none)", b)
		}
	}
	return nil
}
