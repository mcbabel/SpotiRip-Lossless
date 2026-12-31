package tui

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

func screen(t *testing.T) tcell.SimulationScreen {
	t.Helper()
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Fini)
	return s
}

func snapshot(t *testing.T, s tcell.SimulationScreen, a *app, name string) string {
	t.Helper()
	a.draw(s)
	w, h := s.Size()
	var rows []string
	var data [][]any
	for y := 0; y < h; y++ {
		var line strings.Builder
		for x := 0; x < w; x++ {
			r, _, st, _ := s.GetContent(x, y)
			line.WriteRune(r)
			if name != "" {
				fg, bg, attr := st.Decompose()
				data = append(data, []any{string(r), fg.Hex(), bg.Hex(), attr&tcell.AttrBold != 0})
			}
		}
		rows = append(rows, strings.TrimRight(line.String(), " "))
	}
	if dir := os.Getenv("TUI_CAPTURE"); dir != "" && name != "" {
		b, err := json.Marshal([]any{w, h, data})
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, name+".json"), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return strings.Join(rows, "\n")
}

func press(a *app, k tcell.Key) { a.key(tcell.NewEventKey(k, 0, tcell.ModNone)) }

func typeText(a *app, s string) {
	for _, r := range s {
		a.key(tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone))
	}
}

func expect(t *testing.T, s string, values ...string) {
	t.Helper()
	for _, v := range values {
		if !strings.Contains(s, v) {
			t.Fatalf("missing %q\n%s", v, s)
		}
	}
}

func TestScreens(t *testing.T) {
	s := screen(t)
	for _, size := range [][2]int{{56, 18}, {80, 24}, {99, 25}, {100, 24}, {112, 31}, {148, 42}} {
		a := newApp("")
		w, h := size[0], size[1]
		s.SetSize(w, h)
		name := ""
		if w == 112 {
			name = "SpotiRip-TUI"
		} else if w == 80 {
			name = "compact"
		}
		expect(t, snapshot(t, s, a, name), "Paste a Spotify link", "OFFLINE DEMO", "Continue", "Try a sample")
		press(a, tcell.KeyF2)
		if w == 112 {
			name = "SpotiRip-Options"
		} else {
			name = ""
		}
		expect(t, snapshot(t, s, a, name), "Audio + video", "Review job", "More options")
		for i, tab := range tabs {
			typeText(a, fmt.Sprint(i+1))
			expect(t, snapshot(t, s, a, ""), tab)
			if i == system || i == files {
				press(a, tcell.KeyEnd)
				expect(t, snapshot(t, s, a, ""), a.selected().label)
			}
		}
		typeText(a, "?")
		expect(t, snapshot(t, s, a, ""), "Quick help")
		press(a, tcell.KeyEsc)
		press(a, tcell.KeyF5)
		expect(t, snapshot(t, s, a, ""), "Review  /  Start job")
		press(a, tcell.KeyEnd)
		press(a, tcell.KeyEnter)
		if !a.job.running || a.tab != activity {
			t.Fatal("did not start")
		}
		for i := 0; i < 48; i++ {
			a.advance()
		}
		name = ""
		if w == 112 {
			name = "SpotiRip-Activity"
		}
		expect(t, snapshot(t, s, a, name), "AUDIO", "VIDEO", "1 saved", "%")
		for a.job.running {
			a.advance()
		}
		expect(t, snapshot(t, s, a, ""), "Preview finished")
	}
}

func TestEditor(t *testing.T) {
	a := newApp("fixture")
	s := screen(t)
	s.SetSize(80, 24)
	press(a, tcell.KeyF5)
	expect(t, snapshot(t, s, a, ""), "Paste a Spotify link")
	a.bracket(true)
	typeText(a, "q4")
	press(a, tcell.KeyEnter)
	a.bracket(false)
	press(a, tcell.KeyEnter)
	if a.quit || a.dialog != "" || a.notice == "" {
		t.Fatal("paste fired shortcut or accepted malformed input")
	}
	a.bracket(true)
	typeText(a, "spotify:track:"+exampleID)
	a.bracket(false)
	press(a, tcell.KeyEnter)
	if a.opt.source != "spotify:track:"+exampleID || a.dialog != "" {
		t.Fatal("paste not saved")
	}
	press(a, tcell.KeyTab)
	press(a, tcell.KeyEnter)
	press(a, tcell.KeyCtrlU)
	typeText(a, "Müsic 東京")
	press(a, tcell.KeyLeft)
	press(a, tcell.KeyDelete)
	typeText(a, "京")
	expect(t, snapshot(t, s, a, ""), "Müsic")
	press(a, tcell.KeyEnter)
	if a.opt.output != "Müsic 東京" {
		t.Fatal(a.opt.output)
	}
	typeText(a, "1")
	a.more = true
	a.focus("choose")
	typeText(a, " ")
	if !a.opt.manual() || a.selected().id != "choose" {
		t.Fatal("lost selection")
	}
	typeText(a, "2")
	a.focus("workers")
	press(a, tcell.KeyRight)
	if a.opt.workers != 2 || a.opt.parallel() != 1 {
		t.Fatal("worker limit")
	}
}

func TestStopAndManual(t *testing.T) {
	a := newApp("")
	a.sample()
	a.opt.choose = true
	a.review(transfer)
	press(a, tcell.KeyEnter)
	for i := 0; i < 6; i++ {
		a.advance()
	}
	if !a.job.picking {
		t.Fatal("missing choice")
	}
	press(a, tcell.KeyDown)
	press(a, tcell.KeyEnter)
	if a.job.picking || a.job.pick != 1 {
		t.Fatal("wrong choice")
	}
	typeText(a, "q")
	press(a, tcell.KeyEsc)
	if a.quit || !a.job.running {
		t.Fatal("cancel stop")
	}
	press(a, tcell.KeyEsc)
	press(a, tcell.KeyEnter)
	if a.job.state != "Stopped" {
		t.Fatal(a.job.state)
	}
}

func TestReviewAndSessionSwitch(t *testing.T) {
	a := newApp("fixture")
	a.opt.source = "spotify:album:" + exampleID
	a.setup = true
	a.opt.duplicate = 1
	a.opt.debug = "log.txt"
	a.opt.output = strings.Repeat("long folder/", 20)
	s := screen(t)
	s.SetSize(56, 18)
	press(a, tcell.KeyF5)
	expect(t, snapshot(t, s, a, ""), "overwritten", "Read more")
	press(a, tcell.KeyEnter)
	if a.job.running || a.dialog != "review" {
		t.Fatal("skipped review")
	}
	press(a, tcell.KeyEnd)
	expect(t, snapshot(t, s, a, ""), "Overwrite debug log", "fixture")
	press(a, tcell.KeyEsc)
	a.tab = system
	a.focus(string(update))
	press(a, tcell.KeyEnter)
	expect(t, snapshot(t, s, a, ""), "Replaces SpotiRip")
	press(a, tcell.KeyEsc)
	if a.job.running || a.dialog != "" {
		t.Fatal("update launched")
	}
}

func TestLiveMeter(t *testing.T) {
	a := newApp("fixture")
	a.tab = activity
	a.job = job{running: true, task: transfer, opt: defaults(), state: "Running"}
	a.receive(event{Event: command.Event{Kind: command.Progress, Stream: "video/mp4", Percent: 63}})
	s := screen(t)
	expect(t, snapshot(t, s, a, ""), "video/mp4", "63%", "▰")
	a.receive(event{Event: command.Event{Kind: command.VideoSaved, Path: "sample.mp4"}})
	if a.job.stream != "" {
		t.Fatal("stale progress")
	}
}
