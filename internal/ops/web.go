package ops

import (
	"fmt"

	"github.com/saral-gupta7/pixel/internal/img"
)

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
