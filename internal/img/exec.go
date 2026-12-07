package img

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
)

var safeArg = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./-]+$`)

func Quote(s string) string {
	if s != "" && safeArg.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func Command(argv []string) string {
	q := make([]string, len(argv))
	for i, a := range argv {
		q[i] = Quote(a)
	}
	return strings.Join(q, " ")
}

func Exec(ctx context.Context, argv []string) error {
	out, err := exec.CommandContext(ctx, argv[0], argv[1:]...).CombinedOutput()
	if ctx.Err() != nil {
		return context.Canceled
	}
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return fmt.Errorf("%s isn't installed", argv[0])
		}
		msg := strings.TrimSpace(string(out))
		if lines := strings.Split(msg, "\n"); len(lines) > 2 {
			msg = strings.Join(lines[len(lines)-2:], "\n")
		}
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("%s: %s", filepath.Base(argv[0]), msg)
	}
	return nil
}

func Has(bin string) bool { _, err := exec.LookPath(bin); return err == nil }

func HasSips() bool { return runtime.GOOS == "darwin" && Has("sips") }

var (
	fmtOnce sync.Once
	formats string
)

func Can(format string) bool {
	fmtOnce.Do(func() {
		if out, err := exec.Command("magick", "-list", "format").Output(); err == nil {
			formats = string(out)
		}
	})
	re := regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(strings.ToUpper(format)) + `\*?\s+\S+\s+rw`)
	return re.MatchString(formats)
}

func Version() string {
	out, err := exec.Command("magick", "-version").Output()
	if err != nil {
		return ""
	}
	f := strings.Fields(string(out))
	if len(f) >= 3 {
		v := f[2]
		if i := strings.Index(v, "-"); i > 0 {
			v = v[:i]
		}
		return v
	}
	return "?"
}
