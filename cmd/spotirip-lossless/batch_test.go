package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	audiofilespb "github.com/devgianlu/go-librespot/proto/spotify/extendedmetadata/audiofiles"
	metadatapb "github.com/devgianlu/go-librespot/proto/spotify/metadata"
	streamingpb "github.com/devgianlu/go-librespot/proto/spotify/streaming"
)

func quietStatus(t *testing.T) {
	t.Helper()
	out, errOut := status.out, status.errOut
	status.out, status.errOut = io.Discard, io.Discard
	t.Cleanup(func() { status.out, status.errOut = out, errOut })
}

func TestNeedsPause(t *testing.T) {
	for _, err := range []error{errBothMethodsFailed, errLosslessUnavailable, errRateLimited} {
		if !needsPause(err) {
			t.Fatalf("%v must trigger the retry pause", err)
		}
	}
	if needsPause(errAllFormatsRefused) {
		t.Fatal("a plain refusal must not trigger the retry pause")
	}
	if needsPause(errors.New("network down")) {
		t.Fatal("an unrelated error must not trigger the retry pause")
	}
}

func TestPauseReason(t *testing.T) {
	if got := pauseReason(errLosslessUnavailable); !strings.Contains(got, "Lossless") {
		t.Fatalf("reason = %q, want the Lossless wording", got)
	}
	if got := pauseReason(errBothMethodsFailed); !strings.Contains(got, "rate limited") {
		t.Fatalf("reason = %q, want the rate limit wording", got)
	}
}

func TestBatchControlPausesOnceThenStops(t *testing.T) {
	quietStatus(t)
	previous := retryPause
	retryPause = 10 * time.Millisecond
	t.Cleanup(func() { retryPause = previous })
	control := &batchControl{}
	retry, err := control.pause(context.Background(), "reason")
	if err != nil || !retry {
		t.Fatalf("first pause: retry=%v err=%v", retry, err)
	}
	if control.halted() {
		t.Fatal("the first pause must not stop the batch")
	}
	retry, err = control.pause(context.Background(), "reason")
	if err != nil || retry {
		t.Fatalf("second pause: retry=%v err=%v", retry, err)
	}
	if !control.halted() {
		t.Fatal("the second pause must stop the batch")
	}
}

func TestBatchControlPauseAfterStopDoesNotWait(t *testing.T) {
	quietStatus(t)
	previous := retryPause
	retryPause = time.Hour
	t.Cleanup(func() { retryPause = previous })
	control := &batchControl{}
	control.stop()
	start := time.Now()
	retry, err := control.pause(context.Background(), "reason")
	if err != nil || retry {
		t.Fatalf("retry=%v err=%v", retry, err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("a stopped batch waited %v", elapsed)
	}
}

func TestBatchControlWaitHonoursThePause(t *testing.T) {
	control := &batchControl{}
	control.until = time.Now().Add(60 * time.Millisecond)
	start := time.Now()
	if err := control.wait(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if elapsed := time.Since(start); elapsed < 40*time.Millisecond {
		t.Fatalf("waited %v, want the pause", elapsed)
	}
}

func TestBatchControlWaitStopsWithContext(t *testing.T) {
	control := &batchControl{}
	control.until = time.Now().Add(time.Hour)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := control.wait(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestNextBestIsAskedOnce(t *testing.T) {
	resetNextBest()
	t.Cleanup(resetNextBest)
	previous := promptNextBestFn
	calls := 0
	promptNextBestFn = func(string) bool { calls++; return true }
	t.Cleanup(func() { promptNextBestFn = previous })
	if !askNextBest("Ogg Vorbis 320") {
		t.Fatal("the answer must be accepted")
	}
	if !askNextBest("Ogg Vorbis 320") {
		t.Fatal("the stored answer must be reused")
	}
	if calls != 1 {
		t.Fatalf("prompted %d times, want 1", calls)
	}
}

func TestNextBestDeclinedIsRemembered(t *testing.T) {
	resetNextBest()
	t.Cleanup(resetNextBest)
	previous := promptNextBestFn
	calls := 0
	promptNextBestFn = func(string) bool { calls++; return false }
	t.Cleanup(func() { promptNextBestFn = previous })
	if askNextBest("Ogg Vorbis 320") {
		t.Fatal("the answer must be declined")
	}
	if askNextBest("Ogg Vorbis 320") {
		t.Fatal("the stored answer must be reused")
	}
	if calls != 1 {
		t.Fatalf("prompted %d times, want 1", calls)
	}
}

func TestParseNextBestAnswer(t *testing.T) {
	for input, want := range map[string]bool{
		"1": true, "y": true, "YES": true, "ja": true,
		"2": false, "n": false, "no": false, "": false,
	} {
		got, ok := parseNextBestAnswer(input)
		if !ok || got != want {
			t.Fatalf("%q = %v/%v, want %v/true", input, got, ok, want)
		}
	}
	if _, ok := parseNextBestAnswer("vielleicht"); ok {
		t.Fatal("an unknown answer must not be accepted")
	}
}

func TestNextBestCandidatesSkipFLAC(t *testing.T) {
	files := []*audiofilespb.ExtendedAudioFile{
		candidate(metadatapb.AudioFile_FLAC_FLAC_24BIT),
		candidate(metadatapb.AudioFile_OGG_VORBIS_320),
		candidate(metadatapb.AudioFile_OGG_VORBIS_160),
	}
	got := formats(nextBestCandidates(files))
	want := []metadatapb.AudioFile_Format{metadatapb.AudioFile_OGG_VORBIS_320, metadatapb.AudioFile_OGG_VORBIS_160}
	if len(got) != len(want) {
		t.Fatalf("candidates = %v, want %v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("candidates = %v, want %v", got, want)
		}
	}
}

func TestLosslessRegionListed(t *testing.T) {
	for code, want := range map[string]bool{"EG": true, "DE": false, "": false} {
		status.marketMu.Lock()
		status.market = ""
		status.marketMu.Unlock()
		status.setMarket(code)
		if got := status.losslessRegionListed(); got != want {
			t.Fatalf("market %q: listed = %v, want %v", code, got, want)
		}
	}
}

func TestMarketAwaitReturnsWhenSignalled(t *testing.T) {
	market.reset()
	t.Cleanup(market.reset)
	go func() {
		time.Sleep(20 * time.Millisecond)
		market.signal()
	}()
	start := time.Now()
	market.await(2 * time.Second)
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("await took %v, want the signal", elapsed)
	}
}

func TestMarketAwaitWaitsOnlyOnce(t *testing.T) {
	market.reset()
	t.Cleanup(market.reset)
	start := time.Now()
	market.await(60 * time.Millisecond)
	if elapsed := time.Since(start); elapsed < 40*time.Millisecond {
		t.Fatalf("first await took %v, want the timeout", elapsed)
	}
	start = time.Now()
	market.await(5 * time.Second)
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("second await took %v, want no wait", elapsed)
	}
}

func TestOtherInteractivity(t *testing.T) {
	if got := otherInteractivity(streamingpb.Interactivity_DOWNLOAD); got != streamingpb.Interactivity_INTERACTIVE {
		t.Fatalf("other = %v, want INTERACTIVE", got)
	}
	if got := otherInteractivity(streamingpb.Interactivity_INTERACTIVE); got != streamingpb.Interactivity_DOWNLOAD {
		t.Fatalf("other = %v, want DOWNLOAD", got)
	}
}

func TestLicenseRetryable(t *testing.T) {
	if !licenseRetryable(errors.New("network down")) {
		t.Fatal("network errors must be retried")
	}
	if !licenseRetryable(licenseStatusError(http.StatusServiceUnavailable)) {
		t.Fatal("transient server statuses must be retried")
	}
	if licenseRetryable(licenseStatusError(http.StatusForbidden)) {
		t.Fatal("a refused license must not be retried")
	}
	if licenseRetryable(licenseStatusError(http.StatusTooManyRequests)) {
		t.Fatal("a rate limit must be left to the batch")
	}
}
