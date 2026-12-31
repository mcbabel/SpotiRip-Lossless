package main

import (
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"time"

	librespot "github.com/devgianlu/go-librespot"
	extmetadatapb "github.com/devgianlu/go-librespot/proto/spotify/extendedmetadata"
	audiofilespb "github.com/devgianlu/go-librespot/proto/spotify/extendedmetadata/audiofiles"
	metadatapb "github.com/devgianlu/go-librespot/proto/spotify/metadata"
	streamingpb "github.com/devgianlu/go-librespot/proto/spotify/streaming"
	"github.com/devgianlu/go-librespot/spclient"
	"github.com/mcbabel/SpotiRip-Lossless/internal/spotifyclean"
)

const selfTestTrack = "5HNCy40Ni5BZJFw1TKzRsC"

func selfTest(ctx context.Context, sp *spclient.Spclient, client *http.Client) error {
	id, err := librespot.SpotifyIdFromBase62(librespot.SpotifyIdTypeTrack, selfTestTrack)
	if err != nil {
		return err
	}
	var track metadatapb.Track
	if err := sp.ExtendedMetadataSimple(ctx, *id, extmetadatapb.ExtensionKind_TRACK_V4, &track); err != nil {
		return fmt.Errorf("metadata: %w", err)
	}
	flacID, err := hex.DecodeString("810bc855e65b53255527e223019549845e8a2d22")
	if err != nil {
		return err
	}
	flacErr := probeAudio(ctx, sp, client, flacID, metadatapb.AudioFile_FLAC_FLAC_24BIT, "fLaC")
	if flacErr == nil {
		status.println("Self-test passed: login, metadata, PlayPlay, and cipher are working")
		return nil
	}
	if isRateLimited(flacErr) {
		return fmt.Errorf("PlayPlay: %w: wait and try again later", flacErr)
	}
	if !isLicenseRefused(flacErr) {
		return fmt.Errorf("PlayPlay: %w", flacErr)
	}
	var files audiofilespb.AudioFilesExtensionResponse
	if err := sp.ExtendedMetadataSimple(ctx, *id, extmetadatapb.ExtensionKind_AUDIO_FILES, &files); err != nil {
		return fmt.Errorf("audio formats: %w", err)
	}
	var ogg *audiofilespb.ExtendedAudioFile
	for _, entry := range audioCandidates(files.Files, "best") {
		if isOggAudioFormat(entry.File.GetFormat()) {
			ogg = entry
			break
		}
	}
	if ogg == nil {
		return fmt.Errorf("PlayPlay: %w: the self-test track offers no Ogg Vorbis file", flacErr)
	}
	if err := probeAudio(ctx, sp, client, ogg.File.FileId, ogg.File.GetFormat(), "OggS"); err != nil {
		if isRateLimited(err) {
			return fmt.Errorf("PlayPlay: %w: wait and try again later", err)
		}
		if isLicenseRefused(err) {
			return fmt.Errorf("PlayPlay: Spotify refused FLAC and Ogg Vorbis for this account: %w", err)
		}
		return fmt.Errorf("PlayPlay: %w", err)
	}
	status.printf("Self-test passed: login, metadata, PlayPlay, and cipher are working (verified %s; Spotify refused FLAC for this account)\n", audioDescription(ogg))
	return nil
}

func probeAudio(ctx context.Context, sp *spclient.Spclient, client *http.Client, fileID []byte, format metadatapb.AudioFile_Format, header string) error {
	var engine *spotifyclean.Engine
	if !isClearAudioFormat(format) {
		metadata, err := spotifyclean.ReadClientMetadata()
		if err != nil {
			return fmt.Errorf("client metadata: %w", err)
		}
		token, err := hex.DecodeString(metadata.PlayPlayToken)
		if err != nil {
			return fmt.Errorf("PlayPlay token: %w", err)
		}
		sp.SetAppVersion(metadata.AppVersion)
		license, err := sp.PlayPlayRequest(ctx, fileID, &streamingpb.PlayPlayLicenseRequest{
			Version:       ptr(metadata.PlayPlayVersion),
			Token:         token,
			ContentType:   ptr(streamingpb.ContentType_AUDIO_TRACK),
			Interactivity: ptr(streamingpb.Interactivity_DOWNLOAD),
			Timestamp:     ptr(time.Now().Unix()),
		})
		if err != nil {
			return err
		}
		engine, err = spotifyclean.New()
		if err != nil {
			return err
		}
		defer engine.Close()
		key, err := engine.Derive(license.RawResponse)
		if err != nil {
			return err
		}
		if err := engine.InitCipher(key); err != nil {
			return err
		}
	}
	resolved, err := sp.ResolveStorageInteractive(ctx, fileID, &format, false)
	if err != nil {
		return err
	}
	if len(resolved.Cdnurl) == 0 {
		return fmt.Errorf("no CDN URL available for the self-test")
	}
	response, err := client.Get(resolved.Cdnurl[0])
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("CDN HTTP %d", response.StatusCode)
	}
	encrypted := make([]byte, 16)
	if _, err := io.ReadFull(response.Body, encrypted); err != nil {
		return err
	}
	if engine != nil {
		if err := engine.Decrypt(0, encrypted); err != nil {
			return err
		}
	}
	if string(encrypted[:4]) != header {
		return fmt.Errorf("self-test did not produce the expected %s header: %x", header, encrypted)
	}
	return nil
}
