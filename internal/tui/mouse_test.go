package tui

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

func hitByID(t *testing.T, s tcell.Screen, a *app, id string) target {
	t.Helper()
	a.draw(s)
	w, h := s.Size()
	for _, v := range a.pointer.targets {
		if v.x < 0 || v.y < 0 || v.x+v.w > w || v.y+v.h > h {
			t.Fatalf("offscreen %s in %dx%d", v.id, w, h)
		}
		if v.id == id {
			return v
		}
	}
	t.Fatalf("no %q target on tab %d / %s", id, a.tab, a.dialog)
	return target{}
}

func mouseAt(a *app, x, y int, b tcell.ButtonMask) {
	a.mouse(tcell.NewEventMouse(x, y, b, tcell.ModNone))
}

func click(t *testing.T, s tcell.Screen, a *app, id string) {
	t.Helper()
	v := hitByID(t, s, a, id)
	x, y := v.x+v.w/2, v.y+v.h/2
	mouseAt(a, x, y, 0)
	mouseAt(a, x, y, tcell.Button1)
	a.draw(s)
	mouseAt(a, x, y, 0)
}

func TestMouseJourney(t *testing.T) {
	for _, size := range [][2]int{{56, 18}, {80, 24}, {112, 31}} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			s := screen(t)
			s.SetSize(size[0], size[1])
			a := newApp("")
			tap := func(id string) { t.Helper(); click(t, s, a, id) }
			reads := 0
			a.readClipboard = func() (string, error) {
				reads++
				return "https://open.spotify.com/track/" + exampleID + "?si=demo", nil
			}
			tap("link")
			tap("continue")
			if a.notice == "" || reads != 0 || a.setup {
				t.Fatal("empty link or implicit paste")
			}
			tap("paste")
			tap("continue")
			if reads != 1 || !a.setup || sourceKind(a.opt.source) != "track" {
				t.Fatal("link")
			}
			tap("mode:2")
			if a.opt.audio() || !a.opt.video() {
				t.Fatal("video only")
			}
			tap("mode:1")
			tap("row:quality")
			tap("choice:2")
			if a.opt.quality != 2 || a.dialog != "" {
				t.Fatal("choice")
			}
			tap("row:height")
			tap("preset:720")
			tap("apply")
			if a.opt.height != "720" {
				t.Fatal("height")
			}
			tap("row:more")
			for i := 0; i < 9; i++ {
				mouseAt(a, 2, 7, tcell.WheelDown)
				a.draw(s)
			}
			tap("row:verify")
			if !a.opt.verify {
				t.Fatal("toggle")
			}
			tap("tab:Files")
			tap("row:duplicate")
			tap("choice:2")
			tap("row:workers")
			tap("choice:0")
			if a.opt.duplicate != 2 || a.opt.workers != 1 {
				t.Fatal("files")
			}
			tap("tab:System")
			if size[1] == 18 {
				for i := 0; i < len(a.rows()) && a.selected().action != version; i++ {
					tap("down")
				}
			}
			tap("row:Check version")
			tap("cancel")
			tap("help")
			tap("return")
			tap("tab:New job")
			tap("review")
			a.draw(s)
			for i := 0; a.scroll < a.scrollMax && i < 20; i++ {
				tap("down")
			}
			tap("confirm:Run preview")
			if !a.job.running || a.tab != activity {
				t.Fatal("not started")
			}
			tap("stop")
			tap("keep")
			tap("stop")
			a.pointer.lastClick = a.pointer.lastClick.Add(-time.Second)
			tap("stopConfirm")
			if a.job.state != "Stopped" {
				t.Fatal("not stopped")
			}
			tap("new")
			if !a.home() || len(a.link.value) > 0 {
				t.Fatal("old link")
			}
			tap("sample")
			tap("editLink")
			tap("quit")
			if !a.quit {
				t.Fatal("quit")
			}
		})
	}
}

func TestMouseRelease(t *testing.T) {
	s := screen(t)
	a := newApp("")
	v := hitByID(t, s, a, "sample")
	mouseAt(a, v.x, v.y, tcell.Button1)
	mouseAt(a, v.x, v.y, tcell.Button1)
	mouseAt(a, 0, 0, tcell.ButtonNone)
	if a.setup {
		t.Fatal("drag activated a button")
	}
	click(t, s, a, "sample")
	v = hitByID(t, s, a, "row:more")
	for i := 0; i < 3; i++ {
		mouseAt(a, v.x+i, v.y, tcell.Button1)
	}
	mouseAt(a, v.x+2, v.y, tcell.ButtonNone)
	if !a.more {
		t.Fatal("not exactly one click")
	}
	click(t, s, a, "row:choose")
	click(t, s, a, "review")
	click(t, s, a, "confirm:Run preview")
	for i := 0; i < 5; i++ {
		a.advance()
	}
	click(t, s, a, "help")
	click(t, s, a, "back")
	click(t, s, a, "format:1")
	click(t, s, a, "choose")
	if a.job.picking || a.job.pick != 1 {
		t.Fatal("format")
	}
}

func TestPasteAndCursor(t *testing.T) {
	s := screen(t)
	a := newApp("")
	a.readClipboard = func() (string, error) { return "", errors.New("mock") }
	click(t, s, a, "paste")
	if !strings.Contains(a.notice, "Paste") && !strings.Contains(a.notice, "paste") {
		t.Fatal("missing fallback")
	}
	a.bracket(true)
	typeText(a, "hello")
	press(a, tcell.KeyEnter)
	typeText(a, "q")
	a.bracket(false)
	if a.quit || len(a.link.value) != 0 || a.notice == "" {
		t.Fatal("multi-line accepted")
	}
	typeText(a, "abcd")
	v := hitByID(t, s, a, "link")
	mouseAt(a, v.x+4, v.y+1, tcell.Button1)
	mouseAt(a, v.x+4, v.y+1, tcell.ButtonNone)
	typeText(a, "X")
	if string(a.link.value) != "abXcd" {
		t.Fatal("click did not position cursor")
	}
	click(t, s, a, "clear")
	if len(a.link.value) != 0 {
		t.Fatal("clear")
	}
}

func TestReviewDoubleClick(t *testing.T) {
	a := newApp("")
	a.sample()
	s := screen(t)
	s.SetSize(80, 24)
	v := hitByID(t, s, a, "review")
	x, y := v.x+v.w-5, v.y
	for i := 0; i < 2; i++ {
		mouseAt(a, x, y, tcell.Button1)
		mouseAt(a, x, y, tcell.ButtonNone)
		a.draw(s)
	}
	if a.dialog != "review" || a.job.running {
		t.Fatal("double click bypassed review")
	}
	a.pointer.lastClick = a.pointer.lastClick.Add(-time.Second)
	click(t, s, a, "confirm:Run preview")
	if !a.job.running {
		t.Fatal("explicit confirmation failed")
	}
}
