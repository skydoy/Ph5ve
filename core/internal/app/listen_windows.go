//go:build windows

package app

import (
	"syscall"

	"golang.org/x/sys/windows"
)

// SO_EXCLUSIVEADDRUSE is not exported by x/sys/windows; its value is ~SO_REUSEADDR.
const soExclusiveAddrUse = ^0x0004

// exclusiveListen sets SO_EXCLUSIVEADDRUSE so bind fails when the port is
// already in use by any process (even one using SO_REUSEADDR).
func exclusiveListen(network, address string, c syscall.RawConn) error {
	var serr error
	if err := c.Control(func(fd uintptr) {
		serr = windows.SetsockoptInt(windows.Handle(fd), windows.SOL_SOCKET, soExclusiveAddrUse, 1)
	}); err != nil {
		return err
	}
	return serr
}
