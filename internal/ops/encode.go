package ops

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/saral-gupta7/pixel/internal/img"
)

func source(in *img.Info) (string, [][]string, []string) {
	if !in.NeedsSips() {
		return in.Path, nil, nil
	}
	tmp := tempName("pixel-heic-*.png")
	return tmp, [][]string{{"sips", "-s", "format", "png", in.Path, "--out", tmp}}, []string{tmp}
}

func tempName(pattern string) string {
	f, err := os.CreateTemp("", pattern)
	if err != nil {
		return filepath.Join(os.TempDir(), strings.ReplaceAll(pattern, "*", strconv.Itoa(os.Getpid())))
	}
	f.Close()
	os.Remove(f.Name())
	return f.Name()
}

// encode finishes a magick command for the target format, falling back to
// avifenc for AVIF when ImageMagick lacks it.
func encode(src string, pre [][]string, temps []string, args []string, out, format string, q int) (Job, error) {
	j := Job{Out: out, Steps: pre, Temps: temps}
	if format == "avif" && !img.Can("AVIF") {
		if !img.Has("avifenc") {
			return j, fmt.Errorf("AVIF needs avifenc: brew install libavif (or pick webp)")
		}
		tmp := tempName("pixel-avif-*.png")
		j.Steps = append(j.Steps, append(append([]string{"magick", src}, args...), tmp))
		j.Steps = append(j.Steps, []string{"avifenc", "-q", strconv.Itoa(q), "-s", "6", tmp, out})
		j.Temps = append(j.Temps, tmp)
		return j, nil
	}
	cmd := append([]string{"magick", src}, args...)
	switch format {
	case "jpg", "jpeg", "webp", "avif":
		cmd = append(cmd, "-quality", strconv.Itoa(q))
	}
	j.Steps = append(j.Steps, append(cmd, out))
	return j, nil
}
