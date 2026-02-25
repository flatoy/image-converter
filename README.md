# image-converter

A macOS CLI for converting images and videos into web-friendly image formats.

Supported output formats:
- APNG
- AVIF
- GIF
- JPEG
- PNG
- WebP

## Requirements
- `ffmpeg` and `ffprobe` available on your `PATH`

## Usage

Interactive (default):

```
image-converter
```

Non-interactive examples:

```
image-converter --input photo.jpg --format webp
image-converter --input ./clips --format apng --recursive
image-converter --input video.mov --format apng --fps 24 --duration 6 --max-dim 1280
image-converter --input photo.jpg --format avif --target-size 1.5MB
```

Flags:
- `--input` file or directory
- `--format` output format (`apng`, `avif`, `gif`, `jpeg`, `png`, `webp`)
- `--output-dir` output directory (default: same as input)
- `--quality` 1-100 for lossy formats
- `--recursive` scan directories recursively
- `--animated` force animated output when possible
- `--still` force still output for video inputs
- `--fps` frames per second for animated outputs
- `--duration` duration in seconds for animated outputs
- `--max-dim` max pixel dimension (applies to animated and still outputs)
- `--target-size` target output size (e.g. `1.5MB`)
- `--interactive` run interactive mode explicitly
