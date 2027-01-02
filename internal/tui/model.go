package tui

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

const (
	newJob = iota
	files
	activity
	system
)

var tabs = []string{"New job", "Files", "Activity", "System"}

const example = "spotify:playlist:0000000000000000000001"
const defaultFolder = command.DefaultFolder
const template = command.DefaultTemplate
const defaultCredentials = command.DefaultCredentials

var kinds = []string{"track", "episode", "album", "artist", "playlist"}
var idPattern = regexp.MustCompile("^[0-9A-Za-z]{22}$")

type options struct {
	source, output, pattern, wvd, credentials, debug, manifest string
	mode, quality, duplicate, workers                          int
	height, limit                                              string
	choose, lyrics, subtitles, verify                          bool
}

func defaults() options {
	opts := command.Defaults()
	return options{output: opts.OutputDir, pattern: template, credentials: opts.CredentialPath, workers: opts.Concurrent}
}

var modes = []string{"Audio", "Audio + video", "Video only"}
var qualities = []string{"Best available", "FLAC", "OGG 320", "OGG 160", "AAC 24"}

var duplicates = []string{"Skip existing", "Replace", "Keep both"}

func (o options) audio() bool { return o.mode != 2 }

func (o options) video() bool { return o.mode != 0 }

func (o options) manual() bool { return o.audio() && o.choose }

func (o options) parallel() int {
	return command.Options{SelectFormat: o.manual(), Concurrent: o.workers}.Workers()
}

func (o options) format() string {
	if o.manual() {
		return "Ask per item"
	}
	return qualities[o.quality]
}

func (o options) resolution() string {
	if o.height == "" {
		return "Best available"
	}
	return "Up to " + o.height + "p"
}

func (o options) filePreview(ext string) string {
	return command.ExamplePath(o.output, o.pattern, ext)
}

func sourceKind(s string) string {
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "spotify:") {
		p := strings.Split(s, ":")
		if len(p) == 3 && contains(kinds, p[1]) && idPattern.MatchString(p[2]) {
			return p[1]
		}
		return ""
	}
	if strings.Contains(s, "://") {
		u, err := url.Parse(s)
		if err != nil || u.Scheme != "https" || u.Host != "open.spotify.com" || u.User != nil {
			return ""
		}
		p := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(p) == 3 && strings.HasPrefix(p[0], "intl-") {
			p = p[1:]
		}
		if len(p) == 2 && contains(kinds, p[0]) && idPattern.MatchString(p[1]) {
			return p[0]
		}
		return ""
	}
	if f, err := os.Stat(s); err == nil && f.Mode().IsRegular() {
		return "link list"
	}
	return ""
}

func contains(items []string, name string) bool {
	for _, x := range items {
		if x == name {
			return true
		}
	}
	return false
}

func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf) {
			return -1
		}
		return r
	}, s)
}

type task string

const (
	transfer   task = "Start job"
	diagnostic task = "Run self-test"
	update     task = "Update SpotiRip"
	version    task = "Check version"
)

// Convert the form's display values once. Both views use the same job
// defaults and validation, even when controls are hidden for this source.
func (o options) request(t task) command.Options {
	req := command.Defaults()
	if t == version {
		req.ShowVersion = true
		return req
	}
	req.CredentialPath = o.credentials
	if t == update {
		req.SelfUpdate = true
		req.UpdateManifest = o.manifest
		return req
	}
	req.DebugLog = o.debug
	kind := sourceKind(o.source)
	if t == diagnostic {
		req.SelfTest = true
		if kind == "track" {
			req.Link = o.source
		}
		return req
	}
	req.Link = o.source
	req.OutputDir = o.output
	req.OutputTemplate = o.pattern
	req.Concurrent = o.parallel()
	req.Limit, _ = strconv.Atoi(o.limit)
	req.OnDuplicate = command.DuplicateModes[o.duplicate]
	req.Video, req.VideoOnly = o.video(), !o.audio()
	req.SelectFormat = o.manual()
	if o.audio() && !o.manual() {
		req.AudioQuality = command.AudioQualities[o.quality]
	}
	req.Lyrics = o.audio() && o.lyrics && kind != "episode"
	if o.video() {
		req.VideoQuality, _ = strconv.Atoi(o.height)
		req.Subtitles = o.subtitles
		if kind != "episode" {
			req.WVDPath = o.wvd
		}
	}
	req.Verify = o.verify
	return req
}

type row struct {
	id, label, value, hint string
	kind                   byte
	text                   *string
	toggle                 *bool
	choice                 *int
	values                 []string
	action                 task
	disabled               bool
}

func field(id, label string, p *string, placeholder, hint string) row {
	v := *p
	if v == "" {
		v = placeholder
	}
	return row{id: id, label: label, value: v, text: p, kind: 'e', hint: hint}
}

func choice(id, label string, p *int, values []string, hint string) row {
	return row{id: id, label: label, value: values[*p], kind: 'c', choice: p, values: values, hint: hint}
}

func toggle(id, label string, p *bool, hint string) row {
	v := "[ ] Off"
	if *p {
		v = "[x] On"
	}
	return row{id: id, label: label, value: v, kind: 't', toggle: p, hint: hint}
}

func button(t task, hint string) row {
	return row{id: string(t), label: string(t), kind: 'b', action: t, hint: hint}
}

func (a *app) rows() []row {
	o := &a.opt
	switch a.tab {
	case newJob:
		rows := []row{
			choice("mode", "Save as", &o.mode, modes, "Choose one output or save audio and video separately."),
		}
		if o.audio() {
			if o.manual() {
				rows = append(rows, row{id: "manual", label: "Audio quality", value: "Ask per item", kind: 't', toggle: &o.choose, hint: "Turn off manual selection to choose a fixed quality."})
			} else {
				rows = append(rows, choice("quality", "Audio quality", &o.quality, qualities, command.QualityHints[o.quality]))
			}
		}
		if o.video() {
			rows = append(rows, field("height", "Max video height", &o.height, "Automatic", "Enter a height in pixels, e.g. 1080. Clear for best."))
		}
		label := "More options"
		if a.more {
			label = "Fewer options"
		}
		rows = append(rows, row{id: "more", label: label, kind: 't', toggle: &a.more, hint: "Format selection, extras and file verification."})
		if a.more {
			if o.audio() {
				rows = append(rows, toggle("choose", "Pick each format", &o.choose, "Choose a format per item. Uses one worker."))
				if sourceKind(o.source) != "episode" {
					rows = append(rows, toggle("lyrics", "Lyrics", &o.lyrics, "Use Spotify for synced or plain lyrics on music tracks."))
				}
			}
			if o.video() {
				rows = append(rows, toggle("subtitles", "Subtitles", &o.subtitles, "Embed available video subtitles."))
			}
			rows = append(rows, toggle("verify", "Verify output", &o.verify, "Check each completed file with FFprobe and a full decode."))
		}
		return rows
	case files:
		workers := row{id: "workers", label: "Parallel jobs", value: strconv.Itoa(o.parallel()), kind: 'n', hint: fmt.Sprintf("Run 1 to %d jobs at once. The default is %d.", command.MaxWorkers, command.Defaults().Concurrent)}
		if o.manual() {
			workers.value = "1 · Manual choice"
			workers.disabled = true
			workers.hint = "Turn off Pick each format in New job to change this."
		}
		return []row{
			field("output", "Save folder", &o.output, defaultFolder, "Relative paths start in the working directory."),
			o.patternRow(false), o.patternRow(true),
			choice("duplicate", "If file exists", &o.duplicate, duplicates, "Check audio and video separately. Keep both adds a number."),
			workers,
			field("limit", "Item limit", &o.limit, "No limit", "Counts distinct items. Repeats stay in the playlist."),
		}
	case system:
		return []row{
			a.profileRow(),
			toggle("compact", "Compact layout", &a.compact, "Use a single column even on wide screens."),
			field("credentials", "Login file", &o.credentials, "Default", "File location only. The CLI handles sign-in on first use."),
			field("wvd", "Video device file", &o.wvd, "Not set", "Optional .wvd for music videos. Episodes do not need it."),
			field("debug", "Debug log", &o.debug, "Off", "Optional log path. Existing log contents will be replaced."),
			field("manifest", "Update manifest", &o.manifest, "CLI default", "Use a trusted HTTPS manifest or leave empty for the saved URL."),
			button(diagnostic, "Test sign-in and the CLI with the selected track or the default."),
			button(version, "Read the version of SpotiRip."),
			button(update, "Review and confirm before replacing SpotiRip. A backup is kept."),
			{id: "motion", kind: 't', label: "Reduce motion", toggle: &a.reduced, value: map[bool]string{true: "[x] On", false: "[ ] Off"}[a.reduced], hint: "Keep the animated activity indicator still."},
		}
	}
	return nil
}

func validate(id, v string) string {
	switch id {
	case "height", "limit":
		if _, ok := command.Positive(v); v != "" && !ok {
			return "Use a positive whole number or clear the field."
		}
	case "pattern":
		if v != "" && !command.ValidTemplate(v) {
			return "Use a relative template with supported placeholders. No .."
		}
	case "source":
		if v != "" && sourceKind(v) == "" {
			return "Paste an open.spotify.com link, Spotify URI or existing list file."
		}
	case "manifest":
		if v == "" {
			return ""
		}
		u, err := url.Parse(v)
		if err != nil || !command.ValidUpdateURL(u) {
			return "Use a trusted HTTPS URL without embedded credentials."
		}
	case "wvd":
		if v != "" && !strings.EqualFold(filepath.Ext(v), ".wvd") {
			return "Choose a .wvd file or clear the field."
		}
	}
	return ""
}

func (o options) detail() string {
	var parts []string
	if o.audio() {
		parts = append(parts, o.format())
	}
	if o.video() {
		parts = append(parts, "MP4")
	}
	return fmt.Sprintf("%s  /  %s", strings.Join(parts, " + "), duplicates[o.duplicate])
}
