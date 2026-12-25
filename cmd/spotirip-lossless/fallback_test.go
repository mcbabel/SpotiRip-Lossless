package main

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	audiofilespb "github.com/devgianlu/go-librespot/proto/spotify/extendedmetadata/audiofiles"
	metadatapb "github.com/devgianlu/go-librespot/proto/spotify/metadata"
	streamingpb "github.com/devgianlu/go-librespot/proto/spotify/streaming"
	"github.com/devgianlu/go-librespot/spclient"
	"github.com/mcbabel/SpotiRip-Lossless/internal/spotifyclean"
)

func candidate(format metadatapb.AudioFile_Format) *audiofilespb.ExtendedAudioFile {
	return &audiofilespb.ExtendedAudioFile{File: &metadatapb.AudioFile{Format: ptr(format), FileId: []byte{byte(format)}}}
}

func allCandidates() []*audiofilespb.ExtendedAudioFile {
	return []*audiofilespb.ExtendedAudioFile{
		candidate(metadatapb.AudioFile_AAC_24),
		candidate(metadatapb.AudioFile_OGG_VORBIS_96),
		candidate(metadatapb.AudioFile_FLAC_FLAC_24BIT),
		candidate(metadatapb.AudioFile_Format(10)),
		candidate(metadatapb.AudioFile_OGG_VORBIS_320),
		candidate(metadatapb.AudioFile_FLAC_FLAC),
		candidate(metadatapb.AudioFile_OGG_VORBIS_160),
	}
}

func formats(entries []*audiofilespb.ExtendedAudioFile) []metadatapb.AudioFile_Format {
	result := make([]metadatapb.AudioFile_Format, 0, len(entries))
	for _, entry := range entries {
		result = append(result, entry.File.GetFormat())
	}
	return result
}

func licenseStatusError(status int) error {
	return &spclient.PlayPlayStatusError{StatusCode: status}
}

func TestAudioCandidatesKeepsSupportedFormatsBestFirst(t *testing.T) {
	want := []metadatapb.AudioFile_Format{
		metadatapb.AudioFile_FLAC_FLAC_24BIT,
		metadatapb.AudioFile_FLAC_FLAC,
		metadatapb.AudioFile_OGG_VORBIS_320,
		metadatapb.AudioFile_OGG_VORBIS_160,
		metadatapb.AudioFile_OGG_VORBIS_96,
		metadatapb.AudioFile_AAC_24,
	}
	got := formats(audioCandidates(allCandidates(), "best"))
	if len(got) != len(want) {
		t.Fatalf("candidates = %v, want %v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("candidates = %v, want %v", got, want)
		}
	}
}

func TestAudioCandidatesRespectsExplicitQuality(t *testing.T) {
	for quality, want := range map[string][]metadatapb.AudioFile_Format{
		"flac":   {metadatapb.AudioFile_FLAC_FLAC_24BIT, metadatapb.AudioFile_FLAC_FLAC},
		"ogg320": {metadatapb.AudioFile_OGG_VORBIS_320},
		"ogg160": {metadatapb.AudioFile_OGG_VORBIS_160},
		"aac":    {metadatapb.AudioFile_AAC_24},
	} {
		got := formats(audioCandidates(allCandidates(), quality))
		if len(got) != len(want) {
			t.Fatalf("%s candidates = %v, want %v", quality, got, want)
		}
		for index := range want {
			if got[index] != want[index] {
				t.Fatalf("%s candidates = %v, want %v", quality, got, want)
			}
		}
	}
}

func TestPickCandidateFallsBackAfterRefusal(t *testing.T) {
	candidates := audioCandidates(allCandidates(), "best")
	var tried []metadatapb.AudioFile_Format
	choice, err := pickCandidate(candidates, 0, true, func(file *metadatapb.AudioFile) (*spotifyclean.Engine, error) {
		tried = append(tried, file.GetFormat())
		if file.GetFormat() == metadatapb.AudioFile_FLAC_FLAC_24BIT || file.GetFormat() == metadatapb.AudioFile_FLAC_FLAC {
			return nil, licenseStatusError(http.StatusForbidden)
		}
		return nil, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if choice.index != 2 || candidates[choice.index].File.GetFormat() != metadatapb.AudioFile_OGG_VORBIS_320 {
		t.Fatalf("selected index %d (%v), want OGG_VORBIS_320", choice.index, candidates[choice.index].File.GetFormat())
	}
	if len(choice.tried) != 2 || len(tried) != 3 {
		t.Fatalf("tried %v, refused %v", tried, choice.tried)
	}
}

func TestPickCandidateStopsOnRateLimit(t *testing.T) {
	candidates := audioCandidates(allCandidates(), "best")
	attempts := 0
	_, err := pickCandidate(candidates, 0, true, func(*metadatapb.AudioFile) (*spotifyclean.Engine, error) {
		attempts++
		return nil, licenseStatusError(http.StatusTooManyRequests)
	})
	if !errors.Is(err, errRateLimited) {
		t.Fatalf("error = %v, want rate limit", err)
	}
	if attempts != 1 {
		t.Fatalf("attempts = %d, want 1", attempts)
	}
}

func TestPickCandidateWithoutFallback(t *testing.T) {
	candidates := audioCandidates(allCandidates(), "best")
	attempts := 0
	_, err := pickCandidate(candidates, 0, false, func(*metadatapb.AudioFile) (*spotifyclean.Engine, error) {
		attempts++
		return nil, licenseStatusError(http.StatusForbidden)
	})
	if err == nil || !strings.Contains(err.Error(), "available alternatives") || !strings.Contains(err.Error(), "Ogg Vorbis") {
		t.Fatalf("unexpected error: %v", err)
	}
	if attempts != 1 {
		t.Fatalf("attempts = %d, want 1", attempts)
	}
}

func TestPickCandidateAllRefused(t *testing.T) {
	candidates := audioCandidates(allCandidates(), "best")
	_, err := pickCandidate(candidates, 0, true, func(*metadatapb.AudioFile) (*spotifyclean.Engine, error) {
		return nil, licenseStatusError(http.StatusForbidden)
	})
	if err == nil || !strings.Contains(err.Error(), "every available format") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestPickCandidateKeepsOtherErrors(t *testing.T) {
	candidates := audioCandidates(allCandidates(), "best")
	attempts := 0
	_, err := pickCandidate(candidates, 0, true, func(*metadatapb.AudioFile) (*spotifyclean.Engine, error) {
		attempts++
		return nil, errors.New("network down")
	})
	if err == nil || err.Error() != "network down" {
		t.Fatalf("unexpected error: %v", err)
	}
	if attempts != 1 {
		t.Fatalf("attempts = %d, want 1", attempts)
	}
}

func TestCandidateErrorForAAC(t *testing.T) {
	if err := candidateError("aac"); err == nil || !strings.Contains(err.Error(), "does not offer AAC") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLicenseInteractivity(t *testing.T) {
	streamingLicense.Store(false)
	if got := licenseInteractivity(); got != streamingpb.Interactivity_DOWNLOAD {
		t.Fatalf("interactivity = %v, want DOWNLOAD", got)
	}
	streamingLicense.Store(true)
	defer streamingLicense.Store(false)
	if got := licenseInteractivity(); got != streamingpb.Interactivity_INTERACTIVE {
		t.Fatalf("interactivity = %v, want INTERACTIVE", got)
	}
}

func TestClientTimeZone(t *testing.T) {
	t.Setenv("TZ", "Europe/Vienna")
	if got := clientTimeZone(); got != "Europe/Vienna" {
		t.Fatalf("time zone = %q, want Europe/Vienna", got)
	}
	t.Setenv("TZ", "")
	if got := clientTimeZone(); got == "" {
		t.Fatal("time zone must not be empty")
	}
}

func TestClientLanguage(t *testing.T) {
	for _, testCase := range []struct {
		name  string
		value string
		want  string
	}{
		{"LANG", "de_DE.UTF-8", "de"},
		{"LANG", "en_US", "en"},
		{"LANG", "C", "en"},
		{"LC_ALL", "fr_FR.UTF-8", "fr"},
	} {
		t.Setenv("LC_ALL", "")
		t.Setenv("LC_MESSAGES", "")
		t.Setenv("LANG", "")
		t.Setenv(testCase.name, testCase.value)
		if got := clientLanguage(); got != testCase.want {
			t.Fatalf("%s=%s: language = %q, want %q", testCase.name, testCase.value, got, testCase.want)
		}
	}
}
