package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	metadatapb "github.com/devgianlu/go-librespot/proto/spotify/metadata"
	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

func TestProfileCLIOverrides(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	t.Setenv("HOME", dir)
	save, err := parseArguments([]string{"--save-profile", "Phone", "--file-name", "title", "--folders", "none", "--output", "Mobile", "--compact", "--reduce-motion", "--select"})
	if err != nil {
		t.Fatal(err)
	}
	if err := save.runLocal(); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"--profile", "Phone", "--audio-quality", "ogg320", "--folders", "artist", "--preview"},
		{"--folders", "artist", "--audio-quality", "ogg320", "--profile", "Phone", "--preview"},
	} {
		got, err := parseArguments(args)
		if err != nil || got.SelectFormat || got.AudioQuality != "ogg320" || got.OutputDir != "Mobile" || got.OutputTemplate != "{artist}/{title}.{ext}" || !got.reduced || !got.compact {
			t.Fatalf("%+v %v", got, err)
		}
	}
	plain, err := parseArguments([]string{"--preview"})
	if err != nil || plain.Options != command.Defaults() {
		t.Fatal("CLI default drift")
	}
}

func TestCLIRejectsAmbiguousOptions(t *testing.T) {
	for _, args := range [][]string{
		{"--file-name", "wrong", "--preview"},
		{"--folder-template", "../", "--preview"},
		{"--output-template", "{title}", "--folders", "artist", "--preview"},
		{"--reset-settings", "--save-profile", "Phone"},
		{"--save-profile", "../Phone"},
		{"--list-profiles", "source"},
	} {
		if _, err := parseArguments(args); err == nil {
			t.Errorf("accepted %q", args)
		}
	}
}

func TestBatchReportsDistinctItems(t *testing.T) {
	c := command.Counts{Total: 6, Existing: 1}
	var payload bytes.Buffer
	r := reporter{structured: true, out: &payload}
	for _, err := range []error{nil, errDuplicate, fmt.Errorf("wrapped: %w", errRateLimited), errNotStarted} {
		addResult(&c, err)
		r.batch(c)
	}
	if c.Completed != 1 || c.Existing != 2 || c.Failed != 1 || c.Remaining() != 2 || c.Percent() != 66 {
		t.Fatal(c)
	}
	d := json.NewDecoder(&payload)
	for _, remaining := range []int{4, 3, 2, 2} {
		var ev command.Event
		if err := d.Decode(&ev); err != nil || ev.Kind != command.Batch || ev.Counts.Remaining() != remaining {
			t.Fatal(ev, err)
		}
	}
	initial := command.Counts{Total: 2, Existing: 2}
	if initial.Percent() != 100 {
		t.Fatal(initial)
	}
}

func TestFailureAdviceAndRedaction(t *testing.T) {
	err := errors.Join(fmt.Errorf("private https://example.org/song?token=redact-me"), fmt.Errorf("429: %w", errRateLimited))
	for _, structured := range []bool{false, true} {
		var output bytes.Buffer
		r := reporter{structured: structured, out: &output, errOut: &output}
		r.problem(err, false)
		if strings.Contains(output.String(), "redact-me") || !strings.Contains(output.String(), command.RateHint) {
			t.Fatal(output.String())
		}
		if !structured && strings.Contains(output.String(), "private") {
			t.Fatal("technical details visible by default")
		}
		if structured && !strings.Contains(output.String(), "detail") {
			t.Fatal("missing details")
		}
	}
}

func TestLosslessWarningOnlyAfterFailure(t *testing.T) {
	for _, structured := range []bool{false, true} {
		for _, tc := range []struct{ market, want string }{
			{"eg", "unavailable in Egypt"}, {"DE", "registered in Germany"},
			{"", command.LosslessHint}, {"123", command.LosslessHint}, {"ZZ", command.LosslessHint},
		} {
			var out bytes.Buffer
			r := reporter{structured: structured, out: &out}
			r.setMarket(tc.market)
			if out.Len() != 0 {
				t.Fatal("account country alone triggered a warning")
			}
			r.noLossless("No FLAC offered.")
			r.noLossless("Another unavailable track.")
			r.setMarket(tc.market)
			got := out.String()
			if strings.Count(got, "\n") != 1 || !strings.Contains(got, tc.want) || strings.Contains(got, "Another") || strings.Contains(got, "saved") {
				t.Fatal(got)
			}
			if structured {
				var ev command.Event
				if err := json.Unmarshal(out.Bytes(), &ev); err != nil || ev.Kind != command.Warning {
					t.Fatal(ev, err)
				}
			} else if !strings.HasPrefix(got, "Warning: ") {
				t.Fatal(got)
			}
		}
	}
}

func TestLateAccountCountryAndConcurrentWorkers(t *testing.T) {
	var out bytes.Buffer
	r := reporter{out: &out}
	r.noLossless("No FLAC offered.")
	if !strings.Contains(out.String(), command.LosslessHint) {
		t.Fatal(out.String())
	}
	for _, code := range []string{"ZZ", "1Z", "EGX", "eg\n", "ıQ"} {
		r.setMarket(code)
	}
	var workers sync.WaitGroup
	for range 16 {
		workers.Go(func() { r.setMarket("eg") })
		workers.Go(func() { r.noLossless("Another unavailable track.") })
	}
	workers.Wait()
	if strings.Count(out.String(), "Egypt") != 1 || strings.Count(out.String(), "Warning: ") != 2 {
		t.Fatal(out.String())
	}
}

func TestNoCountryDiagnosisForOtherErrors(t *testing.T) {
	for _, err := range []error{errRateLimited, context.Canceled, os.ErrPermission, &net.DNSError{Err: "offline"}} {
		var out bytes.Buffer
		r := reporter{out: &out, errOut: &out}
		r.setMarket("EG")
		r.problem(err, false)
		if strings.Contains(out.String(), "Egypt") || strings.Contains(out.String(), "saved") || strings.Contains(out.String(), "switched") {
			t.Fatal(out.String())
		}
	}
}

func TestLosslessPreferenceAndManualChoices(t *testing.T) {
	ogg := candidate(metadatapb.AudioFile_OGG_VORBIS_320)
	flac := candidate(metadatapb.AudioFile_FLAC_FLAC)
	for _, tc := range []struct {
		quality, kind         string
		manual                bool
		wantQuality, fallback string
	}{
		{"best", "track", false, "best", "Ogg Vorbis 320 kb/s"},
		{"flac", "track", false, "best", "Ogg Vorbis 320 kb/s"},
		{"best", "episode", false, "best", ""},
		{"flac", "episode", false, "flac", ""},
		{"flac", "track", true, "flac", ""},
		{"best", "track", true, "best", ""},
		{"ogg320", "track", false, "ogg320", ""},
		{"ogg160", "track", false, "ogg160", ""},
		{"aac", "track", false, "aac", ""},
	} {
		opts := cliOptions{Options: command.Options{AudioQuality: tc.quality, SelectFormat: tc.manual}}
		if got := opts.preferredQuality(tc.kind); got != tc.wantQuality {
			t.Errorf("%+v got quality %s", tc, got)
		}
		if got := opts.fallbackFormat(tc.kind, ogg); got != tc.fallback {
			t.Errorf("%+v got fallback %q", tc, got)
		}
		if got := opts.fallbackFormat(tc.kind, flac); got != "" {
			t.Errorf("FLAC reported as a downgrade: %s", got)
		}
	}
}

func TestLosslessFallbackReportedOnlyAfterSave(t *testing.T) {
	for _, structured := range []bool{false, true} {
		var out bytes.Buffer
		r := reporter{out: &out, structured: structured}
		r.setMarket("EG")
		r.noLossless("Spotify offered no FLAC for this track.")
		opts := cliOptions{Options: command.Options{AudioQuality: "flac"}}
		files := audioCandidates(allCandidates(), opts.preferredQuality("track"))
		if len(files) < 3 || !matchesAudioQuality(files[0].File.GetFormat(), "flac") {
			t.Fatal("listed country must not remove FLAC")
		}
		offers := audioCandidates(files[2:], opts.preferredQuality("track"))
		fallback := opts.fallbackFormat("track", offers[0])
		path := filepath.Join(t.TempDir(), "Example.ogg")
		part := path + ".part"
		if err := finishAudioFile(part, path, fallback, &r); err == nil || strings.Contains(out.String(), "saved") {
			t.Fatal("reported success on rename failure")
		}
		if err := os.WriteFile(part, []byte("offline fixture"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := finishAudioFile(part, path, fallback, &r); err != nil {
			t.Fatal(err)
		}
		if data, err := os.ReadFile(path); err != nil || string(data) != "offline fixture" {
			t.Fatal("missing final file", err)
		}
		if structured {
			var warning, saved command.Event
			dec := json.NewDecoder(&out)
			if dec.Decode(&warning) != nil || dec.Decode(&saved) != nil || warning.Kind != command.Warning || !strings.Contains(warning.Text, "Egypt") || saved.Kind != command.AudioSaved || saved.Path != path || !strings.Contains(saved.Text, "Ogg Vorbis 320 kb/s") {
				t.Fatal(warning, saved)
			}
		} else {
			for _, text := range []string{"Egypt", "Automatically switched to Ogg Vorbis 320 kb/s", "saved the file", path} {
				if !strings.Contains(out.String(), text) {
					t.Fatal(out.String())
				}
			}
		}
	}
}
