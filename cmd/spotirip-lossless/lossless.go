package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	audiofilespb "github.com/devgianlu/go-librespot/proto/spotify/extendedmetadata/audiofiles"
)

// errLosslessMissing marks a track that offers no FLAC at all.
var errLosslessMissing = errors.New("Spotify offered no FLAC for this track")

// errLosslessUnavailable marks an explicit Lossless request that Spotify
// declines although the account country is not listed as unavailable. The
// batch waits once and tests both license methods again.
var errLosslessUnavailable = errors.New("Spotify declined Lossless for this account")

// nextBestChoice remembers the answer for the whole run. The question is
// asked once, and every later track of the same run follows that answer.
type nextBestChoice struct {
	mu       sync.Mutex
	decided  bool
	accepted bool
}

var nextBest nextBestChoice

// promptNextBestFn is replaceable in tests.
var promptNextBestFn = promptNextBest

func askNextBest(label string) bool {
	nextBest.mu.Lock()
	defer nextBest.mu.Unlock()
	if !nextBest.decided {
		nextBest.accepted = promptNextBestFn(label)
		nextBest.decided = true
	}
	return nextBest.accepted
}

func resetNextBest() {
	nextBest.mu.Lock()
	defer nextBest.mu.Unlock()
	nextBest.decided = false
	nextBest.accepted = false
}

func parseNextBestAnswer(input string) (accepted bool, ok bool) {
	switch strings.ToLower(strings.TrimSpace(input)) {
	case "1", "y", "yes", "j", "ja":
		return true, true
	case "2", "n", "no", "nein":
		return false, true
	case "":
		return false, true
	}
	return false, false
}

func promptNextBest(label string) bool {
	labels := []string{"Use " + label, "Cancel this track"}
	status.formats(labels)
	reader := bufio.NewReader(os.Stdin)
	for {
		if !status.structured {
			fmt.Print("Selection [1 = use it, 2 = cancel]: ")
		}
		input, err := reader.ReadString('\n')
		if err != nil && len(input) == 0 {
			return false
		}
		accepted, ok := parseNextBestAnswer(input)
		if ok {
			return accepted
		}
		if status.structured {
			status.formats(labels)
			continue
		}
		status.printf("Enter 1 or 2.\n")
	}
}

// nextBestCandidates lists every supported format except FLAC, best first.
func nextBestCandidates(files []*audiofilespb.ExtendedAudioFile) []*audiofilespb.ExtendedAudioFile {
	all := audioCandidates(files, "best")
	filtered := make([]*audiofilespb.ExtendedAudioFile, 0, len(all))
	for _, entry := range all {
		if !matchesAudioQuality(entry.File.GetFormat(), "flac") {
			filtered = append(filtered, entry)
		}
	}
	return filtered
}
