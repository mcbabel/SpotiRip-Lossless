package tui

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

func (a *app) reviewLines() []string {
	o := a.opt
	lines := []string{}
	if a.cli == "" {
		lines = append(lines, "Offline demo. No changes or network requests.")
	}
	if a.next == update {
		lines = append(lines, "Replaces SpotiRip and keeps a backup. Only use trusted manifests.")
		if o.manifest != "" {
			lines = append(lines, "Manifest   "+queryString.ReplaceAllString(o.manifest, "$1"))
		}
	}
	if a.next == transfer {
		lines = append(lines, o.detail()+fmt.Sprintf("  ·  %d parallel", o.parallel()))
		for _, note := range a.checks {
			lines = append(lines, "Warning  "+note)
		}
		lines = append(lines, "Source     "+safeSource(o.source), "Example    "+o.samplePath())
		var extras []string
		if o.video() {
			extras = append(extras, o.resolution())
			if o.subtitles {
				extras = append(extras, "Subtitles")
			}
		}
		if o.lyrics && o.audio() && sourceKind(o.source) != "episode" {
			extras = append(extras, "Lyrics via Spotify")
		}
		if o.verify {
			extras = append(extras, "Verify")
		}
		if o.limit != "" {
			extras = append(extras, "Limit "+o.limit)
		}
		if len(extras) > 0 {
			lines = append(lines, strings.Join(extras, "  ·  "))
		}
	}
	if a.next == diagnostic {
		target := "default track"
		if sourceKind(o.source) == "track" {
			target = safeSource(o.source)
		}
		lines = append(lines, "Checks login and metadata for "+target+".")
	}
	if a.next == diagnostic || a.next == transfer {
		lines = append(lines, "Login      "+o.credentials)
		if o.debug != "" {
			lines = append(lines, "Overwrite debug log   "+o.debug)
		}
	}
	if a.cli != "" {
		lines = append(lines, "Program    "+a.cli)
	}
	return lines
}

func (a *app) modal(c canvas) {
	p, h, n := c.p, c.h, c.w-2*c.p
	if n > 92 {
		p += (n - 92) / 2
		n = 92
	}
	y := 6
	switch a.dialog {
	case "confirmPrefs":
		a.confirmPreferences(c, p, y, n)
	case "choice":
		r := a.selected()
		c.bold(p, y, n, r.label, mint)
		switch r.id {
		case "naming", "folders":
			c.text(p+25, y, n-25, "Preview", muted)
		case "quality":
			c.text(p+25, y, n-25, "What to expect", muted)
		}
		current := -1
		if r.kind == 'n' {
			current = a.opt.workers - 1
		} else if r.choice != nil {
			current = *r.choice
		}
		options := a.menuChoices()
		room := h - 12
		step := 1
		if len(options)*2-1 <= room {
			step = 2
		}
		first := max(0, a.menuIndex-room+1)
		for j, label := range options[first:min(len(options), first+room)] {
			i := first + j
			a.choiceLine(c, p, y+2+j*step, n, r, i, current, label)
		}
		a.choicePreview(c, p, n, h-4, r)
		if len(options) > room {
			c.keyButton("up", p+13, h-2, "↑", false, tcell.KeyUp)
			c.keyButton("down", p+19, h-2, "↓", false, tcell.KeyDown)
			c.text(p+26, h-2, n-36, fmt.Sprintf("%d/%d", a.menuIndex+1, len(options)), muted)
		}
		c.keyButton("cancel", p, h-2, "Cancel", false, tcell.KeyEsc)
		c.keyButton("select", p+n-10, h-2, "Select", true, tcell.KeyEnter)
	case "edit":
		r := a.selected()
		switch r.id {
		case "profiles":
			r.label = "Profile name"
			r.hint = "Use a name like Phone or Music Library. 1–32 characters."
		case "naming":
			r.hint = "{artist} {album} {track} {disc} {title} {ext} · No folders"
		case "folders":
			r.hint = "Use / between folders, e.g. {artist}/{album}. Clear for none."
		}
		c.bold(p, y, n, "Edit  /  "+r.label, mint)
		c.wrap(p, y+2, n, r.hint, muted, 2)
		c.textbox("field", p, y+4, n, 3, &a.edit, "")
		if a.notice != "" {
			c.wrap(p, y+7, n, a.notice, gold, 2)
		} else if r.id == "naming" || r.id == "folders" || r.id == "output" {
			o := a.opt
			input := strings.TrimSpace(string(a.edit.value))
			if r.id == "output" {
				o.output = input
			} else {
				pattern, err := command.ChangePart(o.pattern, input, r.id == "folders", true)
				if err != nil {
					c.text(p, y+8, n, err.Error(), gold)
				} else {
					o.pattern = pattern
				}
			}
			c.text(p, y+7, n, previewText(o, n), mint)
		} else if r.id == "height" || r.id == "limit" {
			values := []string{"Auto", "480", "720", "1080", "2160"}
			if r.id == "limit" {
				values = []string{"All", "1", "5", "10", "25"}
			}
			left := p
			for i, v := range values {
				value := v
				if i == 0 {
					value = ""
				}
				c.button("preset:"+v, left, y+8, 8, 1, v, string(a.edit.value) == value, func() { a.edit.set(value) })
				left += 9
			}
		}
		c.keyButton("cancel", p, h-2, "Cancel", false, tcell.KeyEsc)
		c.keyButton("clear", p+12, h-2, "Clear", false, tcell.KeyCtrlU)
		c.keyButton("paste", p+23, h-2, "Paste", false, tcell.KeyCtrlV)
		c.keyButton("apply", p+n-9, h-2, "Apply", true, tcell.KeyEnter)
	case "help", "review", "details":
		title := "Quick help"
		lines := []string{
			"Click a section, option or button to use it.",
			"Paste with the Paste button or Ctrl+Shift+V.",
			"Scroll lists with the mouse wheel or arrow keys.",
			"1–4 / Tab        Switch sections",
			"↑ ↓ / Home End   Move through fields",
			"Enter / Space    Select or toggle an option",
			"← →              Change a choice",
			"Ctrl U           Clear the field while editing",
			"F5               Review a job before starting",
			"Esc              Back, cancel or request a stop",
			"End              Follow latest activity",
			"q                Quit outside text fields",
			"System → Profiles saves preferences for later.",
			"D / O            Job details / open save folder",
			"F2 tries a sample in the offline demo.",
			"Launch without arguments for normal use.",
			"SpotiRip Lossless " + a.version,
		}
		if a.dialog == "details" {
			title = "Job details"
			lines = a.job.detailLines()
		}
		if a.dialog == "review" {
			title = "Review  /  " + string(a.next)
			lines = a.reviewLines()
		}
		var shown []string
		for _, s := range lines {
			for width(s) > n {
				part := runewidth.Truncate(s, n, "")
				shown = append(shown, part)
				s = s[len(part):]
			}
			shown = append(shown, s)
		}
		room := h - 12
		a.scrollMax = max(0, len(shown)-room)
		a.scroll = min(a.scroll, a.scrollMax)
		c.bold(p, y, n, title, mint)
		for i, s := range shown[a.scroll:min(len(shown), a.scroll+room)] {
			color := ink
			if strings.HasPrefix(s, "Warning") || strings.Contains(s, "overwritten") || strings.HasPrefix(s, "Overwrite") || strings.HasPrefix(s, "Replaces ") {
				color = gold
			}
			c.text(p, y+2+i, n, s, color)
		}
		if a.scrollMax > 0 {
			c.keyButton("up", p, h-4, "↑", false, tcell.KeyUp)
			c.keyButton("down", p+6, h-4, "↓", false, tcell.KeyDown)
			c.text(p+13, h-4, n-13, fmt.Sprintf("%d–%d of %d", a.scroll+1, a.scroll+room, len(shown)), muted)
		}
		if a.dialog == "help" || a.dialog == "details" {
			c.keyButton("return", p, h-2, "Return", false, tcell.KeyEsc)
		} else {
			action := string(a.next)
			if a.cli == "" {
				action = "Run preview"
			}
			if a.scroll < a.scrollMax {
				action = "Read more"
			}
			c.keyButton("cancel", p, h-2, "Cancel", false, tcell.KeyEsc)
			c.keyButton("confirm:"+action, p+n-width(action)-4, h-2, action, true, tcell.KeyEnter)
		}
	case "stop":
		c.bold(p, y, n, "Stop the current job?", gold)
		c.wrap(p, y+2, n, "The current operation will be interrupted. Files already saved will be kept.", ink, 3)
		c.keyButton("keep", p, h-2, "Keep running", false, tcell.KeyEsc)
		c.keyButton("stopConfirm", p+n-12, h-2, "Stop job", true, tcell.KeyEnter)
	}
}
