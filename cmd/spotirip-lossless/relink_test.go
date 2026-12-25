package main

import (
	"errors"
	"fmt"
	"testing"

	metadatapb "github.com/devgianlu/go-librespot/proto/spotify/metadata"
)

func relinkTrack(name string, duration int32, artists []string, isrc string) *metadatapb.Track {
	track := &metadatapb.Track{Name: ptr(name), Duration: ptr(duration)}
	for _, artist := range artists {
		track.Artist = append(track.Artist, &metadatapb.Artist{Name: ptr(artist)})
	}
	if isrc != "" {
		track.ExternalId = append(track.ExternalId, &metadatapb.ExternalId{Type: ptr("isrc"), Id: ptr(isrc)})
	}
	return track
}

func TestSameRecording(t *testing.T) {
	source := relinkTrack("The Rhythm of Emotion - Starship Radio Edit", 205760, []string{"4u", "Starship"}, "ITA810300110")
	cases := []struct {
		name   string
		target *metadatapb.Track
		want   bool
	}{
		{"same title and isrc", relinkTrack("The Rhythm of Emotion - Starship Radio Edit", 205818, []string{"4u"}, "ITA810300110"), true},
		{"isrc overrides a differing title", relinkTrack("The Rhythm of Emotion - Starship Radio", 205818, []string{"4u"}, "ITA810300110"), true},
		{"different isrc", relinkTrack("The Rhythm of Emotion - Starship Radio Edit", 205818, []string{"4u"}, "ITA810300111"), false},
		{"different duration", relinkTrack("The Rhythm of Emotion - Starship Radio Edit", 300000, []string{"4u"}, "ITA810300110"), false},
		{"additional artist", relinkTrack("The Rhythm of Emotion - Starship Radio Edit", 205818, []string{"4u", "Someone Else"}, "ITA810300110"), false},
		{"no artists", relinkTrack("The Rhythm of Emotion - Starship Radio Edit", 205818, nil, "ITA810300110"), false},
		{"target without isrc needs the title", relinkTrack("The Rhythm of Emotion - Starship Radio", 205818, []string{"4u"}, ""), false},
		{"target without isrc and same title", relinkTrack("The Rhythm of Emotion - Starship Radio Edit", 205818, []string{"4u"}, ""), true},
		{"different mix without isrc", relinkTrack("The Rhythm of Emotion - Radio Edit", 191853, []string{"4u"}, ""), false},
		{"remaster without isrc", relinkTrack("The Rhythm of Emotion - Starship Radio Edit (Remastered)", 205818, []string{"4u"}, ""), false},
		{"case and spacing without isrc", relinkTrack("  the rhythm   of emotion - starship radio edit ", 205818, []string{"4U"}, ""), true},
		{"nil target", nil, false},
	}
	for _, tc := range cases {
		if got := sameRecording(source, tc.target); got != tc.want {
			t.Errorf("%s: sameRecording = %v, want %v", tc.name, got, tc.want)
		}
	}
	if sameRecording(nil, source) {
		t.Error("a nil source must not match")
	}
	if sameRecording(relinkTrack("", 205760, []string{"4u"}, ""), relinkTrack("", 205818, []string{"4u"}, "")) {
		t.Error("an empty title must not match without an isrc")
	}
}

func TestRelinkTrigger(t *testing.T) {
	allRefused := fmt.Errorf("%w (FLAC, Ogg Vorbis)", errAllFormatsRefused)
	requestedRefused := fmt.Errorf("Spotify refused FLAC (%w)", errRequestedFormatRefused)
	other := errors.New("network down")
	if !relinkTrigger(allRefused, true) {
		t.Error("every format refused must trigger in best quality")
	}
	if relinkTrigger(requestedRefused, true) {
		t.Error("a single refused format must not trigger in best quality")
	}
	if !relinkTrigger(requestedRefused, false) {
		t.Error("a refused requested format must trigger with an explicit quality")
	}
	if relinkTrigger(other, true) || relinkTrigger(other, false) {
		t.Error("an unrelated error must not trigger")
	}
	if relinkTrigger(nil, true) || relinkTrigger(nil, false) {
		t.Error("a nil error must not trigger")
	}
}

func TestTrackISRC(t *testing.T) {
	track := relinkTrack("Name", 1000, []string{"Artist"}, "ITA810300109")
	if got := trackISRC(track); got != "ITA810300109" {
		t.Fatalf("trackISRC = %q", got)
	}
	if got := trackISRC(relinkTrack("Name", 1000, []string{"Artist"}, "")); got != "" {
		t.Fatalf("trackISRC without an identifier = %q", got)
	}
}

func TestNormalizeTrackName(t *testing.T) {
	if got := normalizeTrackName("  The   Rhythm OF Emotion  "); got != "the rhythm of emotion" {
		t.Fatalf("normalizeTrackName = %q", got)
	}
}
