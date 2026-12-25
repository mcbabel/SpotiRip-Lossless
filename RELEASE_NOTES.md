# SpotiRip Lossless 2026.12.26.1

December 26, 2026

SpotiRip Lossless is a command-line downloader for Spotify tracks, podcast episodes, and music videos on Linux and Windows, using your own Spotify Premium account.

## New

- Podcast episodes that carry a video can be downloaded with `--video` and `--video-only`. Episode video segments are not DRM protected, so no WVD file is required.

## Changed

- When Spotify refuses or rate limits the download license, the downloader switches to the streaming license at once instead of waiting for the rate-limit retry window. The audio and the derived key are identical; only the license request changes.
- PlayPlay requests carry the client identification of the Spotify desktop client: client id, user agent, and the time zone and language of the local system.

## Fixed

- A track that Spotify refuses under a stale ID is retried with the current track ID of the same recording. This covers albums that were taken down and re-listed, where the album still lists the old IDs. The match requires the same title, compatible artists, a duration within two seconds and, when both sides have one, the same ISRC.

## Verification

- Unit and reference tests, and both release builds, on Linux and Windows
- Real downloads with full decoding and `--verify`: three tracks as FLAC 24-bit, Ogg Vorbis 320, AAC 24, a Widevine music video, and a podcast episode with video and subtitles
- The re-listed album from issue #10: all four tracks resolved to their current IDs, downloaded as FLAC and validated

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
- Engine resources currently target Spotify 1.3.12.2781 on Linux x86-64.
- Video downloads for music videos require a user-supplied Widevine L3 WVD device file; episode videos do not.

## License

First-party code, documentation, and generated semantic resources are source-available under CC BY-NC-SA 4.0. Third-party components retain their respective licenses. This license covers the software, not Spotify content.
