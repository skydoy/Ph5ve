//go:build !windows

package main

// setConsoleUTF8 is a no-op outside Windows; terminals are UTF-8 already.
func setConsoleUTF8() {}
