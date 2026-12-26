package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"

	librespot "github.com/devgianlu/go-librespot"
	extmetadatapb "github.com/devgianlu/go-librespot/proto/spotify/extendedmetadata"
	metadatapb "github.com/devgianlu/go-librespot/proto/spotify/metadata"
	"github.com/devgianlu/go-librespot/session"
)

type batchResult struct {
	link string
	path string
	err  error
}

var errNotStarted = errors.New("not started")

type playlistInfo struct {
	name     string
	imageURL string
}

func resolveLinks(ctx context.Context, options cliOptions) ([]string, *playlistInfo, error) {
	if info, err := os.Stat(options.link); err == nil && info.Mode().IsRegular() {
		data, err := os.ReadFile(options.link)
		if err != nil {
			return nil, nil, err
		}
		var links []string
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			nested := options
			nested.link = line
			resolved, _, err := resolveLinks(ctx, nested)
			if err != nil {
				return nil, nil, fmt.Errorf("%s: %w", line, err)
			}
			links = append(links, resolved...)
		}
		return links, nil, nil
	}
	kind, id := splitSpotifyLink(options.link)
	if kind == "track" || kind == "episode" {
		canonical := canonicalTrack(options.link)
		if canonical == "" {
			return nil, nil, fmt.Errorf("a valid Spotify track or episode link is required")
		}
		return []string{canonical}, nil, nil
	}
	if kind != "album" && kind != "artist" && kind != "playlist" {
		return nil, nil, fmt.Errorf("a supported Spotify link or link list is required")
	}
	sess, _, err := openSession(ctx, options)
	if err != nil {
		return nil, nil, err
	}
	defer sess.Close()
	sp := sess.Spclient()
	var links []string
	var info *playlistInfo
	switch kind {
	case "album":
		albumID, err := librespot.SpotifyIdFromBase62(librespot.SpotifyIdTypeAlbum, id)
		if err != nil {
			return nil, nil, err
		}
		var album metadatapb.Album
		if err := sp.ExtendedMetadataSimple(ctx, *albumID, extmetadatapb.ExtensionKind_ALBUM_V4, &album); err != nil {
			return nil, nil, fmt.Errorf("album metadata: %w", err)
		}
		for _, disc := range album.Disc {
			for _, track := range disc.Track {
				links = append(links, trackLink(track))
			}
		}
	case "artist":
		artistID, err := librespot.SpotifyIdFromBase62(librespot.SpotifyIdTypeArtist, id)
		if err != nil {
			return nil, nil, err
		}
		var artist metadatapb.Artist
		if err := sp.ExtendedMetadataSimple(ctx, *artistID, extmetadatapb.ExtensionKind_ARTIST_V4, &artist); err != nil {
			return nil, nil, fmt.Errorf("artist metadata: %w", err)
		}
		for _, group := range artist.TopTrack {
			for _, track := range group.Track {
				links = append(links, trackLink(track))
			}
		}
		for _, group := range [][]*metadatapb.AlbumGroup{artist.AlbumGroup, artist.SingleGroup, artist.CompilationGroup, artist.AppearsOnGroup} {
			for _, albumGroup := range group {
				for _, album := range albumGroup.Album {
					for _, disc := range album.Disc {
						for _, track := range disc.Track {
							links = append(links, trackLink(track))
						}
					}
				}
			}
		}
	case "playlist":
		playlistID, err := librespot.SpotifyIdFromBase62(librespot.SpotifyIdTypePlaylist, id)
		if err != nil {
			return nil, nil, err
		}
		playlist, err := sp.PlaylistContext(ctx, *playlistID)
		if err != nil {
			return nil, nil, fmt.Errorf("Playlist: %w", err)
		}
		if len(playlist.Pages) == 0 {
			return nil, nil, fmt.Errorf("playlist contains no track page")
		}
		info = &playlistInfo{name: playlist.Metadata["context_description"], imageURL: playlist.Metadata["image_url"]}
		if info.name == "" {
			info.name = id
		}
		if owner := playlist.Metadata["context_owner"]; owner != "" {
			info.name += " by " + owner
		}
		page := playlist.Pages[0]
		for {
			for _, track := range page.Tracks {
				links = append(links, track.GetUri())
			}
			if page.NextPageUrl == "" {
				break
			}
			page, err = sp.PlaylistPage(ctx, page.NextPageUrl)
			if err != nil {
				return nil, nil, fmt.Errorf("playlist page: %w", err)
			}
		}
	}
	return links, info, nil
}

func splitSpotifyLink(link string) (string, string) {
	for _, prefix := range []string{"track", "episode", "album", "artist", "playlist"} {
		if strings.HasPrefix(link, "spotify:"+prefix+":") {
			return prefix, strings.TrimPrefix(link, "spotify:"+prefix+":")
		}
		marker := "/" + prefix + "/"
		if strings.Contains(link, marker) {
			tail := strings.SplitN(strings.SplitN(link, marker, 2)[1], "?", 2)[0]
			if prefix == "track" && strings.HasPrefix(tail, "spotify:track:") {
				return "track", tail
			}
			return prefix, tail
		}
	}
	if strings.HasPrefix(link, "spotify:track:") {
		return "track", strings.TrimPrefix(link, "spotify:track:")
	}
	return "", ""
}

func trackLink(track *metadatapb.Track) string {
	if uri := track.GetCanonicalUri(); uri != "" {
		return uri
	}
	if len(track.GetGid()) == 16 {
		return librespot.SpotifyIdFromGid(librespot.SpotifyIdTypeTrack, track.GetGid()).Uri()
	}
	return ""
}

// The limit applies to distinct jobs. Keep every occurrence of those jobs for M3U8.
func planLinks(links []string, limit int) (queue, order []string) {
	seen := make(map[string]bool)
	for _, link := range links {
		canonical := canonicalTrack(link)
		if canonical == "" {
			continue
		}
		if !seen[canonical] {
			if limit > 0 && len(queue) >= limit {
				continue
			}
			seen[canonical] = true
			queue = append(queue, canonical)
		}
		order = append(order, canonical)
	}
	return queue, order
}

func run(ctx context.Context, options cliOptions) error {
	kind, id := splitSpotifyLink(options.link)
	if kind == "" {
		kind = "file"
		id = "<redacted>"
	}
	options.debug.Printf("command_start version=%s input_kind=%s input_id=%s concurrent=%d audio_quality=%s video=%t video_only=%t verify=%t", currentVersion, kind, id, options.concurrent, options.audioQuality, options.video, options.videoOnly, options.verify)
	if options.selfTest {
		sess, client, err := openSession(ctx, options)
		if err != nil {
			return err
		}
		defer sess.Close()
		return selfTest(ctx, sess.Spclient(), client)
	}
	links, playlist, err := resolveLinks(ctx, options)
	if err != nil {
		return err
	}
	queue, order := planLinks(links, options.limit)
	if len(queue) == 0 {
		return fmt.Errorf("no tracks found to download")
	}
	var index map[string]mediaPaths
	if options.onDuplicate == "skip" {
		index, err = buildDuplicateIndex(options.outputDir)
		if err != nil {
			return err
		}
	}
	pending, paths := planDownloads(queue, options, index)
	if len(pending) == 0 {
		fmt.Println("All existing files will be skipped")
		if playlist != nil {
			return savePlaylist(ctx, options.outputDir, playlist, order, paths)
		}
		return nil
	}
	workers := options.concurrent
	if workers == 0 {
		workers = 2
	}
	if workers < 1 || workers > 3 {
		return fmt.Errorf("--concurrent must be between 1 and 3")
	}
	if options.selectFormat {
		workers = 1
	}
	licenseCtx, cancelLicenses := context.WithCancel(ctx)
	defer cancelLicenses()
	var rateLimited atomic.Bool
	var pacingMu sync.Mutex
	var started int
	jobs := make(chan cliOptions)
	results := make(chan batchResult, len(pending))
	var workersWG sync.WaitGroup
	workersWG.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer workersWG.Done()
			var sess *session.Session
			var client *http.Client
			var sessionErr error
			defer func() {
				if sess != nil {
					sess.Close()
				}
			}()
			for jobOptions := range jobs {
				link := jobOptions.link
				if rateLimited.Load() {
					results <- batchResult{link: link, err: errNotStarted}
					continue
				}
				pacingMu.Lock()
				index := started
				started++
				pacingErr := waitForPacing(ctx, index)
				limited := rateLimited.Load()
				pacingMu.Unlock()
				if pacingErr != nil {
					results <- batchResult{link: link, err: pacingErr}
					continue
				}
				if limited {
					results <- batchResult{link: link, err: errNotStarted}
					continue
				}
				if sess == nil && sessionErr == nil {
					sess, client, sessionErr = openSession(ctx, options)
				}
				if sessionErr != nil {
					results <- batchResult{link: link, err: sessionErr}
					continue
				}
				var saved mediaPaths
				err := download(ctx, licenseCtx, jobOptions, sess, client, &saved)
				if err != nil {
					if errors.Is(err, errRateLimited) {
						rateLimited.Store(true)
						cancelLicenses()
					} else if rateLimited.Load() {
						err = errNotStarted
					}
				}
				// A combined request may have needed only the video. Keep its existing audio entry.
				results <- batchResult{link: link, path: saved.playlistPath(options.videoOnly), err: err}
			}
		}()
	}
	go func() {
		for _, job := range pending {
			if rateLimited.Load() {
				break
			}
			jobs <- job
		}
		close(jobs)
	}()
	workersWG.Wait()
	close(results)
	var failures []string
	received, succeeded, notStarted := 0, 0, 0
	for result := range results {
		received++
		if result.path != "" {
			paths[result.link] = result.path
		}
		if result.err == nil || errors.Is(result.err, errDuplicate) {
			succeeded++
			continue
		}
		if errors.Is(result.err, errNotStarted) {
			notStarted++
			continue
		}
		failures = append(failures, fmt.Sprintf("%s: %v", result.link, result.err))
	}
	notStarted += len(pending) - received
	fmt.Printf("Downloads completed: %d succeeded, %d failed", succeeded, len(failures))
	if notStarted > 0 {
		fmt.Printf(", %d not started", notStarted)
	}
	fmt.Println()
	if playlist != nil {
		if err := savePlaylist(ctx, options.outputDir, playlist, order, paths); err != nil {
			failures = append(failures, err.Error())
		}
	}
	var messages []string
	if len(failures) > 0 {
		messages = append(messages, fmt.Sprintf("failed downloads:\n%s", strings.Join(failures, "\n")))
	}
	if rateLimited.Load() {
		messages = append(messages, fmt.Sprintf("%v; wait and run the command again, completed files are kept", errRateLimited))
	}
	if len(messages) > 0 {
		return errors.New(strings.Join(messages, "\n"))
	}
	return nil
}
