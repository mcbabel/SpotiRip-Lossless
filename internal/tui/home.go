package tui

import (
	"fmt"
	"github.com/gdamore/tcell/v2"
	"strings"
)

func (a *app) header(c canvas) {
	p, end := c.p, c.w-c.p
	c.bold(p, 1, 7, "▂▅▇▄▆▃", mint)
	c.bold(p+8, 1, 9, "SpotiRip", ink)
	if c.w >= 70 {
		c.text(p+18, 1, 9, "LOSSLESS", muted)
	}
	tag, col := "Ready", mint
	if a.cli == "" {
		tag, col = "OFFLINE DEMO", gold
	}
	if a.job.running && a.tab != activity {
		tag = a.job.state
		if a.cli == "" {
			tag = "DEMO · " + tag
		}
	}
	if a.dialog != "" {
		c.keyButton("back", end-11, 1, "× Close", false, tcell.KeyEsc)
		c.right(end-14, 1, tag, col)
		c.rule(p, 4, end-p)
		return
	}
	c.area("home", p, 1, 16, 1, func() { a.tab = newJob })
	c.button("help", end-18, 1, 9, 1, "? Help", false, func() { a.dialog = "help"; a.scroll = 0 })
	exitLabel := "Quit"
	if a.job.running {
		exitLabel = "Stop"
	}
	c.button("quit", end-8, 1, 8, 1, exitLabel, false, func() { a.send(tcell.KeyCtrlC) })
	if width(tag) > end-20-p-16 {
		tag = "Activity"
	}
	if a.job.running && a.tab != activity {
		c.area("status", end-20-width(tag), 1, width(tag), 1, func() { a.tab = activity })
	}
	c.right(end-20, 1, tag, col)
	x := p
	c.rule(p, 4, end-p)
	for i, t := range tabs {
		text := fmt.Sprintf("%d %s", i+1, t)
		n := width(text)
		over := c.area("tab:"+t, x-1, 3, n+2, 2, func() { a.tab = i })
		if i == a.tab {
			c.bold(x, 3, n, text, mint)
			c.text(x, 4, n, strings.Repeat("━", n), mint)
		} else if over {
			c.put(x-1, 3, n+2, " "+text+" ", style(ink, hoverBG))
		} else {
			c.text(x, 3, n, text, muted)
		}
		x += n + max(3, min(7, (end-p-35)/3))
	}
}

func (a *app) landing(c canvas) {
	n := min(76, c.w-2*c.p)
	x := (c.w - n) / 2
	y := 6 + (c.h-18)/2
	c.bold(x, y, n, "Paste a Spotify link", ink)
	c.text(x, y+1, n, "Track, album, playlist, artist or episode", muted)
	extra := 0
	if len(a.link.value) > 0 {
		extra = 5
	}
	c.textbox("link", x, y+3, n-12-extra, 3, &a.link, "https://open.spotify.com/…")
	if extra > 0 {
		c.button("clear", x+n-17, y+3, 4, 3, "×", false, func() { a.link.set(""); a.typing = true })
	}
	c.button("paste", x+n-11, y+3, 11, 3, "Paste", false, a.pasteButton)
	hint, color := "Spotify URIs and list files also work.", muted
	if a.notice != "" {
		hint, color = a.notice, gold
	}
	c.text(x, y+6, n, hint, color)
	if a.cli == "" {
		c.button("sample", x, y+8, 19, 3, "Try a sample", false, a.sample)
	}
	c.button("continue", x+n-19, y+8, 19, 3, "Continue  →", true, a.proceed)
	if c.h >= 24 {
		note := "Enter  Continue     Ctrl+Shift+V  Paste"
		if a.cli == "" {
			note = "Demo mode  ·  No login or files required"
		}
		c.text((c.w-width(note))/2, c.h-2, width(note), note, muted)
	}
}
