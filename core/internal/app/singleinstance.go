package app

import (
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// lockFilePath is where Ph5ve records the running instance (PID + binary path).
func lockFilePath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "ph5ve")
	_ = os.MkdirAll(dir, 0o755)
	return filepath.Join(dir, "ph5ve.lock")
}

// parseLock reads a lock file's content and reports the recorded PID and
// whether it should be stopped: only when it is a different process AND the
// same binary as this one (so Ph5ve never kills another program that merely
// reused the PID). A malformed lock, our own PID, or a different binary all
// mean "leave it alone".
func parseLock(content []byte, selfPID int, selfExe string) (pid int, stop bool) {
	lines := strings.SplitN(strings.TrimSpace(string(content)), "\n", 2)
	p, err := strconv.Atoi(strings.TrimSpace(lines[0]))
	if err != nil || p <= 0 || p == selfPID {
		return 0, false
	}
	sameExe := selfExe != "" && len(lines) > 1 && strings.TrimSpace(lines[1]) == selfExe
	return p, sameExe
}

// claimSingleInstance stops a previous Ph5ve of ours that is still running, so
// its ports (DNS, HTTPS, panel, proxy) are free for this one, then records
// this process in the lock file. It only ever stops the same binary as itself,
// never another program. logf reports what it did (may be nil).
func claimSingleInstance(logf func(format string, args ...any)) {
	exe, _ := os.Executable()
	path := lockFilePath()
	if content, err := os.ReadFile(path); err == nil {
		if pid, stop := parseLock(content, os.Getpid(), exe); stop && processAlive(pid) {
			if logf != nil {
				logf("a previous Ph5ve (pid %d) is still running; stopping it so its ports are free", pid)
			}
			if p, err := os.FindProcess(pid); err == nil {
				_ = p.Kill()
				for i := 0; i < 30 && processAlive(pid); i++ {
					time.Sleep(100 * time.Millisecond)
				}
			}
		}
	}
	_ = os.WriteFile(path, []byte(fmt.Sprintf("%d\n%s\n", os.Getpid(), exe)), 0o644)
}

// statusFilePath is where Ph5ve records the running panel's URL for the tray.
func statusFilePath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "ph5ve")
	_ = os.MkdirAll(dir, 0o755)
	return filepath.Join(dir, "status.json")
}

// writeStatus records the running panel URL so the tray launcher can open it.
func writeStatus(panelURL string) {
	body := fmt.Sprintf("{\"url\":%q,\"pid\":%d}\n", panelURL, os.Getpid())
	_ = os.WriteFile(statusFilePath(), []byte(body), 0o644)
}

// clearStatus removes the status file on shutdown.
func clearStatus() { _ = os.Remove(statusFilePath()) }

// listenPanel binds the panel's TCP port, falling back to the next few ports
// when the wanted one is held by another program (for example an unrelated
// local server). It returns the listener and the port actually used.
func listenPanel(port int) (net.Listener, int, error) {
	// exclusiveListen makes the bind fail on Windows when another process
	// already holds the port (SO_EXCLUSIVEADDRUSE); without it Go happily binds
	// on top of a SO_REUSEADDR listener and the fallback below never fires.
	lc := net.ListenConfig{Control: exclusiveListen}
	var firstErr error
	for p := port; p <= port+9; p++ {
		ln, err := lc.Listen(context.Background(), "tcp", fmt.Sprintf("0.0.0.0:%d", p))
		if err == nil {
			return ln, ln.Addr().(*net.TCPAddr).Port, nil
		}
		if firstErr == nil {
			firstErr = err
		}
	}
	return nil, port, firstErr
}
