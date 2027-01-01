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

const maxRateLimitRounds = 5

func rateLimitCooldown(round int, retryAfter time.Duration) time.Duration {
	cooldown := time.Minute
	for attempt := 1; attempt < round; attempt++ {
		cooldown *= 2
	}
	if cooldown > 10*time.Minute {
		cooldown = 10 * time.Minute
	}
	if retryAfter > cooldown {
		cooldown = retryAfter
	}
	if cooldown > 15*time.Minute {
		cooldown = 15 * time.Minute
	}
	return jitterAround(cooldown, cooldown/10)
}

type throttleGate struct {
	mu    sync.Mutex
	until time.Time
}

func (g *throttleGate) trip(delay time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if until := time.Now().Add(delay); until.After(g.until) {
		g.until = until
	}
}

func (g *throttleGate) wait(ctx context.Context) error {
	g.mu.Lock()
	until := g.until
	g.mu.Unlock()
	if delay := time.Until(until); delay > 0 {
		return waitFor(ctx, delay)
	}
	return nil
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

func downloadJobs(ctx context.Context, options cliOptions, jobs []cliOptions, workers int, gate *throttleGate, pacer *batchPacer) []batchResult {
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
				if err := gate.wait(ctx); err != nil {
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
	jobsByLink := make(map[string]cliOptions, len(pending))
	for _, job := range pending {
		jobsByLink[job.Link] = job
	}
	gate := &throttleGate{}
	pacer := &batchPacer{}
	var failures []error
	explained := false
	for round := 1; round <= maxRateLimitRounds && len(pending) > 0; round++ {
		var deferred []cliOptions
		for _, result := range downloadJobs(ctx, options, pending, workers, gate, pacer) {
			if result.path != "" {
				paths[result.link] = result.path
			}
			if errors.Is(result.err, errRateLimited) {
				if job, ok := jobsByLink[result.link]; ok {
					deferred = append(deferred, job)
				}
				gate.trip(rateLimitCooldown(round, rateLimitDelay(result.err)))
				if !explained {
					explained = true
					status.println("Spotify is rate limiting this account (HTTP 429).")
					status.println("The limit counts for the whole account and for both license types, so no method can skip it.")
					status.println("Throttled tracks are retried automatically after a pause; the batch keeps running.")
				}
				continue
			}
			addResult(&counts, result.err)
			status.batch(counts)
			if result.err != nil && !errors.Is(result.err, errDuplicate) {
				failures = append(failures, fmt.Errorf("%s: %w", result.link, result.err))
			}
		}
		if len(deferred) == 0 {
			pending = nil
			break
		}
		pending = deferred
		if round < maxRateLimitRounds {
			status.printf("Retrying %d throttled track(s), round %d of %d\n", len(pending), round+1, maxRateLimitRounds)
		}
	}
	if len(pending) > 0 {
		links := make([]string, 0, len(pending))
		for _, job := range pending {
			addResult(&counts, errRateLimited)
			status.batch(counts)
			links = append(links, job.Link)
		}
		failures = append(failures, fmt.Errorf("%w; %d track(s) were not downloaded, wait a few minutes and run the same command again, completed files are kept:\n%s", errRateLimited, len(links), strings.Join(links, "\n")))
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
