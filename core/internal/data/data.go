// Package data holds the DNS lists embedded in the binary so the installer is
// a single self-contained file.
package data

import (
	"bufio"
	"embed"
	"strings"
)

//go:embed hijack.txt blocklist-updates.txt blocklist-all.txt blocklist-lg-tv.txt
var FS embed.FS

// Names of the embedded lists.
const (
	Hijack           = "hijack.txt"
	BlocklistUpdates = "blocklist-updates.txt"
	BlocklistAll     = "blocklist-all.txt"
	BlocklistLGTV    = "blocklist-lg-tv.txt"
)

// Raw returns the unmodified contents of an embedded file.
func Raw(name string) string {
	b, err := FS.ReadFile(name)
	if err != nil {
		return ""
	}
	return string(b)
}

// Lines returns the domains in an embedded list. Blank lines and comments
// (# ...) are ignored; hosts-file lines such as "0.0.0.0 example.com" are
// accepted and reduced to the domain. Order is preserved and duplicates are
// removed.
func Lines(name string) []string {
	raw := Raw(name)
	seen := make(map[string]bool)
	var out []string
	sc := bufio.NewScanner(strings.NewReader(raw))
	for sc.Scan() {
		line := sc.Text()
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		domain := fields[0]
		if len(fields) >= 2 && (fields[0] == "0.0.0.0" || fields[0] == "127.0.0.1" || fields[0] == "::") {
			domain = fields[1]
		}
		domain = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(domain)), ".")
		if domain == "" || seen[domain] {
			continue
		}
		seen[domain] = true
		out = append(out, domain)
	}
	return out
}
