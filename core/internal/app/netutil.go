package app

import (
	"net"
	"sort"
	"strings"
)

// Candidate is one local IPv4 address that could be advertised to the PS5.
type Candidate struct {
	IP    string `json:"ip"`
	Name  string `json:"name"`
	Score int    `json:"score"`
}

// DetectIPs lists the usable non-loopback IPv4 addresses of this machine,
// best candidate first. Hotspot/AP interfaces (Android tethering, ESP32 AP)
// and gateway-style addresses such as 192.168.43.1 are preferred.
func DetectIPs() []Candidate {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var out []Candidate
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		// Skip virtual adapters (WSL, Hyper-V, VM/container bridges): their
		// addresses (e.g. 172.x from WSL) are internal and a PS5 on the LAN can
		// never reach them, so advertising one just confuses the console.
		if isVirtualAdapter(iface.Name) {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			var ip net.IP
			switch v := a.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			ip4 := ip.To4()
			if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() || ip4.IsUnspecified() {
				continue
			}
			c := Candidate{IP: ip4.String(), Name: iface.Name}
			c.Score = scoreCandidate(c)
			out = append(out, c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].IP < out[j].IP
	})
	return out
}

// isVirtualAdapter reports whether an interface name looks like a virtual
// adapter (WSL, Hyper-V, VM or container bridges) rather than a real network
// card the PS5 on the LAN can reach.
func isVirtualAdapter(name string) bool {
	n := strings.ToLower(name)
	for _, s := range []string{"veth", "wsl", "hyper-v", "default switch", "vmware", "virtualbox", "vmnet", "docker"} {
		if strings.Contains(n, s) {
			return true
		}
	}
	return false
}

func scoreCandidate(c Candidate) int {
	s := 0
	name := strings.ToLower(c.Name)
	// Typical hotspot / AP interface names on Android, Linux and Windows.
	for _, prefix := range []string{"swlan", "softap", "ap", "wlan1", "wlan2", "rndis", "tether", "local"} {
		if strings.HasPrefix(name, prefix) {
			s += 100
			break
		}
	}
	ip := net.ParseIP(c.IP).To4()
	if ip == nil {
		return s
	}
	// x.x.x.1 is usually the gateway address handed out by a hotspot.
	if ip[3] == 1 {
		s += 50
	}
	switch {
	case ip[0] == 192 && ip[1] == 168:
		s += 40
	case ip[0] == 10:
		s += 30
	case ip[0] == 172 && ip[1] >= 16 && ip[1] <= 31:
		s += 30
	default:
		s += 10
	}
	return s
}

// ResolveAdvertiseIP returns the IP to advertise to the PS5: the configured
// one when it is a valid IPv4, otherwise the best detected candidate.
func ResolveAdvertiseIP(configured string, candidates []Candidate) string {
	configured = strings.TrimSpace(configured)
	if configured != "" && configured != "auto" {
		if ip := net.ParseIP(configured); ip != nil && ip.To4() != nil {
			return ip.To4().String()
		}
	}
	if len(candidates) > 0 {
		return candidates[0].IP
	}
	return "127.0.0.1"
}
