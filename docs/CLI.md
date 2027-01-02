# Command-line guide

[Overview](../README.md) · [Options](#options) · [Diagnostics](#debug-logs) · [Updates](#updates)

## Terminal interface

Run `./spotirip-lossless` on Linux or macOS, or `.\spotirip-lossless.exe` in Windows PowerShell. No second executable is required. Paste a Spotify link, URI or list file, choose **Continue**, then select the output and **Review job**. Nothing runs until you confirm. **System** includes version and update actions. Use **? Help** for keyboard shortcuts.

- **Windows** — Double-click the extracted EXE to use the default terminal host configured in Windows. Starting it without arguments from PowerShell or Command Prompt keeps the interface in that terminal.
- **Linux** — Double-click the extracted executable if your file manager permits it. SpotiRip tries `xdg-terminal-exec`, then `$TERMINAL`, then the terminal preference on Xfce, KDE Plasma, Cinnamon or MATE. It falls back to `x-terminal-emulator` and other installed terminals. Running it without arguments in an existing terminal always uses that terminal.
- **Linux application menu** — If your file manager blocks binary launches, run `bash install-desktop.sh` once from the extracted directory. The menu entry asks the desktop to open SpotiRip in a terminal. Repeat after moving the folder. The entry is stored under `$XDG_DATA_HOME/applications` or `~/.local/share/applications`.
- **macOS (experimental)** — Double-clicking the executable asks Terminal.app to open the interface. Running it without arguments in an existing terminal keeps the interface in that terminal.
- **Terminal** — Use at least 56 columns and 18 rows. At 100 × 24 the file preview appears beside the settings. Mouse support depends on your terminal. Use Ctrl+Shift+V to paste if the clipboard helper is unavailable.
- **Offline demo** — Run `./spotirip-lossless --demo` or `.\spotirip-lossless.exe --demo` in a terminal and click **Try a sample**. No account or network is needed for the demo.

Relative paths use the working directory. When launched from the application menu, this is the extracted program folder. Choose a writable location for the login file and output. For scripts and pipelines, continue passing explicit CLI arguments.

## Profiles and naming

Use **Files → File naming** to choose the text before the extension. **Folder structure** controls the directories under **Save folder**. Example paths use sample data. The final extension depends on the format received. The track number in a name is separate from numbers added by **Keep both** to resolve collisions.

```bash
./spotirip-lossless --file-name title --folders none --audio-quality ogg320 --preview
./spotirip-lossless --output Music --file-name artist-title --folders artist --save-profile Phone
./spotirip-lossless --profile Phone --preview
./spotirip-lossless --profile Phone --folders none --preview
./spotirip-lossless --list-profiles
```

**System → Profiles** saves a selection by name, loads it or restores startup defaults. Saving the same name replaces that profile. Use `--save-profile default` to set the next interactive startup preferences. The CLI loads a profile only when given `--profile NAME`, including `--profile default`. Explicit job options override that profile in any order. `--reset-settings` resets only the startup preferences.

Profiles contain the output directory, naming pattern, quality, manual selection, worker count, duplicate handling, compact layout and reduced motion. Sources, login data, device files, debug paths, actions and per-job extras stay out. Relative paths still use the current working directory. Use an absolute output directory if you start from different folders. Profile names use 1–32 ASCII letters, digits, spaces, hyphens or underscores and start with a letter or digit.

- Linux stores profiles under `$XDG_CONFIG_HOME/spotirip-lossless/profiles` or `~/.config/spotirip-lossless/profiles`.
- Windows uses `%AppData%\spotirip-lossless\profiles`.
- The demo uses temporary in-memory profiles. The compact layout keeps a single column on wide terminals.

## Warnings and progress

**Review job** highlights known conflicts before confirmation. `--preview` shows example paths without sign-in or a transfer. Supply an optional source to include checks for its type. Missing local programs or device files, possible name collisions, overwrite settings, and incompatible quality choices can produce warnings. FLAC is unavailable for direct podcast episodes. Select **Best available** or a supported OGG option.

For music, `--audio-quality flac` and `best` both prefer FLAC and allow a lower quality when Spotify does not offer or declines FLAC. Use `--select` to keep a manual selection fixed. A rate limit, connection error or disk failure alone never triggers a country warning.

After a failed FLAC offer, the app checks the country reported by the signed-in Spotify session. It names the country and explains whether the project lists it as lacking Lossless support. If the country is unknown, the app gives general advice. The list can become outdated and never filters Spotify's offers. No IP lookup, additional API credentials or permanent location storage are needed. Check your plan, [Lossless settings](https://support.spotify.com/us/article/lossless-audio-quality/) and track availability.

The country notice appears once per job. If the country arrives late, it supplements the initial general advice. Each automatically substituted file gets its own confirmation with the actual audio format after the file is saved. An unfinished or skipped file never gets that confirmation.

Progress measures distinct items after applying the item limit. **Completed** counts newly processed items, **Existing** counts matches skipped, **Failed** counts unsuccessful items and **Remaining** includes in-progress and unstarted items. Audio and video file counts are separate. A 100% bar means every item has a result. It can include failures.

Use **D** for details or **O** to open the save folder in Activity. On Linux, opening folders needs `xdg-open` and a desktop session. On Windows it uses Explorer. CLI jobs show a short explanation by default. Use `--details` for diagnostic text. Review paths and identifiers before sharing any output.

## Examples

### Sign in with Spotify

SpotiRip Lossless requires your own Spotify Premium account for both audio and video downloads; anonymous downloads are not supported. Start a download with a Spotify link. On Windows, use `spotirip-lossless.exe` instead of `./spotirip-lossless` in all examples:

```bash
./spotirip-lossless "https://open.spotify.com/track/TRACK_ID"
```

On the first run, the program displays a verification URL and a one-time code:

```text
Open this URL to sign in: <verification URL>
Code: <one-time code>
```

1. Open the displayed URL in your browser.
2. Sign in to your Spotify account and enter the one-time code.
3. Approve access and return to the terminal. The download starts automatically.

Credentials are stored in `.spotify-credentials.json` in the current working directory and reused on subsequent runs. Keep this file private. To use a different location, pass `--credentials FILE`.

If you cancel before completing sign-in, the program reports a Spotify login error and does not download the track or video.

### Lossless audio

```bash
./spotirip-lossless --audio-quality flac \
  "https://open.spotify.com/track/2GxrNKugF82CnoRFbQfzPf"
```

This setting favors FLAC for music. To require a specific format, use `--select` and pick it from the available options. A manual selection stays fixed.

### Podcast episodes

```bash
./spotirip-lossless "https://open.spotify.com/episode/EPISODE_ID"
```

Episode downloads currently support OGG Vorbis 96/160/320, the unencrypted OGG Vorbis variant, and AAC 24. Quality selection considers those supported formats and requires no WVD file. Metadata, cover art, duplicate detection, resume, and `--verify` use the same paths as music downloads. Episodes without a supported offer fail with an explicit error; MP4 podcast variants are not supported. `--video` and `--video-only` also work for episodes that carry a video; episode video segments are not DRM protected, so no WVD file is required.

### Audio and music video

```bash
./spotirip-lossless --video --wvd "/path/to/device.wvd" \
  "https://open.spotify.com/track/TRACK_ID"
```

This produces the best audio-only file and an MP4 file.

### Video only

```bash
./spotirip-lossless --video-only --wvd "/path/to/device.wvd" \
  "https://open.spotify.com/track/TRACK_ID"
```

### Albums, artists, playlists, and link lists

```bash
./spotirip-lossless "https://open.spotify.com/album/ALBUM_ID"
./spotirip-lossless --limit 10 "https://open.spotify.com/artist/ARTIST_ID"
./spotirip-lossless --concurrent 3 "https://open.spotify.com/playlist/PLAYLIST_ID"
./spotirip-lossless links.txt
```

A playlist link also writes `<output>/<Playlist> by <owner>.m3u8`. The file uses relative paths and preserves the original order, including repeated entries. Each distinct track or episode is queued once. `--limit` counts distinct items, and the playlist keeps every occurrence of the selected items.

The playlist lists audio files by default and with `--video`. With `--video-only` it lists MP4 videos. The default `--on-duplicate skip` checks audio and video separately, so a combined request processes only the missing file. Existing files are included in the playlist.

A link list contains one link per line. Empty lines and lines beginning with `#` are ignored. Duplicate tracks and episodes are removed after resolution.

## Options

| Option | Description |
| --- | --- |
| No arguments | Open the terminal interface, starting a terminal on desktop launch if needed |
| `-h, --help` | Show command-line help |
| `--tui` | Open the interface in the current terminal |
| `--demo` | Preview the interface offline using sample data |
| `-o, --output DIR` | Output directory; default: `downloads` |
| `-credentials, --credentials FILE` | Credential file path; default: `.spotify-credentials.json` |
| `--select` | Interactively select an audio format |
| `--audio-quality QUALITY` | `best`, `flac`, `ogg320`, `ogg160`, or `aac`. Both `best` and `flac` allow fallback for music. |
| `--video` | Download audio and music video |
| `--video-only` | Download only the music video |
| `--video-quality PIXELS` | Maximum video height, such as `720` or `1080` |
| `--wvd FILE` | External Widevine L3 device file |
| `--concurrent 1-3` | Number of concurrent downloads; default: `2` |
| `--limit COUNT` | Limit the resolved download queue |
| `--on-duplicate MODE` | `skip`, `replace`, or `new` |
| `--file-name PRESET` | `track-title` (default), `title`, `artist-title` or `title-artist` |
| `--folders PRESET` | `artist-album` (default), `artist`, `album` or `none` |
| `--file-template PATTERN` | Custom filename without directories |
| `--folder-template PATTERN` | Custom relative directory pattern |
| `--output-template TEMPLATE` | Set a full relative layout instead of the separate name and folder flags |
| `--preview` | Offline example paths and checks, with an optional source |
| `--open-folder` | Open the existing output directory without starting a job |
| `--profile NAME` | Apply stored preferences |
| `--save-profile NAME` | Save or replace a named profile without starting a job |
| `--list-profiles` | List saved profile names |
| `--reset-settings` | Reset startup defaults and retain other profiles |
| `--compact` / `--auto-layout` | Store single-column or responsive layout in a profile |
| `--reduce-motion` / `--full-motion` | Store a static or animated activity indicator |
| `--details` | Include technical error information |
| `--lyrics` | Download synchronized or plain lyrics from Spotify |
| `--subtitles` | Download and embed available video subtitles |
| `--verify` | Run FFprobe and fully decode each output with FFmpeg |
| `--debug-log FILE` | Write sanitized HTTP and error diagnostics to FILE |
| `--self-test` | Verify login, metadata, PlayPlay, CDN access, and cipher processing |
| `--update-manifest URL` | Use a trusted HTTPS manifest for updates |
| `--update, --self-update` | Install a newer release from the configured update manifest |
| `--version` | Print the application version |

Use `--` before a filename beginning with a dash. Manual format selection uses one worker. Templates must be relative to the output directory. Absolute paths, parent traversal (`..`), colons and unknown placeholders are rejected.

Output templates support `{artist}`, `{album}`, `{track}`, `{title}`, `{disc}`, and `{ext}`. The default is:

```text
downloads/{artist}/{album}/{track} - {title}.{ext}
```

A flat layout can be selected with:

```bash
./spotirip-lossless --output-template '{artist} - {title}.{ext}' "SPOTIFY_TRACK_URL"
```

## Audio and metadata behavior

- For music, `best` and `flac` prefer FLAC and otherwise rank offers by their actual average bitrate, using the format's nominal bitrate when the service does not provide one. Podcast selection is limited to the verified OGG Vorbis and AAC 24 formats.
- Only formats the downloader can decrypt and package are offered: FLAC, Ogg Vorbis, and AAC 24.
- `--audio-quality aac` selects AAC 24, which Spotify delivers in its SpAC container. The downloader splits the container pages into HE-AAC v2 frames and writes an MP4 file; no WVD file is required.
- With `best` or `flac`, the app reports when a lower quality was saved for a music track. Explicit OGG and AAC choices and `--select` remain fixed.
- A fallback file is always downloaded from the start because it uses a different key.
- When Spotify temporarily limits requests, license requests are retried for about five minutes. If the limit persists, the batch stops, reports how many downloads were not started, and keeps completed files.
- Audio streams are decrypted and packaged without re-encoding.
- FLAC, OGG/Vorbis, MP4, and other supported containers receive appropriate metadata and cover art.
- Tags include title, artists, album, track/disc numbers, date, ISRC, composer, copyright, and a single `SPOTIFY_URL` value where available.
- `.part` files can be resumed with HTTP Range and position-dependent cipher processing.
- `--verify` checks the finished file, including a complete decode.

## Debug logs

To capture diagnostics for a failed download, repeat the same command with `--debug-log`:

```bash
./spotirip-lossless --debug-log spotirip-debug.log --verify "SPOTIFY_TRACK_URL"
```

On Windows CMD:

```bat
spotirip-lossless.exe --debug-log spotirip-debug.log --verify "SPOTIFY_TRACK_URL"
```

The log records the application version, platform, content and file IDs, HTTP methods, hosts, paths, status codes, timing, and relevant response headers such as `Retry-After`, rate-limit fields, and request IDs. PlayPlay and Widevine error responses are included up to 4 KiB when they contain text; successful license responses are never logged.

Authorization tokens, cookies, account identifiers, credential data, license challenges, content keys, WVD contents, and URL query values are excluded or redacted. Configured credential, WVD, output, and link-list paths are also redacted. The log is created with user-only permissions and replaces an earlier log at the same path. The program rejects a log path that would overwrite the credential, WVD, or input link-list file.

Review the log before attaching it to a bug report. Never attach credential or WVD files themselves.

## Updates

Configure the release manifest once:

```bash
./spotirip-lossless --self-update \
  --update-manifest "https://github.com/mcbabel/SpotiRip-Lossless/releases/latest/download/update-manifest.json"
```

The manifest URL is stored in `.spotirip-update.json`. Subsequent updates only require:

```bash
./spotirip-lossless --self-update
```

The updater verifies the archive size and SHA-256, runs the new executable's self-test, and only then replaces the current executable. A timestamped backup is retained. See [the update guide](SELF_UPDATE.md).
