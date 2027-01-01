package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	librespot "github.com/devgianlu/go-librespot"
	extmetadatapb "github.com/devgianlu/go-librespot/proto/spotify/extendedmetadata"
	metadatapb "github.com/devgianlu/go-librespot/proto/spotify/metadata"
	"github.com/devgianlu/go-librespot/session"
	"github.com/mcbabel/SpotiRip-Lossless/internal/command"
)

type batchResult struct {
	link string
	path string
	err  error
}

var errSource = errors.New("invalid or empty source")

var errNotStarted = errors.New("not started")

// retryPause is the single wait before both license methods are tested again.
var retryPause = 5 * time.Minute

var errTryLater = errors.New("please try again in 30 minutes")

const stopMessage = "Still not working with both license methods. Please try again in 30 minutes. Completed files are kept."

func needsPause(err error) bool {
	return errors.Is(err, errBothMethodsFailed) || errors.Is(err, errLosslessUnavailable) || errors.Is(err, errRateLimited)
}

func pauseReason(err error) string {
	if errors.Is(err, errLosslessUnavailable) {
		return "Spotify still declines Lossless for this account."
	}
	return "Both license methods are rate limited."
}

type batchControl struct {
	mu      sync.Mutex
	paused  bool
	stopped bool
	until   time.Time
}

func (c *batchControl) halted() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.stopped
}

func (c *batchControl) wait(ctx context.Context) error {
	c.mu.Lock()
	until := c.until
	c.mu.Unlock()
	if delay := time.Until(until); delay > 0 {
		return waitFor(ctx, delay)
	}
	return nil
}

// pause waits once per run and reports whether the caller may test again.
func (c *batchControl) pause(ctx context.Context, reason string) (bool, error) {
	c.mu.Lock()
	switch {
	case c.stopped:
		c.mu.Unlock()
		return false, nil
	case c.paused:
		c.stopped = true
		c.mu.Unlock()
		status.println(stopMessage)
		return false, nil
	}
	c.paused = true
	c.until = time.Now().Add(retryPause)
	c.mu.Unlock()
	status.println(reason)
	status.printf("Waiting %s, then testing both license methods again.\n", formatWait(retryPause))
	if err := waitFor(ctx, retryPause); err != nil {
		return false, err
	}
	return true, nil
}

func (c *batchControl) stop() {
	c.mu.Lock()
	c.stopped = true
	c.mu.Unlock()
}

type batchPacer struct {
	mu      sync.Mutex
	started int
}

func (p *batchPacer) next(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	index := p.started
	p.started++
	return waitForPacing(ctx, index)
}

func downloadJobs(ctx context.Context, options cliOptions, jobs []cliOptions, workers int, control *batchControl, pacer *batchPacer) []batchResult {
	queue := make(chan cliOptions)
	results := make(chan batchResult, len(jobs))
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
			for jobOptions := range queue {
				if control.halted() {
					results <- batchResult{link: jobOptions.Link, err: errNotStarted}
					continue
				}
				if err := control.wait(ctx); err != nil {
					results <- batchResult{link: jobOptions.Link, err: err}
					continue
				}
				if err := pacer.next(ctx); err != nil {
					results <- batchResult{link: jobOptions.Link, err: err}
					continue
				}
				if sess == nil && sessionErr == nil {
					sess, client, sessionErr = openSession(ctx, options)
				}
				if sessionErr != nil {
					results <- batchResult{link: jobOptions.Link, err: sessionErr}
					continue
				}
				var saved mediaPaths
				err := download(ctx, ctx, jobOptions, sess, client, &saved)
				if err != nil && needsPause(err) {
					if control.halted() {
						err = errNotStarted
					} else {
						retry, pauseErr := control.pause(ctx, pauseReason(err))
						switch {
						case pauseErr != nil:
							err = pauseErr
						case !retry:
							err = fmt.Errorf("%w: %w", errTryLater, err)
						default:
							saved = mediaPaths{}
							err = download(ctx, ctx, jobOptions, sess, client, &saved)
							if err != nil && needsPause(err) {
								control.stop()
								status.println(stopMessage)
								err = fmt.Errorf("%w: %w", errTryLater, err)
							}
						}
					}
				}
				// A combined request may have needed only the video. Keep its existing audio entry.
				results <- batchResult{link: jobOptions.Link, path: saved.playlistPath(jobOptions.VideoOnly), err: err}
			}
		}()
	}
	go func() {
		for _, job := range jobs {
			queue <- job
		}
		close(queue)
	}()
	workersWG.Wait()
	close(results)
	collected := make([]batchResult, 0, len(jobs))
	for result := range results {
		collected = append(collected, result)
	}
	return collected
}

type playlistInfo struct {
	name     string
	imageURL string
}

func resolveLinks(ctx context.Context, options cliOptions) ([]string, *playlistInfo, error) {
	if info, err := os.Stat(options.Link); err == nil && info.Mode().IsRegular() {
		data, err := os.ReadFile(options.Link)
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
			nested.Link = line
			resolved, _, err := resolveLinks(ctx, nested)
			if err != nil {
				return nil, nil, fmt.Errorf("%s: %w", line, err)
			}
			links = append(links, resolved...)
		}
		return links, nil, nil
	}
	kind, id := splitSpotifyLink(options.Link)
	if kind == "track" || kind == "episode" {
		canonical := canonicalTrack(options.Link)
		if canonical == "" {
			return nil, nil, fmt.Errorf("%w: a valid Spotify track or episode link is required", errSource)
		}
		return []string{canonical}, nil, nil
	}
	if kind != "album" && kind != "artist" && kind != "playlist" {
		return nil, nil, fmt.Errorf("%w: a supported Spotify link or link list is required", errSource)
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
	kind, id := splitSpotifyLink(options.Link)
	if kind == "" {
		kind = "file"
		id = "<redacted>"
	}
	options.debug.Printf("command_start version=%s input_kind=%s input_id=%s concurrent=%d audio_quality=%s video=%t video_only=%t verify=%t", currentVersion, kind, id, options.Concurrent, options.AudioQuality, options.Video, options.VideoOnly, options.Verify)
	if options.SelfTest {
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
	queue, order := planLinks(links, options.Limit)
	if len(queue) == 0 {
		return fmt.Errorf("%w: no tracks found to download", errSource)
	}
	var index map[string]mediaPaths
	if options.OnDuplicate == "skip" {
		index, err = buildDuplicateIndex(options.OutputDir)
		if err != nil {
			return err
		}
	}
	pending, paths := planDownloads(queue, options, index)
	counts := command.Counts{Total: len(queue), Existing: len(queue) - len(pending)}
	status.batch(counts)
	if len(pending) == 0 {
		status.println("All existing files will be skipped")
		if playlist != nil {
			return savePlaylist(ctx, options.OutputDir, playlist, order, paths)
		}
		return nil
	}
	workers := options.Workers()
	if workers < 1 || workers > command.MaxWorkers {
		return fmt.Errorf("--concurrent must be between 1 and %d", command.MaxWorkers)
	}
	control := &batchControl{}
	pacer := &batchPacer{}
	var failures []error
	for _, result := range downloadJobs(ctx, options, pending, workers, control, pacer) {
		if result.path != "" {
			paths[result.link] = result.path
		}
		if errors.Is(result.err, errNotStarted) {
			continue
		}
		addResult(&counts, result.err)
		status.batch(counts)
		if result.err != nil && !errors.Is(result.err, errDuplicate) {
			failures = append(failures, fmt.Errorf("%s: %w", result.link, result.err))
		}
	}
	status.summary(counts.Completed, counts.Failed, counts.Remaining())
	if playlist != nil {
		if err := savePlaylist(ctx, options.OutputDir, playlist, order, paths); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func addResult(counts *command.Counts, err error) {
	switch {
	case err == nil:
		counts.Completed++
	case errors.Is(err, errDuplicate):
		counts.Existing++
	case errors.Is(err, errNotStarted):
		return
	default:
		counts.Failed++
	}
}
