package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

// On music jobs the FLAC preset uses the existing FLAC-first ranking.
// Manual picks, explicit lossy presets and podcasts retain their own rules.
func (o cliOptions) preferredQuality(kind string) string {
	if kind == "track" && !o.SelectFormat && o.AudioQuality == "flac" {
		return "best"
	}
	return o.AudioQuality
}

func (o cliOptions) localAction() bool {
	return o.list || o.reset || o.preview || o.openFolder || o.saveProfile != ""
}

func (o cliOptions) runLocal() error {
	switch {
	case o.list:
		names, err := command.ListProfiles()
		if err != nil {
			return err
		}
		if len(names) == 0 {
			status.println("No saved profiles.")
		} else {
			status.println(strings.Join(names, "\n"))
		}
	case o.reset:
		if err := command.ResetSettings(); err != nil {
			return err
		}
		status.println("Startup preferences reset. Named profiles kept.")
	case o.saveProfile != "":
		if err := command.SaveProfile(o.saveProfile, o.Profile(o.reduced, o.compact)); err != nil {
			return err
		}
		status.println("Saved profile", o.saveProfile)
	case o.openFolder:
		return command.OpenFolder(o.OutputDir)
	case o.preview:
		kind, _ := splitSpotifyLink(o.Link)
		status.println("Example paths · offline preview")
		if !o.VideoOnly && !(kind == "episode" && o.AudioQuality == "flac") {
			status.println("Audio ", command.ExamplePath(o.OutputDir, o.OutputTemplate, command.ExampleExtension(o.AudioQuality, kind)))
			status.println("Quality ", o.AudioQuality, "·", command.QualityHints[slices.Index(command.AudioQualities, o.AudioQuality)])
			if o.SelectFormat {
				status.println("Pick each format · one worker")
			}
		}
		if o.Video {
			status.println("Video ", command.ExamplePath(o.OutputDir, o.OutputTemplate, "mp4"))
		}
		status.printf("Existing files  %s  ·  %d parallel\n", o.OnDuplicate, o.Workers())
		for _, note := range o.Checks(kind) {
			status.println("Warning:", note)
		}
	default:
		return fmt.Errorf("no local action selected")
	}
	return nil
}
