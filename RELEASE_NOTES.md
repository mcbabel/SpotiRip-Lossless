# SpotiRip Lossless 2026.12.7.2

December 7, 2026

SpotiRip Lossless is a command-line downloader for Spotify tracks, podcast episodes, and music videos on Linux and Windows, using your own Spotify Premium account.

## Fixes

- Use the documented PlayPlay `DOWNLOAD` interactivity for downloads and self-tests instead of an undefined numeric value
- Serialize PlayPlay license requests across batch workers while media downloads remain parallel
- Retry HTTP 429 responses with exponential backoff and honor `Retry-After` when Spotify provides it
- Preserve request bodies across retries and allow cancellation while waiting
- Use the Widevine `STREAMING` license type for music video requests, matching the reference behavior

These changes address the client-side behavior observed in the PlayPlay 429 report and align Widevine licensing with the reference implementation. A Spotify account or device can still be subject to server-side limits or rejection.

## Verification

- Simulated PlayPlay 429 responses, `Retry-After`, cancellation, and cross-worker request serialization tests
- The reported 12-track album completed all 12 FLAC downloads with full decode verification and twelve HTTP 200 PlayPlay responses
- Real Widevine video downloads with full decoding on Linux and Windows under Wine
- Identical encoded audio and video streams with `AUTOMATIC` and `STREAMING` license requests
- Full go-librespot tests, root unit and race tests, `go vet`, release self-test, and Linux/Windows release builds

Confirmation from the originally rate-limited account is still required to establish whether its server-side limiting is fully resolved.

## Requirements

- Linux x86-64 or Windows x86-64
- A Spotify Premium account
- FFmpeg and FFprobe on `PATH` for video processing, most metadata operations, duplicate detection, and `--verify`
- A user-supplied Widevine L3 WVD device file for music videos; episodes do not require one
- No additional native playback or C++ runtime libraries for release executables

## Diagnostics

Repeat a failing command with `--debug-log spotirip-debug.log`. Review the sanitized log before attaching it to an issue. Never attach credential or WVD files themselves.

## Known limitations

- Podcast episodes currently require a supported OGG Vorbis offer. MP4/AAC podcast formats are not supported.
- Engine resources currently target Spotify 1.3.8.620 on Linux x86-64.
- Video downloads require a user-supplied Widevine L3 WVD device file.

## License

First-party code, documentation, and generated semantic resources are source-available under CC BY-NC-SA 4.0. Third-party components retain their respective licenses. This license covers the software, not Spotify content.
