// Command ph5ve-tray is the desktop launcher for Ph5ve: a system-tray icon
// (menu bar on macOS, indicator on Linux) that starts the Ph5ve daemon, opens
// the control panel in the browser, and can run at login. The daemon itself
// (ph5ve) still runs headless; this is only the friendly front door.
package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"fyne.io/systray"
)

type launcher struct {
	mu  sync.Mutex
	cmd *exec.Cmd
}

func main() {
	l := &launcher{}
	systray.Run(l.onReady, l.onExit)
}

// daemonPath is the ph5ve binary next to this launcher.
func daemonPath() string {
	exe, _ := os.Executable()
	name := "ph5ve"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(filepath.Dir(exe), name)
}

func configDir() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "ph5ve")
}

// statusURL reads the panel URL the running daemon recorded.
func statusURL() string {
	b, err := os.ReadFile(filepath.Join(configDir(), "status.json"))
	if err != nil {
		return ""
	}
	var s struct {
		URL string `json:"url"`
	}
	_ = json.Unmarshal(b, &s)
	return s.URL
}

func openURL(url string) {
	if url == "" {
		return
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

func (l *launcher) start() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.cmd != nil && l.cmd.Process != nil {
		return
	}
	cmd := exec.Command(daemonPath())
	hideWindow(cmd)
	if err := cmd.Start(); err != nil {
		return
	}
	l.cmd = cmd
	go func() { _ = cmd.Wait() }()
}

func (l *launcher) stop() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.cmd != nil && l.cmd.Process != nil {
		_ = l.cmd.Process.Kill()
		l.cmd = nil
	}
}

// firstRun reports (and records) whether this is the first launch ever, so the
// panel opens by itself only once.
func firstRun() bool {
	marker := filepath.Join(configDir(), "opened")
	if _, err := os.Stat(marker); err == nil {
		return false
	}
	_ = os.MkdirAll(configDir(), 0o755)
	_ = os.WriteFile(marker, []byte("1"), 0o644)
	return true
}

func (l *launcher) onReady() {
	systray.SetIcon(iconData)
	systray.SetTitle("Ph5ve")
	systray.SetTooltip("Ph5ve")

	mOpen := systray.AddMenuItem("Open panel", "Open the Ph5ve panel in your browser")
	systray.AddSeparator()
	mStart := systray.AddMenuItem("Start", "Start Ph5ve")
	mStop := systray.AddMenuItem("Stop", "Stop Ph5ve")
	mAuto := systray.AddMenuItemCheckbox("Run at startup", "Start Ph5ve when you log in", autostartEnabled())
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quit", "Stop Ph5ve and close")

	l.start()
	open := firstRun()
	go func() {
		for i := 0; i < 50; i++ {
			if u := statusURL(); u != "" {
				if open {
					openURL(u)
				}
				return
			}
			time.Sleep(200 * time.Millisecond)
		}
	}()

	for {
		select {
		case <-mOpen.ClickedCh:
			openURL(statusURL())
		case <-mStart.ClickedCh:
			l.start()
		case <-mStop.ClickedCh:
			l.stop()
		case <-mAuto.ClickedCh:
			if mAuto.Checked() {
				if setAutostart(false) == nil {
					mAuto.Uncheck()
				}
			} else {
				if setAutostart(true) == nil {
					mAuto.Check()
				}
			}
		case <-mQuit.ClickedCh:
			systray.Quit()
			return
		}
	}
}

func (l *launcher) onExit() { l.stop() }
