// Package img wraps ImageMagick (plus avifenc, exiftool and macOS sips when
// present) and describes image files for the UI.
package img

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

var imageExt = map[string]bool{}

func init() {
	for _, e := range strings.Fields("jpg jpeg png webp gif heic heif tif tiff bmp avif") {
		imageExt["."+e] = true
	}
}

func IsImage(path string) bool { return imageExt[strings.ToLower(filepath.Ext(path))] }

type Info struct {
	Path        string
	Size        int64
	Format      string
	W, H        int
	Colorspace  string
	Alpha       bool
	Quality     int
	Camera      string
	GPS         bool
	Orientation string
	Frames      int
}

func (i *Info) Ext() string { return strings.TrimPrefix(strings.ToLower(filepath.Ext(i.Path)), ".") }

func (i *Info) NeedsSips() bool {
	e := i.Ext()
	return (e == "heic" || e == "heif") && !Can("HEIC") && HasSips()
}

func Probe(ctx context.Context, path string) (*Info, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if st.IsDir() {
		return nil, fmt.Errorf("%s is a folder", path)
	}
	in := &Info{Path: path, Size: st.Size(), Frames: 1}
	if in.NeedsSips() {
		return probeSips(ctx, in)
	}
	out, err := exec.CommandContext(ctx, "magick", "identify", "-ping", "-format",
		"%m|%w|%h|%[colorspace]|%[channels]|%Q|%[EXIF:Make]|%[EXIF:Model]|%[EXIF:GPSLatitude]|%[orientation]\n", path).Output()
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, errors.New("pixel needs ImageMagick: brew install imagemagick")
		}
		return nil, fmt.Errorf("can't read %s as an image", filepath.Base(path))
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	in.Frames = len(lines)
	f := strings.Split(lines[0], "|")
	if len(f) < 10 {
		return nil, fmt.Errorf("can't read %s as an image", filepath.Base(path))
	}
	in.Format = f[0]
	in.W, _ = strconv.Atoi(f[1])
	in.H, _ = strconv.Atoi(f[2])
	in.Colorspace = f[3]
	in.Alpha = strings.Contains(strings.ToLower(f[4]), "a")
	in.Quality, _ = strconv.Atoi(f[5])
	in.Camera = strings.TrimSpace(strings.TrimSpace(f[6]) + " " + strings.TrimSpace(f[7]))
	if m := strings.TrimSpace(f[6]); m != "" && strings.HasPrefix(strings.TrimSpace(f[7]), m) {
		in.Camera = strings.TrimSpace(f[7]) // "Apple Apple iPhone" → "Apple iPhone"
	}
	in.GPS = strings.TrimSpace(f[8]) != ""
	in.Orientation = f[9]
	return in, nil
}

func probeSips(ctx context.Context, in *Info) (*Info, error) {
	out, err := exec.CommandContext(ctx, "sips", "-g", "pixelWidth", "-g", "pixelHeight", "-g", "format", in.Path).Output()
	if err != nil {
		return nil, fmt.Errorf("can't read %s", filepath.Base(in.Path))
	}
	for _, l := range strings.Split(string(out), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(l), ": ")
		if !ok {
			continue
		}
		switch k {
		case "pixelWidth":
			in.W, _ = strconv.Atoi(v)
		case "pixelHeight":
			in.H, _ = strconv.Atoi(v)
		case "format":
			in.Format = strings.ToUpper(v)
		}
	}
	return in, nil
}
