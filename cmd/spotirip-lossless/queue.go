package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	librespot "github.com/devgianlu/go-librespot"
)

var errDuplicate = errors.New("existing file skipped")

func canonicalTrack(link string) string {
	kind, id := splitSpotifyLink(link)
	if kind != "track" && kind != "episode" {
		return ""
	}
	mediaType := librespot.SpotifyIdTypeTrack
	if kind == "episode" {
		mediaType = librespot.SpotifyIdTypeEpisode
	}
	mediaID, err := librespot.SpotifyIdFromBase62(mediaType, id)
	if err != nil {
		return ""
	}
	return "https://open.spotify.com/" + kind + "/" + mediaID.Base62()
}

type mediaPaths struct {
	audio string
	video string
}

func (p mediaPaths) playlistPath(videoOnly bool) string {
	if videoOnly {
		return p.video
	}
	return p.audio
}

func probeMedia(path string) (link string, video bool) {
	command := exec.Command("ffprobe", "-v", "error", "-show_entries",
		"format_tags:stream_tags:stream=codec_type:stream_disposition=attached_pic", "-of", "json", path)
	output, err := command.Output()
	if err != nil {
		return "", false
	}
	type tags struct {
		SpotifyURL string `json:"SPOTIFY_URL"`
	}
	var info struct {
		Format  struct{ Tags tags }
		Streams []struct {
			Tags        tags
			CodecType   string `json:"codec_type"`
			Disposition struct {
				AttachedPic int `json:"attached_pic"`
			}
		}
	}
	if err := json.Unmarshal(output, &info); err != nil {
		return "", false
	}
	link = info.Format.Tags.SpotifyURL
	for _, stream := range info.Streams {
		if link == "" {
			link = stream.Tags.SpotifyURL
		}
		// Embedded cover art is also reported as a video stream.
		if stream.CodecType == "video" && stream.Disposition.AttachedPic == 0 {
			video = true
		}
	}
	return canonicalTrack(link), video
}

func buildDuplicateIndex(outputDir string) (map[string]mediaPaths, error) {
	index := make(map[string]mediaPaths)
	if _, err := os.Stat(outputDir); os.IsNotExist(err) {
		return index, nil
	}
	return index, filepath.WalkDir(outputDir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || strings.HasSuffix(path, ".part") {
			return nil
		}
		switch strings.ToLower(filepath.Ext(path)) {
		case ".flac", ".ogg", ".mp3", ".m4a", ".mp4":
		default:
			return nil
		}
		if link, video := probeMedia(path); link != "" {
			paths := index[link]
			if video {
				paths.video = path
			} else {
				paths.audio = path
			}
			index[link] = paths
		}
		return nil
	})
}

func planDownloads(links []string, options cliOptions, index map[string]mediaPaths) ([]cliOptions, map[string]string) {
	pending := make([]cliOptions, 0, len(links))
	paths := make(map[string]string)
	for _, link := range links {
		existing := index[link]
		if path := existing.playlistPath(options.videoOnly); path != "" {
			paths[link] = path
		}
		needAudio := !options.videoOnly && existing.audio == ""
		needVideo := (options.video || options.videoOnly) && existing.video == ""
		if !needAudio && !needVideo {
			continue
		}
		job := options
		job.link = link
		job.video = needVideo
		job.videoOnly = !needAudio
		pending = append(pending, job)
	}
	return pending, paths
}

func uniqueOutputPath(path string, mode string) (string, error) {
	if mode != "new" {
		return path, nil
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return path, nil
	}
	extension := filepath.Ext(path)
	base := strings.TrimSuffix(path, extension)
	for index := 1; index < 10000; index++ {
		candidate := fmt.Sprintf("%s (%d)%s", base, index, extension)
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("no available filename for %s", path)
}
