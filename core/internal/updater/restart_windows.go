//go:build windows

package updater

import (
	"os"
	"os/exec"
)

// restart launches the new binary (Windows has no exec) with the same args and
// exits the current process so it releases its ports.
func restart(exe string) error {
	cmd := exec.Command(exe, os.Args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	os.Exit(0)
	return nil
}
