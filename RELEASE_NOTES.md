# SpotiRip Lossless 2026.12.9.1

December 9, 2026

SpotiRip Lossless is a command-line downloader for Spotify tracks, podcast episodes, and music videos on Linux and Windows, using your own Spotify Premium account.

## New

- AAC 24 downloads for tracks and podcast episodes with `--audio-quality aac`. Spotify delivers this format in its own SpAC container; the downloader splits it into HE-AAC v2 frames and writes an MP4 file. No WVD file is required.
- Automatic fallback in `best` mode: when Spotify refuses the license for a file, the downloader moves on to the next best offer and reports the change, for example `Spotify refused FLAC 24-bit (lossless) for this track; using Ogg Vorbis instead.`
- Bounded rate-limit handling: HTTP 429 responses are retried for about five minutes per request. If the limit persists, the batch stops and reports how many downloads were not started. Completed files are kept.

## Changed

- An explicit `--audio-quality` choice or `--select` is never changed silently. When Spotify refuses the chosen file, the error names the available alternatives.
- The self-test verifies Ogg Vorbis when Spotify refuses FLAC for the account and reports the verified format.
- Format selection offers only formats the downloader can decrypt and package: FLAC, Ogg Vorbis, and AAC 24.

## Verification

- Unit, race, and reference tests, `go vet`, and both release builds
- Real downloads with full decoding on Linux and under Wine: FLAC, OGG, AAC 24, a 12-track album as AAC, a podcast episode, and a Widevine video
- AAC duration matches the FLAC version of the same track

The fallback and rate-limit paths are covered by simulated responses; a real refusal or rate limit could not be reproduced on the test account. Confirmation from affected accounts is still required.

## Requirements

- Linux x86-64 or Windows x86-64
- A Spotify Premium account
- FFmpeg and FFprobe on `PATH` for video processing, AAC output, most metadata operations, duplicate detection, and `--verify`
- A user-supplied Widevine L3 WVD device file for music videos; episodes and audio downloads do not require one
- No additional native playback or C++ runtime libraries for release executables

## Diagnostics

Repeat a failing command with `--debug-log spotirip-debug.log`. Review the sanitized log before attaching it to an issue. Never attach credential or WVD files themselves.

## Known limitations

- Spotify can refuse the lossless offer for an account or rate limit it for hours. The downloader reports this and falls back or stops, but it cannot remove a server-side limit.
- AAC 48, xHE-AAC, and MP4 podcast variants are not supported.
- Engine resources currently target Spotify 1.3.8.620 on Linux x86-64.
- Video downloads require a user-supplied Widevine L3 WVD device file.

## License

First-party code, documentation, and generated semantic resources are source-available under CC BY-NC-SA 4.0. Third-party components retain their respective licenses. This license covers the software, not Spotify content.
