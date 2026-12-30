// Ph5ve - offline PS5 jailbreak host + firewall.
//
// One binary, same behaviour on Windows, Linux, macOS, Android (through the
// APK) and other Linux devices: it serves the HenKatio jailbreak page over
// HTTPS, answers DNS so the PS5 User's Guide opens the jailbreak by itself,
// and blocks Sony's firmware update servers.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"ph5ve/internal/app"
)

// version is replaced at build time:
//
//	-ldflags "-X main.version=0.1.0"
var version = "dev"

func main() {
	setConsoleUTF8()
	cfg, showVersion, err := app.ParseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		fmt.Fprintln(os.Stderr, "Usage:", app.Usage)
		os.Exit(2)
	}
	if showVersion {
		fmt.Println("Ph5ve", version)
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx, cfg, version); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
