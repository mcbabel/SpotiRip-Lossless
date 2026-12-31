package tui

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/gdamore/tcell/v2"
)

const maxField = 4096

type editor struct {
	value  []rune
	cursor int
}

func (ed *editor) set(text string) {
	ed.value = []rune(text)
	ed.cursor = len(ed.value)
}

func (ed *editor) key(k tcell.Key, r rune) bool {
	switch k {
	case tcell.KeyCtrlU:
		ed.set("")
	case tcell.KeyHome, tcell.KeyCtrlA:
		ed.cursor = 0
	case tcell.KeyEnd, tcell.KeyCtrlE:
		ed.cursor = len(ed.value)
	case tcell.KeyLeft:
		ed.cursor = max(ed.cursor-1, 0)
	case tcell.KeyRight:
		ed.cursor = min(ed.cursor+1, len(ed.value))
	case tcell.KeyBackspace, tcell.KeyBackspace2:
		if ed.cursor > 0 {
			ed.cursor--
			ed.value = slices.Delete(ed.value, ed.cursor, ed.cursor+1)
		}
	case tcell.KeyDelete:
		if ed.cursor < len(ed.value) {
			ed.value = slices.Delete(ed.value, ed.cursor, ed.cursor+1)
		}
	case tcell.KeyRune:
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf) {
			return true
		}
		if len(ed.value) >= maxField {
			return false
		}
		ed.value = slices.Insert(ed.value, ed.cursor, r)
		ed.cursor++
	}
	return true
}

// Read only on a deliberate Paste action. Never forward field values to a shell.
func clipboardText() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	var tools [][]string
	if runtime.GOOS == "windows" {
		tools = append(tools, []string{filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", "[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false); Get-Clipboard -Raw"})
	} else {
		if os.Getenv("WAYLAND_DISPLAY") != "" {
			tools = append(tools, []string{"wl-paste", "--no-newline", "--type", "text"})
		}
		tools = append(tools, []string{"xclip", "-selection", "clipboard", "-out"}, []string{"xsel", "--clipboard", "--output"},
			[]string{"/usr/bin/python3", "-I", "-c", "import tkinter as tk; w=tk.Tk(); w.withdraw(); print(w.clipboard_get(),end=''); w.destroy()"})
	}
	for _, args := range tools {
		if ctx.Err() != nil {
			break
		}
		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		out, err := cmd.StdoutPipe()
		if err != nil {
			continue
		}
		if err = cmd.Start(); err != nil {
			out.Close()
			continue
		}
		data, err := io.ReadAll(io.LimitReader(out, maxField*4+1))
		out.Close()
		if cmd.Wait() == nil && err == nil && len(data) > 0 && len(data) <= maxField*4 {
			return string(data), nil
		}
	}
	return "", errors.New("clipboard unavailable")
}

func (a *app) home() bool { return a.tab == newJob && !a.setup }

func (a *app) toLink() {
	a.tab = newJob
	a.setup = false
	a.typing = false
	a.notice = ""
	if a.opt.source == example {
		a.link.set("")
	} else if a.opt.source != "" {
		a.link.set(a.opt.source)
	}
	a.opt.source = ""
}

func (a *app) sample() {
	if a.cli != "" {
		return
	}
	a.opt.source = example
	a.opt.mode = 1
	a.opt.height = "1080"
	a.link.set("")
	a.setup = true
	a.typing = false
	a.pos[newJob] = 0
	a.notice = ""
}

func (a *app) proceed() {
	v := strings.TrimSpace(string(a.link.value))
	if v == "" {
		a.notice = "Paste a Spotify link first."
		return
	}
	if sourceKind(v) == "" || a.cli != "" && v == example {
		a.notice = "Use a Spotify URL, URI or existing list file."
		return
	}
	a.opt.source = v
	a.link.set(v)
	a.tab = newJob
	a.setup = true
	a.typing = false
	a.pos[newJob] = 0
	a.notice = ""
}

func (a *app) activeEditor() *editor {
	if a.dialog == "edit" {
		return &a.edit
	}
	if a.dialog == "" && a.home() {
		return &a.link
	}
	return nil
}

func (a *app) pasteText(s string) {
	ed := a.activeEditor()
	if ed == nil {
		return
	}
	s = strings.TrimSpace(s)
	if s == "" || strings.ContainsAny(s, "\r\n") || len([]rune(s)) > maxField {
		a.notice = "Paste a single line of up to 4096 characters."
		return
	}
	s = clean(s)
	if ed == &a.link {
		a.typing = true
		ed.set(s)
	} else {
		if len(ed.value)+len([]rune(s)) > maxField {
			a.notice = "Field too long."
			return
		}
		for _, r := range s {
			ed.key(tcell.KeyRune, r)
		}
	}
}

func (a *app) pasteButton() {
	if a.activeEditor() == nil {
		return
	}
	s, err := a.readClipboard()
	if err != nil {
		a.notice = "Paste in the terminal with Ctrl+Shift+V."
		if runtime.GOOS == "windows" {
			a.notice = "Use the terminal paste shortcut or Shift+Insert."
		}
		return
	}
	a.pasteText(s)
}

func (a *app) bracket(start bool) {
	a.paste = start
	if start {
		if a.dialog == "" && !a.home() && a.selected().kind == 'e' {
			a.change(1)
		}
		a.pasted = nil
	} else {
		if a.activeEditor() != nil {
			a.notice = ""
			a.pasteText(string(a.pasted))
		}
		a.pasted = nil
	}
}

func (a *app) editKey(k tcell.Key, r rune) {
	switch k {
	case tcell.KeyCtrlV:
		a.pasteButton()
	case tcell.KeyEnter:
		f := a.selected()
		v := strings.TrimSpace(string(a.edit.value))
		if a.applySpecialEdit(f.id, v) {
			return
		}
		if reason := validate(f.id, v); reason != "" {
			a.notice = reason
			return
		}
		if v == "" {
			switch f.id {
			case "pattern":
				v = template
			case "output":
				v = defaultFolder
			case "credentials":
				v = defaultCredentials
			}
		}
		*f.text = v
		a.dialog = ""
		a.edit = editor{}
		if a.job.picking || a.job.login != "" {
			a.tab = activity
		}
	default:
		if !a.edit.key(k, r) {
			a.notice = "Maximum field length is 4096 characters."
		}
	}
}
