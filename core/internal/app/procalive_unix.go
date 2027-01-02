//go:build !windows

package app

import "syscall"

// processAlive reports whether a process with this PID exists. Signal 0 does
// not touch the process; EPERM means it exists but we may not signal it.
func processAlive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}
