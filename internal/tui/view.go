package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
)

const (
	bg      = 0x10161f
	line    = 0x33404f
	muted   = 0x99aabe
	ink     = 0xe6edf5
	mint    = 0x70e2be
	lilac   = 0xc2adff
	gold    = 0xffce83
	red     = 0xff9991
	focusBG = 0x20343c
)

type canvas struct {
	a *app
	tcell.Screen
	w, h, p int
}

func style(f, b int) tcell.Style {
	return tcell.StyleDefault.Foreground(tcell.NewHexColor(int32(f))).Background(tcell.NewHexColor(int32(b)))
}

func width(s string) int { return runewidth.StringWidth(s) }

func clip(s string, n int) string {
	if n <= 0 {
		return ""
	}
	return runewidth.Truncate(s, n, "…")
}

func (c canvas) put(x, y, n int, s string, st tcell.Style) {
	if y < 0 || y >= c.h || x < 0 || x >= c.w {
		return
	}
	for _, r := range clip(clean(s), min(n, c.w-x)) {
		d := runewidth.RuneWidth(r)
		if d == 0 {
			continue
		}
		c.SetContent(x, y, r, nil, st)
		x += d
	}
}

func (c canvas) text(x, y, n int, s string, fg int) { c.put(x, y, n, s, style(fg, bg)) }

func (c canvas) bold(x, y, n int, s string, fg int) { c.put(x, y, n, s, style(fg, bg).Bold(true)) }

func (c canvas) right(end, y int, s string, fg int) { c.text(end-width(s), y, width(s), s, fg) }

func (c canvas) rule(x, y, n int) { c.text(x, y, n, strings.Repeat("─", max(0, n)), line) }

func (a *app) draw(s tcell.Screen) {
	w, h := s.Size()
	a.pointer.targets = a.pointer.targets[:0]
	c := canvas{a: a, Screen: s, w: w, h: h, p: 2}
	if w >= 96 {
		c.p = 4
	}
	s.SetStyle(style(ink, bg))
	s.HideCursor()
	s.Fill(' ', style(ink, bg))
	defer s.Show()
	if w < 56 || h < 18 {
		c.bold(1, 1, w-2, "SpotiRip    ·    Enlarge to 56 × 18", gold)
		hint := "q  Quit"
		if a.job.running {
			hint = "Ctrl C  Request stop"
		}
		if a.dialog == "stop" {
			hint = "Enter  Stop  /  Esc  Back"
		}
		c.text(1, 3, w-2, hint, ink)
		return
	}
	a.header(c)
	if a.dialog != "" {
		a.modal(c)
		return
	}
	if a.home() {
		a.landing(c)
		return
	}
	if a.tab == activity {
		a.activityView(c)
		return
	}
	a.form(c)
}

func (a *app) summary(c canvas, x, n int) {
	o := a.opt
	if a.tab == system {
		c.bold(x, 6, n, "SpotiRip Lossless", mint)
		c.text(x, 8, n, a.version, ink)
		path := a.cli
		if path == "" {
			path = "Offline demo"
		}
		y := c.wrap(x, 10, n, path, muted, 3)
		c.rule(x, y+1, n)
		c.wrap(x, y+3, n, "Settings apply to this session. Sign-in starts when a job needs it.", muted, 3)
		return
	}
	c.bold(x, 6, n, "Output preview", ink)
	c.right(x+n, 6, "EXAMPLE", muted)
	c.bold(x, 8, n, "Low Tide", mint)
	c.text(x, 9, n, "Lea North  /  Relay  /  3", muted)
	y := 11
	for i, on := range []bool{o.audio(), o.video()} {
		if !on {
			continue
		}
		label, color, desc, ext := "AUDIO", mint, o.format(), o.extension()
		if i == 1 {
			label, color, desc, ext = "VIDEO", lilac, o.resolution(), "mp4"
		}
		c.bold(x, y, 6, label, color)
		c.text(x+8, y, n-8, desc, ink)
		path := o.filePreview(ext)
		if i == 0 && o.episodeFLAC() {
			path = "Unavailable for podcasts"
		}
		if width(path) > n {
			if c.h >= 29 {
				folder, file := filepath.Split(path)
				c.text(x, y+1, n, folder, muted)
				y++
				path = "└─ " + file
			} else {
				path = "…" + string(filepath.Separator) + filepath.Base(path)
			}
		}
		if c.area("preview:"+label, x, y+1, n, 1, func() { a.tab = files; a.focus("naming"); a.menu() }) {
			c.put(x, y+1, n, path, style(mint, hoverBG).Underline(true))
		} else {
			c.text(x, y+1, n, path, muted)
		}
		y += 3
	}
	if y < c.h-6 {
		c.rule(x, y, n)
	}
	if y+2 < c.h-5 {
		c.text(x, y+2, n, duplicates[o.duplicate]+fmt.Sprintf("  ·  %d parallel", o.parallel()), ink)
	}
	if y+4 < c.h-5 {
		msg := "Audio and video are checked separately."
		if !o.video() || !o.audio() {
			msg = "Only the selected media type is saved."
		}
		if sourceKind(o.source) == "playlist" {
			msg = "M3U8 keeps the playlist order and repeated tracks."
		}
		c.wrap(x, y+4, n, msg, muted, c.h-5-(y+4))
	}
}

func (c canvas) wrap(x, y, n int, s string, color, limit int) int {
	for line := 0; line < limit && len(s) > 0; line++ {
		part := s
		if width(s) > n && line < limit-1 {
			part = runewidth.Truncate(s, n, "")
			if cut := strings.LastIndex(part, " "); cut > len(part)/2 {
				part = part[:cut]
			}
		}
		if len(part) == 0 {
			break
		}
		c.text(x, y, n, part, color)
		y++
		s = strings.TrimLeft(s[len(part):], " ")
	}
	return y
}

func safeSource(s string) string {
	if s == example {
		return "Relay · Sample playlist"
	}
	if strings.HasPrefix(s, "https://") {
		s, _, _ = strings.Cut(s, "?")
	}
	if sourceKind(s) == "link list" {
		return filepath.Clean(s)
	}
	return s
}
