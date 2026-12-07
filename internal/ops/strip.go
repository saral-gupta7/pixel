package ops

import (
	"fmt"

	"github.com/saral-gupta7/pixel/internal/img"
)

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
