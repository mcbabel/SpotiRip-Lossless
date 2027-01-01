package main

import (
	"bufio"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	audiofilespb "github.com/devgianlu/go-librespot/proto/spotify/extendedmetadata/audiofiles"
	metadatapb "github.com/devgianlu/go-librespot/proto/spotify/metadata"
	streamingpb "github.com/devgianlu/go-librespot/proto/spotify/streaming"
	"github.com/devgianlu/go-librespot/spclient"
	"github.com/mcbabel/SpotiRip-Lossless/internal/spotifyclean"
)

var errRateLimited = errors.New("Spotify temporarily limited requests")

var errAllFormatsRefused = errors.New("Spotify refused the license for every available format")

var errRequestedFormatRefused = errors.New("the requested format was refused")

var errBothMethodsFailed = errors.New("both license methods failed")

func supportedAudioFormat(format metadatapb.AudioFile_Format) bool {
	switch format {
	case metadatapb.AudioFile_FLAC_FLAC, metadatapb.AudioFile_FLAC_FLAC_24BIT,
		metadatapb.AudioFile_OGG_VORBIS_96, metadatapb.AudioFile_OGG_VORBIS_160,
		metadatapb.AudioFile_OGG_VORBIS_320, audioFormatOGGVorbis160000Unencrypted,
		metadatapb.AudioFile_AAC_24:
		return true
	}
	return false
}

func isSpACAudioFormat(format metadatapb.AudioFile_Format) bool {
	return format == metadatapb.AudioFile_AAC_24
}

func isOggAudioFormat(format metadatapb.AudioFile_Format) bool {
	switch format {
	case metadatapb.AudioFile_OGG_VORBIS_96, metadatapb.AudioFile_OGG_VORBIS_160,
		metadatapb.AudioFile_OGG_VORBIS_320, audioFormatOGGVorbis160000Unencrypted:
		return true
	}
	return false
}

func audioCandidates(files []*audiofilespb.ExtendedAudioFile, quality string) []*audiofilespb.ExtendedAudioFile {
	available := make([]*audiofilespb.ExtendedAudioFile, 0, len(files))
	for _, entry := range files {
		if entry == nil || entry.File == nil || entry.File.Format == nil {
			continue
		}
		if !supportedAudioFormat(entry.File.GetFormat()) || !matchesAudioQuality(entry.File.GetFormat(), quality) {
			continue
		}
		available = append(available, entry)
	}
	sort.SliceStable(available, func(i, j int) bool {
		return audioQuality(available[i]) > audioQuality(available[j])
	})
	return available
}

func candidateError(quality string) error {
	switch quality {
	case "aac":
		return fmt.Errorf("this track does not offer AAC")
	case "", "best":
		return fmt.Errorf("no supported audio format is available for this track; supported formats: FLAC and Ogg Vorbis")
	default:
		return fmt.Errorf("this track does not offer the requested format (%s)", quality)
	}
}

func promptCandidate(candidates []*audiofilespb.ExtendedAudioFile) (int, error) {
	labels := make([]string, len(candidates))
	for index, entry := range candidates {
		labels[index] = audioDescription(entry)
	}
	status.formats(labels)
	reader := bufio.NewReader(os.Stdin)
	for {
		if !status.structured {
			fmt.Print("Selection [1 = highest quality]: ")
		}
		input, err := reader.ReadString('\n')
		if err != nil && len(input) == 0 {
			return 0, nil
		}
		input = strings.TrimSpace(input)
		if input == "" {
			return 0, nil
		}
		choice, parseErr := strconv.Atoi(input)
		if parseErr == nil && choice >= 1 && choice <= len(candidates) {
			return choice - 1, nil
		}
		if status.structured {
			status.formats(labels)
			continue
		}
		status.printf("Enter a number from 1 to %d.\n", len(candidates))
	}
}

func licenseStatus(err error) int {
	var status *spclient.PlayPlayStatusError
	if errors.As(err, &status) {
		return status.StatusCode
	}
	return 0
}

func isLicenseRefused(err error) bool {
	return licenseStatus(err) == http.StatusForbidden
}

func isRateLimited(err error) bool {
	return licenseStatus(err) == http.StatusTooManyRequests
}

func licenseRetryable(err error) bool {
	switch licenseStatus(err) {
	case 0:
		return true
	case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}

type licenseFunc func(ctx context.Context, sp *spclient.Spclient, file *metadatapb.AudioFile) (*spotifyclean.Engine, error)

var acquireLicense licenseFunc = playPlayLicense

var streamingLicense atomic.Bool

const playPlayClientID = "65b708073fc0480ea92a077233ca87bd"

func clientTimeZone() string {
	if tz := strings.TrimSpace(os.Getenv("TZ")); tz != "" {
		return tz
	}
	if data, err := os.ReadFile("/etc/timezone"); err == nil {
		if tz := strings.TrimSpace(string(data)); tz != "" {
			return tz
		}
	}
	if target, err := os.Readlink("/etc/localtime"); err == nil {
		if index := strings.Index(target, "zoneinfo/"); index >= 0 {
			return target[index+len("zoneinfo/"):]
		}
	}
	return "UTC"
}

func clientLanguage() string {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		value := strings.TrimSpace(os.Getenv(name))
		if value == "" || value == "C" || value == "POSIX" {
			continue
		}
		if index := strings.IndexAny(value, "._"); index >= 0 {
			value = value[:index]
		}
		if index := strings.Index(value, "_"); index >= 0 {
			value = value[:index]
		}
		if value != "" {
			return strings.ToLower(value)
		}
	}
	return "en"
}

func licenseInteractivity() streamingpb.Interactivity {
	if streamingLicense.Load() {
		return streamingpb.Interactivity_INTERACTIVE
	}
	return streamingpb.Interactivity_DOWNLOAD
}

func requestPlayPlayLicense(ctx context.Context, sp *spclient.Spclient, file *metadatapb.AudioFile, metadata spotifyclean.ClientMetadata, interactivity streamingpb.Interactivity) (*streamingpb.PlayPlayLicenseResponse, error) {
	playPlayToken, err := hex.DecodeString(metadata.PlayPlayToken)
	if err != nil {
		return nil, fmt.Errorf("PlayPlay token: %w", err)
	}
	request := &streamingpb.PlayPlayLicenseRequest{
		Version:       ptr(metadata.PlayPlayVersion),
		Token:         playPlayToken,
		ContentType:   ptr(streamingpb.ContentType_AUDIO_TRACK),
		Interactivity: ptr(interactivity),
		Timestamp:     ptr(time.Now().Unix()),
	}
	return sp.PlayPlayRequestOnce(ctx, file.FileId, request)
}

func useStreamingLicense(message string) {
	if streamingLicense.CompareAndSwap(false, true) {
		status.println(message)
	}
}

func otherInteractivity(mode streamingpb.Interactivity) streamingpb.Interactivity {
	if mode == streamingpb.Interactivity_DOWNLOAD {
		return streamingpb.Interactivity_INTERACTIVE
	}
	return streamingpb.Interactivity_DOWNLOAD
}

func newEngine(license *streamingpb.PlayPlayLicenseResponse) (*spotifyclean.Engine, error) {
	engine, err := spotifyclean.New()
	if err != nil {
		return nil, err
	}
	key, err := engine.Derive(license.RawResponse)
	if err != nil {
		engine.Close()
		return nil, err
	}
	if err := engine.InitCipher(key); err != nil {
		engine.Close()
		return nil, err
	}
	return engine, nil
}

func playPlayLicense(ctx context.Context, sp *spclient.Spclient, file *metadatapb.AudioFile) (*spotifyclean.Engine, error) {
	if isClearAudioFormat(file.GetFormat()) {
		return nil, nil
	}
	metadata, err := spotifyclean.ReadClientMetadata()
	if err != nil {
		return nil, fmt.Errorf("client metadata: %w", err)
	}
	sp.SetAppVersion(metadata.AppVersion)
	sp.SetPlayPlayClientHeaders(playPlayClientID, clientTimeZone(), clientLanguage())
	mode := licenseInteractivity()
	license, err := requestPlayPlayLicense(ctx, sp, file, metadata, mode)
	if err != nil && isRateLimited(err) {
		status.println("Spotify rate limited this account. Testing the other license method.")
		other := otherInteractivity(mode)
		license, err = requestPlayPlayLicense(ctx, sp, file, metadata, other)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", errBothMethodsFailed, err)
		}
		streamingLicense.Store(other == streamingpb.Interactivity_INTERACTIVE)
		return newEngine(license)
	}
	if err != nil && mode == streamingpb.Interactivity_DOWNLOAD {
		license, err = requestPlayPlayLicense(ctx, sp, file, metadata, streamingpb.Interactivity_INTERACTIVE)
		if err == nil {
			useStreamingLicense("Download license unavailable; using the streaming license instead")
		}
	}
	if err != nil && licenseRetryable(err) {
		if waitErr := waitFor(ctx, jitterAround(3*time.Second, time.Second)); waitErr != nil {
			return nil, waitErr
		}
		license, err = requestPlayPlayLicense(ctx, sp, file, metadata, licenseInteractivity())
	}
	if err != nil {
		return nil, err
	}
	return newEngine(license)
}

type candidateChoice struct {
	index  int
	engine *spotifyclean.Engine
	tried  []string
}

func pickCandidate(candidates []*audiofilespb.ExtendedAudioFile, start int, allowFallback bool, try func(*metadatapb.AudioFile) (*spotifyclean.Engine, error)) (candidateChoice, error) {
	choice := candidateChoice{index: -1}
	for index := start; index < len(candidates); index++ {
		engine, err := try(candidates[index].File)
		if err == nil {
			choice.index = index
			choice.engine = engine
			return choice, nil
		}
		choice.tried = append(choice.tried, audioDescription(candidates[index]))
		if isRateLimited(err) {
			return choice, fmt.Errorf("%w: %w", errRateLimited, err)
		}
		if !isLicenseRefused(err) {
			return choice, err
		}
		if !allowFallback {
			return choice, refusedAlternativeError(candidates, start, choice.tried[0])
		}
	}
	if len(choice.tried) == 0 {
		return choice, errors.New("no audio candidate is available")
	}
	return choice, fmt.Errorf("%w (%s)", errAllFormatsRefused, strings.Join(choice.tried, ", "))
}

func refusedAlternativeError(candidates []*audiofilespb.ExtendedAudioFile, start int, refused string) error {
	alternatives := make([]string, 0, len(candidates)-start-1)
	for index := start + 1; index < len(candidates); index++ {
		alternatives = append(alternatives, audioDescription(candidates[index]))
	}
	if len(alternatives) == 0 {
		return fmt.Errorf("Spotify refused %s for this track and no other supported format is available (%w)", refused, errRequestedFormatRefused)
	}
	return fmt.Errorf("Spotify refused %s for this track; available alternatives: %s (%w)", refused, strings.Join(alternatives, ", "), errRequestedFormatRefused)
}
