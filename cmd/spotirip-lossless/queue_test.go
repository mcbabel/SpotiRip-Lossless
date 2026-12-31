package main

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

func TestPlanDownloads(t *testing.T) {
	const link = "https://open.spotify.com/episode/" + testEpisodeID
	audio := mediaPaths{audio: "one.flac"}
	video := mediaPaths{video: "one.mp4"}
	both := mediaPaths{audio: audio.audio, video: video.video}
	for _, tc := range []struct {
		mode     string
		have     mediaPaths
		want     string
		playlist string
	}{
		{"audio", video, "audio", ""},
		{"audio", both, "skip", audio.audio},
		{"video", audio, "video", ""},
		{"video", both, "skip", video.video},
		{"both", mediaPaths{}, "both", ""},
		{"both", audio, "video", audio.audio},
		{"both", video, "audio", ""},
		{"both", both, "skip", audio.audio},
	} {
		t.Run(tc.mode+"-want-"+tc.want, func(t *testing.T) {
			options := cliOptions{Options: command.Options{Video: tc.mode != "audio", VideoOnly: tc.mode == "video", OnDuplicate: "skip"}}
			jobs, paths := planDownloads([]string{link}, options, map[string]mediaPaths{link: tc.have})
			if paths[link] != tc.playlist {
				t.Errorf("playlist path = %q, want %q", paths[link], tc.playlist)
			}
			if tc.want == "skip" {
				if len(jobs) != 0 {
					t.Fatal("scheduled a complete item")
				}
				return
			}
			if len(jobs) != 1 || jobs[0].Link != link || jobs[0].Video != (tc.want != "audio") || jobs[0].VideoOnly != (tc.want == "video") {
				t.Fatalf("jobs = %+v, want one %s job", jobs, tc.want)
			}
		})
	}
}

func TestPlanMixedBatch(t *testing.T) {
	order := []string{"audio", "video", "both", "new"}
	index := map[string]mediaPaths{
		"audio": {audio: "old.flac"},
		"video": {video: "old.mp4"},
		"both":  {audio: "both.ogg", video: "both.mp4"},
	}
	options := cliOptions{Options: command.Options{Video: true, OnDuplicate: "skip"}}
	jobs, paths := planDownloads(order, options, index)
	if len(jobs) != 3 || jobs[0].Link != "audio" || !jobs[0].VideoOnly ||
		jobs[1].Link != "video" || jobs[1].Video || jobs[1].VideoOnly ||
		jobs[2].Link != "new" || !jobs[2].Video || jobs[2].VideoOnly {
		t.Fatalf("unexpected jobs: %+v", jobs)
	}
	if len(paths) != 2 || paths["audio"] != "old.flac" || paths["both"] != "both.ogg" {
		t.Fatalf("unexpected playlist paths: %v", paths)
	}
}

func TestDuplicateIndexSeparatesVideoAndCoverArt(t *testing.T) {
	for _, name := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(name); err != nil {
			t.Skipf("%s is not installed", name)
		}
	}
	dir := t.TempDir()
	link := "https://open.spotify.com/episode/" + testEpisodeID
	makeFile := func(name string, args ...string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		args = append(args, "-t", "0.2", "-metadata", "SPOTIFY_URL="+link, path)
		if output, err := exec.Command("ffmpeg", args...).CombinedOutput(); err != nil {
			t.Fatalf("creating %s: %v: %s", name, err, output)
		}
		return path
	}
	audio := makeFile("one.flac", "-f", "lavfi", "-i", "anullsrc", "-f", "lavfi", "-i", "color=s=32x32",
		"-map", "0:a", "-map", "1:v", "-c:a", "flac", "-c:v", "png", "-frames:v", "1", "-disposition:v", "attached_pic")
	video := makeFile("one.mp4", "-f", "lavfi", "-i", "color=s=32x32", "-f", "lavfi", "-i", "anullsrc",
		"-c:v", "mpeg4", "-c:a", "aac", "-movflags", "use_metadata_tags")
	index, err := buildDuplicateIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := index[link]; got.audio != audio || got.video != video {
		t.Fatalf("incorrect audio/video index: %+v", got)
	}
}
