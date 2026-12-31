package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"golang.org/x/term"
)

func openDesktopTerminal(exe string) (bool, error) {
	in := term.IsTerminal(int(os.Stdin.Fd()))
	out := term.IsTerminal(int(os.Stdout.Fd()))
	if in && out {
		return false, nil
	}
	if in || out || os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return false, errors.New("open SpotiRip in an interactive terminal, or use --help for command-line options")
	}
	return true, launchTerminal(exe, os.Getenv("TERMINAL"))
}

func launchTerminal(exe, preferred string) error {
	// Use the desktop's default first. Pass the binary and --tui as separate
	// arguments, even for paths with spaces. --tui cannot spawn another terminal.
	names := []string{"xdg-terminal-exec", preferred, "x-terminal-emulator", "gnome-terminal", "kgx", "konsole", "xfce4-terminal", "mate-terminal", "kitty", "alacritty", "foot", "xterm"}
	var last error
	for _, name := range names {
		if name == "" {
			continue
		}
		path, err := exec.LookPath(name)
		if err != nil || !filepath.IsAbs(path) {
			continue
		}
		args := []string{exe, "--tui"}
		switch filepath.Base(name) {
		case "xdg-terminal-exec", "kitty", "foot":
		case "gnome-terminal", "kgx":
			args = append([]string{"--"}, args...)
		case "xfce4-terminal", "mate-terminal":
			args = append([]string{"-x"}, args...)
		default:
			args = append([]string{"-e"}, args...)
		}
		cmd := exec.Command(path, args...)
		cmd.Dir = filepath.Dir(exe)
		if err = cmd.Run(); err == nil {
			return nil
		}
		last = fmt.Errorf("%s: %w", name, err)
	}
	if last != nil {
		return fmt.Errorf("could not start a terminal: %w", last)
	}
	return errors.New("no compatible terminal found. Open a terminal and run SpotiRip there")
}
