package ops

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/saral-gupta7/pixel/internal/img"
)

var OutputField = Field{Key: "output", Label: "output", Kind: Text, Hint: "a file name, or a folder when doing several"}

func target(v Values, in *img.Info, many bool, suffix, ext string) string {
	if ext == "" {
		ext = in.Ext()
	}
	base := strings.TrimSuffix(filepath.Base(in.Path), filepath.Ext(in.Path))
	o := strings.TrimSpace(v["output"])
	switch {
	case o != "" && many: // a folder of results, original names
		return Unique(filepath.Join(o, base+"."+ext))
	case o != "":
		if filepath.Ext(o) == "" {
			o += "." + ext
		}
		return o
	}
	dir := filepath.Dir(in.Path)
	name := base + "-" + suffix + "." + ext
	if suffix == "" {
		name = base + "." + ext
	}
	return Unique(filepath.Join(dir, name))
}

func Unique(p string) string {
	if _, err := os.Stat(p); os.IsNotExist(err) {
		return p
	}
	ext := filepath.Ext(p)
	base := strings.TrimSuffix(p, ext)
	for i := 2; ; i++ {
		c := fmt.Sprintf("%s-%d%s", base, i, ext)
		if _, err := os.Stat(c); os.IsNotExist(err) {
			return c
		}
	}
}

// source returns the path ImageMagick should read, plus any decode steps
// (HEIC via macOS sips when ImageMagick can't read it).

func quality(level string) int {
	switch level {
	case "high":
		return 90
	case "small":
		return 65
	}
	return 80
}

func each(in []*img.Info, fn func(i *img.Info) (Job, error)) (*Plan, error) {
	p := &Plan{}
	for _, i := range in {
		j, err := fn(i)
		if err != nil {
			if len(in) > 1 {
				return nil, fmt.Errorf("%s: %w", filepath.Base(i.Path), err)
			}
			return nil, err
		}
		j.In = i.Path
		p.Jobs = append(p.Jobs, j)
	}
	if len(p.Jobs) == 1 {
		p.Output = p.Jobs[0].Out
	} else if len(p.Jobs) > 1 {
		p.Output = filepath.Dir(p.Jobs[0].Out)
	}
	return p, nil
}

func atoi(s string, lo, hi int, what string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "px")))
	if err != nil || n < lo || n > hi {
		return 0, fmt.Errorf("%s must be a whole number from %d to %d", what, lo, hi)
	}
	return n, nil
}

func fileSize(p string) int64 {
	if st, err := os.Stat(p); err == nil {
		return st.Size()
	}
	return 0
}

// keepSmaller copies src over dst when compression made dst bigger.
func keepSmaller(src, dst string) func() error {
	return func() error {
		if a, b := fileSize(src), fileSize(dst); a > 0 && b >= a {
			data, err := os.ReadFile(src)
			if err != nil {
				return err
			}
			return os.WriteFile(dst, data, 0o644)
		}
		return nil
	}
}
