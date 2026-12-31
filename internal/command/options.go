// Package command contains the contract shared by the CLI and the terminal UI.
package command

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const DefaultTemplate = "{artist}/{album}/{track} - {title}.{ext}"
const DefaultCredentials = ".spotify-credentials.json"
const DefaultFolder = "downloads"
const MaxWorkers = 3

var AudioQualities = []string{"best", "flac", "ogg320", "ogg160", "aac"}
var DuplicateModes = []string{"skip", "replace", "new"}

type Options struct {
	OutputDir, CredentialPath, Link, WVDPath                  string
	OnDuplicate, AudioQuality, OutputTemplate                 string
	UpdateManifest, DebugLog                                  string
	Concurrent, Limit, VideoQuality                           int
	SelectFormat, Video, VideoOnly, Lyrics, Subtitles, Verify bool
	Help, SelfTest, SelfUpdate, ShowVersion                   bool
}

func Defaults() Options {
	return Options{OutputDir: DefaultFolder, CredentialPath: DefaultCredentials, Concurrent: 2, OnDuplicate: DuplicateModes[0], AudioQuality: AudioQualities[0]}
}

func (o Options) Workers() int {
	if o.SelectFormat {
		return 1
	}
	if o.Concurrent == 0 {
		return Defaults().Concurrent
	}
	return o.Concurrent
}

func Positive(value string) (int, bool) {
	n, err := strconv.Atoi(value)
	return n, err == nil && n > 0
}

func ValidUpdateURL(u *url.URL) bool {
	if u == nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return false
	}
	return u.Scheme == "https" || u.Scheme == "http" && slices.Contains([]string{"127.0.0.1", "localhost", "::1"}, u.Hostname())
}

var knownPlaceholders = strings.NewReplacer("{artist}", "", "{album}", "", "{track}", "", "{title}", "", "{ext}", "", "{disc}", "")

func ValidTemplate(t string) bool {
	if t == "" || strings.HasPrefix(t, "/") || strings.HasPrefix(t, "\\") || filepath.IsAbs(t) || filepath.VolumeName(t) != "" || strings.Contains(t, ":") {
		return false
	}
	for _, part := range strings.Split(strings.ReplaceAll(t, "\\", "/"), "/") {
		if part == ".." {
			return false
		}
	}
	return !strings.ContainsAny(knownPlaceholders.Replace(t), "{}")
}

func (o Options) Validate() error {
	if !o.Help && !o.ShowVersion && !o.SelfTest && !o.SelfUpdate && o.Link == "" {
		return fmt.Errorf("Spotify link is required")
	}
	return o.ValidateSettings()
}

func (o Options) ValidateSettings() error {
	if o.Concurrent < 1 || o.Concurrent > MaxWorkers {
		return fmt.Errorf("--concurrent must be between 1 and %d", MaxWorkers)
	}
	if o.Limit < 0 || o.VideoQuality < 0 {
		return fmt.Errorf("limit and video height cannot be negative")
	}
	if !slices.Contains(DuplicateModes, o.OnDuplicate) {
		return fmt.Errorf("--on-duplicate expects skip, replace, or new")
	}
	if !slices.Contains(AudioQualities, o.AudioQuality) {
		return fmt.Errorf("unknown audio quality: %s", o.AudioQuality)
	}
	if o.Help || o.ShowVersion {
		return nil
	}
	if o.OutputTemplate != "" && !ValidTemplate(o.OutputTemplate) {
		return fmt.Errorf("use a relative output template with supported placeholders and no parent traversal")
	}
	if o.UpdateManifest != "" {
		u, err := url.Parse(o.UpdateManifest)
		if err != nil || !ValidUpdateURL(u) {
			return fmt.Errorf("use an HTTPS update manifest without embedded credentials")
		}
	}
	return o.ValidateDebugLog()
}

func (o Options) ValidateDebugLog() error {
	if o.DebugLog == "" {
		return nil
	}
	for _, p := range []string{o.CredentialPath, o.WVDPath, o.Link} {
		if sameFilePath(o.DebugLog, p) {
			return fmt.Errorf("debug log must not overwrite %s", p)
		}
	}
	return nil
}

func sameFilePath(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	x, e1 := filepath.Abs(a)
	y, e2 := filepath.Abs(b)
	if e1 == nil && e2 == nil && x == y {
		return true
	}
	fi, e1 := os.Stat(a)
	fj, e2 := os.Stat(b)
	return e1 == nil && e2 == nil && os.SameFile(fi, fj)
}

// Args returns distinct arguments for exec.Command, never a shell command.
func (o Options) Args() []string {
	var a []string
	add := func(flag, val string) {
		if val != "" {
			a = append(a, flag, val)
		}
	}
	if o.Help {
		return []string{"--help"}
	}
	if o.ShowVersion {
		return []string{"--version"}
	}
	add("--credentials", o.CredentialPath)
	if o.SelfUpdate {
		a = append(a, "--self-update")
		add("--update-manifest", o.UpdateManifest)
		return a
	}
	add("--debug-log", o.DebugLog)
	if o.SelfTest {
		a = append(a, "--self-test")
		if o.Link != "" {
			a = append(a, "--", o.Link)
		}
		return a
	}
	add("--output", o.OutputDir)
	add("--output-template", o.OutputTemplate)
	add("--concurrent", strconv.Itoa(o.Workers()))
	if o.Limit != 0 {
		add("--limit", strconv.Itoa(o.Limit))
	}
	add("--on-duplicate", o.OnDuplicate)
	if !o.VideoOnly {
		if o.SelectFormat {
			a = append(a, "--select")
		} else {
			add("--audio-quality", o.AudioQuality)
		}
		if o.Lyrics {
			a = append(a, "--lyrics")
		}
	}
	if o.Video || o.VideoOnly {
		if o.VideoOnly {
			a = append(a, "--video-only")
		} else {
			a = append(a, "--video")
		}
		if o.VideoQuality != 0 {
			add("--video-quality", strconv.Itoa(o.VideoQuality))
		}
		add("--wvd", o.WVDPath)
		if o.Subtitles {
			a = append(a, "--subtitles")
		}
	}
	if o.Verify {
		a = append(a, "--verify")
	}
	return append(a, "--", o.Link)
}
