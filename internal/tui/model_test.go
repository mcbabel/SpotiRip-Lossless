package tui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const exampleID = "0123456789abcdefghijkL"

func TestSources(t *testing.T) {
	for _, k := range kinds {
		for _, s := range []string{"spotify:" + k + ":" + exampleID, "https://open.spotify.com/intl-de/" + k + "/" + exampleID + "?si=demo", "https://open.spotify.com/" + k + "/" + exampleID} {
			if sourceKind(s) != k {
				t.Errorf("%s refused", s)
			}
		}
	}
	for _, s := range []string{"https://user@open.spotify.com/track/" + exampleID, "https://open.spotify.com.example.com/track/" + exampleID, "spotify:episode:test", "spotify:user:" + exampleID, "--version"} {
		if sourceKind(s) != "" {
			t.Error(s)
		}
	}
	path := filepath.Join(t.TempDir(), "list with spaces.txt")
	if err := os.WriteFile(path, []byte(example), 0600); err != nil {
		t.Fatal(err)
	}
	if sourceKind(path) != "link list" {
		t.Error("list")
	}
}

func TestValidate(t *testing.T) {
	for _, v := range []string{"../a", "/absolute", "{foo}", "{album/track}", "x\\..\\track", "C:\\music\\track"} {
		if validate("pattern", v) == "" {
			t.Error(v)
		}
	}
	for _, v := range []string{"{disc}/" + template, "{artist} - {title}", ""} {
		if validate("pattern", v) != "" {
			t.Error(v)
		}
	}
	for _, v := range []string{"-1", "0", "2.5", "x"} {
		if validate("limit", v) == "" || validate("height", v) == "" {
			t.Error(v)
		}
	}
	for _, v := range []string{"http://example.org/a", "https://user:pass@example.org/m", "file:///tmp/x"} {
		if validate("manifest", v) == "" {
			t.Error(v)
		}
	}
	for _, v := range []string{"https://example.org/m", "http://127.0.0.1:8080/m", ""} {
		if validate("manifest", v) != "" {
			t.Error(v)
		}
	}
}

func TestArguments(t *testing.T) {
	o := defaults()
	o.source = "spotify:track:" + exampleID
	o.output = "folder with spaces"
	o.mode = 1
	o.quality = 2
	o.wvd = "file.wvd"
	o.verify = true
	o.lyrics = true
	o.subtitles = true
	o.debug = "debug.log"
	o.height = "720"
	o.limit = "8"
	o.duplicate = 2
	want := []string{"--credentials", defaultCredentials, "--debug-log", "debug.log", "--output", o.output, "--output-template", template, "--concurrent", "2", "--limit", "8", "--on-duplicate", "new", "--audio-quality", "ogg320", "--lyrics", "--video", "--video-quality", "720", "--wvd", "file.wvd", "--subtitles", "--verify", "--", o.source}
	if got := o.request(transfer).Args(); !slices.Equal(want, got) {
		t.Fatal(got)
	}
	o.choose = true
	args := o.request(transfer).Args()
	if !contains(args, "--select") || contains(args, "--audio-quality") || !strings.Contains(strings.Join(args, " "), "--concurrent 1 ") {
		t.Fatal(args)
	}
	o.mode = 2
	o.source = "spotify:episode:" + exampleID
	args = o.request(transfer).Args()
	for _, x := range []string{"--select", "--lyrics", "--wvd", "--audio-quality", "--video"} {
		if contains(args, x) {
			t.Fatal(x, args)
		}
	}
	if !contains(args, "--video-only") || !contains(args, "--subtitles") {
		t.Fatal(args)
	}
	o.manifest = "https://example.com/manifest"
	if args = o.request(update).Args(); !slices.Equal(args, []string{"--credentials", defaultCredentials, "--self-update", "--update-manifest", o.manifest}) {
		t.Error(args)
	}
	if args = o.request(version).Args(); !slices.Equal(args, []string{"--version"}) {
		t.Error(args)
	}
	if args = o.request(diagnostic).Args(); !contains(args, "--self-test") || contains(args, o.source) {
		t.Error(args)
	}
	o.source = "spotify:track:" + exampleID
	if !contains(o.request(diagnostic).Args(), o.source) {
		t.Error("no track")
	}
}

func TestHiddenSettings(t *testing.T) {
	a := newApp("")
	a.more = true
	a.opt.source = "spotify:episode:" + exampleID
	for _, r := range a.rows() {
		if r.id == "lyrics" {
			t.Fatal("lyrics for episode")
		}
	}
	a.opt.mode = 2
	for _, r := range a.rows() {
		if r.id == "choose" || r.id == "quality" {
			t.Error(r.id)
		}
	}
}
