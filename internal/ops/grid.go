package ops

import (
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/saral-gupta7/pixel/internal/img"
)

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
