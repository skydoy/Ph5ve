package payloadmanager

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuiltinInstalledAndStamped(t *testing.T) {
	dir := t.TempDir()
	pm := New(dir)

	p := pm.Get(builtinOpenNPName)
	if p == nil {
		t.Fatal("bundled OpenNP app was not installed")
	}
	if p.Version != builtinOpenNPVersion || p.Source != builtinOpenNPSource || p.Folder != builtinOpenNPFolder {
		t.Fatalf("bundled metadata not stamped: %+v", p)
	}
	data, err := os.ReadFile(filepath.Join(dir, builtinOpenNPFile))
	if err != nil {
		t.Fatalf("bundled file not on disk: %v", err)
	}
	if len(data) != len(builtinOpenNP) || !isELF(data) {
		t.Fatalf("bundled file wrong: %d bytes, elf=%v", len(data), isELF(data))
	}

	// A second manager over the same dir must not error or duplicate.
	if New(dir).Get(builtinOpenNPName) == nil {
		t.Fatal("bundled app missing after second start")
	}
}
