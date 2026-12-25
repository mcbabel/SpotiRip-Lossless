# SpotiRip Lossless 2026.12.25.1

December 25, 2026

SpotiRip Lossless is a command-line downloader for Spotify tracks, podcast episodes, and music videos on Linux and Windows, using your own Spotify Premium account.

## New

- Playlist downloads also save the playlist cover next to the M3U file.
- Track starts in a batch are paced: the first track starts immediately, every following track starts after a randomized pause of 10 to 20 seconds, and every eighth track after a longer pause of 40 to 140 seconds. Request retries use jittered waits as well.

## Changed

- The downloader follows Spotify client 1.3.12.2781. The PlayPlay key derivation runs the new client's response handler chain, and the audio cipher uses the new keystream tables and the reduced cipher VMs.
- Client metadata now reports version 1.3.12.2781, app version 131202781, and the matching PlayPlay token. Accounts that received HTTP 403 for the lossless offer with the previous client identity should retry with this release.

## Fixed

- Music videos are resolved through the video associations extension, because Spotify no longer fills the video reference on the audio track. The previous field is still used as a fallback.

## Verification

- Unit and reference tests, and both release builds, on Linux and Windows
- Real downloads with full decoding and `--verify`: three tracks as FLAC 24-bit, Ogg Vorbis 320, AAC 24, and a Widevine music video

The reported HTTP 403 refusals could not be reproduced on the test account, which never received them. Confirmation from affected accounts is still required.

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
- Video downloads require a user-supplied Widevine L3 WVD device file.

## License

First-party code, documentation, and generated semantic resources are source-available under CC BY-NC-SA 4.0. Third-party components retain their respective licenses. This license covers the software, not Spotify content.
