//go:build windows

package main

import "syscall"

// setConsoleUTF8 switches the Windows console to UTF-8 (code page 65001) so
// the Portuguese accents in the banner and logs are readable in cmd/PowerShell.
func setConsoleUTF8() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	_, _, _ = kernel32.NewProc("SetConsoleOutputCP").Call(65001)
	_, _, _ = kernel32.NewProc("SetConsoleCP").Call(65001)
}
