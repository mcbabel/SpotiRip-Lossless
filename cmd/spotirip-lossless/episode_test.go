package main

import (
	"slices"
	"strings"
	"testing"

	audiofilespb "github.com/devgianlu/go-librespot/proto/spotify/extendedmetadata/audiofiles"
	metadatapb "github.com/devgianlu/go-librespot/proto/spotify/metadata"
)

const testEpisodeID = "512ojhOuo1ktJprKbVcKyQ"

func TestEpisodeLinks(t *testing.T) {
	for _, link := range []string{
		"spotify:episode:" + testEpisodeID,
		"https://open.spotify.com/episode/" + testEpisodeID + "?si=share",
		"https://open.spotify.com/intl-de/episode/" + testEpisodeID + "?si=share",
	} {
		kind, id := splitSpotifyLink(link)
		if kind != "episode" || id != testEpisodeID {
			t.Fatalf("splitSpotifyLink(%q) = %q, %q", link, kind, id)
		}
	}
	want := "https://open.spotify.com/episode/" + testEpisodeID
	if got := canonicalTrack("spotify:episode:" + testEpisodeID); got != want {
		t.Fatalf("canonical episode = %q, want %q", got, want)
	}
	track := "https://open.spotify.com/track/2GxrNKugF82CnoRFbQfzPf"
	got, order := planLinks([]string{want, "spotify:episode:" + testEpisodeID, track}, 0)
	if !slices.Equal(got, []string{want, track}) {
		t.Fatalf("mixed links = %v", got)
	}
	if !slices.Equal(order, []string{want, want, track}) {
		t.Fatalf("mixed playlist order = %v", order)
	}
}

func TestEpisodeTrack(t *testing.T) {
	episodeCover := &metadatapb.ImageGroup{Image: []*metadatapb.Image{{FileId: []byte{1}}}}
	showCover := &metadatapb.ImageGroup{Image: []*metadatapb.Image{{FileId: []byte{2}}}}
	episode := &metadatapb.Episode{
		Gid:         make([]byte, 16),
		Name:        ptr("Episode title"),
		Number:      ptr(int32(42)),
		Duration:    ptr(int32(1234)),
		PublishTime: &metadatapb.Date{Year: ptr(int32(2026))},
		CoverImage:  episodeCover,
		Show: &metadatapb.Show{
			Name:       ptr("Podcast show"),
			Publisher:  ptr("Publisher"),
			CoverImage: showCover,
			Copyright:  []*metadatapb.Copyright{{Text: ptr("Copyright text")}},
		},
	}
	track := episodeTrack(episode)
	if track.GetName() != "Episode title" || track.GetNumber() != 42 || track.GetDuration() != 1234 {
		t.Fatalf("unexpected episode fields: %+v", track)
	}
	if track.Artist[0].GetName() != "Podcast show" || track.GetAlbum().GetName() != "Podcast show" {
		t.Fatalf("unexpected show mapping: %+v", track)
	}
	if track.GetAlbum().GetType() != metadatapb.Album_PODCAST || track.GetAlbum().GetDate().GetYear() != 2026 {
		t.Fatalf("unexpected album mapping: %+v", track.GetAlbum())
	}
	if track.GetAlbum().GetCoverGroup() != episodeCover {
		t.Fatal("episode cover was not preferred")
	}
	if track.GetAlbum().GetCopyright()[0].GetText() != "Copyright text" {
		t.Fatal("copyright was not preserved")
	}

	episode.CoverImage = nil
	episode.Show.Name = ptr("")
	track = episodeTrack(episode)
	if track.Artist[0].GetName() != "Publisher" || track.GetAlbum().GetCoverGroup() != showCover {
		t.Fatalf("show fallback was not used: %+v", track)
	}
	if got := episodeTrack(&metadatapb.Episode{Name: ptr("Standalone")}); got.GetName() != "Standalone" || got.GetAlbum() == nil {
		t.Fatalf("standalone episode was not mapped safely: %+v", got)
	}
}

func TestEpisodeVideoManifestID(t *testing.T) {
	if _, err := episodeVideoManifestID(&metadatapb.Episode{}); err == nil || !strings.Contains(err.Error(), "no video is available for this episode") {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := episodeVideoManifestID(&metadatapb.Episode{Video: []*metadatapb.VideoFile{{}}}); err == nil {
		t.Fatal("an empty video entry must not resolve")
	}
	episode := &metadatapb.Episode{Video: []*metadatapb.VideoFile{{}, {FileId: []byte{0xde, 0xad, 0xbe, 0xef}}}}
	id, err := episodeVideoManifestID(episode)
	if err != nil || id != "deadbeef" {
		t.Fatalf("manifest ID = %q, %v", id, err)
	}
}

func TestEpisodeFormatSupport(t *testing.T) {
	files := []*metadatapb.AudioFile{
		nil,
		{},
		{Format: ptr(metadatapb.AudioFile_OGG_VORBIS_96)},
		{Format: ptr(metadatapb.AudioFile_AAC_24)},
		{Format: ptr(metadatapb.AudioFile_Format(12))},
		{Format: ptr(audioFormatOGGVorbis160000Unencrypted)},
	}
	supported := supportedEpisodeAudio(files)
	if len(supported) != 3 || supported[0].GetFormat() != metadatapb.AudioFile_OGG_VORBIS_96 || supported[1].GetFormat() != metadatapb.AudioFile_AAC_24 || supported[2].GetFormat() != audioFormatOGGVorbis160000Unencrypted {
		t.Fatalf("unexpected supported episode formats: %+v", supported)
	}
	entry := &audiofilespb.ExtendedAudioFile{File: supported[0]}
	if got := audioDescription(entry); got != "Ogg Vorbis" {
		t.Fatalf("description = %q", got)
	}
	if audioExtension(supported[0].GetFormat()) != ".ogg" {
		t.Fatal("episode format extensions are incorrect")
	}
	if !isClearAudioFormat(audioFormatOGGVorbis160000Unencrypted) || isClearAudioFormat(metadatapb.AudioFile_OGG_VORBIS_96) {
		t.Fatal("clear OGG format was not distinguished from PlayPlay OGG")
	}
	if audioExtension(metadatapb.AudioFile_Format(999)) != ".audio" {
		t.Fatal("unknown formats must remain unsupported")
	}
}

func TestEpisodeAudioQualityFallback(t *testing.T) {
	files := []*audiofilespb.ExtendedAudioFile{
		{File: &metadatapb.AudioFile{Format: ptr(metadatapb.AudioFile_OGG_VORBIS_96)}},
		{File: &metadatapb.AudioFile{Format: ptr(metadatapb.AudioFile_OGG_VORBIS_320)}},
		{File: &metadatapb.AudioFile{Format: ptr(metadatapb.AudioFile_OGG_VORBIS_160)}},
	}
	if selected := selectAudio(files); selected.File.GetFormat() != metadatapb.AudioFile_OGG_VORBIS_320 {
		t.Fatalf("selected %s instead of OGG_VORBIS_320", selected.File.GetFormat())
	}
}
