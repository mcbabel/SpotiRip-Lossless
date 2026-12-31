#!/usr/bin/env bash
# Optional launcher for Linux file managers that do not run binaries directly.
set -euo pipefail

folder=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
binary=$folder/spotirip-lossless
if [[ ! -x "$binary" || ! -f "$binary" ]]; then
    printf 'Run this script from the extracted Linux package beside spotirip-lossless.\n' >&2
    exit 1
fi
if [[ $folder == *[$'\r\n\t']* ]]; then
    printf 'Move the application to a directory without tabs or newlines.\n' >&2
    exit 1
fi

# Desktop Exec has two escaping layers (string value and quoted argument).
workdir=${folder//\\/\\\\}
command=${binary//\\/\\\\\\\\}
command=${command//\$/\\\\$}
command=${command//\`/\\\\\`}
command=${command//\"/\\\\\"}
command=${command//%/%%}
dest=${XDG_DATA_HOME:-"$HOME/.local/share"}/applications
mkdir -p "$dest"
entry="$dest/spotirip-lossless.desktop"
cat > "$entry" <<EOF
[Desktop Entry]
Type=Application
Name=SpotiRip Lossless
Icon=audio-x-generic
Exec="$command" --tui
Path=$workdir
Terminal=true
Categories=AudioVideo;Audio;
EOF
printf 'Installed application menu entry at %s\n' "$entry"
