package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDesktopTerminalCommand(t *testing.T) {
	t.Setenv("XDG_CURRENT_DESKTOP", "")
	t.Setenv("XDG_SESSION_DESKTOP", "")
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
			if tt.name == "desktop default" {
				if err := os.WriteFile(filepath.Join(dir, tt.preferred), []byte("#!/bin/sh\nexit 0\n"), 0755); err != nil {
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

func TestDesktopPreferenceBeatsSystemAlternative(t *testing.T) {
	for _, tt := range []struct {
		desktop, query, value, terminal, flags string
	}{
		{"Xubuntu:XFCE", "", "", "exo-open", "--launch\nTerminalEmulator\n"},
		{"KDE", "kreadconfig6", "kitty", "kitty", ""},
		{"plasma", "kreadconfig5", "konsole", "konsole", "-e\n"},
		{"MATE", "gsettings", "'mate-terminal'", "mate-terminal", "-x\n"},
		{"X-Cinnamon", "gsettings", "'gnome-terminal'", "gnome-terminal", "--\n"},
		{"KDE", "kreadconfig6", "missing-terminal", "x-terminal-emulator", "-e\n"},
	} {
		t.Run(tt.desktop+"/"+tt.terminal, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("PATH", dir)
			t.Setenv("XDG_CURRENT_DESKTOP", tt.desktop)
			install := func(name, script string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+script+"\n"), 0755); err != nil {
					t.Fatal(err)
				}
			}
			if tt.query != "" {
				t.Setenv("PREFERENCE", tt.value)
				install(tt.query, `printf '%s\n' "$PREFERENCE"`)
			}
			for _, name := range []string{"x-terminal-emulator", tt.terminal} {
				install(name, `printf '%s\n' "${0##*/}" "$@" >> args`)
			}
			exe := filepath.Join(dir, "SpotiRip test $USER ; #")
			if err := launchTerminal(exe, ""); err != nil {
				t.Fatal(err)
			}
			want := tt.terminal + "\n" + tt.flags + exe + "\n--tui\n"
			got, err := os.ReadFile(filepath.Join(dir, "args"))
			if err != nil || string(got) != want {
				t.Fatalf("got %q (%v), want %q", got, err, want)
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
