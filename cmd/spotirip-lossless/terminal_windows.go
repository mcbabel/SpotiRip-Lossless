package main

import (
	"fmt"
	"os"
	"syscall"

	"golang.org/x/term"
)

// Explorer starts this console-subsystem binary in the configured Windows
// terminal host. Reuse that console and any existing shell. Only a detached
// process needs to allocate one. tcell opens CONIN$ and CONOUT$ directly.
func openDesktopTerminal(_ string) (bool, error) {
	if term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) {
		return false, nil
	}
	k32 := syscall.NewLazyDLL("kernel32.dll")
	if window, _, _ := k32.NewProc("GetConsoleWindow").Call(); window != 0 {
		return false, fmt.Errorf("open SpotiRip in an interactive terminal, or use --help for command-line options")
	}
	if ok, _, err := k32.NewProc("AllocConsole").Call(); ok == 0 {
		return false, fmt.Errorf("open Windows console: %w", err)
	}
	return false, nil
}
