package ops

import (
	"fmt"
	"strconv"

	"github.com/saral-gupta7/pixel/internal/img"
)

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
