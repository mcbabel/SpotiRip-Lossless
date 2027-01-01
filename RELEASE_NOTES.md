# SpotiRip Lossless 2027.1.1.1

January 1, 2027

SpotiRip Lossless is a downloader for Spotify tracks, podcast episodes, and music videos on Linux and Windows, with a command line and an interactive terminal interface, using your own Spotify Premium account.

## New

- An interactive terminal interface for Linux and Windows. Starting SpotiRip without arguments opens it, `--tui` opens it in the current terminal, and `--demo` previews it offline with sample data. It works with mouse and keyboard; explicit command-line jobs stay in command-line mode.
- File names and folders can be chosen independently with `--file-name`, `--folders`, `--file-template`, `--folder-template`, and `--output-template`. `--preview` shows the resulting paths offline before anything is downloaded.
- Startup preferences and named profiles: `--profile`, `--save-profile`, `--list-profiles`, `--reset-settings`, `--compact` and `--auto-layout`, `--reduce-motion` and `--full-motion`.
- The interface shows live batch totals, explains common problems, and opens the output folder with `--open-folder`. `--details` adds technical error information.
- When an explicit Lossless request is declined and the account country is listed as unavailable, SpotiRip names the country and offers the next best format once per run.
- Unsupported podcast quality and missing local tools are highlighted.
- Desktop launches use the configured terminal, and `scripts/install-desktop.sh` adds an optional Linux application menu entry.
- A Windows ZIP with a SHA-256 checksum ships alongside the existing update archives.

## Changed

- For music, `--audio-quality flac` now prefers FLAC and allows the next best available format; the actual replacement is reported after saving. Manual selections remain fixed.
- A rate-limited license request tests the other license method at once, waits five minutes, tests both methods again and then stops the batch with a hint to try again in 30 minutes. Completed files are kept.
- An explicit Lossless request that Spotify declines follows the same five-minute rule when the account country is not listed as unavailable. The decision waits up to eight seconds for the account country.
- The command line and the terminal interface share one set of options, output templates are validated early, and job status is reported through structured events.
- Command startup, argument parsing, output paths, and job handling are separated.
- Vendored dependencies are aligned with the local reference modules, including coder/websocket 1.8.17, golang.org/x/crypto and golang.org/x/net.
- The full option reference and the build instructions moved into the packaged documentation.

## Fixed

- Audio and video duplicates are checked separately, including when only one output of a combined request exists.
- New and skipped MP4 files are included in video-only playlists, and audio paths are kept in combined mode.
- Repeated playlist entries are preserved while each distinct item is queued once.
- AAC 24 support for podcast episodes is documented.

## Verification

- Unit and reference tests on Linux, with the race detector, and cross-compiled for Windows
- CI on `main`: build, tests, and checks of the generated dependencies and licenses
- Real downloads with `--verify`: a track as FLAC 24-bit, in the default mode and with an explicit `--audio-quality flac`
- The terminal interface and a download were checked by hand on Linux
- The rate-limit pause and the Lossless choice are covered by unit tests; no live run triggered them

## Requirements

- Linux x86-64 or Windows x86-64
- A Spotify Premium account
- FFmpeg and FFprobe on `PATH` for video processing, AAC output, most metadata operations, duplicate detection, and `--verify`
- A user-supplied Widevine L3 WVD device file for music videos; episodes and audio downloads do not require one
- No additional native playback or C++ runtime libraries for release executables

## Diagnostics

Repeat a failing command with `--debug-log spotirip-debug.log`. Review the sanitized log before attaching it to an issue. Never attach credential or WVD files themselves.

## Known limitations

- Spotify can refuse the lossless offer for an account or rate limit it. The downloader reports this, waits five minutes once and then stops with a hint; it cannot remove a server-side limit.
- AAC 48, xHE-AAC, and MP4 podcast variants are not supported.
- Engine resources currently target Spotify 1.3.12.2781 on Linux x86-64.
- Video downloads for music videos require a user-supplied Widevine L3 WVD device file; episode videos do not.

## License

First-party code, documentation, and generated semantic resources are source-available under CC BY-NC-SA 4.0. Third-party components retain their respective licenses. This license covers the software, not Spotify content.
