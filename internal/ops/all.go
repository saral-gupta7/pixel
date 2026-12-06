package ops

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/saral-gupta7/pixel/internal/img"
)

// All is every op, in menu order.
var All = []*Op{webOp, convertOp, resizeOp, compressOp, cropOp, rotateOp, stripOp, faviconOp, gridOp, infoOp}

var qualities = []string{"balanced", "high", "small"}

// ---- web --------------------------------------------------------------------------

var webOp = &Op{
	Name: "web", Desc: "ready for a website · resized, stripped, modern format",
	Fields: []Field{
		{Key: "width", Label: "max width", Kind: Choice, Options: []string{"1920", "2560", "1280", "800", "keep"}, Default: "1920", Free: true,
			Hint: "only ever shrinks · height follows"},
		{Key: "format", Label: "format", Kind: Choice, Options: []string{"webp", "avif", "jpg"}, Default: "webp",
			Hint: "webp works everywhere · avif is ~20% smaller again"},
		{Key: "quality", Label: "quality", Kind: Choice, Options: qualities, Default: "balanced"},
		OutputField,
	},
	Build: func(in []*img.Info, v Values) (*Plan, error) {
		return each(in, func(i *img.Info) (Job, error) {
			src, pre, temps := source(i)
			args := []string{"-auto-orient"}
			if v["width"] != "keep" {
				w, err := atoi(v["width"], 16, 20000, "max width")
				if err != nil {
					return Job{}, err
				}
				args = append(args, "-resize", fmt.Sprintf("%dx%d>", w, w*4))
			}
			if v["format"] == "jpg" && i.Alpha {
				args = append(args, "-background", "white", "-flatten")
			}
			args = append(args, "-strip")
			return encode(src, pre, temps, args, target(v, i, len(in) > 1, "web", v["format"]), v["format"], quality(v["quality"]))
		})
	},
}

// ---- convert ----------------------------------------------------------------------

var convertOp = &Op{
	Name: "convert", Desc: "change format · webp avif jpg png gif",
	Fields: []Field{
		{Key: "format", Label: "format", Kind: Choice, Options: []string{"webp", "jpg", "png", "avif", "gif"}, Default: "webp"},
		{Key: "quality", Label: "quality", Kind: Choice, Options: qualities, Default: "balanced",
			Show: func(v Values) bool { return v["format"] != "png" && v["format"] != "gif" }},
		OutputField,
	},
	Build: func(in []*img.Info, v Values) (*Plan, error) {
		return each(in, func(i *img.Info) (Job, error) {
			f := v["format"]
			suffix := ""
			if strings.EqualFold(i.Ext(), f) || (f == "jpg" && i.Ext() == "jpeg") {
				suffix = "converted"
			}
			src, pre, temps := source(i)
			args := []string{"-auto-orient"}
			if f == "jpg" && i.Alpha {
				args = append(args, "-background", "white", "-flatten")
			}
			return encode(src, pre, temps, args, target(v, i, len(in) > 1, suffix, f), f, quality(v["quality"]))
		})
	},
}

// ---- resize -----------------------------------------------------------------------

var resizeOp = &Op{
	Name: "resize", Desc: "shrink to a width or by half · never upscales",
	Fields: []Field{
		{Key: "to", Label: "to", Kind: Choice, Options: []string{"1920", "1280", "800", "50%", "2560", "custom"}, Default: "1920",
			Hint: "pixels wide; height follows the aspect ratio"},
		{Key: "width", Label: "width", Kind: Text, Default: "1080", Show: func(v Values) bool { return v["to"] == "custom" }},
		OutputField,
	},
	Build: func(in []*img.Info, v Values) (*Plan, error) {
		return each(in, func(i *img.Info) (Job, error) {
			src, pre, temps := source(i)
			geo, suffix := "50%", "half"
			if v["to"] != "50%" {
				s := v["to"]
				if s == "custom" {
					s = v["width"]
				}
				w, err := atoi(s, 8, 20000, "width")
				if err != nil {
					return Job{}, err
				}
				geo, suffix = fmt.Sprintf("%dx%d>", w, w*4), strconv.Itoa(w)
			}
			ext := i.Ext()
			if i.NeedsSips() {
				ext = "jpg"
			}
			q := i.Quality
			if q <= 0 || q > 100 {
				q = 88
			}
			return encode(src, pre, temps, []string{"-auto-orient", "-resize", geo}, target(v, i, len(in) > 1, suffix, ext), ext, q)
		})
	},
}

// ---- compress ---------------------------------------------------------------------

var compressOp = &Op{
	Name: "compress", Desc: "same pixels, smaller file · jpg png webp gif",
	Fields: []Field{
		{Key: "level", Label: "level", Kind: Choice, Options: []string{"balanced", "light", "strong"}, Default: "balanced",
			Hint: "strong also drops metadata and, for png, reduces to 256 colours"},
		OutputField,
	},
	Build: func(in []*img.Info, v Values) (*Plan, error) {
		return each(in, func(i *img.Info) (Job, error) {
			ext := i.Ext()
			src, pre, temps := source(i)
			if i.NeedsSips() {
				ext = "jpg"
			}
			out := target(v, i, len(in) > 1, "small", ext)
			q := map[string]int{"light": 86, "balanced": 78, "strong": 64}[v["level"]]
			var args []string
			switch ext {
			case "jpg", "jpeg":
				args = []string{"-sampling-factor", "4:2:0", "-interlace", "JPEG"}
			case "webp", "avif":
			case "png":
				args = []string{"-define", "png:compression-level=9", "-define", "png:compression-filter=5"}
				if v["level"] == "strong" {
					args = append(args, "-colors", "256", "-dither", "FloydSteinberg")
				}
			case "gif":
				args = []string{"-layers", "optimize"}
			default:
				return Job{}, fmt.Errorf("compress works on jpg, png, webp, avif and gif; convert %s first", ext)
			}
			if v["level"] == "strong" {
				args = append(args, "-strip")
			}
			j, err := encode(src, pre, temps, args, out, ext, q)
			if err == nil && !i.NeedsSips() {
				j.After = keepSmaller(i.Path, out)
			}
			return j, err
		})
	},
}

// ---- crop -------------------------------------------------------------------------

var cropOp = &Op{
	Name: "crop", Desc: "to an aspect ratio · square, portrait, wide",
	Fields: []Field{
		{Key: "ratio", Label: "ratio", Kind: Choice, Options: []string{"1:1", "4:5", "16:9", "9:16", "3:2", "4:3"}, Default: "1:1", Free: true,
			Hint: "1:1 avatars · 4:5 instagram · 16:9 slides · 9:16 stories"},
		{Key: "keep", Label: "keep", Kind: Choice, Options: []string{"centre", "top", "bottom"}, Default: "centre"},
		OutputField,
	},
	Build: func(in []*img.Info, v Values) (*Plan, error) {
		ratio := strings.TrimSpace(v["ratio"])
		a, b, ok := strings.Cut(ratio, ":")
		ra, e1 := strconv.ParseFloat(a, 64)
		rb, e2 := strconv.ParseFloat(b, 64)
		if !ok || e1 != nil || e2 != nil || ra <= 0 || rb <= 0 {
			return nil, fmt.Errorf("ratio must look like 16:9")
		}
		grav := map[string]string{"centre": "center", "top": "north", "bottom": "south"}[v["keep"]]
		return each(in, func(i *img.Info) (Job, error) {
			src, pre, temps := source(i)
			ext := i.Ext()
			if i.NeedsSips() {
				ext = "jpg"
			}
			q := i.Quality
			if q <= 0 || q > 100 {
				q = 90
			}
			// compute the crop box ourselves so it works on every ImageMagick version
			w, h := float64(i.W), float64(i.H)
			cw, ch := w, w*rb/ra
			if ch > h {
				cw, ch = h*ra/rb, h
			}
			geo := fmt.Sprintf("%dx%d+0+0", int(math.Round(cw)), int(math.Round(ch)))
			args := []string{"-auto-orient", "-gravity", grav, "-crop", geo, "+repage"}
			return encode(src, pre, temps, args, target(v, i, len(in) > 1, strings.ReplaceAll(ratio, ":", "x"), ext), ext, q)
		})
	},
}

// ---- rotate -----------------------------------------------------------------------

var rotateOp = &Op{
	Name: "rotate", Desc: "fix sideways photos · turn, mirror, flip",
	Fields: []Field{
		{Key: "how", Label: "how", Kind: Choice, Options: []string{"auto-fix", "90° right", "90° left", "180°", "mirror", "flip"}, Default: "auto-fix",
			Hint: "auto-fix reads the camera's orientation tag and applies it for good"},
		OutputField,
	},
	Build: func(in []*img.Info, v Values) (*Plan, error) {
		args := map[string][]string{
			"auto-fix": {"-auto-orient"}, "90° right": {"-auto-orient", "-rotate", "90"}, "90° left": {"-auto-orient", "-rotate", "-90"},
			"180°": {"-auto-orient", "-rotate", "180"}, "mirror": {"-auto-orient", "-flop"}, "flip": {"-auto-orient", "-flip"},
		}[v["how"]]
		if args == nil {
			return nil, fmt.Errorf("unknown rotation %q", v["how"])
		}
		return each(in, func(i *img.Info) (Job, error) {
			src, pre, temps := source(i)
			ext := i.Ext()
			if i.NeedsSips() {
				ext = "jpg"
			}
			q := i.Quality
			if q <= 0 || q > 100 {
				q = 92
			}
			return encode(src, pre, temps, args, target(v, i, len(in) > 1, "rotated", ext), ext, q)
		})
	},
}

// ---- strip ------------------------------------------------------------------------

var stripOp = &Op{
	Name: "strip", Desc: "remove location and camera data before sharing",
	Fields: []Field{
		{Key: "what", Label: "remove", Kind: Choice, Options: []string{"everything", "location only"}, Default: "everything",
			Hint: "lossless with exiftool installed; pixels are never touched"},
		OutputField,
	},
	Build: func(in []*img.Info, v Values) (*Plan, error) {
		hasExif := img.Has("exiftool")
		if v["what"] == "location only" && !hasExif {
			return nil, fmt.Errorf("removing only location needs exiftool: brew install exiftool (or remove everything)")
		}
		return each(in, func(i *img.Info) (Job, error) {
			out := target(v, i, len(in) > 1, "clean", i.Ext())
			if hasExif && !i.NeedsSips() {
				tag := "-all="
				if v["what"] == "location only" {
					tag = "-gps:all="
				}
				return Job{Out: out, Steps: [][]string{{"exiftool", "-q", tag, "-o", out, i.Path}}}, nil
			}
			src, pre, temps := source(i)
			ext := i.Ext()
			if i.NeedsSips() {
				ext = "jpg"
				out = target(v, i, len(in) > 1, "clean", ext)
			}
			q := i.Quality
			if q <= 0 || q > 100 {
				q = 92
			}
			return encode(src, pre, temps, []string{"-auto-orient", "-strip"}, out, ext, q)
		})
	},
}

// ---- favicon ----------------------------------------------------------------------

var faviconOp = &Op{
	Name: "favicon", Desc: "one image → every icon a website needs", Single: true,
	Fields: []Field{
		{Key: "fit", Label: "fit", Kind: Choice, Options: []string{"pad", "crop"}, Default: "pad",
			Hint: "pad keeps the whole image on a transparent square · crop fills it"},
		OutputField,
	},
	Build: func(in []*img.Info, v Values) (*Plan, error) {
		i := in[0]
		dir := strings.TrimSpace(v["output"])
		if dir == "" {
			dir = Unique(strings.TrimSuffix(i.Path, filepath.Ext(i.Path)) + "-icons")
		}
		src, pre, temps := source(i)
		square := func(n int) []string {
			s := strconv.Itoa(n)
			if v["fit"] == "crop" {
				return []string{"-auto-orient", "-resize", s + "x" + s + "^", "-gravity", "center", "-extent", s + "x" + s}
			}
			return []string{"-auto-orient", "-background", "none", "-resize", s + "x" + s, "-gravity", "center", "-extent", s + "x" + s}
		}
		steps := pre
		for _, f := range []struct {
			name string
			n    int
		}{{"icon-512.png", 512}, {"icon-192.png", 192}, {"apple-touch-icon.png", 180}} {
			steps = append(steps, append(append([]string{"magick", src}, square(f.n)...), filepath.Join(dir, f.name)))
		}
		ico := append(append([]string{"magick", src}, square(256)...), "-define", "icon:auto-resize=48,32,16", filepath.Join(dir, "favicon.ico"))
		steps = append(steps, ico)
		head := filepath.Join(dir, "head.html")
		return &Plan{Output: dir, MkDir: true, Jobs: []Job{{In: i.Path, Steps: steps, Temps: temps, After: func() error {
			return os.WriteFile(head, []byte(`<link rel="icon" href="/favicon.ico" sizes="48x48">
<link rel="icon" href="/icon-192.png" type="image/png" sizes="192x192">
<link rel="apple-touch-icon" href="/apple-touch-icon.png">
<link rel="manifest" href="/site.webmanifest">
`), 0o644)
		}}, {In: i.Path, Out: "", After: func() error {
			return os.WriteFile(filepath.Join(dir, "site.webmanifest"), []byte(`{
  "icons": [
    { "src": "/icon-192.png", "sizes": "192x192", "type": "image/png" },
    { "src": "/icon-512.png", "sizes": "512x512", "type": "image/png" }
  ]
}
`), 0o644)
		}}}}, nil
	},
}

// ---- grid -------------------------------------------------------------------------

var gridOp = &Op{
	Name: "grid", Desc: "a contact sheet of several images", MinInputs: 2,
	Fields: []Field{
		{Key: "columns", Label: "columns", Kind: Choice, Options: []string{"auto", "2", "3", "4", "5", "6"}, Default: "auto"},
		{Key: "tile", Label: "tile size", Kind: Choice, Options: []string{"400", "300", "600"}, Default: "400", Free: true},
		{Key: "background", Label: "background", Kind: Choice, Options: []string{"dark", "light", "white"}, Default: "dark"},
		OutputField,
	},
	Build: func(in []*img.Info, v Values) (*Plan, error) {
		cols := int(math.Ceil(math.Sqrt(float64(len(in)))))
		if v["columns"] != "auto" {
			c, err := atoi(v["columns"], 1, 20, "columns")
			if err != nil {
				return nil, err
			}
			cols = c
		}
		t, err := atoi(v["tile"], 32, 4000, "tile size")
		if err != nil {
			return nil, err
		}
		bg := map[string]string{"dark": "#141414", "light": "#efede8", "white": "#ffffff"}[v["background"]]
		out := strings.TrimSpace(v["output"])
		if out == "" {
			out = Unique(filepath.Join(filepath.Dir(in[0].Path), "grid.jpg"))
		} else if filepath.Ext(out) == "" {
			out += ".jpg"
		}
		var pre [][]string
		var temps, files []string
		for _, i := range in {
			src, p, t := source(i)
			pre, temps, files = append(pre, p...), append(temps, t...), append(files, src)
		}
		// tiles → rows (+append) → sheet (-append); no fonts needed, unlike montage
		ts := strconv.Itoa(t) + "x" + strconv.Itoa(t)
		cmd := []string{"magick", "-background", bg}
		for r := 0; r < len(files); r += cols {
			cmd = append(cmd, "(")
			for _, f := range files[r:min(r+cols, len(files))] {
				cmd = append(cmd, "(", f, "-auto-orient", "-resize", ts, "-gravity", "center", "-extent", ts,
					"-bordercolor", bg, "-border", "8", ")")
			}
			cmd = append(cmd, "+append", ")")
		}
		cmd = append(cmd, "-gravity", "northwest", "-append", "-bordercolor", bg, "-border", "8", "-quality", "88", out)
		return &Plan{Output: out, Jobs: []Job{{In: in[0].Path, Out: out, Steps: append(pre, cmd), Temps: temps}}}, nil
	},
}

// ---- info -------------------------------------------------------------------------

var infoOp = &Op{Name: "info", Desc: "dimensions, format, camera, location", Single: true, Inspect: true}
