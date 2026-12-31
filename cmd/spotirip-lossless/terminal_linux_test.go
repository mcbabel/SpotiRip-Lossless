package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDesktopTerminalCommand(t *testing.T) {
	for _, tt := range []struct {
		name, preferred, terminal, flag string
		fails                           bool
	}{
		{"desktop default", "kitty", "xdg-terminal-exec", "", false},
		{"user choice", "kitty", "kitty", "", false},
		{"distribution", "", "x-terminal-emulator", "-e", false},
		{"gnome", "", "gnome-terminal", "--", false},
		{"xfce", "", "xfce4-terminal", "-x", false},
		{"fallback", "", "x-terminal-emulator", "-e", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("PATH", dir)
			if tt.fails {
				if err := os.WriteFile(filepath.Join(dir, "xdg-terminal-exec"), []byte("#!/bin/sh\nexit 1\n"), 0755); err != nil {
					t.Fatal(err)
				}
			}
			script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > args\n"
			if err := os.WriteFile(filepath.Join(dir, tt.terminal), []byte(script), 0755); err != nil {
				t.Fatal(err)
			}
			exe := filepath.Join(dir, "SpotiRip test $USER ; #")
			if err := launchTerminal(exe, tt.preferred); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(filepath.Join(dir, "args"))
			if err != nil {
				t.Fatal(err)
			}
			want := exe + "\n--tui\n"
			if tt.flag != "" {
				want = tt.flag + "\n" + want
			}
			if string(got) != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func TestNoDesktopTerminal(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if err := launchTerminal("/missing/spotirip-lossless", ""); err == nil {
		t.Fatal("missing terminal accepted")
	}
}
