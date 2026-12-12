# tubetap

Download YouTube videos with [yt-dlp](https://github.com/yt-dlp/yt-dlp), extract the
highest-quality audio with ffmpeg, and tag the result.

## Requirements

- `yt-dlp` and `ffmpeg`/`ffprobe` on `PATH`
- Go 1.27+ to build

## Usage

Positional arguments are the sole input: each one is either a **YouTube URL**
or a **path to a text file** with one URL per line (`#` comments and blank
lines allowed). Mix them freely — all targets are merged in order and
deduplicated.

```sh
# single video → ./jawed - Me at the zoo.m4a
tubetap https://www.youtube.com/watch?v=jNQXAC9IVRw

# custom output dir + format
tubetap --out ~/Music --format mp3 https://youtu.be/jNQXAC9IVRw

# bulk: URL list file
tubetap --out ~/Music playlist.txt

# merge: list files and individual URLs together
tubetap playlist.txt https://youtu.be/jNQXAC9IVRw more.txt

# keep the intermediate video file
tubetap --keep-video https://youtu.be/jNQXAC9IVRw

# YouTube sign-in required? pass a Netscape cookies file
tubetap --cookies cookies.txt https://youtu.be/jNQXAC9IVRw
```

Single-dash forms (`-out`, `-format`, …) are also accepted. `--help`/`-h` and
`--version`/`-v` are built in.

Flags:

| flag | default | description |
| --- | --- | --- |
| `--out` | `.` | output directory for audio |
| `--format` | `m4a` | audio container: `m4a`, `mp3`, `opus`, `flac`, `wav`, … |
| `--keep-video` | `false` | keep the downloaded video after extraction |
| `--cookies` | — | Netscape cookies file passed to yt-dlp |
| `--remote-components` | — | JS challenge solver: `ejs:github` or `ejs:npm` (needs deno/node); recovers formats YouTube hides behind signature/n challenges |
| `--quiet` | `false` | suppress progress output |

## How it works

1. **Metadata** — yt-dlp's download-time info JSON provides title/artist/date
   (fallback: retried `yt-dlp -J`). The title tag is the **song title** extracted
   from 《…》/「…」 delimiters in the video title when present,
   e.g. `《我這樣愛你》黎明｜CCG女聲翻唱｜…` → `我這樣愛你`; otherwise the full
   video title is used.
2. **Download** — `yt-dlp -f bestvideo+bestaudio/best` merges the best streams.
3. **Extract** — ffmpeg picks the audio track; stream-copies when the codec fits
   the target container, otherwise re-encodes (AAC 192k, LAME VBR, Opus 160k, …).
4. **Tag** — ffmpeg remuxes (`-c copy`) with the song title/artist/album/date
   metadata, plus a `comment` tag holding the original YouTube URL
   (provenance, written even when other metadata is unavailable).
5. **Rename** — the audio file becomes `<artist> - <song name>.<ext>`, e.g.
   `CCG - 我這樣愛你.m4a`; name collisions get ` (2)`, ` (3)`, … suffixes. When
   metadata is unavailable the file keeps its video-based name.

## Layout

```
cmd/tubetap/              entrypoint + signal handling
internal/cli/             urfave/cli v3 command definition
internal/config/          options struct
internal/batch/           URL list files + dedupe
internal/downloader/      yt-dlp wrapper
internal/audio/           ffmpeg extraction
internal/metadata/        metadata fetch + tagging
internal/naming/          <artist> - <song> filename building
internal/pipeline/        per-URL orchestration
```

## Development

```sh
make test    # go test ./...
make         # native binary → bin/
make build   # cross-platform binaries → build/
```