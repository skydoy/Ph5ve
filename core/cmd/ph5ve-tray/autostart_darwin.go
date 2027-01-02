//go:build darwin

package main

import (
	"os"
	"path/filepath"
)

// autostartFile is a LaunchAgent plist in ~/Library/LaunchAgents.
func autostartFile() string {
	return filepath.Join(os.Getenv("HOME"), "Library", "LaunchAgents", "com.ph5ve.tray.plist")
}

func autostartEnabled() bool {
	_, err := os.Stat(autostartFile())
	return err == nil
}

func setAutostart(on bool) error {
	path := autostartFile()
	if !on {
		err := os.Remove(path)
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>Label</key><string>com.ph5ve.tray</string>
  <key>ProgramArguments</key><array><string>` + exe + `</string></array>
  <key>RunAtLoad</key><true/>
</dict></plist>
`
	return os.WriteFile(path, []byte(plist), 0o644)
}
