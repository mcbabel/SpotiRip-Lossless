package tui

import (
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
)

const (
	panel       = 0x1c2837
	hoverBG     = 0x2d4154
	accentHover = 0xa2f8d9
)

type target struct {
	id         string
	x, y, w, h int
	click      func(int)
}
type pointer struct {
	targets      []target
	hover, down  string
	held         bool
	lastClick    time.Time
	lastX, lastY int
}

func (p *pointer) at(x, y int) target {
	for i := len(p.targets) - 1; i >= 0; i-- {
		t := p.targets[i]
		if x >= t.x && x < t.x+t.w && y >= t.y && y < t.y+t.h {
			return t
		}
	}
	return target{}
}

func (a *app) send(k tcell.Key) { a.key(tcell.NewEventKey(k, 0, tcell.ModNone)) }

func (a *app) mouse(e *tcell.EventMouse) bool {
	if a.paste {
		return false
	}
	p := &a.pointer
	x, y := e.Position()
	t := p.at(x, y)
	b := e.Buttons()
	if b&(tcell.WheelDown|tcell.WheelUp) != 0 {
		if a.dialog == "" && a.home() || a.dialog == "edit" || a.dialog == "stop" || len(p.targets) == 0 {
			return false
		}
		k := tcell.KeyDown
		if b&tcell.WheelUp != 0 {
			k = tcell.KeyUp
		}
		a.send(k)
		return true
	}
	changed := t.id != p.hover
	p.hover = t.id
	if b&tcell.Button1 != 0 {
		if !p.held {
			p.held = true
			p.down = t.id
			return t.id != "" || changed
		}
		return changed
	}
	if p.held {
		down := p.down
		p.held = false
		p.down = ""
		if b == tcell.ButtonNone && t.id != "" && t.id == down {
			// A double click on Review must never confirm the next dialog.
			confirm := strings.HasPrefix(t.id, "confirm:") || t.id == "stopConfirm"
			if confirm && x == p.lastX && y == p.lastY && e.When().Sub(p.lastClick) < 350*time.Millisecond {
				return true
			}
			p.lastClick, p.lastX, p.lastY = e.When(), x, y
			a.notice = ""
			t.click(x - t.x)
			p.hover = ""
		}
		return true
	}
	return changed
}

func (c canvas) hit(id string, x, y, w, h int, click func(int)) bool {
	p := &c.a.pointer
	p.targets = append(p.targets, target{id, x, y, w, h, click})
	return p.hover == id
}

func (c canvas) area(id string, x, y, w, h int, click func()) bool {
	return c.hit(id, x, y, w, h, func(int) { click() })
}

func (c canvas) fill(x, y, w, h, back int) {
	for i := 0; i < h; i++ {
		c.put(x, y+i, w, strings.Repeat(" ", w), style(ink, back))
	}
}

func (c canvas) button(id string, x, y, w, h int, label string, primary bool, click func()) {
	over := c.area(id, x, y, w, h, click)
	fg, back := ink, panel
	if over {
		back = hoverBG
	}
	if primary {
		fg, back = bg, mint
		if over {
			back = accentHover
		}
	}
	if over && c.a.pointer.down == id {
		fg, back = bg, gold
	}
	c.fill(x, y, w, h, back)
	c.put(x+max(0, (w-width(label))/2), y+h/2, w, label, style(fg, back).Bold(primary || over))
}

func (c canvas) keyButton(id string, x, y int, label string, primary bool, k tcell.Key) {
	c.button(id, x, y, width(label)+4, 1, label, primary, func() { c.a.send(k) })
}

func (c canvas) textbox(id string, x, y, n, h int, ed *editor, placeholder string) {
	before := string(ed.value[:ed.cursor])
	start := 0
	if width(before) > n-4 {
		visible := runewidth.TruncateLeft(before, width(before)-(n-4), "")
		start = ed.cursor - len([]rune(visible))
		before = visible
	}
	over := c.hit(id, x, y, n, h, func(col int) {
		if ed == &c.a.link {
			c.a.typing = true
		}
		ed.cursor = start
		for col -= 2; col > 0 && ed.cursor < len(ed.value); ed.cursor++ {
			col -= runewidth.RuneWidth(ed.value[ed.cursor])
		}
	})
	back := panel
	if over {
		back = focusBG
	}
	c.fill(x, y, n, h, back)
	text, fg := string(ed.value[start:]), ink
	if len(ed.value) == 0 {
		text = placeholder
		fg = muted
	}
	c.put(x+2, y+h/2, n-3, text, style(fg, back))
	c.ShowCursor(x+2+width(before), y+h/2)
}
