package app

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"sync"

	"ph5ve/internal/dns"
	"ph5ve/internal/np"
	"ph5ve/internal/proxy"
)

// settingsFile is the on-disk form of the panel settings. Pointers tell an
// absent key (keep the default) from a false value.
type settingsFile struct {
	Updates  *bool  `json:"updates,omitempty"`
	All      *bool  `json:"all,omitempty"`
	LGTV     *bool  `json:"lg-tv,omitempty"`
	Internet *bool  `json:"internet,omitempty"`
	Guests   *bool  `json:"guests,omitempty"`
	IP       string `json:"ip,omitempty"`
	PSNTo    string `json:"psn_to,omitempty"`
}

// settingsState backs the panel's live settings: it applies each change to the
// running servers (DNS rules/mode, proxy blocklist, OpenNP guests) and saves
// the result to disk so it survives a restart. It satisfies admin.SettingsStore.
type settingsState struct {
	mu       sync.Mutex
	path     string
	updates  bool
	all      bool
	lgtv     bool
	internet bool // true = firewall (internet on), false = offline
	guests   bool
	ip       string
	psnTo    string // "block" | "opennp"

	dnsSrv   *dns.Server
	proxySrv *proxy.Server
	npHub    *np.Hub
	ips      []string // IPs the PS5 may be pointed at (valid ip choices)
}

func loadSettingsFile(path string) (*settingsFile, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var sf settingsFile
	if err := json.Unmarshal(raw, &sf); err != nil {
		return nil, err
	}
	return &sf, nil
}

// applySettingsFile overlays a saved settings file onto the start-up config,
// so the running servers are built already reflecting the saved choices.
func applySettingsFile(cfg *Config, sf *settingsFile) {
	has := map[string]bool{}
	for _, n := range cfg.Blocklists {
		has[n] = true
	}
	if sf.Updates != nil {
		has["updates"] = *sf.Updates
	}
	if sf.All != nil {
		has["all"] = *sf.All
	}
	if sf.LGTV != nil {
		has["lg-tv"] = *sf.LGTV
	}
	if sf.Updates != nil || sf.All != nil || sf.LGTV != nil {
		var list []string
		for _, n := range []string{"updates", "all", "lg-tv"} {
			if has[n] {
				list = append(list, n)
			}
		}
		cfg.Blocklists = list
	}
	if sf.Internet != nil {
		if *sf.Internet {
			cfg.Mode = "firewall"
		} else {
			cfg.Mode = "offline"
		}
	}
	if sf.Guests != nil {
		cfg.NPAllowGuest = *sf.Guests
	}
	if sf.IP != "" {
		cfg.IP = sf.IP
	}
}

func hasList(list []string, name string) bool {
	for _, n := range list {
		if n == name {
			return true
		}
	}
	return false
}

func (s *settingsState) blocklistsLocked() []string {
	var list []string
	if s.updates {
		list = append(list, "updates")
	}
	if s.all {
		list = append(list, "all")
	}
	if s.lgtv {
		list = append(list, "lg-tv")
	}
	return list
}

func (s *settingsState) modeLocked() string {
	if s.internet {
		return "firewall"
	}
	return "offline"
}

// Snapshot returns the current settings for /api/status and /api/settings.
func (s *settingsState) Snapshot() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	lists := s.blocklistsLocked()
	if len(lists) == 0 {
		lists = []string{"none"}
	}
	return map[string]any{
		"updates":    s.updates,
		"all":        s.all,
		"lg-tv":      s.lgtv,
		"internet":   s.internet,
		"guests":     s.guests,
		"ip":         s.ip,
		"ips":        s.ips,
		"psn_to":     s.psnTo,
		"mode":       s.modeLocked(),
		"mode_label": ModeLabel(s.modeLocked()),
		"blocklists": lists,
	}
}

// Apply validates and applies a subset of the settings keys, pushes the change
// to the servers and saves it. It returns the new Snapshot.
func (s *settingsState) Apply(patch map[string]any) (map[string]any, error) {
	s.mu.Lock()
	// Validate every key first so a bad patch changes nothing.
	for k, v := range patch {
		switch k {
		case "updates", "all", "lg-tv", "internet", "guests":
			if _, ok := v.(bool); !ok {
				s.mu.Unlock()
				return nil, fmt.Errorf("%s must be true or false", k)
			}
		case "ip":
			ip, ok := v.(string)
			if !ok || net.ParseIP(ip) == nil {
				s.mu.Unlock()
				return nil, fmt.Errorf("ip must be a valid IP address")
			}
		case "psn_to":
			to, ok := v.(string)
			if !ok || (to != "block" && to != "opennp") {
				s.mu.Unlock()
				return nil, fmt.Errorf("psn_to must be \"block\" or \"opennp\"")
			}
		default:
			s.mu.Unlock()
			return nil, fmt.Errorf("unknown setting %q", k)
		}
	}
	for k, v := range patch {
		switch k {
		case "updates":
			s.updates = v.(bool)
		case "all":
			s.all = v.(bool)
		case "lg-tv":
			s.lgtv = v.(bool)
		case "internet":
			s.internet = v.(bool)
		case "guests":
			s.guests = v.(bool)
		case "ip":
			s.ip = v.(string)
		case "psn_to":
			s.psnTo = v.(string)
		}
	}
	s.pushLocked()
	s.saveLocked()
	s.mu.Unlock()
	return s.Snapshot(), nil
}

// pushLocked rebuilds the DNS rules from the current blocklists and advertise
// IP and pushes every change to the running servers. Caller holds mu.
func (s *settingsState) pushLocked() {
	advertise := s.ip
	rules, _ := buildRules(Config{Blocklists: s.blocklistsLocked()}, advertise, s.psnTo)
	if s.dnsSrv != nil {
		s.dnsSrv.SetRules(rules)
		s.dnsSrv.SetMode(dns.Mode(s.modeLocked()))
	}
	if s.proxySrv != nil {
		s.proxySrv.SetBlock(rules.Block)
	}
	if s.npHub != nil {
		s.npHub.SetAllowGuest(s.guests)
	}
}

// saveLocked writes the settings to disk (best effort). Caller holds mu.
func (s *settingsState) saveLocked() {
	if s.path == "" {
		return
	}
	u, a, l, in, g := s.updates, s.all, s.lgtv, s.internet, s.guests
	sf := settingsFile{Updates: &u, All: &a, LGTV: &l, Internet: &in, Guests: &g, IP: s.ip, PSNTo: s.psnTo}
	if raw, err := json.MarshalIndent(sf, "", "  "); err == nil {
		_ = os.WriteFile(s.path, raw, 0o644)
	}
}
