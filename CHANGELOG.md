# Changelog

All notable changes are documented here. Versions use numeric dotted identifiers and release tags use the same value prefixed with `v`.

## Unreleased

### Changed

- Fetch lyrics from Spotify instead of LRCLIB. The tool names the track when no lyrics are available or the lyrics cannot be fetched.
- Embed the largest cover Spotify keeps for an album instead of the largest copy listed in the metadata. The image server keeps a larger copy for most albums; the download falls back to the listed copy when it is missing or not larger.

### Fixed

- Use the manifest of the latest published release for updates when no manifest is configured, so the update action works without a one-time setup.

## 2027.1.1.1

### Added

- Choose file names and folders independently and preview the result offline.
- Save startup preferences and named profiles for the terminal interface and CLI.
- Show live batch totals, explain common problems and open the output folder from Activity.
- Highlight unsupported podcast quality and missing local tools. Explain regional Lossless limits using the Spotify account country only after FLAC is unavailable or refused.
- Launch the integrated mouse and keyboard interface when SpotiRip starts without arguments. Keep explicit CLI jobs in command-line mode.
- Support desktop launches in the configured terminal and include an optional Linux application menu installer.
- Add `--tui` for the current terminal and `--demo` for an offline preview.
- Offer a Windows ZIP with a SHA-256 checksum alongside the existing update archives.
- Test the terminal version action and check generated dependencies and licenses in CI.
- Offer the next best format once per run when an explicit Lossless request is declined and the account country is listed as unavailable.

### Changed

- For music, `--audio-quality flac` now prefers FLAC and allows the next best available format. Report the actual replacement after saving. Manual selections remain fixed.
- Share CLI and terminal options, validate output templates early and report job status through structured events.
- Separate command startup, argument parsing, output paths and job handling.
- Align vendored dependencies with the local reference modules.
- Move the full option reference and build instructions to the packaged documentation.
- A rate-limited license request tests the other license method at once, waits five minutes, tests both methods again and then stops the batch with a hint to try again in 30 minutes. Completed files are kept.
- An explicit Lossless request that Spotify declines follows the same five-minute rule when the account country is not listed as unavailable. The decision waits up to eight seconds for the account country.
- Update the reference module dependencies: coder/websocket 1.8.17, golang.org/x/crypto and golang.org/x/net.

### Fixed

- Check audio and video duplicates separately, including when only one output of a combined request exists
- Include new and skipped MP4 files in video-only playlists and keep audio paths in combined mode
- Preserve repeated playlist entries while queuing each distinct item once
- Document AAC 24 support for podcast episodes

## 2026.12.26.1

### Added

- Download the video of podcast episodes with `--video` and `--video-only`; episode video segments are not DRM protected, so no WVD file is required

### Changed

- Fall back to the streaming license as soon as the download license fails, without waiting for the rate-limit retry window, so downloads keep working while the download quota is exhausted
- Send the client identification of the Spotify desktop client with PlayPlay requests: client id, user agent, and the time zone and language of the local system

### Fixed

- Retry a track that Spotify refuses under a stale ID with the current track ID of the same recording

## 2026.12.25.1

### Added

- Save the playlist cover next to the M3U file
- Pace the start of every track and jitter request retries, so a batch does not trigger rate limits

### Changed

- Follow Spotify client 1.3.12.2781: the PlayPlay key derivation runs the new client's response handler chain, and the audio cipher uses the new keystream tables and the reduced cipher VMs
- Client metadata now reports version 1.3.12.2781, app version 131202781 and the matching PlayPlay token

### Fixed

- Resolve music videos through the video associations extension, because Spotify no longer fills the video reference on the audio track
- Trim trailing whitespace and dots from output filenames repeatedly, so titles ending in " ." no longer produce names with a trailing space
- Truncate overlong filenames at a UTF-8 character boundary and re-trim the result
- Embed cover art and metadata in Ogg Vorbis files that carry extra bytes after the last page
- Report Ogg Vorbis downloads that end without an end-of-stream page

## 2026.12.9.1

### Added

- AAC 24 downloads for tracks and podcast episodes through Spotify's SpAC container, written as MP4 files with HE-AAC v2 audio
- Automatic fallback to the next best format in `best` mode when Spotify refuses the license for a file, with a message naming the refused and the selected format
- Fallback candidates are downloaded from the start, and explicit `--audio-quality` or `--select` choices report the available alternatives instead of switching silently
- Bounded rate-limit handling: HTTP 429 retries last about five minutes per request, after which the batch stops and reports the downloads that were not started

### Changed

- Restrict format selection to FLAC, Ogg Vorbis, and AAC 24, the formats the downloader can decrypt and package
- The self-test verifies Ogg Vorbis when Spotify refuses FLAC for the account and reports the verified format

## 2026.12.7.2

### Fixed

- Use the documented PlayPlay `DOWNLOAD` interactivity for downloads and self-tests instead of the undefined numeric value
- Serialize PlayPlay license requests across batch workers and retry HTTP 429 responses with `Retry-After` support and exponential backoff
- Use the Widevine `STREAMING` license type for music video requests, matching the reference client behavior

## 2026.12.7.1

### Added

- Sanitized `--debug-log FILE` diagnostics for login, PlayPlay, Widevine, metadata, CDN, and final command errors
- HTTP status, timing, request-ID, `Retry-After`, and rate-limit diagnostics with redacted secrets, paths, and URL queries
- PlayPlay and Widevine error-body capture with a 4 KiB limit; successful license responses are not logged
- Podcast episode downloads through supported OGG Vorbis/PlayPlay formats, including the unencrypted OGG variant
- Show, publisher, episode number, publish date, and cover-art metadata mapping
- Track/episode link lists, duplicate detection, resume, and full output verification

### Changed

- Rebuild the terminal demo with VHS using captured output from real downloads

### Known limitations

- Podcast episodes currently require a supported OGG Vorbis offer; MP4/AAC podcast formats are not supported

## 2026.11.25.1

### Added

- Daily monitoring of Spotify's public stable and testing Linux package indexes
- M3U8 playlist generation with ordered relative paths, duplicate handling, and atomic file replacement
- Deduplicated issue notifications for newly detected Spotify client packages
- Optional live login, metadata, PlayPlay, CDN, and cipher self-test using a repository secret with sanitized output

### Changed

- Remove unnecessary explanatory text from the terminal demo footer

## 2026.11.24.3

### Changed

- Exclude unused playback decoders and their native library dependencies from release builds with the `nodsp` build tag
- Statically link the Linux C++ runtime and validate release dependencies with `ldd`
- Remove native playback-library and C++ runtime version conflicts from Linux release executables

## 2026.11.24.2

### Changed

- Reuse authenticated sessions and HTTP clients for all tracks handled by the same batch worker
- Download video and audio profiles and their segments concurrently with bounded workers
- Preserve completed video segments for interrupted downloads and assemble them in order on resume
- Decrypt video and audio tracks concurrently and embed metadata and cover art during the initial mux
- Standardize first-party messages and tooling on English
- Curate release notes and add a terminal demo

### Added

- Unit coverage for video segment ordering, failed downloads, and segment reuse
- Local end-to-end coverage for WebVTT subtitle download and MP4 embedding
- Dependabot configuration for Go modules and GitHub Actions
- Dependency-only vulnerability checks with govulncheck

## 2026.11.24.1

### Added

- Windows x86-64 executable with the same audio, video, batch, resume, metadata, and self-update features as Linux
- Windows-safe output filenames and statically linked MinGW/C++ runtime
- Native Windows CI and GitHub Actions release packages for Linux and Windows

### Verified

- Windows engine and update tests under Wine
- Real FLAC, OGG, and 1080p MP4 downloads with full decode verification under Wine

## 2026.11.23.1

### Changed

- Raised the build requirement to Go 1.27 and updated application and test dependencies
- Updated CI and release automation to `actions/checkout` 7.0.1 and `actions/setup-go` 7.1.0

### Added

- Linux x86-64 CLI with embedded protocol and cipher resources for Spotify audio and music video downloads
- Best-quality FLAC, OGG Vorbis, and AAC selection with interactive format selection
- Audio-only, audio-plus-video, and video-only modes
- Album, artist, playlist, and link-list queues with bounded concurrency
- Duplicate detection, retries, and HTTP Range resume
- Metadata, cover art, lyrics, subtitles, and full output verification
- Reconstructed P-Code and nested bytecode engine with a Go CTR hot path
- Differential, concurrency, seek, partial-block, and shared-runtime reset tests
- HTTPS self-update with SHA-256 verification, self-testing, and atomic rollback
- CI and tagged-release workflows
- CC BY-NC-SA 4.0 licensing and collected third-party license texts

### Verified

- FLAC 24-bit downloads with complete decoding
- OGG and concurrent audio downloads
- 1920x1080 H.264/AAC video in `--video` and `--video-only` modes
- Self-update against a local release server, including replacement and rollback
- Release executable self-test and archive checksum validation

### Known limitations

- Current engine resources target Spotify 1.3.8.620 and Linux x86-64.
- Video requires a user-supplied Widevine L3 WVD file.
- WebVTT download and embedding are covered by a local end-to-end test; the tested Spotify tracks did not expose subtitle language codes.
