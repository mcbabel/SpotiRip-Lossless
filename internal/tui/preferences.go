package tui

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

func (a *app) profile() command.Profile {
	o := a.opt
	return command.Profile{
		Output: o.output, Pattern: o.pattern, Quality: command.AudioQualities[o.quality],
		Duplicate: command.DuplicateModes[o.duplicate], Workers: o.workers,
		Reduced: a.reduced, Compact: a.compact, SelectFormat: o.choose,
	}
}

func (a *app) applyProfile(name string, p command.Profile) {
	a.activeProfile = name
	a.opt.output, a.opt.pattern = p.Output, p.Pattern
	a.opt.quality = slices.Index(command.AudioQualities, p.Quality)
	a.opt.duplicate = slices.Index(command.DuplicateModes, p.Duplicate)
	a.opt.workers = p.Workers
	a.opt.choose = p.SelectFormat
	a.reduced, a.compact = p.Reduced, p.Compact
}

func (a *app) loadStartup() {
	if a.cli == "" {
		return
	}
	p, err := command.LoadProfile("default")
	if err == nil {
		a.applyProfile("default", p)
	} else if !errors.Is(err, os.ErrNotExist) {
		a.notice = "Could not read startup settings. Check Profiles in System."
	}
}

func (a *app) profileRow() row {
	name := a.activeProfile
	if name == "" {
		name = "Session"
	}
	values := []string{"Save as a new profile…", "Save as startup defaults", "Reset startup defaults"}
	for _, v := range a.names {
		values = append(values, "Load  ·  "+v)
	}
	return row{id: "profiles", kind: 'c', label: "Profiles", value: name, values: values, hint: "Save these preferences, reset defaults or load a profile."}
}

func (a *app) loadNames() error {
	if a.cli != "" {
		names, err := command.ListProfiles()
		if err != nil {
			return err
		}
		a.names = names
	} else {
		a.names = nil
		for name := range a.demoProfiles {
			a.names = append(a.names, name)
		}
		slices.Sort(a.names)
	}
	return nil
}

func (a *app) selectProfile(i int) {
	a.dialog = ""
	switch i {
	case 0:
		a.edit.set("")
		a.dialog = "edit"
	case 1:
		a.pendingProfile = "default"
		a.dialog = "confirmPrefs"
	case 2:
		a.pendingProfile = ""
		a.dialog = "confirmPrefs"
	default:
		name := a.names[i-3]
		p := a.demoProfiles[name]
		if a.cli != "" {
			var err error
			p, err = command.LoadProfile(name)
			if err != nil {
				a.notice = "Could not load profile. " + clean(err.Error())
				return
			}
		}
		a.applyProfile(name, p)
		a.notice = "Loaded " + name + ". Review your file settings before starting."
	}
}

func (a *app) savePreferences() {
	name := a.pendingProfile
	reset := name == ""
	if reset {
		name = "default"
	}
	p := a.profile()
	var err error
	if a.cli == "" {
		if reset {
			delete(a.demoProfiles, name)
		} else {
			if a.demoProfiles == nil {
				a.demoProfiles = map[string]command.Profile{}
			}
			a.demoProfiles[name] = p
		}
	} else if reset {
		err = command.ResetSettings()
	} else {
		err = command.SaveProfile(name, p)
	}
	a.dialog = ""
	if err != nil {
		a.notice = "Could not save. " + clean(err.Error())
		return
	}
	if reset {
		a.applyProfile("", command.Defaults().Profile(false, false))
		a.notice = "Startup defaults reset. Named profiles kept."
	} else {
		a.activeProfile = name
		a.notice = "Saved " + name + "."
	}
	if a.cli == "" {
		a.notice += " Demo only, no files written."
	}
}

func (a *app) confirmPreferences(c canvas, p, y, n int) {
	title, body, action := "Save profile  /  "+a.pendingProfile, "Saves folder, naming, audio quality, duplicate handling, workers and display. No links or sign-in data.", "Save"
	if a.pendingProfile == "" {
		title, body, action = "Reset startup preferences?", "Restore the original file, quality and display settings now and on next start. Named profiles and files stay in place.", "Reset"
	} else if a.pendingProfile == "default" {
		title = "Use on next start?"
		body += " Replaces the startup defaults."
	} else if slices.ContainsFunc(a.names, func(v string) bool { return strings.EqualFold(v, a.pendingProfile) }) {
		title = "Replace profile  /  " + a.pendingProfile + "?"
		action = "Replace"
	}
	if a.cli == "" {
		body = "Demo only. " + body
	}
	c.bold(p, y, n, title, mint)
	c.wrap(p, y+2, n, body, ink, 5)
	c.keyButton("cancel", p, c.h-2, "Cancel", false, tcell.KeyEsc)
	c.keyButton("confirm:prefs", p+n-width(action)-4, c.h-2, action, true, tcell.KeyEnter)
}

func (o options) patternRow(folder bool) row {
	dir, name := command.TemplateParts(o.pattern)
	presets, id, label, current := command.FileNames, "naming", "File naming", name
	if folder {
		presets, id, label, current = command.Folders, "folders", "Folder structure", dir
	}
	index := len(presets)
	labels := make([]string, 0, index+1)
	for i, p := range presets {
		labels = append(labels, p.Label)
		if p.Pattern == current {
			index = i
		}
	}
	labels = append(labels, "Custom…")
	return choice(id, label, &index, labels, "Choose a preset or edit just this part with Custom.")
}

func (a *app) choosePart(r row, index int) {
	folder := r.id == "folders"
	presets := command.FileNames
	dir, name := command.TemplateParts(a.opt.pattern)
	if folder {
		presets = command.Folders
		name = dir
	}
	if index == len(presets) {
		a.dialog = "edit"
		a.edit.set(name)
		return
	}
	result, err := command.ChangePart(a.opt.pattern, presets[index].Key, folder, false)
	if err != nil {
		a.notice = err.Error()
		return
	}
	a.opt.pattern = result
	a.dialog = ""
}

func (a *app) applySpecialEdit(id, value string) bool {
	switch id {
	case "profiles":
		if err := command.CheckProfileName(value); err != nil {
			a.notice = err.Error()
			return true
		}
		a.pendingProfile = value
		a.dialog = "confirmPrefs"
	case "naming", "folders":
		pattern, err := command.ChangePart(a.opt.pattern, value, id == "folders", true)
		if err != nil {
			a.notice = err.Error()
			return true
		}
		a.opt.pattern = pattern
		a.dialog = ""
	default:
		return false
	}
	a.edit = editor{}
	return true
}

func (o options) episodeFLAC() bool {
	return o.audio() && !o.manual() && command.AudioQualities[o.quality] == "flac" && sourceKind(o.source) == "episode"
}

func (o options) samplePath() string {
	if o.episodeFLAC() {
		return "No podcast FLAC. Choose Best available or OGG."
	}
	if !o.audio() {
		return o.filePreview("mp4")
	}
	return o.filePreview(o.extension())
}

func previewText(o options, n int) string {
	path := o.samplePath()
	if width(path) > n {
		return runewidth.TruncateLeft(path, width(path)-n+1, "…")
	}
	return path
}

func (a *app) choicePreview(c canvas, p, n, y int, r row) {
	o := a.opt
	switch r.id {
	case "naming", "folders":
		folder := r.id == "folders"
		presets := command.FileNames
		if folder {
			presets = command.Folders
		}
		if a.menuIndex == len(presets) {
			c.text(p, y, n, "Edit a pattern using {artist}, {title} and more.", muted)
			return
		}
		o.pattern, _ = command.ChangePart(o.pattern, presets[a.menuIndex].Key, folder, false)
		c.text(p, y, 8, "Example", muted)
		c.text(p+9, y, n-9, previewText(o, n-9), mint)
	case "quality":
		if a.menuIndex == 1 && sourceKind(o.source) == "episode" {
			c.text(p, y, n, "No podcast FLAC. Choose Best available or OGG.", gold)
		} else if n >= 76 {
			c.text(p, y, n, "Lossless depends on the track, plan and region.", muted)
		} else {
			c.text(p, y, n, command.QualityHints[a.menuIndex], muted)
		}
	case "profiles":
		if a.cli == "" {
			c.text(p, y, n, "Demo profiles last until you quit.", gold)
		} else {
			c.text(p, y, n, "Only startup defaults load automatically.", muted)
		}
	}
}

func (a *app) choiceLine(c canvas, x, y, n int, r row, i, current int, label string) {
	over := c.area(fmt.Sprintf("choice:%d", i), x, y, n, 1, func() { a.choose(i) })
	back, fg, secondary := panel, ink, muted
	if over {
		back = hoverBG
	}
	selected := i == a.menuIndex
	if selected {
		back, fg, secondary = mint, bg, bg
	}
	c.fill(x, y, n, 1, back)
	if i == current {
		c.put(x+1, y, 1, "✓", style(fg, back))
	}
	var example string
	switch r.id {
	case "naming":
		if i < len(command.FileNames) && !a.opt.episodeFLAC() {
			ext := a.opt.extension()
			if !a.opt.audio() {
				ext = "mp4"
			}
			example = command.ExamplePath("", command.FileNames[i].Pattern, ext)
		}
	case "folders":
		if i < len(command.Folders) {
			example = strings.NewReplacer("{artist}", "Lea North", "{album}", "Relay").Replace(command.Folders[i].Pattern)
			if example == "" {
				example = "Save folder only"
			}
		}
	case "quality":
		if n >= 76 {
			example = command.QualityHints[i]
		} else {
			example = []string{"Automatic", "Lossless", "High quality", "Smaller files", "Low bitrate"}[i]
		}
	}
	c.put(x+3, y, n-4, label, style(fg, back).Bold(selected))
	if example != "" {
		c.put(x+25, y, n-26, example, style(secondary, back))
	}
}
