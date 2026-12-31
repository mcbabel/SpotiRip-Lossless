package tui

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

func (a *app) activityView(c canvas) {
	p, h, n := c.p, c.h, c.w-2*c.p
	j := a.job
	if j.task == "" {
		c.bold(p, 7, n, "No jobs yet", ink)
		c.wrap(p, 9, n, "Set up a job in New job. Press F5 to check the details before starting.", muted, 3)
		c.keyButton("new", p, h-2, "New job", true, tcell.KeyEnter)
		return
	}
	color := mint
	if j.problem != "" || j.state == "Failed" {
		color = red
	} else if j.state == "Stopped" || j.picking || j.login != "" {
		color = gold
	}
	title := string(j.task)
	if j.task == transfer {
		title = modes[j.opt.mode]
	}
	c.bold(p, 6, n-20, title, ink)
	c.right(p+n, 6, j.state, color)
	if j.login != "" {
		c.text(p, 8, n, "Open this address to sign in", muted)
		y := c.wrap(p, 9, n, j.login, mint, 3)
		c.bold(p, y+1, n, "Code   "+j.code, gold)
		c.keyButton("stop", p, h-2, "Stop", false, tcell.KeyEsc)
		return
	}
	if j.picking {
		y := c.wrap(p, 7, n, j.warning, gold, 2)
		c.text(p, max(8, y), n, "Choose an audio format", muted)
		start := max(0, j.pick-(h-14)+1)
		for i, s := range j.formats[start:min(len(j.formats), start+h-14)] {
			index := i + start
			c.button(fmt.Sprintf("format:%d", index), p, 10+i, n, 1, s, index == j.pick, func() { a.job.pick = index })
		}
		c.keyButton("stop", p, h-2, "Stop", false, tcell.KeyEsc)
		c.keyButton("up", p+10, h-2, "↑", false, tcell.KeyUp)
		c.keyButton("down", p+16, h-2, "↓", false, tcell.KeyDown)
		c.keyButton("choose", p+n-10, h-2, "Choose", true, tcell.KeyEnter)
		return
	}
	y := 7
	if h >= 22 {
		y++
	}
	if j.task == transfer && j.counts.Total > 0 {
		c.batchMeter(p, y, n, j.counts)
		y += 3
		if h >= 23 {
			y++
		}
	}
	if a.notice != "" || j.problem != "" || j.warning != "" || j.state == "Stopped" {
		message, col := j.warning, gold
		if j.state == "Stopped" {
			message = "Job stopped. Completed files are kept."
		}
		if j.problem != "" {
			message, col = j.problem, red
		}
		if a.notice != "" {
			message, col = a.notice, gold
		}
		y = c.wrap(p, y, n, message, col, min(4, h-3-y))
		if a.notice == "" && j.problem != "" && j.warning != "" {
			y = c.wrap(p, y, n, j.warning, gold, min(2, h-3-y))
		}
		if h >= 24 {
			y++
		}
	}
	if j.audioNote != "" && y < h-3 {
		y = c.wrap(p, y, n, j.audioNote, mint, min(2, h-3-y))
	}
	if j.task == transfer && y < h-3 {
		s := safeSource(j.opt.source)
		if a.cli == "" {
			s = "Lea North  /  Relay  /  Low Tide"
		}
		if h >= 23 && y < h-7 {
			c.text(p, y, n, s, muted)
			y++
		}
		for i, enabled := range []bool{j.opt.audio(), j.opt.video()} {
			if !enabled || y >= h-3 {
				continue
			}
			label, fg := "AUDIO", mint
			if i == 1 {
				label, fg = "VIDEO", lilac
			}
			c.bold(p, y, 6, label, fg)
			status := j.result(i)
			title := j.last[i]
			if a.cli == "" {
				bar := min(56, n-25)
				percent := min(100, max(0, (j.ticks-4)*100/(demoEnd(i)-4)))
				if j.running && percent < 100 {
					status = fmt.Sprintf("%d%%", percent)
				}
				c.meter(p+8, y, bar, percent, fg)
			} else {
				if j.running && title == "" {
					title = "Awaiting file report"
				}
				c.text(p+8, y, n-24, title, muted)
			}
			c.right(p+n, y, status, fg)
			y++
			if h >= 29 {
				y++
			}
		}
	}
	if j.running && j.stream != "" && y < h-3 {
		c.text(p, y, 20, j.stream, muted)
		c.meter(p+21, y, min(50, n-31), j.percent, mint)
		c.right(p+n, y, fmt.Sprintf("%d%%", j.percent), ink)
		y++
	}
	if y < h-5 {
		c.rule(p, y, n)
		y++
		c.text(p, y, 14, "Activity log", muted)
		if j.offset > 0 {
			c.keyButton("latest", p+n-17, y, "Follow latest", false, tcell.KeyEnd)
		}
		if j.running && j.offset == 0 {
			indicator := "Working"
			if !a.reduced {
				indicator += strings.Repeat(".", 1+(j.ticks/3)%3)
			}
			c.right(p+n, y, indicator, mint)
		}
		y++
	}
	end := max(0, len(j.log)-j.offset)
	room := max(0, h-3-y)
	for i, s := range j.log[max(0, end-room):end] {
		fg := ink
		if strings.HasPrefix(s, "Audio") {
			fg = mint
		} else if strings.HasPrefix(s, "Video") {
			fg = lilac
		} else if strings.HasPrefix(s, "Warning") || strings.HasPrefix(s, "CLI  ") {
			fg = gold
		}
		c.text(p, y+i, n, s, fg)
	}
	x := p
	if n >= 74 {
		c.keyButton("up", x, h-2, "↑", false, tcell.KeyUp)
		c.keyButton("down", x+6, h-2, "↓", false, tcell.KeyDown)
		c.keyButton("end", x+12, h-2, "Latest", false, tcell.KeyEnd)
		x += 24
	}
	c.button("details", x, h-2, 16, 1, "View details", false, a.showDetails)
	if j.task == transfer && a.cli != "" {
		c.button("openFolder", x+17, h-2, 15, 1, "Open folder", false, a.openFolder)
	}
	if j.running {
		c.keyButton("stop", p+n-12, h-2, "Stop job", false, tcell.KeyEsc)
	} else {
		c.keyButton("new", p+n-11, h-2, "New job", true, tcell.KeyEnter)
	}
}

func (c canvas) meter(x, y, size, percent, color int) {
	blocks := size * min(100, max(0, percent)) / 100
	c.text(x, y, size, strings.Repeat("▰", blocks), color)
	c.text(x+blocks, y, size-blocks, strings.Repeat("▰", size-blocks), line)
}

func (c canvas) batchMeter(p, y, n int, b command.Counts) {
	label := fmt.Sprintf("%d / %d", b.Total-b.Remaining(), b.Total)
	c.bold(p, y, 18, label, ink)
	c.meter(p+width(label)+2, y, n-width(label)-9, b.Percent(), mint)
	c.right(p+n, y, fmt.Sprintf("%d%%", b.Percent()), mint)
	for i, item := range []struct {
		label string
		value int
	}{
		{"Completed", b.Completed}, {"Existing", b.Existing}, {"Remaining", b.Remaining()}, {"Failed", b.Failed},
	} {
		x := p + i*n/4
		color := ink
		if i == 3 && item.value > 0 {
			color = red
		}
		c.text(x, y+1, n/4, item.label, muted)
		c.bold(x, y+2, n/4, fmt.Sprint(item.value), color)
	}
}

func (a *app) showDetails() {
	if a.job.task == "" {
		return
	}
	a.dialog = "details"
	a.scroll, a.scrollMax = 0, 0
}

func (a *app) openFolder() {
	if a.job.task != transfer || a.cli == "" {
		return
	}
	if err := command.OpenFolder(a.job.opt.output); err != nil {
		a.notice = clean(err.Error())
	}
}

func (j job) detailLines() []string {
	var lines []string
	if j.problem != "" {
		lines = append(lines, j.problem)
	}
	if j.warning != "" {
		lines = append(lines, j.warning)
	}
	if j.task == transfer {
		lines = append(lines, "Save folder  "+clean(j.opt.output))
		if j.counts.Total > 0 {
			lines = append(lines, fmt.Sprintf("%d completed · %d existing · %d remaining · %d failed", j.counts.Completed, j.counts.Existing, j.counts.Remaining(), j.counts.Failed))
		}
	}
	if len(j.details) > 0 {
		lines = append(lines, "Technical details")
		lines = append(lines, j.details...)
	}
	lines = append(lines, "Activity log")
	return append(lines, j.log...)
}
