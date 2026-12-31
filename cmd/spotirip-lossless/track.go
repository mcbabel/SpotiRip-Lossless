package main

import (
	"fmt"
	"regexp"

	librespot "github.com/devgianlu/go-librespot"
)

var trackURLPattern = regexp.MustCompile(`(?:spotify:track:|open\.spotify\.com/(?:intl-[\w-]+/)?track/)([A-Za-z0-9]{22})`)

func parseTrack(value string) (*librespot.SpotifyId, error) {
	match := trackURLPattern.FindStringSubmatch(value)
	if match == nil {
		return nil, fmt.Errorf("a Spotify track link is required")
	}
	id, err := librespot.SpotifyIdFromBase62(librespot.SpotifyIdTypeTrack, match[1])
	if err != nil {
		return nil, err
	}
	return id, nil
}

func ptr[T any](value T) *T { return &value }
