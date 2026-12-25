package main

import (
	"encoding/hex"
	"fmt"

	metadatapb "github.com/devgianlu/go-librespot/proto/spotify/metadata"
)

func episodeTrack(episode *metadatapb.Episode) *metadatapb.Track {
	show := episode.GetShow()
	artistName := show.GetName()
	if artistName == "" {
		artistName = show.GetPublisher()
	}
	var artists []*metadatapb.Artist
	if artistName != "" {
		artists = append(artists, &metadatapb.Artist{Name: ptr(artistName)})
	}
	cover := episode.GetCoverImage()
	if len(cover.GetImage()) == 0 {
		cover = show.GetCoverImage()
	}
	return &metadatapb.Track{
		Gid:      episode.GetGid(),
		Name:     episode.Name,
		Number:   episode.Number,
		Duration: episode.Duration,
		Explicit: episode.Explicit,
		Artist:   artists,
		Album: &metadatapb.Album{
			Name:       ptr(show.GetName()),
			Artist:     artists,
			Type:       ptr(metadatapb.Album_PODCAST),
			Date:       episode.GetPublishTime(),
			Label:      ptr(show.GetPublisher()),
			CoverGroup: cover,
			Copyright:  show.GetCopyright(),
		},
	}
}

const audioFormatOGGVorbis160000Unencrypted metadatapb.AudioFile_Format = 27

func supportedEpisodeAudio(files []*metadatapb.AudioFile) []*metadatapb.AudioFile {
	var supported []*metadatapb.AudioFile
	for _, file := range files {
		if file == nil || file.Format == nil {
			continue
		}
		switch file.GetFormat() {
		case metadatapb.AudioFile_OGG_VORBIS_96, metadatapb.AudioFile_OGG_VORBIS_160,
			metadatapb.AudioFile_OGG_VORBIS_320, audioFormatOGGVorbis160000Unencrypted,
			metadatapb.AudioFile_AAC_24:
			supported = append(supported, file)
		}
	}
	return supported
}

func isClearAudioFormat(format metadatapb.AudioFile_Format) bool {
	return format == audioFormatOGGVorbis160000Unencrypted
}

func episodeVideoManifestID(episode *metadatapb.Episode) (string, error) {
	for _, file := range episode.GetVideo() {
		if len(file.GetFileId()) > 0 {
			return hex.EncodeToString(file.GetFileId()), nil
		}
	}
	return "", fmt.Errorf("no video is available for this episode")
}
