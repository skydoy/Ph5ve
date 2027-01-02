package payloadmanager

import (
	"bytes"
	_ "embed"
	"os"
	"path/filepath"
)

// builtinOpenNP is the OpenNP PS5 app, bundled with Ph5ve so it is ready to
// send out of the box. After it is installed on a console, the app updates
// itself from the OpenNP hub; the embedded copy is only the starting point and
// is bumped whenever a newer Ph5ve is built.
//
//go:embed builtin/opennp-daemon.elf
var builtinOpenNP []byte

const (
	builtinOpenNPFile    = "opennp-daemon.elf"
	builtinOpenNPName    = "opennp-daemon"
	builtinOpenNPVersion = "0.5.9"
	builtinOpenNPDate    = "2027-01-02"
	builtinOpenNPFolder  = "OpenNP"
	builtinOpenNPSource  = "OpenNP app (bundled)"
	builtinOpenNPNote    = "Updates come from the OpenNP hub."
)

// installBuiltin writes the bundled OpenNP app into filesDir when it is missing
// or differs from the embedded copy (a newer Ph5ve build). A user who removes
// it gets it back on the next start, which is intended: it must always ship.
func (pm *PayloadManager) installBuiltin() {
	if len(builtinOpenNP) == 0 {
		return
	}
	dst := filepath.Join(pm.filesDir, builtinOpenNPFile)
	if cur, err := os.ReadFile(dst); err == nil && bytes.Equal(cur, builtinOpenNP) {
		return
	}
	if err := os.WriteFile(dst, builtinOpenNP, 0o644); err != nil {
		pm.log.Add("PAYLOAD", "warn", "could not install bundled OpenNP app: %v", err)
		return
	}
	pm.log.Add("PAYLOAD", "info", "bundled OpenNP app v%s installed (%d bytes)", builtinOpenNPVersion, len(builtinOpenNP))
}

// stampBuiltinLocked fills the bundled app's version/date/folder/source/note
// when the manifest did not set them. Caller holds mu.
func (pm *PayloadManager) stampBuiltinLocked() {
	p := pm.payloads[builtinOpenNPName]
	if p == nil {
		return
	}
	if p.Version == "" {
		p.Version = builtinOpenNPVersion
	}
	if p.Date == "" {
		p.Date = builtinOpenNPDate
	}
	if p.Folder == "" {
		p.Folder = builtinOpenNPFolder
	}
	if p.Source == "" {
		p.Source = builtinOpenNPSource
	}
	if p.Note == "" {
		p.Note = builtinOpenNPNote
	}
}
