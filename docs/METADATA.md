# Metadata and cover art

## Embedded information

After a successful download, the CLI adds available information without re-encoding:

- title
- artist and album artist
- album
- track and disc numbers
- release date, ISRC, composer, and copyright when supplied
- Spotify link as a single `SPOTIFY_URL` tag
- cover art at the largest resolution offered by album metadata

The link is not duplicated in `COMMENT` or `DESCRIPTION`. FFmpeg replaces global metadata during reprocessing, while the OGG path removes older URL comments explicitly. Players therefore do not receive duplicate Spotify URL entries.

## Cover selection

Cover information comes from album metadata. The CLI selects the image with the largest width-by-height area and downloads it from:

```text
https://i.scdn.co/image/<file-id>
```

The image is stored temporarily for processing and removed afterward. No WVD or credential file is used. If the track response lacks a usable image but contains an album GID, `ensureCoverMetadata` retrieves the full album metadata. Some releases provide no cover; in that case the media file remains without an image rather than creating an empty cover stream.

## FLAC

FLAC uses standard container and picture mechanisms. Audio data is not re-encoded, and the cover is embedded as front cover.

Validation commands:

```bash
flac -t FILE.flac
ffprobe -v error -show_entries format_tags:stream_tags FILE.flac
```

## OGG and Vorbis

FFmpeg cannot simply attach an arbitrary cover video stream to OGG, so the project uses a dedicated OGG postprocessor.

### Vorbis comments

The CLI locates the Vorbis comment packet `0x03 + "vorbis"`, preserves existing comments, and replaces or appends known fields.

The comment packet contains:

- vendor length and vendor string,
- comment count,
- length and content of each comment,
- a final framing bit.

### Cover art

The cover is encoded as a FLAC picture block and written as Base64 in `METADATA_BLOCK_PICTURE`. The block includes:

- picture type 3 for front cover,
- MIME type,
- description,
- width, height, color depth, and color count,
- data length and image bytes.

### Pages and CRC

Affected OGG pages are rebuilt after the comment packet grows. The implementation preserves or updates:

- segment count and segment table,
- payload,
- stream serial number,
- consecutive sequence numbers,
- newly calculated CRC values.

A missing segment-count field or malformed picture block is not accepted as success. FFprobe must recognize the result, and FFmpeg must decode it completely.

## MP4

Metadata and cover art are added after muxing. Because a real video stream already exists, the cover is inserted as an additional video stream with `attached_pic`. `ffprobe -select_streams v` counts existing video streams, ensuring that the disposition targets the cover even when subtitles are present. `use_metadata_tags` preserves the custom `SPOTIFY_URL` entry in the MP4 container.

## Error handling

A metadata failure does not discard a successful media download; it produces a warning. Changes to this functionality still require concrete container and metadata tests.

## Podcast episodes

Podcast episodes use `EPISODE_V4` metadata. The downloader selects among OGG Vorbis 96/160/320 and the unencrypted OGG Vorbis variant. PlayPlay-protected OGG uses the existing audio decryption path; the unencrypted variant is written directly. No WVD file is required for episodes. MP4/AAC podcast variants are not currently supported, and episodes without a supported OGG offer return an explicit error.

The show name is used as artist and album, with the publisher as a fallback artist. Episode number, publish date, publisher, copyright, and cover art are mapped where available. The episode cover is preferred over the show cover.

`--video` and `--video-only` work for podcast episodes that carry a video. The video comes from the `video` entries of `EPISODE_V4`; the file ID of such an entry is the source ID of the same manifest endpoint that serves music videos. Episode video segments are not DRM protected, so neither a WVD file nor a PlayPlay license is involved; a manifest that does carry encryption information still goes through Widevine. An episode without a video returns an explicit error, and with `--video` the audio download is kept. The audio-quality selection, duplicate detection, resume, metadata, cover art, and `--verify` paths are shared with music tracks.

## Reproducibility

Metadata changes naturally alter the container hash. Container integrity is checked through codec properties and complete decoding rather than by comparing a tagged file's hash.

With `--verify`, these checks run after metadata processing: FFprobe validates containers and streams, and FFmpeg decodes the entire file with `-xerror`. `--lyrics` is independent and creates either a synchronized `.lrc` file or a plain `.txt` file through LRCLIB.
