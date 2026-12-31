package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"unicode/utf8"

	metadatapb "github.com/devgianlu/go-librespot/proto/spotify/metadata"
	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

func finishAudioFile(part, path, fallback string, report *reporter) error {
	if err := os.Rename(part, path); err != nil {
		return err
	}
	report.audioSaved(path, fallback)
	return nil
}

func renderOutputPath(options cliOptions, track *metadatapb.Track, extension string) (string, error) {
	artist := "Unknown"
	if len(track.Artist) > 0 {
		artist = track.Artist[0].GetName()
	}
	template := options.OutputTemplate
	if template == "" {
		template = command.DefaultTemplate
	}
	trackNumber := strconv.Itoa(int(track.GetNumber()))
	discNumber := strconv.Itoa(int(track.GetDiscNumber()))
	replacer := strings.NewReplacer(
		"{artist}", safeName(artist),
		"{album}", safeName(track.GetAlbum().GetName()),
		"{title}", safeName(track.GetName()),
		"{track}", safeName(trackNumber),
		"{disc}", safeName(discNumber),
		"{ext}", strings.TrimPrefix(extension, "."),
	)
	rendered := replacer.Replace(template)
	if !strings.Contains(template, "{ext}") {
		rendered += extension
	}
	clean := filepath.Clean(rendered)
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("output template must stay within the destination directory")
	}
	return filepath.Join(options.OutputDir, clean), nil
}

func prepareOutputPath(path string, mode string) (string, error) {
	if mode == "skip" {
		if _, err := os.Stat(path); err == nil {
			return path, errDuplicate
		}
	}
	return uniqueOutputPath(path, mode)
}

// Keep the actual output path for both skipped and newly written videos.
func saveVideoOutput(options cliOptions, track *metadatapb.Track, write func(string) error) (string, error) {
	path, err := renderOutputPath(options, track, ".mp4")
	if err != nil {
		return "", err
	}
	path, err = prepareOutputPath(path, options.OnDuplicate)
	if err != nil {
		return path, err
	}
	if err := write(path); err != nil {
		return "", err
	}
	return path, nil
}

func safeName(value string) string {
	return safeNameForOS(value, runtime.GOOS)
}

func trimFileName(value string) string {
	for {
		trimmed := strings.Trim(strings.TrimSpace(value), ".")
		if trimmed == value {
			return trimmed
		}
		value = trimmed
	}
}

func safeNameForOS(value, goos string) string {
	value = regexp.MustCompile(`[\x00-\x1f/\\]+`).ReplaceAllString(value, "_")
	if goos == "windows" {
		value = regexp.MustCompile(`[<>:"|?*]+`).ReplaceAllString(value, "_")
	}
	value = trimFileName(value)
	if len(value) > 160 {
		cut := 160
		for cut > 0 && !utf8.RuneStart(value[cut]) {
			cut--
		}
		value = trimFileName(value[:cut])
	}
	if value == "" {
		return "Unknown"
	}
	if goos == "windows" {
		base := strings.ToUpper(strings.SplitN(value, ".", 2)[0])
		reserved := base == "CON" || base == "PRN" || base == "AUX" || base == "NUL" || base == "CLOCK$"
		if len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) && base[3] >= '1' && base[3] <= '9' {
			reserved = true
		}
		if reserved {
			value = "_" + value
		}
	}
	return value
}
