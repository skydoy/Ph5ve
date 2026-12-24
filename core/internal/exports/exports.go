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
	b.WriteString("# Ph5ve - configuração dnsmasq\n")
	b.WriteString("# Cola no fim de /etc/dnsmasq.conf (ou em /etc/dnsmasq.d/ph5ve.conf) e reinicia o dnsmasq.\n")
	b.WriteString("#\n# Guia do Utilizador da PS5 → esta máquina (jailbreak automático):\n")
	writeList(&b, func(d string) string { return fmt.Sprintf("address=/%s/%s", d, o.HostIP) }, o.Hijack)

	b.WriteString("\n# Servidores de download de atualizações (PS5/PS4) - NXDOMAIN:\n")
	writeList(&b, func(d string) string { return fmt.Sprintf("address=/%s/#", d) }, o.BlockUpdates)

	b.WriteString("\n# (opcional) Todos os serviços PlayStation/PSN/Sony (corta PSN, loja e downloads de jogos):\n")
	writeList(&b, func(d string) string { return fmt.Sprintf("# address=/%s/#", d) }, o.BlockAll)

	b.WriteString("\n# (opcional) TV LG webOS - atualizações, telemetria e anúncios:\n")
	writeList(&b, func(d string) string { return fmt.Sprintf("# address=/%s/#", d) }, o.BlockLGTV)
	return b.String()
}

// AdGuard renders AdGuard Home filtering rules. The User's Guide redirect is a
// DNS rewrite and has to be created in the AdGuard Home UI (note included).
func AdGuard(o Options) string {
	var b strings.Builder
	b.WriteString("! Ph5ve - AdGuard Home\n")
	b.WriteString("! Filtros → DNS → Adicionar bloco de regras personalizado (ou Filtros → Listas de bloqueio → custom).\n")
	b.WriteString("!\n! Guia do Utilizador (DNS rewrite, criar na interface):\n")
	writeList(&b, func(d string) string { return fmt.Sprintf("!   %s → %s", d, o.HostIP) }, o.Hijack)

	b.WriteString("\n! Servidores de download de atualizações (PS5/PS4):\n")
	writeList(&b, func(d string) string { return fmt.Sprintf("||%s^", d) }, o.BlockUpdates)

	b.WriteString("\n! (opcional) Todos os serviços PlayStation/PSN/Sony:\n")
	writeList(&b, func(d string) string { return fmt.Sprintf("! ||%s^", d) }, o.BlockAll)

	b.WriteString("\n! (opcional) TV LG webOS - atualizações, telemetria e anúncios:\n")
	writeList(&b, func(d string) string { return fmt.Sprintf("! ||%s^", d) }, o.BlockLGTV)
	return b.String()
}

// Hosts renders a hosts-format list: the hijack line plus 0.0.0.0 blocks.
// Works for hosts files, Pi-hole "Local DNS" style adlists and many routers.
func Hosts(o Options) string {
	var b strings.Builder
	b.WriteString("# Ph5ve - ficheiro hosts / lista de bloqueio\n")
	b.WriteString("# Guia do Utilizador da PS5 → esta máquina:\n")
	writeList(&b, func(d string) string { return fmt.Sprintf("%s %s", o.HostIP, d) }, o.Hijack)

	b.WriteString("\n# Servidores de download de atualizações (PS5/PS4):\n")
	writeList(&b, func(d string) string { return "0.0.0.0 " + d }, o.BlockUpdates)

	b.WriteString("\n# (opcional) Todos os serviços PlayStation/PSN/Sony:\n")
	writeList(&b, func(d string) string { return "# 0.0.0.0 " + d }, o.BlockAll)

	b.WriteString("\n# (opcional) TV LG webOS - atualizações, telemetria e anúncios:\n")
	writeList(&b, func(d string) string { return "# 0.0.0.0 " + d }, o.BlockLGTV)
	return b.String()
}

// LGTVHosts renders a hosts file that only protects an LG webOS TV (blocks its
// update servers, telemetry and ads). Same content as the "blocklist-lg-tv"
// list, with a header.
func LGTVHosts(o Options) string {
	var b strings.Builder
	b.WriteString("# Ph5ve - proteção da TV LG webOS\n")
	b.WriteString("# Bloqueia atualizações de firmware, telemetria e publicidade da LG.\n")
	b.WriteString("# NÃO bloquear (necessários para relógio NTP, login e arranque):\n")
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
