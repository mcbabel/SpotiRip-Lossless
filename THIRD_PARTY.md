# Third-party components

SpotiRip Lossless includes or uses the following components. First-party licensing is described in `LICENSE` and `NOTICE`; it does not replace the terms of third-party projects.

## go-librespot

- Project: https://github.com/devgianlu/go-librespot
- Local source: `reference/go-librespot`
- License: `reference/go-librespot/LICENSE`
- Usage: Spotify authentication, protocol, metadata, and CDN access
- Local changes: current Linux PlayPlay request, client version, complete response preservation, a single-attempt PlayPlay request, and the client identification headers

## gowidevine

- Project: https://github.com/iyear/gowidevine
- Local source: `reference/gowidevine`
- License: `reference/gowidevine/LICENSE`
- Usage: Widevine challenge generation, license processing, and MP4 CENC decryption

## Terminal interface

The interactive interface uses [tcell](https://github.com/gdamore/tcell) for screen and mouse events, [go-runewidth](https://github.com/mattn/go-runewidth) for text layout and Go's x/term module for terminal detection. Their licenses and dependencies are included under `licenses/vendor`.

## Go modules

The complete module list is in `go.mod`; build inputs are vendored in `vendor/`. These include `mp4ff`, Protocol Buffers, and networking and audio packages required by go-librespot. Corresponding license texts are collected in the `licenses` directory.

## Spot5 portable P-Code runtime

- Project: https://github.com/abhi245y/spot5
- Local source: `internal/spotifyclean/native/pcode_runtime.cpp`, derived from Spot5's `third_party/cspot/cspot/src/pplay/pcode_runtime.cpp`
- License: GNU General Public License version 3 or later; see `licenses/reference/spot5/LICENSE` and `reference/spot5/README.md`
- Usage: portable guest-memory mapping and address translation for the P-Code runtime
- Local changes: allocated guest-memory ranges replace fixed Linux and Windows mappings; the existing Spotify semantic resources are unchanged

## Reconstructed Spotify resources

`program.bin.gz` and `initial-memory.bin.gz` were produced by analyzing the installed Spotify Linux client 1.3.12.2781. They contain semantic operations, tables, and data, not a Spotify ELF or executable Spotify machine code. Unicorn is neither linked nor used at runtime.

These resources do not include a Spotify credential file or WVD file. Reference packages, analysis snapshots, test accounts, and test downloads are excluded from releases.

## First-party license

First-party code, documentation, and generated semantic resources are licensed under Creative Commons Attribution-NonCommercial-ShareAlike 4.0 International (CC BY-NC-SA 4.0). This is a source-available license with noncommercial and share-alike conditions. It is not an OSI-approved open-source license.
