package main

import (
	"fmt"
	"io"
	"os"

	metadatapb "github.com/devgianlu/go-librespot/proto/spotify/metadata"
)

func validateAudio(path string, format metadatapb.AudioFile_Format) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	header := make([]byte, 12)
	if _, err := io.ReadFull(file, header); err != nil {
		return fmt.Errorf("audio header: %w", err)
	}
	valid := true
	switch format {
	case metadatapb.AudioFile_FLAC_FLAC, metadatapb.AudioFile_FLAC_FLAC_24BIT:
		valid = string(header[:4]) == "fLaC"
	case metadatapb.AudioFile_OGG_VORBIS_96, metadatapb.AudioFile_OGG_VORBIS_160, metadatapb.AudioFile_OGG_VORBIS_320, audioFormatOGGVorbis160000Unencrypted:
		valid = string(header[:4]) == "OggS"
	case metadatapb.AudioFile_MP3_256, metadatapb.AudioFile_MP3_320, metadatapb.AudioFile_MP3_160, metadatapb.AudioFile_MP3_96, metadatapb.AudioFile_MP3_160_ENC:
		valid = string(header[:3]) == "ID3" || header[0] == 0xff && header[1]&0xe0 == 0xe0
	case metadatapb.AudioFile_AAC_24, metadatapb.AudioFile_AAC_48, metadatapb.AudioFile_XHE_AAC_24, metadatapb.AudioFile_XHE_AAC_16, metadatapb.AudioFile_XHE_AAC_12:
		valid = string(header[4:8]) == "ftyp" || header[0] == 0xff && header[1]&0xf0 == 0xf0
	}
	if isSpACAudioFormat(format) {
		valid = string(header[:4]) == spacMagic
	}
	if !valid {
		return fmt.Errorf("the decoded file does not match format %s", format.String())
	}
	return nil
}

func normalizeAudio(path string, format metadatapb.AudioFile_Format) error {
	if isSpACAudioFormat(format) {
		return convertSpACToM4A(path)
	}
	switch format {
	case metadatapb.AudioFile_OGG_VORBIS_96, metadatapb.AudioFile_OGG_VORBIS_160, metadatapb.AudioFile_OGG_VORBIS_320, audioFormatOGGVorbis160000Unencrypted:
	default:
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	for offset := 0; offset+27 <= len(data); {
		if string(data[offset:offset+4]) != "OggS" {
			return fmt.Errorf("invalid OGG page at byte %d", offset)
		}
		segments := int(data[offset+26])
		headerSize := 27 + segments
		if offset+headerSize > len(data) {
			return fmt.Errorf("truncated OGG page")
		}
		payload := offset + headerSize
		if payload+7 <= len(data) && data[payload] == 1 && string(data[payload+1:payload+7]) == "vorbis" {
			if offset == 0 {
				return nil
			}
			return os.WriteFile(path, data[offset:], 0o644)
		}
		pageSize := headerSize
		for _, size := range data[offset+27 : offset+headerSize] {
			pageSize += int(size)
		}
		if pageSize <= 0 || offset+pageSize > len(data) {
			return fmt.Errorf("invalid OGG page size")
		}
		offset += pageSize
	}
	return fmt.Errorf("no Vorbis header found in OGG file")
}
