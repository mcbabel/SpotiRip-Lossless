package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	librespot "github.com/devgianlu/go-librespot"
	extmetadatapb "github.com/devgianlu/go-librespot/proto/spotify/extendedmetadata"
	audiofilespb "github.com/devgianlu/go-librespot/proto/spotify/extendedmetadata/audiofiles"
	metadatapb "github.com/devgianlu/go-librespot/proto/spotify/metadata"
	"github.com/devgianlu/go-librespot/session"
	"github.com/mcbabel/SpotiRip-Lossless/internal/spotifyclean"
)

type ctrWriter struct {
	writer io.Writer
	engine *spotifyclean.Engine
	offset uint64
}

func (w *ctrWriter) Write(p []byte) (int, error) {
	if err := w.engine.Decrypt(w.offset, p); err != nil {
		return 0, err
	}
	n, err := w.writer.Write(p)
	w.offset += uint64(n)
	return n, err
}

func download(ctx context.Context, licenseCtx context.Context, options cliOptions, sess *session.Session, client *http.Client, saved *mediaPaths) error {
	kind, id := splitSpotifyLink(options.Link)
	options.debug.Printf("download_start kind=%s id=%s audio_quality=%s video=%t video_only=%t", kind, id, options.AudioQuality, options.Video, options.VideoOnly)
	sp := sess.Spclient()
	outputDir := options.OutputDir
	var track *metadatapb.Track
	var mediaID librespot.SpotifyId
	var audioFiles []*audiofilespb.ExtendedAudioFile
	var episode *metadatapb.Episode
	saveVideo := func() error {
		path, err := downloadVideo(ctx, sp, client, track, episode, options)
		saved.video = path
		return err
	}
	if kind == "episode" {
		episodeID, err := librespot.SpotifyIdFromBase62(librespot.SpotifyIdTypeEpisode, id)
		if err != nil {
			return err
		}
		var current metadatapb.Episode
		if err := sp.ExtendedMetadataSimple(ctx, *episodeID, extmetadatapb.ExtensionKind_EPISODE_V4, &current); err != nil {
			return fmt.Errorf("episode metadata: %w", err)
		}
		episode = &current
		mediaID = *episodeID
		options.Link = canonicalTrack(mediaID.Uri())
		track = episodeTrack(episode)
		if options.VideoOnly {
			return saveVideo()
		}
		for _, file := range supportedEpisodeAudio(episode.Audio) {
			audioFiles = append(audioFiles, &audiofilespb.ExtendedAudioFile{File: file})
		}
		if options.Lyrics {
			status.println("Lyrics are only supported for music tracks")
		}
	} else {
		trackID, err := parseTrack(options.Link)
		if err != nil {
			return err
		}
		track = &metadatapb.Track{}
		if err := sp.ExtendedMetadataSimple(ctx, *trackID, extmetadatapb.ExtensionKind_TRACK_V4, track); err != nil {
			return fmt.Errorf("track metadata: %w", err)
		}
		mediaID = librespot.SpotifyIdFromGid(librespot.SpotifyIdTypeTrack, track.Gid)
		options.Link = canonicalTrack(mediaID.Uri())
		if err := ensureCoverMetadata(ctx, sp, track); err != nil {
			status.printf("Warning: %v\n", err)
		}
		if options.VideoOnly {
			return saveVideo()
		}
		var audioFilesResponse audiofilespb.AudioFilesExtensionResponse
		if err := sp.ExtendedMetadataSimple(ctx, mediaID, extmetadatapb.ExtensionKind_AUDIO_FILES, &audioFilesResponse); err != nil {
			return fmt.Errorf("audio formats: %w", err)
		}
		audioFiles = audioFilesResponse.Files
	}
	quality := options.preferredQuality(kind)
	if kind == "track" && options.wantsLossless() && len(audioFiles) > 0 && len(audioCandidates(audioFiles, "flac")) == 0 {
		status.noLossless("Spotify offered no FLAC for this track.")
	}
	explicitLossless := kind == "track" && !options.SelectFormat && options.AudioQuality == "flac"
	candidates := audioCandidates(audioFiles, quality)
	if explicitLossless {
		candidates = audioCandidates(audioFiles, "flac")
	}
	if len(candidates) == 0 && !explicitLossless {
		if kind == "episode" {
			return fmt.Errorf("no supported podcast audio format is available; supported formats: OGG Vorbis 96/160/320 and AAC 24")
		}
		return fmt.Errorf("%w: %w", errQuality, candidateError(quality))
	}
	start := 0
	if options.SelectFormat {
		chosen, err := promptCandidate(candidates)
		if err != nil {
			return err
		}
		start = chosen
	}
	allowFallback := !options.SelectFormat && (quality == "" || quality == "best") && !explicitLossless
	try := func(file *metadatapb.AudioFile) (*spotifyclean.Engine, error) {
		return acquireLicense(licenseCtx, sp, file)
	}
	var choice candidateChoice
	var err error
	losslessDeclined := false
	if len(candidates) == 0 {
		losslessDeclined = true
		err = errLosslessMissing
	} else {
		choice, err = pickCandidate(candidates, start, allowFallback, try)
		if err != nil && explicitLossless && !errors.Is(err, errBothMethodsFailed) &&
			(isLicenseRefused(err) || errors.Is(err, errRequestedFormatRefused) || errors.Is(err, errAllFormatsRefused)) {
			losslessDeclined = true
		}
	}
	if losslessDeclined {
		market.await(marketAwait)
		if !status.losslessRegionListed() {
			return fmt.Errorf("%w: %w", errLosslessUnavailable, err)
		}
		status.noLossless("Spotify declined FLAC for this track.")
		next := nextBestCandidates(audioFiles)
		if len(next) == 0 {
			return fmt.Errorf("%w: no other supported format is available for this track", errQuality)
		}
		if !askNextBest(audioDescription(next[0])) {
			return fmt.Errorf("%w: Lossless is unavailable in this country and the next best format was not used", errQuality)
		}
		candidates = next
		start = 0
		allowFallback = true
		choice, err = pickCandidate(candidates, start, allowFallback, try)
		if err != nil {
			if errors.Is(err, errBothMethodsFailed) {
				return err
			}
			return fmt.Errorf("%w: %w", errTryLater, err)
		}
	}
	if err != nil {
		if errors.Is(err, errBothMethodsFailed) {
			return err
		}
		if isRateLimited(err) {
			options.debug.Printf("rate_limited kind=%s id=%s", kind, id)
		}
		if kind == "track" && !options.relinked && relinkTrigger(err, allowFallback) {
			link, relinkErr := currentTrackLink(ctx, sp, track, mediaID)
			if relinkErr == nil {
				status.printf("Spotify refused this track ID; retrying with the current ID %s\n", link)
				retry := options
				retry.Link = link
				retry.relinked = true
				return download(ctx, licenseCtx, retry, sess, client, saved)
			}
			err = fmt.Errorf("%w; %s", err, relinkHint)
		}
		if kind == "track" && matchesAudioQuality(candidates[start].File.GetFormat(), "flac") &&
			(errors.Is(err, errRequestedFormatRefused) || errors.Is(err, errAllFormatsRefused)) {
			status.noLossless("Spotify declined FLAC for this track.")
		}
		return err
	}
	selected := candidates[choice.index]
	file := selected.File
	engine := choice.engine
	if engine != nil {
		defer engine.Close()
	}
	fresh := choice.index != start
	if len(choice.tried) > 0 {
		if matchesAudioQuality(candidates[start].File.GetFormat(), "flac") && !matchesAudioQuality(file.GetFormat(), "flac") {
			status.noLossless("Spotify declined FLAC for this track.")
		}
		refused := strings.Join(choice.tried, ", ")
		status.printf("Spotify refused %s for this track; using %s instead.\n", refused, audioDescription(selected))
		options.debug.Printf("format_fallback refused=%q selected=%s", refused, file.GetFormat())
	}
	bitrate := int64(selected.AverageBitrate)
	if bitrate == 0 {
		bitrate = nominalAudioBitrate(file.GetFormat())
	}
	status.audio(file.FileId, file.Format.String(), bitrate)

	resolved, err := sp.ResolveStorageInteractive(ctx, file.FileId, file.Format, false)
	if err != nil {
		return fmt.Errorf("Storage Resolve: %w", err)
	}
	if len(resolved.Cdnurl) == 0 {
		return fmt.Errorf("Spotify returned no CDN URL")
	}

	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return err
	}
	outputPath, err := renderOutputPath(options, track, audioExtension(file.GetFormat()))
	if err != nil {
		return err
	}
	outputPath, err = prepareOutputPath(outputPath, options.OnDuplicate)
	if err != nil {
		if errors.Is(err, errDuplicate) {
			saved.audio = outputPath
			if options.Video {
				return saveVideo()
			}
		}
		return err
	}
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return err
	}
	if err != nil {
		return err
	}
	partPath := outputPath + ".part"
	partFlags := os.O_CREATE | os.O_RDWR
	if fresh {
		partFlags |= os.O_TRUNC
	}
	out, err := os.OpenFile(partPath, partFlags, 0o644)
	if err != nil {
		return fmt.Errorf("output file: %w", err)
	}
	defer out.Close()
	resumeOffset, err := out.Seek(0, io.SeekEnd)
	if err != nil {
		return fmt.Errorf("resume position: %w", err)
	}

	downloadClient := *client
	downloadClient.Timeout = 0
	var lastErr error
	refreshCount := 0
	for attempt := 0; attempt < len(resolved.Cdnurl); attempt++ {
		cdnURL := resolved.Cdnurl[attempt]
		if _, err := out.Seek(resumeOffset, io.SeekStart); err != nil {
			return err
		}
		if err := out.Truncate(resumeOffset); err != nil {
			return err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, cdnURL, nil)
		if err != nil {
			lastErr = err
			continue
		}
		if resumeOffset > 0 {
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-", resumeOffset))
		}
		resp, err := doWithRetry(ctx, &downloadClient, req)
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable && resumeOffset > 0 {
			resp.Body.Close()
			resumeOffset = 0
			if _, err := out.Seek(0, io.SeekStart); err != nil {
				return err
			}
			if err := out.Truncate(0); err != nil {
				return err
			}
			attempt--
			continue
		}
		if resp.StatusCode == http.StatusForbidden && refreshCount == 0 {
			resp.Body.Close()
			refreshCount++
			resolved, err = sp.ResolveStorageInteractive(ctx, file.FileId, file.Format, false)
			if err != nil {
				lastErr = err
				continue
			}
			if len(resolved.Cdnurl) == 0 {
				lastErr = fmt.Errorf("the renewed storage resolve response contains no CDN URL")
				break
			}
			attempt = -1
			continue
		}
		if resp.StatusCode != http.StatusOK && !(resumeOffset > 0 && resp.StatusCode == http.StatusPartialContent) {
			resp.Body.Close()
			lastErr = fmt.Errorf("CDN HTTP %d", resp.StatusCode)
			continue
		}
		if resumeOffset > 0 && resp.StatusCode == http.StatusPartialContent {
			var start int64
			if _, err := fmt.Sscanf(resp.Header.Get("Content-Range"), "bytes %d-", &start); err != nil || start != resumeOffset {
				resp.Body.Close()
				resumeOffset = 0
				if _, err := out.Seek(0, io.SeekStart); err != nil {
					return err
				}
				if err := out.Truncate(0); err != nil {
					return err
				}
				attempt--
				continue
			}
		}
		if resumeOffset > 0 && resp.StatusCode == http.StatusOK {
			resumeOffset = 0
			if _, err := out.Seek(0, 0); err != nil {
				return err
			}
			if err := out.Truncate(0); err != nil {
				return err
			}
		}
		var writer io.Writer = out
		if engine != nil {
			writer = &ctrWriter{writer: out, engine: engine, offset: uint64(resumeOffset)}
		}
		_, err = io.CopyBuffer(writer, resp.Body, make([]byte, 256*1024))
		resp.Body.Close()
		if err == nil {
			if err := out.Sync(); err != nil {
				return err
			}
			if err := out.Close(); err != nil {
				return err
			}
			if err := validateAudio(partPath, file.GetFormat()); err != nil {
				return err
			}
			if err := normalizeAudio(partPath, file.GetFormat()); err != nil {
				return err
			}
			if err := finishAudioFile(partPath, outputPath, options.fallbackFormat(kind, selected), &status); err != nil {
				return err
			}
			saved.audio = outputPath
			if err := embedMetadata(ctx, client, track, options.Link, outputPath, outputDir); err != nil {
				status.printf("Warning: could not embed metadata/cover: %v\n", err)
			}
			if options.Lyrics && kind != "episode" {
				lyricsPath, err := downloadLyrics(ctx, mediaID, outputPath)
				if err != nil {
					status.printf("Warning: could not download lyrics for %s: %v\n", track.GetName(), err)
				} else if lyricsPath != "" {
					status.printf("Lyrics completed: %s\n", lyricsPath)
				} else {
					status.printf("No lyrics available on Spotify for %s\n", track.GetName())
				}
			}
			if options.Verify {
				if err := verifyMedia(ctx, outputPath); err != nil {
					return err
				}
				status.printf("Validated: %s\n", outputPath)
			}
			if options.Video {
				if err := saveVideo(); err != nil {
					return fmt.Errorf("video download: %w", err)
				}
			}
			return nil
		}
		lastErr = err
		resumeOffset, _ = out.Seek(0, io.SeekEnd)
	}
	return fmt.Errorf("CDN download: %w", lastErr)
}
