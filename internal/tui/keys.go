package tui

import (
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

func (a *app) selected() row {
	rows := a.rows()
	if len(rows) == 0 {
		return row{}
	}
	a.pos[a.tab] = min(a.pos[a.tab], len(rows)-1)
	return rows[a.pos[a.tab]]
}

func (a *app) focus(id string) {
	for i, r := range a.rows() {
		if r.id == id {
			a.pos[a.tab] = i
			return
		}
	}
}

func (a *app) change(delta int) {
	r := a.selected()
	if r.disabled {
		a.notice = r.hint
		return
	}
	switch r.kind {
	case 'e':
		a.dialog = "edit"
		a.edit.set(*r.text)
	case 't':
		*r.toggle = !*r.toggle
	case 'c':
		if r.id == "profiles" {
			a.menu()
			return
		}
		a.choose((*r.choice + delta + len(r.values)) % len(r.values))
	case 'n':
		a.opt.workers = (a.opt.workers-1+delta+command.MaxWorkers)%command.MaxWorkers + 1
	case 'b':
		a.review(r.action)
	}
	a.focus(r.id)
}

func (a *app) review(t task) {
	if a.job.running {
		a.tab = activity
		a.notice = "One job is already running."
		return
	}
	if t == transfer && (a.opt.source == "" || sourceKind(a.opt.source) == "") {
		a.tab = newJob
		a.toLink()
		a.notice = "Enter a Spotify link, URI or existing list path first."
		return
	}
	if t == transfer && a.cli != "" && a.opt.source == example {
		a.notice = "Replace the demo URI with your source."
		return
	}
	if err := a.opt.request(t).Validate(); err != nil {
		a.notice = err.Error()
		return
	}
	a.checks = nil
	if t == transfer && a.cli != "" {
		kind := sourceKind(a.opt.source)
		req := a.opt.request(t)
		if a.opt.episodeFLAC() {
			a.tab = newJob
			a.focus("quality")
			a.notice = "No podcast FLAC. Choose Best available or OGG."
			return
		}
		a.checks = req.Checks(kind)
	}
	a.next = t
	a.scroll = 0
	a.scrollMax = 0
	a.dialog = "review"
}

func (a *app) menuChoices() []string {
	r := a.selected()
	if r.kind == 'n' {
		values := make([]string, command.MaxWorkers)
		for i := range values {
			values[i] = strconv.Itoa(i + 1)
		}
		return values
	}
	return r.values
}

func (a *app) menu() {
	r := a.selected()
	if r.disabled {
		a.notice = r.hint
		return
	}
	if r.id == "profiles" {
		if err := a.loadNames(); err != nil {
			a.notice = clean(err.Error())
			return
		}
		a.menuIndex = 0
		a.dialog = "choice"
		return
	}
	a.dialog = "choice"
	if r.kind == 'n' {
		a.menuIndex = a.opt.workers - 1
	} else {
		a.menuIndex = *r.choice
	}
}

func (a *app) choose(index int) {
	r := a.selected()
	switch r.id {
	case "profiles":
		a.selectProfile(index)
		return
	case "naming", "folders":
		a.choosePart(r, index)
		return
	}
	if r.kind == 'n' {
		a.opt.workers = index + 1
	} else {
		*r.choice = index
	}
	a.dialog = ""
}

func (a *app) newJob() {
	a.link.set("")
	a.opt.source = ""
	a.toLink()
}

func (a *app) key(e *tcell.EventKey) {
	k, r := e.Key(), e.Rune()
	if a.paste {
		if len(a.pasted) <= maxField {
			if k == tcell.KeyRune {
				a.pasted = append(a.pasted, r)
			} else if k == tcell.KeyEnter || k == tcell.KeyCtrlJ {
				a.pasted = append(a.pasted, '\n')
			}
		}
		return
	}
	a.notice = ""
	if k == tcell.KeyCtrlC {
		if a.job.running {
			a.dialog = "stop"
		} else {
			a.quit = true
		}
		return
	}
	if k == tcell.KeyEsc {
		if a.dialog != "" {
			a.dialog = ""
			a.edit = editor{}
			return
		}
		if a.home() {
			a.typing = false
			return
		}
		if a.tab == newJob {
			a.toLink()
			return
		}
		if a.tab == activity && a.job.running {
			a.dialog = "stop"
		} else {
			a.tab = newJob
		}
		return
	}
	if a.dialog == "help" || a.dialog == "review" || a.dialog == "details" {
		switch k {
		case tcell.KeyDown:
			a.scroll = min(a.scrollMax, a.scroll+1)
			return
		case tcell.KeyUp:
			a.scroll = max(0, a.scroll-1)
			return
		case tcell.KeyHome:
			a.scroll = 0
			return
		case tcell.KeyEnd:
			a.scroll = a.scrollMax
			return
		}
	}
	switch a.dialog {
	case "confirmPrefs":
		if k == tcell.KeyEnter {
			a.savePreferences()
		}
		return
	case "choice":
		switch k {
		case tcell.KeyHome:
			a.menuIndex = 0
		case tcell.KeyEnd:
			a.menuIndex = len(a.menuChoices()) - 1
		case tcell.KeyDown:
			a.menuIndex = min(len(a.menuChoices())-1, a.menuIndex+1)
		case tcell.KeyUp:
			a.menuIndex = max(0, a.menuIndex-1)
		case tcell.KeyEnter:
			a.choose(a.menuIndex)
		}
		return
	case "edit":
		a.editKey(k, r)
		return
	case "help", "details":
		if r == '?' || k == tcell.KeyF1 || k == tcell.KeyEnter || r == 'q' {
			a.dialog = ""
		}
		return
	case "review":
		if k == tcell.KeyEnter {
			if a.scroll < a.scrollMax {
				a.scroll++
				return
			}
			a.dialog = ""
			a.start()
		}
		return
	case "stop":
		if k == tcell.KeyEnter {
			a.dialog = ""
			a.tab = activity
			if a.cli == "" {
				a.finish("Stopped")
			} else if a.cancel != nil {
				a.cancel()
				a.job.state = "Stopping"
			}
		}
		return
	}
	if a.home() {
		switch k {
		case tcell.KeyEnter, tcell.KeyF5:
			a.proceed()
			return
		case tcell.KeyCtrlV:
			a.pasteButton()
			return
		case tcell.KeyF2:
			if a.cli == "" {
				a.sample()
			}
			return
		case tcell.KeyTab, tcell.KeyBacktab, tcell.KeyF1:
		default:
			if a.typing || k != tcell.KeyRune || !strings.ContainsRune("qQ?1234", r) {
				a.typing = true
				if !a.link.key(k, r) {
					a.notice = "Maximum field length is 4096 characters."
				}
				return
			}
		}
	}
	if a.tab == activity && a.job.picking {
		j := &a.job
		switch k {
		case tcell.KeyUp:
			j.pick = max(0, j.pick-1)
		case tcell.KeyDown:
			j.pick = min(len(j.formats)-1, j.pick+1)
		case tcell.KeyEnter:
			if len(j.formats) > 0 {
				if a.reply != nil {
					a.reply <- j.pick + 1
				}
				j.add("Selected  " + j.formats[j.pick])
				j.picking = false
				j.formats = nil
				j.state = "Running"
			}
		}
		if r == 'q' {
			a.dialog = "stop"
		}
		return
	}
	switch {
	case r == 'q' || r == 'Q':
		if a.job.running {
			a.dialog = "stop"
		} else {
			a.quit = true
		}
	case r == '?' || k == tcell.KeyF1:
		a.dialog = "help"
		a.scroll = 0
	case k == tcell.KeyF5:
		a.review(transfer)
	case k == tcell.KeyTab:
		a.tab = (a.tab + 1) % len(tabs)
	case k == tcell.KeyBacktab:
		a.tab = (a.tab + len(tabs) - 1) % len(tabs)
	case r >= '1' && r <= '4':
		a.tab = int(r - '1')
	case a.tab == activity:
		if r == 'd' || r == 'D' {
			a.showDetails()
			return
		}
		if r == 'o' || r == 'O' {
			a.openFolder()
			return
		}
		switch k {
		case tcell.KeyUp:
			a.job.offset = min(max(0, len(a.job.log)-1), a.job.offset+1)
		case tcell.KeyDown:
			a.job.offset = max(0, a.job.offset-1)
		case tcell.KeyEnd:
			a.job.offset = 0
		case tcell.KeyEnter:
			if !a.job.running {
				a.newJob()
			}
		}
	case k == tcell.KeyUp:
		a.pos[a.tab] = max(0, a.pos[a.tab]-1)
	case k == tcell.KeyDown:
		a.pos[a.tab] = min(len(a.rows())-1, a.pos[a.tab]+1)
	case k == tcell.KeyHome:
		a.pos[a.tab] = 0
	case k == tcell.KeyEnd:
		a.pos[a.tab] = len(a.rows()) - 1
	case k == tcell.KeyEnter:
		if strings.ContainsRune("cn", rune(a.selected().kind)) {
			a.menu()
		} else {
			a.change(1)
		}
	case k == tcell.KeyLeft || k == tcell.KeyRight || r == ' ':
		if strings.ContainsRune("cnt", rune(a.selected().kind)) {
			if k == tcell.KeyLeft {
				a.change(-1)
			} else {
				a.change(1)
			}
		}
	}
}
