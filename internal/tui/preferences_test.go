package tui

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

func TestNamingByMouse(t *testing.T) {
	for _, size := range [][2]int{{56, 18}, {80, 24}, {112, 31}} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			s := screen(t)
			s.SetSize(size[0], size[1])
			a := newApp("")
			tap := func(id string) { click(t, s, a, id) }
			tap("tab:Files")
			tap("row:naming")
			expect(t, snapshot(t, s, a, ""), "Title only", "Low Tide.flac", "Custom")
			tap("choice:1")
			tap("row:folders")
			tap("choice:3")
			if a.opt.pattern != "{title}.{ext}" {
				t.Fatal(a.opt.pattern)
			}
			expect(t, snapshot(t, s, a, ""), "Title only", "No subfolders", "Low Tide.flac")
			tap("row:naming")
			tap("choice:4")
			tap("clear")
			typeText(a, "{bad}")
			tap("apply")
			if a.dialog != "edit" || a.notice == "" {
				t.Fatal("bad template accepted")
			}
			tap("clear")
			typeText(a, "{artist}_{title}")
			expect(t, snapshot(t, s, a, ""), "Lea North_Low Tide.flac")
			tap("apply")
			if a.opt.pattern != "{artist}_{title}" {
				t.Fatal(a.opt.pattern)
			}
			tap("row:folders")
			tap("choice:4")
			typeText(a, "{album}")
			tap("apply")
			if a.opt.pattern != "{album}/{artist}_{title}" {
				t.Fatal(a.opt.pattern)
			}
		})
	}
}

func TestProfileMouseAndRestart(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	t.Setenv("HOME", dir)
	s := screen(t)
	s.SetSize(80, 24)
	a := newApp("fixture")
	a.tab = system
	a.opt.output = "Phone Music"
	a.opt.pattern = "{title}.{ext}"
	a.opt.quality = 2
	a.opt.source = "spotify:track:" + exampleID
	a.opt.debug = "private.log"
	a.reduced = true
	tap := func(id string) { click(t, s, a, id) }
	tap("row:compact")
	tap("row:profiles")
	tap("choice:0")
	typeText(a, "Phone")
	tap("apply")
	tap("confirm:prefs")
	tap("row:profiles")
	tap("choice:1")
	tap("confirm:prefs")
	after := newApp("fixture")
	after.loadStartup()
	if a.profile() != after.profile() || after.opt.source != "" || after.opt.debug != "" {
		t.Fatalf("profile mismatch %+v", after.profile())
	}
	tap("row:profiles")
	tap("choice:2")
	tap("cancel")
	if a.opt.output != "Phone Music" {
		t.Fatal("cancel lost settings")
	}
	tap("row:profiles")
	tap("choice:2")
	tap("confirm:prefs")
	if a.opt.output != defaultFolder || a.reduced || a.compact {
		t.Fatal("reset failed")
	}
	tap("row:profiles")
	tap("choice:3")
	if a.profile() != after.profile() {
		t.Fatal("named profile lost")
	}
}

func TestDemoNeverWritesPreferences(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	t.Setenv("HOME", dir)
	a := newApp("")
	a.pendingProfile = "Phone"
	a.savePreferences()
	if err := a.loadNames(); err != nil || len(a.names) != 1 {
		t.Fatal(a.names, err)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatal("demo wrote user settings")
	}
}

func TestActivitySummaryAndDetails(t *testing.T) {
	for _, size := range [][2]int{{56, 18}, {80, 24}, {112, 31}} {
		s := screen(t)
		s.SetSize(size[0], size[1])
		a := newApp("fixture")
		a.tab = activity
		a.job = job{running: true, task: transfer, opt: defaults(), state: "Running"}
		a.receive(event{Event: command.Event{Kind: command.Batch, Counts: &command.Counts{Total: 114, Completed: 9, Existing: 12, Failed: 2}}})
		expect(t, snapshot(t, s, a, ""), "23 / 114", "20%", "Completed", "Existing", "Remaining", "91", "Failed")
		a.receive(event{Event: command.Event{Kind: command.Failure, Text: command.RateHint, Detail: "internal detail\nAuthorization: Bearer private-value"}})
		a.receive(event{done: true, err: fmt.Errorf("exit status 1")})
		text := snapshot(t, s, a, "")
		expect(t, text, "Interrupted", "Spotify temporarily", "View details", "Open folder")
		if strings.Contains(text, "internal detail") {
			t.Fatal("details leaked")
		}
		click(t, s, a, "details")
		text = snapshot(t, s, a, "")
		press(a, tcell.KeyEnd)
		text += snapshot(t, s, a, "")
		expect(t, text, "Job details", "internal detail")
		if strings.Contains(text, "private-value") {
			t.Fatal("secret shown")
		}
		click(t, s, a, "return")
		if a.dialog != "" {
			t.Fatal("still in details")
		}
	}
}

func TestRegionWarningInActivity(t *testing.T) {
	for _, size := range [][2]int{{56, 18}, {80, 24}, {112, 31}} {
		s := screen(t)
		s.SetSize(size[0], size[1])
		a := newApp("fixture")
		a.tab = activity
		a.job = job{running: true, task: transfer, opt: defaults(), state: "Running"}
		a.receive(event{Event: command.Event{Kind: command.Batch, Counts: &command.Counts{Total: 1}}})
		a.receive(event{Event: command.Event{Kind: command.Warning, Text: "Spotify offered no FLAC for this track. " + command.LosslessRegionWarning("EG")}})
		expect(t, snapshot(t, s, a, ""), "Lossless", "Egypt", "Stop job")
		a.receive(event{Event: command.Event{Kind: command.ChooseFormat, Choices: []string{"OGG 320", "OGG 160"}}})
		expect(t, snapshot(t, s, a, ""), "Egypt", "Choose an audio format", "OGG 320", "Choose")
		a.job.picking = false
		a.receive(event{Event: command.Event{Kind: command.AudioSaved, Path: "Song.ogg", Text: "Automatically switched to Ogg Vorbis 320 kb/s and saved the file."}})
		expect(t, snapshot(t, s, a, ""), "Egypt", "Automatically switched", "Ogg Vorbis", "saved")
		a.receive(event{Event: command.Event{Kind: command.AudioSaved, Path: "Other.flac"}})
		if a.job.audioNote != "" || !strings.Contains(strings.Join(a.job.log, " "), "Automatically switched") {
			t.Fatal("fallback note must stay with the correct file")
		}
		a.receive(event{Event: command.Event{Kind: command.Failure, Text: "Spotify did not offer the requested quality."}})
		a.receive(event{done: true, err: fmt.Errorf("exit status 1")})
		expect(t, snapshot(t, s, a, ""), "Egypt", "requested quality", "View details")
	}
}

func TestEpisodeAndQualityHints(t *testing.T) {
	a := newApp("fixture")
	a.opt.source = "spotify:episode:" + exampleID
	a.setup = true
	a.opt.quality = 1
	if strings.Contains(a.opt.samplePath(), ".flac") {
		t.Fatal("unavailable format shown in preview")
	}
	a.review(transfer)
	if a.dialog != "" || a.selected().id != "quality" || !strings.Contains(a.notice, "podcast") {
		t.Fatal(a.notice)
	}
	s := screen(t)
	s.SetSize(80, 24)
	press(a, tcell.KeyEnter)
	expect(t, snapshot(t, s, a, ""), "FLAC first", "Falls back")
	press(a, tcell.KeyDown)
	expect(t, snapshot(t, s, a, ""), "320 kb/s")
}
