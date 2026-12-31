package main

import (
	"testing"

	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

func TestSharedArguments(t *testing.T) {
	job := command.Defaults()
	job.Link = "-my list.txt"
	job.OutputDir = "music with spaces"
	job.OutputTemplate = "{disc}/{track} - {title}.{ext}"
	job.Concurrent = command.MaxWorkers
	job.Video, job.Subtitles, job.Lyrics, job.Verify = true, true, true, true
	job.VideoQuality = 720
	job.AudioQuality = "ogg320"
	job.OnDuplicate = "new"
	job.Limit = 8
	job.DebugLog = "debug.log"
	job.CredentialPath = "folder with spaces/login.json"
	job.WVDPath = "external.wvd"

	manual := job
	manual.AudioQuality = command.Defaults().AudioQuality
	manual.SelectFormat = true
	manual.Concurrent = 1
	update := command.Defaults()
	update.SelfUpdate = true
	update.UpdateManifest = "https://example.com/update.json"
	version := command.Defaults()
	version.ShowVersion = true
	diagnostic := command.Defaults()
	diagnostic.SelfTest = true
	diagnostic.Link = "spotify:track:0123456789abcdefghijkL"

	for _, want := range []command.Options{job, manual, update, version, diagnostic} {
		args := want.Args()
		got, err := parseArguments(args)
		if err != nil || got.Options != want {
			t.Errorf("%q => %+v, %v, want %+v", args, got.Options, err, want)
		}
	}
}

func TestSharedValidation(t *testing.T) {
	for _, args := range [][]string{
		{"--concurrent", "4", "links.txt"},
		{"--output-template", "../{title}", "links.txt"},
		{"--output-template", "{unknown}", "links.txt"},
		{"--update", "--update-manifest", "http://example.org/manifest"},
		{"--debug-log", "settings", "--credentials", "./settings", "links.txt"},
	} {
		if _, err := parseArguments(args); err == nil {
			t.Errorf("accepted %q", args)
		}
	}
}
