<div align="center">

# ● pixel

**Images, sorted.**

A calm terminal UI for everyday image jobs: web-ready exports, resizing,
compression, crops, stripping location data, favicons and contact sheets,
for one image or a whole folder. The real `magick` command is always on screen.

[Website](https://pixel.srlgpta.xyz) · [Install](#install) · [Operations](#operations) · [Scripting](#scripting)

</div>

```
  ● pixel                                          magick 7.1.2 ✓

  ▍ 24 images  IMG_2041.jpg, IMG_2042.jpg, … · 96.3 MB

  what are we doing today?

  ▸ web         ready for a website · resized, stripped, modern format
    convert     change format · webp avif jpg png gif
    resize      shrink to a width or by half · never upscales
    …
```

## Install

pixel drives [ImageMagick](https://imagemagick.org), so install that first (`brew install imagemagick`). Then:

```sh
# Script: macOS / Linux, latest release into ~/.local/bin
curl -fsSL https://pixel.srlgpta.xyz/install.sh | sh

# Go (1.26+)
go install github.com/saral-gupta7/pixel/cmd/pixel@latest

# Or grab an archive for macOS, Linux or Windows:
# https://github.com/saral-gupta7/pixel/releases
```

Optional helpers: `avifenc` (`brew install libavif`) for AVIF when your
ImageMagick lacks it, and `exiftool` for lossless metadata stripping.
iPhone HEIC photos are read through macOS's built-in `sips` when needed.
`pixel doctor` shows what's available.

## Usage

```sh
pixel                 # open the UI in the current folder
pixel *.jpg           # open the UI with images ready
pixel web             # jump straight to an operation
```

In the picker, `enter` takes one image, `space` marks several, and `a` marks
every image in the folder. Batches run one image at a time with a real
progress bar, and every result lands beside its original with a suffix
(`IMG_2041-web.webp`). pixel never overwrites a file unless you ask.

## Operations

| | |
|---|---|
| `web` | resize to a max width, strip metadata, save as webp / avif / jpg, in one go |
| `convert` | webp · jpg · png · avif · gif |
| `resize` | 1920 / 1280 / 800 / 50% / custom; only ever shrinks |
| `compress` | jpg, png (optionally 256 colours), webp, gif; keeps the original if it can't do better |
| `crop` | 1:1, 4:5, 16:9, 9:16, 3:2, 4:3, from the centre, top or bottom |
| `rotate` | apply the camera's orientation for good, turn, mirror, flip |
| `strip` | remove everything, or just the GPS location, before sharing |
| `favicon` | one image → `favicon.ico`, apple-touch-icon, 192/512 icons, manifest and `<head>` tags |
| `grid` | a contact sheet of several images |
| `info` | dimensions, format, quality, camera, and whether it carries a location |

## Scripting

```sh
pixel web photos/*.jpg --width 1920 --format avif -o web/
pixel strip IMG_2041.heic --what "location only"
pixel crop avatar.png --ratio 1:1
pixel favicon logo.png
pixel resize hero.png --to 1280 -n      # just print the magick command
```

Run `pixel <operation> --help` for every flag.

## License

MIT
