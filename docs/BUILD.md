# Building SpotiRip Lossless

[Overview](../README.md) · [Contributing](../CONTRIBUTING.md)

## Requirements

- Go 1.27 or newer
- C and C++17 compilers with CGo enabled and static C++ runtime support
- MinGW-w64 for Windows targets
- Apple Clang and the macOS C++ runtime for Darwin targets

The release script needs Bash and Python 3 (`python3` on Linux or `python` in Git Bash on Windows) for validation and ZIP packaging. The Linux Paste button can use Python with Tk as a fallback if no clipboard utility is installed.

For the standard Linux test suite on Ubuntu, install the following packages.

```bash
sudo apt install build-essential python3 ffmpeg flac libasound2-dev libflac-dev libmpg123-dev libogg-dev libvorbis-dev
```

## Build from source

```bash
go test -tags=nodsp ./cmd/... ./internal/...
go build -tags=nodsp -o bin/spotirip-lossless ./cmd/spotirip-lossless
```

Use MinGW-w64 to build the Windows executable from Linux.

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=1 \
  CC=x86_64-w64-mingw32-gcc CXX=x86_64-w64-mingw32-g++ \
  go build -tags=nodsp -ldflags="-linkmode=external -extldflags=-Wl,-Bstatic" \
  -o bin/spotirip-lossless.exe ./cmd/spotirip-lossless
```

Go dependencies are vendored. The semantic engine resources are embedded under `internal/spotifyclean/native`.

### macOS (experimental)

On macOS, use the same `nodsp` build and test tags as the release package:

```bash
go test -tags=nodsp ./cmd/... ./internal/...
go build -tags=nodsp -ldflags="-linkmode=external -extld=clang++" -o bin/spotirip-lossless ./cmd/spotirip-lossless
```

The minimal port keeps the existing Spotify Linux client resources and PlayPlay identity. It does not yet regenerate resources from Spotify's macOS client or add native Mach-O resource handling.

Build a release package locally for verification.

```bash
./scripts/build-release.sh
```

Linux releases include `install-desktop.sh`. Windows builds also produce a ZIP for Explorer. Linux, Windows, and macOS keep a TAR.GZ for self-update. Each archive has a SHA-256 file in `dist/`. Set `UPDATE_BASE_URL` to the release asset directory when generating an update manifest.

## Local checks

```bash
go mod tidy -diff
go mod verify
go vet ./cmd/... ./internal/...
go test -race ./cmd/... ./internal/...
./scripts/build-release.sh
python3 scripts/test-terminal.py dist/spotirip-lossless-linux-amd64/spotirip-lossless
```

The last command needs Linux. It checks offline profiles and quality warnings with a temporary configuration, opens a pseudoterminal, starts the packaged program without arguments, checks its version in Activity and exits. It uses no account or network.

After editing dependencies, run `go mod tidy`, `go mod vendor` and `python3 scripts/collect-licenses.py` in order. Review changes in `go.mod`, `go.sum`, `vendor/` and `licenses/`. CI regenerates those files and checks for differences, including new files.

## Project layout

- `cmd/spotirip-lossless` — CLI, login, downloads, batch processing, metadata, video, verification, and self-update
- `internal/command` — Shared job options, validation and structured events
- `internal/tui` — Interactive screens, input handling and CLI job control
- `internal/spotifyclean` — Go engine API, CTR hot path, tests, and protocol metadata
- `internal/spotifyclean/native` — P-Code runtime, nested bytecode VM, and compressed semantic resources
- `reference` — Adjusted go-librespot and gowidevine sources
- `scripts` — Release build and license collection
- `docs` — User and update documentation
