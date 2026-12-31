package command

import (
	"fmt"
	"path/filepath"
	"strings"
)

type Preset struct {
	Key, Label, Pattern string
}

var FileNames = []Preset{
	{"track-title", "Track number – Title", "{track} - {title}.{ext}"},
	{"title", "Title only", "{title}.{ext}"},
	{"artist-title", "Artist – Title", "{artist} - {title}.{ext}"},
	{"title-artist", "Title – Artist", "{title} - {artist}.{ext}"},
}
var Folders = []Preset{
	{"artist-album", "Artist / Album", "{artist}/{album}"},
	{"artist", "Artist only", "{artist}"},
	{"album", "Album only", "{album}"},
	{"none", "No subfolders", ""},
}

var QualityHints = []string{
	"Prefers FLAC, then the best supported alternative.",
	"FLAC first. Falls back if Lossless is unavailable.",
	"High quality at 320 kb/s. Check Ogg player support.",
	"Smaller files at 160 kb/s. Requires Ogg support.",
	"24 kb/s. Very small files, low fidelity.",
}

func TemplateParts(pattern string) (folder, name string) {
	if pattern == "" {
		pattern = DefaultTemplate
	}
	i := strings.LastIndexAny(pattern, "/\\")
	if i < 0 {
		return "", pattern
	}
	return pattern[:i], pattern[i+1:]
}

// Change only the selected half of a path. Explicit custom templates still
// support literal text, including names that happen to match a preset key.
func ChangePart(pattern, value string, folder, custom bool) (string, error) {
	dir, name := TemplateParts(pattern)
	presets := FileNames
	if folder {
		presets = Folders
	}
	if !custom {
		found := false
		for _, p := range presets {
			if p.Key == value {
				value = p.Pattern
				found = true
				break
			}
		}
		if !found {
			return "", fmt.Errorf("unknown preset %q, see --help", value)
		}
	}
	if folder {
		if value != "" && (!ValidTemplate(value) || strings.HasSuffix(value, "/") || strings.HasSuffix(value, "\\")) {
			return "", fmt.Errorf("use a relative folder, for example {artist}/{album}")
		}
		dir = value
	} else {
		if !ValidTemplate(value) || strings.ContainsAny(value, "/\\") || value == "." {
			return "", fmt.Errorf("use a file name without folders, for example {title}.{ext}")
		}
		name = value
	}
	if dir == "" {
		return name, nil
	}
	return dir + "/" + name, nil
}

func ExamplePath(output, pattern, ext string) string {
	if pattern == "" {
		pattern = DefaultTemplate
	}
	path := strings.NewReplacer("{artist}", "Lea North", "{album}", "Relay", "{disc}", "1", "{track}", "3", "{title}", "Low Tide", "{ext}", ext).Replace(pattern)
	if !strings.Contains(pattern, "{ext}") {
		path += "." + ext
	}
	return filepath.Join(output, path)
}

func ExampleExtension(quality, kind string) string {
	if kind == "episode" && quality == "best" {
		return "ogg"
	}
	switch quality {
	case "ogg320", "ogg160":
		return "ogg"
	case "aac":
		return "m4a"
	default:
		return "flac"
	}
}
