package main

import (
	"fmt"
	"os"

	"github.com/mcbabel/SpotiRip-Lossless/internal/tui"
)

// Only whole invocations enter the UI. In particular, jobs started by the
// UI always carry arguments and go through the normal CLI parser.
func interactive(args []string) bool {
	return len(args) == 0 || len(args) == 1 && (args[0] == "--tui" || args[0] == "--demo")
}

func runInteractive(args []string) error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate SpotiRip: %w", err)
	}
	if len(args) == 0 {
		if launched, err := openDesktopTerminal(exe); launched || err != nil {
			return err
		}
	} else if args[0] == "--demo" {
		exe = ""
	}
	return tui.Run(exe, currentVersion)
}
