package ops

import (
	"strings"

	"github.com/saral-gupta7/pixel/internal/img"
)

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
