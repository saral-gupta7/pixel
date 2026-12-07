package ops

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/saral-gupta7/pixel/internal/img"
)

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
