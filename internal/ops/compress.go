package ops

import (
	"fmt"

	"github.com/saral-gupta7/pixel/internal/img"
)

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
