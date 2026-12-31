package main

import (
	"fmt"

	audiofilespb "github.com/devgianlu/go-librespot/proto/spotify/extendedmetadata/audiofiles"
	metadatapb "github.com/devgianlu/go-librespot/proto/spotify/metadata"
)

func nominalAudioBitrate(format metadatapb.AudioFile_Format) int64 {
	switch format {
	case metadatapb.AudioFile_OGG_VORBIS_320:
		return 320000
	case metadatapb.AudioFile_OGG_VORBIS_160, audioFormatOGGVorbis160000Unencrypted:
		return 160000
	case metadatapb.AudioFile_OGG_VORBIS_96:
		return 96000
	}
	return 0
}

func audioQuality(entry *audiofilespb.ExtendedAudioFile) int64 {
	switch entry.File.GetFormat() {
	case metadatapb.AudioFile_FLAC_FLAC_24BIT:
		return 1<<62 + 1
	case metadatapb.AudioFile_FLAC_FLAC:
		return 1 << 62
	}
	if entry.AverageBitrate > 0 {
		return int64(entry.AverageBitrate)
	}
	return nominalAudioBitrate(entry.File.GetFormat())
}

func selectAudio(files []*audiofilespb.ExtendedAudioFile) *audiofilespb.ExtendedAudioFile {
	var selected *audiofilespb.ExtendedAudioFile
	for _, entry := range files {
		if entry == nil || entry.File == nil || entry.File.Format == nil {
			continue
		}
		if selected == nil || audioQuality(entry) > audioQuality(selected) {
			selected = entry
		}
	}
	return selected
}

func (o cliOptions) fallbackFormat(kind string, entry *audiofilespb.ExtendedAudioFile) string {
	if kind != "track" || o.SelectFormat || !o.wantsLossless() || matchesAudioQuality(entry.File.GetFormat(), "flac") {
		return ""
	}
	name := audioDescription(entry)
	if bps := nominalAudioBitrate(entry.File.GetFormat()); entry.AverageBitrate == 0 && bps > 0 {
		return fmt.Sprintf("%s %d kb/s", name, bps/1000)
	}
	return name
}

func audioDescription(entry *audiofilespb.ExtendedAudioFile) string {
	var name string
	switch entry.File.GetFormat() {
	case metadatapb.AudioFile_FLAC_FLAC_24BIT:
		name = "FLAC 24-bit (lossless)"
	case metadatapb.AudioFile_FLAC_FLAC:
		name = "FLAC (lossless)"
	case metadatapb.AudioFile_OGG_VORBIS_96, metadatapb.AudioFile_OGG_VORBIS_160, metadatapb.AudioFile_OGG_VORBIS_320, audioFormatOGGVorbis160000Unencrypted:
		name = "Ogg Vorbis"
	case metadatapb.AudioFile_MP3_256, metadatapb.AudioFile_MP3_320, metadatapb.AudioFile_MP3_160, metadatapb.AudioFile_MP3_96, metadatapb.AudioFile_MP3_160_ENC:
		name = "MP3"
	case metadatapb.AudioFile_AAC_24, metadatapb.AudioFile_AAC_48:
		name = "AAC"
	case metadatapb.AudioFile_XHE_AAC_24, metadatapb.AudioFile_XHE_AAC_16, metadatapb.AudioFile_XHE_AAC_12:
		name = "xHE-AAC"
	default:
		name = entry.File.GetFormat().String()
	}
	if entry.AverageBitrate > 0 {
		return fmt.Sprintf("%s, approximately %.0f kbit/s", name, float64(entry.AverageBitrate)/1000)
	}
	return name
}

func matchesAudioQuality(format metadatapb.AudioFile_Format, quality string) bool {
	switch quality {
	case "", "best":
		return true
	case "flac":
		return format == metadatapb.AudioFile_FLAC_FLAC || format == metadatapb.AudioFile_FLAC_FLAC_24BIT
	case "ogg320":
		return format == metadatapb.AudioFile_OGG_VORBIS_320
	case "ogg160":
		return format == metadatapb.AudioFile_OGG_VORBIS_160
	case "aac":
		switch format {
		case metadatapb.AudioFile_AAC_24, metadatapb.AudioFile_AAC_48, metadatapb.AudioFile_XHE_AAC_24, metadatapb.AudioFile_XHE_AAC_16, metadatapb.AudioFile_XHE_AAC_12:
			return true
		}
	}
	return false
}

func audioExtension(format metadatapb.AudioFile_Format) string {
	switch format {
	case metadatapb.AudioFile_FLAC_FLAC, metadatapb.AudioFile_FLAC_FLAC_24BIT:
		return ".flac"
	case metadatapb.AudioFile_OGG_VORBIS_96, metadatapb.AudioFile_OGG_VORBIS_160, metadatapb.AudioFile_OGG_VORBIS_320, audioFormatOGGVorbis160000Unencrypted:
		return ".ogg"
	case metadatapb.AudioFile_MP3_256, metadatapb.AudioFile_MP3_320, metadatapb.AudioFile_MP3_160, metadatapb.AudioFile_MP3_96, metadatapb.AudioFile_MP3_160_ENC:
		return ".mp3"
	case metadatapb.AudioFile_AAC_24, metadatapb.AudioFile_AAC_48, metadatapb.AudioFile_XHE_AAC_24, metadatapb.AudioFile_XHE_AAC_16, metadatapb.AudioFile_XHE_AAC_12:
		return ".m4a"
	default:
		return ".audio"
	}
}
