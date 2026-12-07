# SpotiRip Lossless 2026.12.7.1

December 7, 2026

SpotiRip Lossless is a command-line downloader for Spotify tracks, podcast episodes, and music videos on Linux and Windows, using your own Spotify Premium account.

## Highlights

- New `--debug-log FILE` option for sanitized HTTP and command-error diagnostics
- Detailed PlayPlay and Widevine failure information, including status codes, timing, request IDs, `Retry-After`, and rate-limit headers
- Podcast episode downloads in supported OGG Vorbis formats with show metadata, dates, episode numbers, and cover art
- Rebuilt terminal demo rendered with VHS from the captured output of real downloads
- Existing FLAC, OGG, MP4, batch, resume, M3U8, metadata, verification, and self-update functionality

## Debug logs

Repeat a failing command with `--debug-log`:

```bash
./spotirip-lossless --debug-log spotirip-debug.log --verify "SPOTIFY_TRACK_URL"
```

Windows CMD:

```bat
spotirip-lossless.exe --debug-log spotirip-debug.log --verify "SPOTIFY_TRACK_URL"
```

Attach the reviewed `spotirip-debug.log` to the bug report. The log includes application and platform details, content and file IDs, HTTP endpoints without query values, status codes, timing, and relevant response headers. Text error bodies from PlayPlay and Widevine are included up to 4 KiB.

Authorization tokens, cookies, account identifiers, credential data, license challenges, content keys, WVD contents, successful license responses, and configured local paths are excluded or redacted. The log is created with user-only permissions and replaces an earlier log at the same path. Never attach credential or WVD files themselves.

## Requirements

- Linux x86-64 or Windows x86-64
- A Spotify Premium account
- FFmpeg and FFprobe on `PATH` for video processing, most metadata operations, duplicate detection, and `--verify`
- A user-supplied Widevine L3 WVD device file for music videos; episodes do not require one
- No additional native playback or C++ runtime libraries for release executables

## Verification

This version is validated with unit and race tests, simulated PlayPlay 429 and PlayPlay/Widevine 403 responses, secret-redaction and response-preservation checks, real FLAC and Widevine video downloads, and Windows cross-build and Wine checks. Debug logs from successful and failed real commands are inspected for sensitive data.

## Known limitations

- This diagnostic update does not itself resolve account- or server-specific PlayPlay 403/429 or Widevine 403 responses; logs from an affected configuration are still needed.
- Podcast episodes currently require a supported OGG Vorbis offer. MP4/AAC podcast formats are not supported.
- Engine resources currently target Spotify 1.3.8.620 on Linux x86-64.
- Video downloads require a user-supplied Widevine L3 WVD device file.

## License

First-party code, documentation, and generated semantic resources are source-available under CC BY-NC-SA 4.0. Third-party components retain their respective licenses. This license covers the software, not Spotify content.
