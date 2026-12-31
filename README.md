# SpotiRip Lossless

Save Spotify tracks, playlists, podcast episodes and videos on **Linux or Windows x86-64**, with an experimental macOS port. Start with a link, choose how your library is organized and review the job before it runs. The terminal interface works with a mouse or keyboard. Scripts can use the same options through the CLI.

**Want FLAC?** [Check Spotify Lossless availability by country](docs/LOSSLESS.md) before installing. Other formats such as Ogg Vorbis may still be available in listed countries.

[**Download for Linux**](https://github.com/mcbabel/SpotiRip-Lossless/releases/latest/download/spotirip-lossless-linux-amd64.tar.gz) · [**Download for Windows**](https://github.com/mcbabel/SpotiRip-Lossless/releases/latest) · [CLI reference](docs/CLI.md#options) · [Build from source](docs/BUILD.md)

![SpotiRip Lossless interactive start screen](assets/terminal.png)

## First run

Download the archive for your system, verify its `.sha256` file on [GitHub Releases](https://github.com/mcbabel/SpotiRip-Lossless/releases/latest) and extract it to a writable folder.

Run SpotiRip without arguments to use the current terminal. Double-click the executable to open the same interface in your desktop’s default terminal.

| Platform | Start the app |
| --- | --- |
| Linux | Extract `spotirip-lossless-linux-amd64.tar.gz` and run `./spotirip-lossless`. If your file manager blocks double-clicks, run `bash install-desktop.sh` once for an application menu entry. |
| Windows | Choose **Extract All** on `spotirip-lossless-windows-amd64.zip` and double-click `spotirip-lossless.exe`. Windows Terminal is recommended. Older releases include a [TAR.GZ](https://github.com/mcbabel/SpotiRip-Lossless/releases/latest/download/spotirip-lossless-windows-amd64.tar.gz). |
| macOS (experimental) | Build from source using the [macOS build notes](docs/BUILD.md#macos-experimental). The current port reuses Spotify's Linux client resources. |

**Try it offline** with `./spotirip-lossless --demo` or `.\spotirip-lossless.exe --demo` in PowerShell. Click **Try a sample** to explore the controls. Demo jobs and profiles stay in memory.

1. In **New job**, paste a Spotify link, URI or path to a list. Choose **Continue**.
2. Select the output and audio quality. In **Files**, check the example path and what happens if a file already exists.
3. Choose **Review job**. Read any warnings, then confirm. On first use, follow the [Spotify sign-in steps](docs/CLI.md#sign-in-with-spotify).
4. Open **Activity** to follow the job. **View details** shows diagnostics and **Open folder** takes you to the files.

You need your own Spotify Premium account for online jobs. Keep `.spotify-credentials.json` private. Install `ffmpeg` and `ffprobe` on `PATH` for video, metadata, duplicate checks and verification. Protected music videos also require a user-supplied device file. No Spotify desktop client or compiler is required for the release packages.

## Make the files fit your player

| I want to… | Choose in the app |
| --- | --- |
| Remove the number from `3 - Low Tide.ogg` | **Files → File naming → Title only**. The result is `Low Tide.ogg`. |
| Use one folder for everything | **Files → Folder structure → No subfolders**. For repeated titles, choose **Keep both** or include the artist. |
| Check a name before starting | Choose a preset or **Custom…** and watch the example path change. |
| Reuse these settings | **System → Profiles → Save as startup defaults** or save a named profile such as `Phone`. |

Try the same naming choices from a terminal without signing in.

```bash
./spotirip-lossless --file-name title --folders none --audio-quality ogg320 --preview
```

## Common questions

**Why did I get OGG instead of FLAC?**

For music, both **Best available** and **FLAC** try Lossless first. If Spotify does not offer FLAC or declines it, SpotiRip can switch to the next best available format. Activity shows the format actually saved. Use manual selection to keep your choice fixed.

If FLAC fails, SpotiRip checks the account country reported by Spotify against the [project’s country list](docs/LOSSLESS.md). For example, an account registered in Egypt may see these messages.

> Spotify offered no FLAC for this track. Spotify Lossless is listed as unavailable in Egypt (your account country).
>
> Automatically switched to Ogg Vorbis 320 kb/s and saved the file.

The list can change. SpotiRip always considers the formats Spotify offers. Availability also depends on the track and subscription. Check **Settings → Audio quality** in Spotify. Podcasts and music videos do not offer Lossless. See [Spotify’s Lossless guide](https://support.spotify.com/us/article/lossless-audio-quality/).

**Which quality should I choose?**

FLAC is lossless and typically larger. OGG 320 prioritizes quality, OGG 160 saves space and AAC 24 is a low-bitrate option. Check whether your player supports the format. SpotiRip keeps the original audio encoding.

**Did I lose my files when the job stopped?**

Completed files remain in the save folder. A `.part` file is unfinished. After a temporary limit (HTTP 429), wait before trying again. Use the same source and folder with **Skip existing** so recognized files are counted as existing. **Replace** overwrites matches.

**Why is the item count different from the playlist length?**

Activity counts distinct items once. Repeated entries keep their playlist positions. An item can produce both audio and video. Failed items count toward progress, so check the final totals.

## Guides

- [CLI examples and options](docs/CLI.md#options) · [Profiles and naming](docs/CLI.md#profiles-and-naming) · [Warnings and progress](docs/CLI.md#warnings-and-progress)
- [Video](docs/VIDEO.md) · [Metadata and cover art](docs/METADATA.md) · [Updates](docs/SELF_UPDATE.md)
- [Builds and project layout](docs/BUILD.md) · [Contributing](CONTRIBUTING.md)

<details>
<summary>Command-line demo</summary>

![SpotiRip Lossless command-line demo](assets/demo.gif)

</details>

## Donations and future development

When Spotify changes break SpotiRip Lossless, restoring compatibility requires substantial analysis, development, and testing. These maintenance updates are only financially viable through donations. If you rely on the project, I would greatly appreciate your support.

A free website for downloading Spotify songs with your own Spotify account is also planned. Donations will help fund its development, hosting, and ongoing maintenance.

[Support SpotiRip Lossless through GitHub Sponsors](https://github.com/sponsors/mcbabel)

## License and notices

First-party code, documentation, and generated semantic resources are licensed under [CC BY-NC-SA 4.0](LICENSE). NonCommercial use, including a noncommercial public service, is permitted with attribution. Shared adaptations must use the same license and indicate changes.

The source is available under a license that the Open Source Initiative has not approved. Third-party components remain under their respective licenses. See [THIRD_PARTY.md](THIRD_PARTY.md), [NOTICE](NOTICE), and the `licenses` directory.

The project license applies only to the software. Users are responsible for complying with applicable content rights and Spotify terms.

SpotiRip Lossless is not affiliated with or endorsed by Spotify.
