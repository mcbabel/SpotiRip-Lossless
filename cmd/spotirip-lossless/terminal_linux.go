package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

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

// On desktops without xdg-terminal-exec, the user's preferred terminal
// can differ from the system-wide x-terminal-emulator alternative.
func desktopTerminal() string {
	desktop := os.Getenv("XDG_CURRENT_DESKTOP")
	if desktop == "" {
		desktop = os.Getenv("XDG_SESSION_DESKTOP")
	}
	for _, name := range strings.Split(strings.ToLower(desktop), ":") {
		switch name {
		case "xfce", "xfce4":
			return "exo-open"
		case "kde", "plasma":
			for _, tool := range []string{"kreadconfig6", "kreadconfig5"} {
				if terminal := terminalSetting(tool, "--file", "kdeglobals", "--group", "General", "--key", "TerminalApplication"); terminal != "" {
					return terminal
				}
			}
		case "x-cinnamon", "cinnamon":
			return terminalSetting("gsettings", "get", "org.cinnamon.desktop.default-applications.terminal", "exec")
		case "mate":
			return terminalSetting("gsettings", "get", "org.mate.applications-terminal", "exec")
		}
	}
	return ""
}

func terminalSetting(tool string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	value, err := exec.CommandContext(ctx, tool, args...).Output()
	if err != nil {
		return ""
	}
	// GSettings quotes strings. Treat the result as one executable name,
	// never as a shell command.
	return strings.Trim(strings.TrimSpace(string(value)), "'")
}

func launchTerminal(exe, preferred string) error {
	// Use the desktop's default first. Pass the binary and --tui as separate
	// arguments, even for paths with spaces. --tui cannot spawn another terminal.
	names := []string{"xdg-terminal-exec", preferred, desktopTerminal(), "x-terminal-emulator", "gnome-terminal", "kgx", "ptyxis", "konsole", "xfce4-terminal", "mate-terminal", "kitty", "alacritty", "foot", "xterm"}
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
		case "xdg-terminal-exec", "kitty", "foot", "footclient":
		case "exo-open":
			args = append([]string{"--launch", "TerminalEmulator"}, args...)
		case "gnome-terminal", "kgx", "ptyxis":
			args = append([]string{"--"}, args...)
		case "wezterm":
			args = append([]string{"start", "--"}, args...)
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
