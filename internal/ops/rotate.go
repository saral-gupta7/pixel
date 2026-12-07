package ops

import (
	"fmt"

	"github.com/saral-gupta7/pixel/internal/img"
)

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
