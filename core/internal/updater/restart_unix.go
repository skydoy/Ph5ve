//go:build !windows

package updater

import (
	"os"
	"syscall"
)

// restart replaces the current process image with the new binary, reusing the
// same args and environment. Listening sockets are close-on-exec, so their
// ports are freed for the new image to bind.
func restart(exe string) error {
	return syscall.Exec(exe, os.Args, os.Environ())
}
