package main

import (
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
	source := relinkTrack("The Rhythm of Emotion - Starship Mix", 330946, []string{"4u", "Starship"}, "ITA810300109")
	cases := []struct {
		name   string
		target *metadatapb.Track
		want   bool
	}{
		{"same recording", relinkTrack("The Rhythm of Emotion - Starship Mix", 330997, []string{"4u"}, "ITA810300109"), true},
		{"different mix", relinkTrack("The Rhythm of Emotion - Radio Edit", 191853, []string{"4u"}, "ITA810300109"), false},
		{"different duration", relinkTrack("The Rhythm of Emotion - Starship Mix", 300000, []string{"4u"}, "ITA810300109"), false},
		{"additional artist", relinkTrack("The Rhythm of Emotion - Starship Mix", 330997, []string{"4u", "Someone Else"}, "ITA810300109"), false},
		{"different isrc", relinkTrack("The Rhythm of Emotion - Starship Mix", 330997, []string{"4u"}, "ITA810300110"), false},
		{"without isrc", relinkTrack("The Rhythm of Emotion - Starship Mix", 330997, []string{"4u"}, ""), true},
		{"no artists", relinkTrack("The Rhythm of Emotion - Starship Mix", 330997, nil, "ITA810300109"), false},
		{"case and spacing", relinkTrack("  the rhythm   of emotion - starship mix ", 330997, []string{"4U"}, "ITA810300109"), true},
		{"remaster", relinkTrack("The Rhythm of Emotion - Starship Mix (Remastered)", 330997, []string{"4u"}, "ITA810300109"), false},
		{"empty name", relinkTrack("", 330997, []string{"4u"}, "ITA810300109"), false},
	}
	for _, tc := range cases {
		if got := sameRecording(source, tc.target); got != tc.want {
			t.Errorf("%s: sameRecording = %v, want %v", tc.name, got, tc.want)
		}
	}
	if sameRecording(nil, source) || sameRecording(source, nil) {
		t.Error("a nil track must not match")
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
