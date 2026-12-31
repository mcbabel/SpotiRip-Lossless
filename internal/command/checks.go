package command

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const LosslessHint = "Lossless availability depends on the track, plan and region. Check Audio quality in Spotify."
const EpisodeHint = "Spotify podcasts do not offer FLAC. Choose Best available or an OGG quality."
const RateHint = "Spotify temporarily limited requests. Wait before trying again. Completed files are kept."

func (o Options) Checks(kind string) []string {
	var notes []string
	if info, err := os.Stat(o.OutputDir); err == nil && !info.IsDir() {
		notes = append(notes, "The save folder points to a file. Choose a directory in Files or with --output.")
	}
	if o.VideoOnly && o.AudioQuality == "flac" {
		notes = append(notes, "Video only creates an MP4. FLAC applies to separate music audio.")
	}
	if !o.VideoOnly {
		switch {
		case o.AudioQuality == "flac" && kind == "episode":
			notes = append(notes, EpisodeHint)
		case o.AudioQuality == "best" && kind == "episode":
			notes = append(notes, "Podcasts use lossy audio. Best available will not produce FLAC.")
		case o.AudioQuality == "aac":
			notes = append(notes, "AAC 24 is low bitrate. Higher AAC rates are not offered here.")
		}
	}
	if o.Video && kind != "episode" && o.WVDPath == "" {
		notes = append(notes, "Protected music videos require a device file. Check System before starting.")
	}
	if o.Video && o.WVDPath != "" {
		if info, err := os.Stat(o.WVDPath); err != nil || !info.Mode().IsRegular() {
			notes = append(notes, "Video device file not found. Check the file path.")
		}
	}
	if o.Video || o.Verify {
		var missing []string
		for _, tool := range []string{"ffmpeg", "ffprobe"} {
			if _, err := exec.LookPath(tool); err != nil {
				missing = append(missing, tool)
			}
		}
		if len(missing) > 0 {
			notes = append(notes, "Missing "+strings.Join(missing, " and ")+". Add the required tools to PATH before video or verification.")
		}
	}
	if !o.Video && !o.Verify && o.OnDuplicate == "skip" {
		if _, err := exec.LookPath("ffprobe"); err != nil {
			notes = append(notes, "Missing ffprobe. Existing tracks may not be recognized by their metadata.")
		}
	}
	if o.OnDuplicate == "replace" {
		notes = append(notes, "Matching files will be overwritten.")
	}
	dir, name := TemplateParts(o.OutputTemplate)
	if dir == "" && name == FileNames[1].Pattern && o.OnDuplicate != "new" {
		notes = append(notes, "Titles can repeat in one folder. Choose Keep both (--on-duplicate new) to avoid name conflicts.")
	}
	return notes
}

func OpenFolder(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if info, err := os.Stat(abs); err != nil || !info.IsDir() {
		return fmt.Errorf("save folder not found: %s", abs)
	}
	launcher := "xdg-open"
	if runtime.GOOS == "windows" {
		launcher = "explorer.exe"
	}
	cmd := exec.Command(launcher, abs)
	if err = cmd.Start(); err != nil {
		return fmt.Errorf("open %s in your file manager: %w", abs, err)
	}
	go cmd.Wait()
	return nil
}
