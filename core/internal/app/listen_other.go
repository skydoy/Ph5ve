//go:build !windows

package app

import "syscall"

// exclusiveListen is a no-op off Windows: there net.Listen already fails when
// the port is held (no SO_REUSEPORT by default), so the fallback fires.
func exclusiveListen(network, address string, c syscall.RawConn) error { return nil }
