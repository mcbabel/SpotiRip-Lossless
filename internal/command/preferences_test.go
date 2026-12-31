package command

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func profileHome(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	t.Setenv("HOME", dir)
}

func TestIndependentNamingPresets(t *testing.T) {
	for _, dir := range Folders {
		for _, file := range FileNames {
			a, err := ChangePart("", file.Key, false, false)
			if err != nil {
				t.Fatal(err)
			}
			b, err := ChangePart(a, dir.Key, true, false)
			if err != nil {
				t.Fatal(err)
			}
			folder, name := TemplateParts(b)
			if folder != dir.Pattern || name != file.Pattern || !ValidTemplate(b) {
				t.Errorf("unexpected template %q", b)
			}
			c, _ := ChangePart("", dir.Key, true, false)
			d, _ := ChangePart(c, file.Key, false, false)
			if b != d {
				t.Fatal("order changed output")
			}
		}
	}
	if got := ExamplePath("music", "{title}.{ext}", "ogg"); got != filepath.Join("music", "Low Tide.ogg") {
		t.Fatal(got)
	}
	v, err := ChangePart("", "{artist}/{disc}", true, true)
	if err != nil {
		t.Fatal(err)
	}
	v, err = ChangePart(v, "{track}_{title}", false, true)
	if err != nil || v != "{artist}/{disc}/{track}_{title}" {
		t.Fatal(v, err)
	}
	for _, part := range []string{"{fake}", "..", "../bad", "/tmp", "C:\\temp", "a/b", "a\\b", ""} {
		if _, err := ChangePart(v, part, false, true); err == nil {
			t.Fatalf("invalid filename %q", part)
		}
	}
}

func TestPreferencesRoundTripAndPrivacy(t *testing.T) {
	profileHome(t)
	o := Defaults()
	o.Link = "private-source"
	o.OutputDir = "My files"
	o.DebugLog = "private-log"
	o.WVDPath = "private-device"
	o.CredentialPath = "private-credential"
	o.UpdateManifest = "https://private-url.example"
	o.OnDuplicate = "new"
	o.AudioQuality = "ogg320"
	o.Lyrics = true
	o.SelectFormat = true
	p := o.Profile(true, true)
	for _, name := range []string{"Music Library", "default"} {
		if err := SaveProfile(name, p); err != nil {
			t.Fatal(err)
		}
		path, _ := profilePath(name)
		data, err := os.ReadFile(path)
		if err != nil || strings.Contains(string(data), "private-") {
			t.Fatal("unexpected profile contents")
		}
		got, err := LoadProfile(name)
		if err != nil || got != p || got.Options().Lyrics {
			t.Fatal(got, err)
		}
	}
	if err := ResetSettings(); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadProfile("default"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	names, err := ListProfiles()
	if err != nil || !slices.Equal(names, []string{"Music Library"}) {
		t.Fatal(names, err)
	}
}

func TestInvalidProfiles(t *testing.T) {
	profileHome(t)
	p := Defaults().Profile(false, false)
	for _, name := range []string{"", "..", "../test", "/tmp", "space ", "Default", "x\n", "A\\B"} {
		if err := SaveProfile(name, p); err == nil {
			t.Fatal(name)
		}
	}
	if err := SaveProfile("Phone", p); err != nil {
		t.Fatal(err)
	}
	p.Pattern = "../unsafe"
	if err := SaveProfile("Phone", p); err == nil {
		t.Fatal("invalid output accepted")
	}
	if got, err := LoadProfile("Phone"); err != nil || got.Pattern != DefaultTemplate {
		t.Fatal("last valid settings lost")
	}
	path, _ := profilePath("Phone")
	for _, data := range []string{"{", "{}", "{\"quality\":\"other\"}"} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadProfile("Phone"); err == nil {
			t.Fatal("invalid profile loaded")
		}
	}
}

func TestChecks(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	o := Defaults()
	o.AudioQuality = "flac"
	if !slices.Contains(o.Checks("episode"), EpisodeHint) {
		t.Fatal("no episode warning")
	}
	if slices.Contains(o.Checks("track"), LosslessHint) {
		t.Fatal("FLAC has not failed yet")
	}
	o.Video = true
	o.Verify = true
	notes := strings.Join(o.Checks("track"), " ")
	for _, part := range []string{"device file", "ffmpeg", "ffprobe"} {
		if !strings.Contains(notes, part) {
			t.Fatal(notes)
		}
	}
	o.VideoOnly = true
	if slices.Contains(o.Checks("episode"), EpisodeHint) {
		t.Fatal("audio-only warning on video job")
	}
	if err := OpenFolder(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("missing folder")
	}
}
