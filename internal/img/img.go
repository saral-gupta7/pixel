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
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

var imageExt = map[string]bool{}

func init() {
	for _, e := range strings.Fields("jpg jpeg png webp gif heic heif tif tiff bmp avif") {
		imageExt["."+e] = true
	}
}

// IsImage reports whether path looks like an image pixel can read.
func IsImage(path string) bool { return imageExt[strings.ToLower(filepath.Ext(path))] }

// Info describes one image.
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

// Ext is the lowercase extension without the dot ("jpg").
func (i *Info) Ext() string { return strings.TrimPrefix(strings.ToLower(filepath.Ext(i.Path)), ".") }

// NeedsSips reports whether ImageMagick can't read this file but macOS sips can (HEIC).
func (i *Info) NeedsSips() bool {
	e := i.Ext()
	return (e == "heic" || e == "heif") && !Can("HEIC") && HasSips()
}

// Probe reads basic facts about an image.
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

// Summary is "4032×3024 · JPEG · 3.1 MB".
func (i *Info) Summary() string {
	parts := []string{fmt.Sprintf("%d×%d", i.W, i.H), i.Format, HumanSize(i.Size)}
	if i.GPS {
		parts = append(parts, "has location")
	}
	return strings.Join(parts, " · ")
}

// Section is a titled group of label/value rows.
type Section struct {
	Title string
	Rows  [][2]string
}

// Describe returns readable sections for the info view.
func (i *Info) Describe() []Section {
	file := Section{Title: "file", Rows: [][2]string{{"name", filepath.Base(i.Path)}, {"size", HumanSize(i.Size)}, {"format", i.Format}}}
	pic := Section{Title: "picture", Rows: [][2]string{{"dimensions", fmt.Sprintf("%d × %d px", i.W, i.H)}, {"megapixels", fmt.Sprintf("%.1f", float64(i.W*i.H)/1e6)}}}
	if i.Colorspace != "" {
		pic.Rows = append(pic.Rows, [2]string{"colour", i.Colorspace})
	}
	if i.Alpha {
		pic.Rows = append(pic.Rows, [2]string{"transparency", "yes"})
	}
	if i.Quality > 0 && (i.Format == "JPEG" || i.Format == "WEBP") {
		pic.Rows = append(pic.Rows, [2]string{"quality", strconv.Itoa(i.Quality)})
	}
	if i.Frames > 1 {
		pic.Rows = append(pic.Rows, [2]string{"frames", strconv.Itoa(i.Frames)})
	}
	meta := Section{Title: "metadata"}
	if i.Camera != "" {
		meta.Rows = append(meta.Rows, [2]string{"camera", i.Camera})
	}
	if i.GPS {
		meta.Rows = append(meta.Rows, [2]string{"location", "yes · pixel strip removes it"})
	} else {
		meta.Rows = append(meta.Rows, [2]string{"location", "none"})
	}
	if i.Orientation != "" && i.Orientation != "Undefined" && i.Orientation != "TopLeft" {
		meta.Rows = append(meta.Rows, [2]string{"orientation", i.Orientation})
	}
	return []Section{file, pic, meta}
}

// Brief is a compact section for the picker preview.
func (i *Info) Brief() Section {
	s := Section{Title: "preview", Rows: [][2]string{
		{"size", fmt.Sprintf("%d × %d", i.W, i.H)},
		{"format", i.Format},
		{"file", HumanSize(i.Size)},
	}}
	if i.Camera != "" {
		s.Rows = append(s.Rows, [2]string{"camera", i.Camera})
	}
	if i.GPS {
		s.Rows = append(s.Rows, [2]string{"location", "yes"})
	}
	return s
}

// HumanSize formats bytes as "3.1 MB".
func HumanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	v := float64(n) / float64(div)
	if v >= 100 {
		return fmt.Sprintf("%.0f %cB", v, "KMGTPE"[exp])
	}
	return fmt.Sprintf("%.1f %cB", v, "KMGTPE"[exp])
}

var safeArg = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./-]+$`)

// Quote shell-quotes s when needed.
func Quote(s string) string {
	if s != "" && safeArg.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// Command renders argv as a shell command line.
func Command(argv []string) string {
	q := make([]string, len(argv))
	for i, a := range argv {
		q[i] = Quote(a)
	}
	return strings.Join(q, " ")
}

// Exec runs a command, returning its stderr on failure.
func Exec(ctx context.Context, argv []string) error {
	out, err := exec.CommandContext(ctx, argv[0], argv[1:]...).CombinedOutput()
	if ctx.Err() != nil {
		return context.Canceled
	}
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return fmt.Errorf("%s isn't installed", argv[0])
		}
		msg := strings.TrimSpace(string(out))
		if lines := strings.Split(msg, "\n"); len(lines) > 2 {
			msg = strings.Join(lines[len(lines)-2:], "\n")
		}
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("%s: %s", filepath.Base(argv[0]), msg)
	}
	return nil
}

// Has reports whether a binary is on PATH.
func Has(bin string) bool { _, err := exec.LookPath(bin); return err == nil }

// HasSips reports whether macOS's sips is available.
func HasSips() bool { return runtime.GOOS == "darwin" && Has("sips") }

var (
	fmtOnce sync.Once
	formats string
)

// Can reports whether ImageMagick can write the given format ("AVIF", "WEBP").
func Can(format string) bool {
	fmtOnce.Do(func() {
		if out, err := exec.Command("magick", "-list", "format").Output(); err == nil {
			formats = string(out)
		}
	})
	re := regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(strings.ToUpper(format)) + `\*?\s+\S+\s+rw`)
	return re.MatchString(formats)
}

// Version returns ImageMagick's version ("7.1.2"), or "" if missing.
func Version() string {
	out, err := exec.Command("magick", "-version").Output()
	if err != nil {
		return ""
	}
	f := strings.Fields(string(out))
	if len(f) >= 3 {
		v := f[2]
		if i := strings.Index(v, "-"); i > 0 {
			v = v[:i]
		}
		return v
	}
	return "?"
}
