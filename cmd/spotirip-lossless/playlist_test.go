package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	metadatapb "github.com/devgianlu/go-librespot/proto/spotify/metadata"
	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

func TestVideoPlaylistKeepsRepeatedEntries(t *testing.T) {
	dir := t.TempDir()
	episode := "https://open.spotify.com/episode/" + testEpisodeID
	track := "https://open.spotify.com/track/2GxrNKugF82CnoRFbQfzPf"
	queue, order := planLinks([]string{episode, track, "spotify:local:unknown",
		"spotify:track:0000000000000000000001", "spotify:episode:" + testEpisodeID}, 2)
	if !slices.Equal(queue, []string{episode, track}) || !slices.Equal(order, []string{episode, track, episode}) {
		t.Fatalf("queue = %v, playlist order = %v", queue, order)
	}
	opts := cliOptions{Options: command.Options{OutputDir: dir, OutputTemplate: "{title}.{ext}", Video: true, VideoOnly: true, OnDuplicate: "skip"}}
	index := map[string]mediaPaths{track: {audio: filepath.Join(dir, "Song.flac"), video: filepath.Join(dir, "Song.mp4")}}
	jobs, paths := planDownloads(queue, opts, index)
	if len(jobs) != 1 || jobs[0].Link != episode {
		t.Fatalf("expected one new episode, got %+v", jobs)
	}
	meta := &metadatapb.Track{Name: ptr("Episode")}
	path, err := saveVideoOutput(jobs[0], meta, func(path string) error {
		return os.WriteFile(path, nil, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
	saved := mediaPaths{video: path}
	paths[episode] = saved.playlistPath(opts.VideoOnly)
	target, written, err := writeM3U(dir, "Videos", order, paths)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	want := "#EXTM3U\n#PLAYLIST:Videos\n./Episode.mp4\n./Song.mp4\n./Episode.mp4\n"
	if written != 3 || string(data) != want {
		t.Fatalf("wrote %d entries: %q, want %q", written, data, want)
	}
}

func TestVideoOutputPaths(t *testing.T) {
	dir := t.TempDir()
	opts := cliOptions{Options: command.Options{OutputDir: dir, OutputTemplate: "{title}.{ext}", OnDuplicate: "skip"}}
	meta := &metadatapb.Track{Name: ptr("Movie")}
	existing := filepath.Join(dir, "Movie.mp4")
	if err := os.WriteFile(existing, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	path, err := downloadVideo(t.Context(), nil, nil, meta, nil, opts)
	if !errors.Is(err, errDuplicate) || path != existing {
		t.Fatalf("skip returned %q, %v", path, err)
	}
	opts.OnDuplicate = "new"
	path, err = saveVideoOutput(opts, meta, func(path string) error {
		return os.WriteFile(path, nil, 0o600)
	})
	if err != nil || path != filepath.Join(dir, "Movie (1).mp4") {
		t.Fatalf("new returned %q, %v", path, err)
	}
	opts.OnDuplicate = "replace"
	failed := errors.New("write failed")
	path, err = saveVideoOutput(opts, meta, func(string) error { return failed })
	if !errors.Is(err, failed) || path != "" {
		t.Fatalf("failed video returned %q, %v", path, err)
	}
}

func TestWriteM3U(t *testing.T) {
	dir := t.TempDir()
	links := []string{"a", "missing", "b"}
	paths := map[string]string{
		"a": filepath.Join(dir, "#Artist", "Album", "01 - One.flac"),
		"b": filepath.Join(dir, "Other", "Album", "02 - Two.ogg"),
	}
	target, written, err := writeM3U(dir, "My Mix", links, paths)
	if err != nil {
		t.Fatal(err)
	}
	if written != 2 {
		t.Fatalf("written = %d, want 2", written)
	}
	if filepath.Base(target) != "My Mix.m3u8" {
		t.Fatalf("target = %s", target)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	want := "#EXTM3U\n#PLAYLIST:My Mix\n./#Artist/Album/01 - One.flac\n./Other/Album/02 - Two.ogg\n"
	if string(data) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", data, want)
	}
}

func TestWriteM3UAtomicFailure(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "My Mix.m3u8")
	if err := os.WriteFile(target, []byte("existing playlist"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(target+".tmp", 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := writeM3U(dir, "My Mix", nil, nil); err == nil {
		t.Fatal("expected write failure")
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "existing playlist" {
		t.Fatalf("existing playlist changed: %q", data)
	}
}
