package img

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

func (i *Info) Summary() string {
	parts := []string{fmt.Sprintf("%d×%d", i.W, i.H), i.Format, HumanSize(i.Size)}
	if i.GPS {
		parts = append(parts, "has location")
	}
	return strings.Join(parts, " · ")
}

type Section struct {
	Title string
	Rows  [][2]string
}

func (i *Info) Describe() []Section {
	file := Section{Title: "file", Rows: [][2]string{{"name", filepath.Base(i.Path)}, {"size", HumanSize(i.Size)}, {"format", i.Format}}}
	pic := Section{Title: "picture", Rows: [][2]string{{"dimensions", fmt.Sprintf("%d × %d px", i.W, i.H)}, {"megapixels", fmt.Sprintf("%.1f", float64(i.W*i.H)/1e6)}}}
	if i.Colorspace != "" {
		pic.Rows = append(pic.Rows, [2]string{"colour", i.Colorspace})
	}
	if i.Alpha {
		pic.Rows = append(pic.Rows, [2]string{"transparency", "yes"})
	}
	if i.Quality > 0 && (i.Format == "JPEG" || i.Format == "WEBP") {
		pic.Rows = append(pic.Rows, [2]string{"quality", strconv.Itoa(i.Quality)})
	}
	if i.Frames > 1 {
		pic.Rows = append(pic.Rows, [2]string{"frames", strconv.Itoa(i.Frames)})
	}
	meta := Section{Title: "metadata"}
	if i.Camera != "" {
		meta.Rows = append(meta.Rows, [2]string{"camera", i.Camera})
	}
	if i.GPS {
		meta.Rows = append(meta.Rows, [2]string{"location", "yes · pixel strip removes it"})
	} else {
		meta.Rows = append(meta.Rows, [2]string{"location", "none"})
	}
	if i.Orientation != "" && i.Orientation != "Undefined" && i.Orientation != "TopLeft" {
		meta.Rows = append(meta.Rows, [2]string{"orientation", i.Orientation})
	}
	return []Section{file, pic, meta}
}

func (i *Info) Brief() Section {
	s := Section{Title: "preview", Rows: [][2]string{
		{"size", fmt.Sprintf("%d × %d", i.W, i.H)},
		{"format", i.Format},
		{"file", HumanSize(i.Size)},
	}}
	if i.Camera != "" {
		s.Rows = append(s.Rows, [2]string{"camera", i.Camera})
	}
	if i.GPS {
		s.Rows = append(s.Rows, [2]string{"location", "yes"})
	}
	return s
}

func HumanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	v := float64(n) / float64(div)
	if v >= 100 {
		return fmt.Sprintf("%.0f %cB", v, "KMGTPE"[exp])
	}
	return fmt.Sprintf("%.1f %cB", v, "KMGTPE"[exp])
}
