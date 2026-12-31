package tui

import (
	"fmt"
	"github.com/gdamore/tcell/v2"
	"strings"
)

func (a *app) form(c canvas) {
	p, h, end := c.p, c.h, c.w-c.p
	if !a.compact && c.w >= 100 && h >= 24 {
		split := int(float64(c.w) * 0.565)
		end = split - 3
		for y := 6; y < h-5; y++ {
			c.text(split, y, 1, "│", line)
		}
		a.summary(c, split+4, c.w-p-split-4)
	}
	n := end - p
	y := 8
	rows := a.rows()
	sel := a.selected()
	pos := a.pos[a.tab]
	if a.tab == newJob {
		name := strings.ToUpper(sourceKind(a.opt.source))
		label := name + "  ·  " + safeSource(a.opt.source)
		if c.area("source", p, 6, n, 1, a.toLink) {
			c.bold(p, 6, n, "← Edit link  ·  "+safeSource(a.opt.source), mint)
		} else {
			c.bold(p, 6, n, label, ink)
		}
		height := 1
		if h >= 23 {
			height = 3
		}
		if h < 21 {
			y = 7
		}
		for i, s := range modes {
			start, stop := p+i*(n+1)/3, p+(i+1)*(n+1)/3-1
			on := a.opt.mode == i
			if on && width(s)+2 <= stop-start {
				s = "✓ " + s
			}
			c.button(fmt.Sprintf("mode:%d", i), start, y, stop-start, height, s, on, func() {
				a.pos[newJob] = 0
				a.opt.mode = i
			})
		}
		y += height + 1
		rows = rows[1:]
	} else {
		title := "Files & scheduling"
		if a.tab == system {
			title = "System & preferences"
		}
		c.bold(p, 6, n, title, ink)
	}
	available := h - 5 - y
	step := 1
	if available >= 2*len(rows)-1 {
		step = 2
	}
	count := min(len(rows), max(1, (available+step-1)/step))
	offset := 0
	if a.tab == newJob {
		offset = 1
	}
	first := min(max(0, pos-offset-count+1), len(rows)-count)
	for i, r := range rows[first : first+count] {
		index := i + first + offset
		a.drawRow(c, r, index, p, y+i*step, n, pos == index)
	}
	c.rule(p, h-5, c.w-2*p)
	hint, col := sel.hint, muted
	if a.notice != "" {
		hint, col = a.notice, gold
	}
	c.text(p, h-4, c.w-2*p, hint, col)
	if a.tab == files && end == c.w-p {
		c.text(p, h-3, 9, "Example", muted)
		c.text(p+9, h-3, n-9, previewText(a.opt, n-9), mint)
	}
	x := p
	if count < len(rows) {
		c.keyButton("up", x, h-2, "↑", false, tcell.KeyUp)
		c.keyButton("down", x+6, h-2, "↓", false, tcell.KeyDown)
		x += 12
	}
	if a.tab == newJob {
		c.button("editLink", x, h-2, 15, 1, "← Edit link", false, a.toLink)
	} else {
		c.button("backJob", x, h-2, 14, 1, "← New job", false, func() { a.tab = newJob })
	}
	if a.tab != system && a.setup {
		label := "Review job  →"
		if a.job.running {
			label = "View activity"
		}
		c.button("review", c.w-p-19, h-2, 19, 1, label, true, func() { a.review(transfer) })
	}
}

func (a *app) drawRow(c canvas, r row, index, x, y, n int, focused bool) {
	over := c.area("row:"+r.id, x, y, n, 1, func() {
		a.pos[a.tab] = index
		if r.kind == 'c' || r.kind == 'n' {
			a.menu()
		} else {
			a.change(1)
		}
	})
	back, fg, vc := panel, ink, muted
	if focused {
		back = focusBG
	}
	if over && !r.disabled {
		back = hoverBG
	}
	c.fill(x, y, n, 1, back)
	if focused {
		c.put(x, y, 1, "▌", style(gold, back))
	}
	suffix := ""
	switch r.kind {
	case 'b':
		fg = mint
		suffix = "→"
	case 'e':
		suffix = "Edit"
	case 't':
		if *r.toggle {
			vc = mint
		}
		if r.id == "more" {
			fg = mint
			suffix = "+"
			if a.more {
				suffix = "−"
			}
		}
	case 'c', 'n':
		suffix = "▾"
	}
	if r.disabled {
		suffix = ""
		fg = muted
	}
	if r.action == transfer {
		r.label = "Review job"
	}
	if r.id == "height" {
		vc = lilac
	}
	labelWidth := min(21, max(17, n/3))
	c.put(x+2, y, labelWidth, r.label, style(fg, back).Bold(focused || r.kind == 'b'))
	c.put(x+labelWidth+3, y, n-labelWidth-width(suffix)-6, r.value, style(vc, back))
	c.put(x+n-width(suffix)-2, y, width(suffix), suffix, style(mint, back))
}
