//go:build !windows

package main

import "os/exec"

// hideWindow is a no-op off Windows (the daemon has no console there).
func hideWindow(cmd *exec.Cmd) {}
