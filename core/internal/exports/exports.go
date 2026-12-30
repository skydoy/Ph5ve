// Package exports renders ready-to-paste firewall/blocklist files for routers
// (dnsmasq, AdGuard Home, Pi-hole, hosts) from the same lists embedded in the
// core binary.
package exports

import (
	"fmt"
	"strings"

	"ph5ve/internal/data"
)

// Options is everything the exporters need to render the files.
type Options struct {
	HostIP       string
	Hijack       []string
	BlockUpdates []string
	BlockAll     []string
	BlockLGTV    []string
}

// Default builds Options from the embedded lists.
func Default(hostIP string) Options {
	return Options{
		HostIP:       hostIP,
		Hijack:       data.Lines(data.Hijack),
		BlockUpdates: data.Lines(data.BlocklistUpdates),
		BlockAll:     data.Lines(data.BlocklistAll),
		BlockLGTV:    data.Lines(data.BlocklistLGTV),
	}
}

func writeList(b *strings.Builder, prefix func(domain string) string, domains []string) {
	for _, d := range domains {
		b.WriteString(prefix(d))
		b.WriteByte('\n')
	}
}

// DNSMasq renders a dnsmasq configuration. Blocked names return NXDOMAIN with
// "address=/domain/#"; the hijacked name points at HostIP.
func DNSMasq(o Options) string {
	var b strings.Builder
	b.WriteString("# Ph5ve - dnsmasq configuration\n")
	b.WriteString("# Paste at the end of /etc/dnsmasq.conf (or into /etc/dnsmasq.d/ph5ve.conf) and restart dnsmasq.\n")
	b.WriteString("#\n# PS5 User's Guide → this machine (automatic jailbreak):\n")
	writeList(&b, func(d string) string { return fmt.Sprintf("address=/%s/%s", d, o.HostIP) }, o.Hijack)

	b.WriteString("\n# Update download servers (PS5/PS4) - NXDOMAIN:\n")
	writeList(&b, func(d string) string { return fmt.Sprintf("address=/%s/#", d) }, o.BlockUpdates)

	b.WriteString("\n# (optional) All PlayStation/PSN/Sony services (cuts PSN, the store and game downloads):\n")
	writeList(&b, func(d string) string { return fmt.Sprintf("# address=/%s/#", d) }, o.BlockAll)

	b.WriteString("\n# (optional) LG webOS TV - updates, telemetry and ads:\n")
	writeList(&b, func(d string) string { return fmt.Sprintf("# address=/%s/#", d) }, o.BlockLGTV)
	return b.String()
}

// AdGuard renders AdGuard Home filtering rules. The User's Guide redirect is a
// DNS rewrite and has to be created in the AdGuard Home UI (note included).
func AdGuard(o Options) string {
	var b strings.Builder
	b.WriteString("! Ph5ve - AdGuard Home\n")
	b.WriteString("! Filters → Custom filtering rules: paste this there (or add it as a custom DNS blocklist).\n")
	b.WriteString("!\n! User's Guide (DNS rewrite, create it in the interface):\n")
	writeList(&b, func(d string) string { return fmt.Sprintf("!   %s → %s", d, o.HostIP) }, o.Hijack)

	b.WriteString("\n! Update download servers (PS5/PS4):\n")
	writeList(&b, func(d string) string { return fmt.Sprintf("||%s^", d) }, o.BlockUpdates)

	b.WriteString("\n! (optional) All PlayStation/PSN/Sony services:\n")
	writeList(&b, func(d string) string { return fmt.Sprintf("! ||%s^", d) }, o.BlockAll)

	b.WriteString("\n! (optional) LG webOS TV - updates, telemetry and ads:\n")
	writeList(&b, func(d string) string { return fmt.Sprintf("! ||%s^", d) }, o.BlockLGTV)
	return b.String()
}

// Hosts renders a hosts-format list: the hijack line plus 0.0.0.0 blocks.
// Works for hosts files, Pi-hole "Local DNS" style adlists and many routers.
func Hosts(o Options) string {
	var b strings.Builder
	b.WriteString("# Ph5ve - hosts file / blocklist\n")
	b.WriteString("# PS5 User's Guide → this machine:\n")
	writeList(&b, func(d string) string { return fmt.Sprintf("%s %s", o.HostIP, d) }, o.Hijack)

	b.WriteString("\n# Update download servers (PS5/PS4):\n")
	writeList(&b, func(d string) string { return "0.0.0.0 " + d }, o.BlockUpdates)

	b.WriteString("\n# (optional) All PlayStation/PSN/Sony services:\n")
	writeList(&b, func(d string) string { return "# 0.0.0.0 " + d }, o.BlockAll)

	b.WriteString("\n# (optional) LG webOS TV - updates, telemetry and ads:\n")
	writeList(&b, func(d string) string { return "# 0.0.0.0 " + d }, o.BlockLGTV)
	return b.String()
}

// LGTVHosts renders a hosts file that only protects an LG webOS TV (blocks its
// update servers, telemetry and ads). Same content as the "blocklist-lg-tv"
// list, with a header.
func LGTVHosts(o Options) string {
	var b strings.Builder
	b.WriteString("# Ph5ve - LG webOS TV protection\n")
	b.WriteString("# Blocks LG firmware updates, telemetry and ads.\n")
	b.WriteString("# Do NOT block (needed for the NTP clock, login and startup):\n")
	b.WriteString("#   lgtvsdp.com, lgeapi.com, netflix.lge.com, eic.common.lgthinq.com\n\n")
	writeList(&b, func(d string) string { return "0.0.0.0 " + d }, o.BlockLGTV)
	return b.String()
}

// Files returns the named exports ready to be served by the admin panel.
func Files(o Options) map[string]string {
	return map[string]string{
		"dnsmasq.conf":     DNSMasq(o),
		"adguard-home.txt": AdGuard(o),
		"hosts.txt":        Hosts(o),
		"lg-tv-hosts.txt":  LGTVHosts(o),
	}
}
