package main

import (
	"context"
	"errors"
	"strings"

	librespot "github.com/devgianlu/go-librespot"
	extmetadatapb "github.com/devgianlu/go-librespot/proto/spotify/extendedmetadata"
	metadatapb "github.com/devgianlu/go-librespot/proto/spotify/metadata"
	"github.com/devgianlu/go-librespot/spclient"
)

const relinkDurationTolerance = 2000

const relinkHint = "the track may have been re-listed under a new ID; open the track page on Spotify and use the link from there"

var errNoCurrentTrackID = errors.New("no current track ID for this recording")

func normalizeTrackName(value string) string {
	return strings.Join(strings.Fields(strings.ToLower(strings.TrimSpace(value))), " ")
}

func trackISRC(track *metadatapb.Track) string {
	for _, entry := range track.GetExternalId() {
		if strings.EqualFold(entry.GetType(), "isrc") {
			return entry.GetId()
		}
	}
	return ""
}

func trackArtists(track *metadatapb.Track) map[string]bool {
	artists := make(map[string]bool, len(track.GetArtist()))
	for _, artist := range track.GetArtist() {
		if name := normalizeTrackName(artist.GetName()); name != "" {
			artists[name] = true
		}
	}
	return artists
}

func sameRecording(source, target *metadatapb.Track) bool {
	if source == nil || target == nil {
		return false
	}
	targetArtists := trackArtists(target)
	if len(targetArtists) == 0 {
		return false
	}
	sourceArtists := trackArtists(source)
	for artist := range targetArtists {
		if !sourceArtists[artist] {
			return false
		}
	}
	difference := source.GetDuration() - target.GetDuration()
	if difference < 0 {
		difference = -difference
	}
	if difference > relinkDurationTolerance {
		return false
	}
	sourceISRC, targetISRC := trackISRC(source), trackISRC(target)
	if sourceISRC != "" && targetISRC != "" {
		return sourceISRC == targetISRC
	}
	name := normalizeTrackName(source.GetName())
	if name == "" {
		return false
	}
	return name == normalizeTrackName(target.GetName())
}

func relinkTrigger(err error, allowFallback bool) bool {
	if errors.Is(err, errAllFormatsRefused) {
		return true
	}
	return !allowFallback && errors.Is(err, errRequestedFormatRefused)
}

func currentTrackLink(ctx context.Context, sp *spclient.Spclient, source *metadatapb.Track, sourceID librespot.SpotifyId) (string, error) {
	uri := source.GetCanonicalUri()
	if uri == "" {
		return "", errNoCurrentTrackID
	}
	targetID, err := librespot.SpotifyIdFromUri(uri)
	if err != nil || targetID.Type() != librespot.SpotifyIdTypeTrack {
		return "", errNoCurrentTrackID
	}
	if targetID.Uri() == sourceID.Uri() {
		return "", errNoCurrentTrackID
	}
	var target metadatapb.Track
	if err := sp.ExtendedMetadataSimple(ctx, *targetID, extmetadatapb.ExtensionKind_TRACK_V4, &target); err != nil {
		return "", errNoCurrentTrackID
	}
	if !sameRecording(source, &target) {
		return "", errNoCurrentTrackID
	}
	link := canonicalTrack(targetID.Uri())
	if link == "" {
		return "", errNoCurrentTrackID
	}
	return link, nil
}
