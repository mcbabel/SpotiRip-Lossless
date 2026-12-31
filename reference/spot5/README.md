# Spot5 portable P-Code runtime

The portable guest-memory implementation in
`internal/spotifyclean/native/pcode_runtime.cpp` is derived from Spot5's
`third_party/cspot/cspot/src/pplay/pcode_runtime.cpp`.

- Project: https://github.com/abhi245y/spot5
- Reference revision: `0be0c4c311d8fdce53f34c1a0d8b1646ae723dfa`
- License: GNU General Public License version 3 or later; see `LICENSE`.

The SpotiRip runtime replaces fixed operating-system memory mappings with
allocated guest-memory ranges and translates guest addresses through those
ranges. This keeps the existing Linux semantic resources usable on macOS.
