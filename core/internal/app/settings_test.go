package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSettingsApplyAndPersist(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ph5ve-settings.json")
	s := &settingsState{path: path, internet: false, ip: "192.168.1.50", psnTo: "block", ips: []string{"192.168.1.50"}}

	// Invalid values are rejected and change nothing.
	if _, err := s.Apply(map[string]any{"updates": "yes"}); err == nil {
		t.Fatal("expected error for non-bool updates")
	}
	if _, err := s.Apply(map[string]any{"psn_to": "nope"}); err == nil {
		t.Fatal("expected error for bad psn_to")
	}
	if _, err := s.Apply(map[string]any{"ip": "not-an-ip"}); err == nil {
		t.Fatal("expected error for bad ip")
	}
	if _, err := s.Apply(map[string]any{"bogus": true}); err == nil {
		t.Fatal("expected error for unknown key")
	}

	view, err := s.Apply(map[string]any{"updates": true, "internet": true, "psn_to": "opennp"})
	if err != nil {
		t.Fatalf("apply: %v", err)
	}
	if view["updates"] != true || view["internet"] != true || view["psn_to"] != "opennp" {
		t.Fatalf("snapshot wrong: %+v", view)
	}
	if view["mode"] != "firewall" {
		t.Fatalf("mode should be firewall, got %v", view["mode"])
	}
	if lists, ok := view["blocklists"].([]string); !ok || len(lists) != 1 || lists[0] != "updates" {
		t.Fatalf("blocklists wrong: %v", view["blocklists"])
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("settings not saved: %v", err)
	}
	// Reload applies onto a config.
	sf, err := loadSettingsFile(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	cfg := Config{Mode: "offline"}
	applySettingsFile(&cfg, sf)
	if cfg.Mode != "firewall" {
		t.Fatalf("applySettingsFile mode: %s", cfg.Mode)
	}
	if !hasList(cfg.Blocklists, "updates") {
		t.Fatalf("applySettingsFile blocklists: %v", cfg.Blocklists)
	}
}

func TestBuildRulesPSNRouting(t *testing.T) {
	cfg := Config{Blocklists: []string{"all"}}
	r, _ := buildRules(cfg, "192.168.1.50", "opennp")
	if len(r.Redirect) == 0 || len(r.Block) != 0 {
		t.Fatalf("opennp: want all domains redirected, got block=%d redirect=%d", len(r.Block), len(r.Redirect))
	}
	// A Sony domain must now resolve to the box (hijack), not block.
	r2, _ := buildRules(cfg, "192.168.1.50", "block")
	if len(r2.Block) == 0 || len(r2.Redirect) != 0 {
		t.Fatalf("block: want all domains blocked, got block=%d redirect=%d", len(r2.Block), len(r2.Redirect))
	}
}
