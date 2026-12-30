package exports

import (
	"strings"
	"testing"
)

func TestDefaultOptionsLoadEmbeddedLists(t *testing.T) {
	o := Default("192.168.1.10")
	if len(o.Hijack) != 1 || o.Hijack[0] != "manuals.playstation.net" {
		t.Fatalf("hijack = %v", o.Hijack)
	}
	if len(o.BlockUpdates) < 20 {
		t.Fatalf("update blocklist too short: %d", len(o.BlockUpdates))
	}
	must := []string{"dus01.ps5.update.playstation.net", "duk01.ps4.update.playstation.net", "update.playstation.net.edgesuite.net"}
	for _, want := range must {
		found := false
		for _, got := range o.BlockUpdates {
			if got == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%q missing from the update list", want)
		}
	}
	// The update-list hosts (f.../h...) must NOT be blocked by default, otherwise
	// the PSN connection test fails with NW-102312-9.
	for _, bad := range []string{"fus01.ps5.update.playstation.net", "hus01.ps5.update.playstation.net"} {
		for _, got := range o.BlockUpdates {
			if got == bad {
				t.Errorf("%q should not be on the update list", bad)
			}
		}
	}
	if len(o.BlockAll) < 10 {
		t.Fatalf("all list too short: %d", len(o.BlockAll))
	}
	if len(o.BlockLGTV) < 50 {
		t.Fatalf("LG TV list too short: %d", len(o.BlockLGTV))
	}
	// Hosts-format LG list must have been parsed down to bare domains.
	for _, d := range o.BlockLGTV {
		if strings.ContainsAny(d, " \t#") || d == "0.0.0.0" {
			t.Fatalf("invalid LG domain: %q", d)
		}
	}
}

func TestDNSMasq(t *testing.T) {
	o := Default("10.0.0.5")
	out := DNSMasq(o)
	for _, want := range []string{
		"address=/manuals.playstation.net/10.0.0.5",
		"address=/dus01.ps5.update.playstation.net/#",
		"address=/duk01.ps4.update.playstation.net/#",
		"# address=/playstation.net/#",
		"# address=/ota.lge.com/#",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("dnsmasq without %q", want)
		}
	}
	// Active (uncommented) block lines must never include the update-list hosts.
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "address=/fus01.") || strings.HasPrefix(line, "address=/hus01.") {
			t.Errorf("unexpected active line: %q", line)
		}
	}
}

func TestAdGuard(t *testing.T) {
	out := AdGuard(Default("10.0.0.5"))
	for _, want := range []string{
		"!   manuals.playstation.net → 10.0.0.5",
		"||dus01.ps5.update.playstation.net^",
		"! ||playstation.net^",
		"! ||ota.lge.com^",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("AdGuard without %q", want)
		}
	}
}

func TestHostsAndLGTVHosts(t *testing.T) {
	o := Default("10.0.0.5")
	hosts := Hosts(o)
	for _, want := range []string{
		"10.0.0.5 manuals.playstation.net",
		"0.0.0.0 dus01.ps5.update.playstation.net",
		"# 0.0.0.0 playstation.net",
	} {
		if !strings.Contains(hosts, want) {
			t.Errorf("hosts without %q", want)
		}
	}

	lg := LGTVHosts(o)
	if !strings.Contains(lg, "0.0.0.0 ota.lge.com") || !strings.Contains(lg, "0.0.0.0 ad.lgappstv.com") {
		t.Errorf("LG TV hosts incomplete")
	}

	files := Files(o)
	if len(files) != 4 {
		t.Errorf("Files() returned %d files", len(files))
	}
}
