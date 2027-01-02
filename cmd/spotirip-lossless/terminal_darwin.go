package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"golang.org/x/term"
)

// Finder launches a GUI application without a terminal. Ask Terminal.app to
// run SpotiRip with --tui so it does not try to open another terminal.
func openDesktopTerminal(exe string) (bool, error) {
	in := term.IsTerminal(int(os.Stdin.Fd()))
	out := term.IsTerminal(int(os.Stdout.Fd()))
	if in && out {
		return false, nil
	}
	if in || out {
		return false, errors.New("open SpotiRip in an interactive terminal, or use --help for command-line options")
	}
	return true, launchMacTerminal(exe)
}

func launchMacTerminal(exe string) error {
	const script = `on run argv
	tell application "Terminal" to activate
	tell application "Terminal" to do script (item 1 of argv)
end run`
	command := quoteShellArgument(exe) + " --tui"
	cmd := exec.Command("osascript", "-e", script, command)
	if output, err := cmd.CombinedOutput(); err != nil {
		if message := strings.TrimSpace(string(output)); message != "" {
			return fmt.Errorf("open Terminal: %w: %s", err, message)
		}
		return fmt.Errorf("open Terminal: %w", err)
	}
	return nil
}

func quoteShellArgument(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}
