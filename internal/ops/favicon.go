package ops

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/saral-gupta7/pixel/internal/img"
)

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
