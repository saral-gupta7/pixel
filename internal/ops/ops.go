// Package ops defines every action pixel can perform. Each op describes its
// options once; the TUI turns them into a form and the CLI into flags.
package ops

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/saral-gupta7/pixel/internal/img"
)

// Kind is how a field is edited.
type Kind int

const (
	Text   Kind = iota // free text
	Choice             // one of Options, cycled with ←/→
)

// Field is one option of an op.
type Field struct {
	Key     string
	Label   string
	Kind    Kind
	Options []string
	Default string
	Hint    string
	Free    bool              // Options are suggestions; any value is accepted from flags
	Show    func(Values) bool // nil = always shown
}

// Visible reports whether the field applies given the current values.
func (f Field) Visible(v Values) bool { return f.Show == nil || f.Show(v) }

// Values holds the chosen option values by key.
type Values map[string]string

// Job turns one input into one output (or a folder of outputs).
type Job struct {
	In    string
	Out   string
	Steps [][]string    // commands run in order
	Temps []string      // files removed afterwards
	After func() error  // optional finishing touch
}

// Plan is a ready-to-run batch.
type Plan struct {
	Jobs   []Job
	Output string // what to show as the result: a file, or a folder
	MkDir  bool   // Output is a folder that is created first
}

// Cmd returns the first job's commands, for display.
func (p *Plan) Cmd() [][]string {
	if len(p.Jobs) == 0 {
		return nil
	}
	return p.Jobs[0].Steps
}

// Run executes every job, reporting how many have finished.
func (p *Plan) Run(ctx context.Context, done func(n int)) error {
	if p.MkDir {
		if err := os.MkdirAll(p.Output, 0o755); err != nil {
			return err
		}
	}
	for i, j := range p.Jobs {
		err := runJob(ctx, j)
		for _, t := range j.Temps {
			os.Remove(t)
		}
		if err != nil {
			if j.Out != "" && !p.MkDir {
				os.Remove(j.Out)
			}
			if len(p.Jobs) > 1 {
				return fmt.Errorf("%s: %w", filepath.Base(j.In), err)
			}
			return err
		}
		if done != nil {
			done(i + 1)
		}
	}
	return nil
}

func runJob(ctx context.Context, j Job) error {
	if j.Out != "" {
		if err := os.MkdirAll(filepath.Dir(j.Out), 0o755); err != nil {
			return err
		}
	}
	for _, s := range j.Steps {
		if err := img.Exec(ctx, s); err != nil {
			return err
		}
	}
	if j.After != nil {
		return j.After()
	}
	return nil
}

// Outputs lists every file the plan writes (for size totals).
func (p *Plan) Outputs() []string {
	var out []string
	for _, j := range p.Jobs {
		if j.Out != "" {
			out = append(out, j.Out)
		}
	}
	return out
}

// Op is one action.
type Op struct {
	Name      string
	Desc      string
	Fields    []Field
	MinInputs int  // grid needs 2+
	Single    bool // only one file at a time (favicon, info)
	Inspect   bool // info: shows details instead of running
	Build     func(in []*img.Info, v Values) (*Plan, error)
}

// Defaults returns the default values of every field.
func (o *Op) Defaults() Values {
	v := Values{}
	for _, f := range o.Fields {
		v[f.Key] = f.Default
	}
	return v
}

// Find returns the op with the given name.
func Find(name string) *Op {
	for _, o := range All {
		if o.Name == name {
			return o
		}
	}
	return nil
}

// ---- helpers ----------------------------------------------------------------------

// OutputField is appended to ops that write files.
var OutputField = Field{Key: "output", Label: "output", Kind: Text, Hint: "a file name, or a folder when doing several"}

// target decides where one input's result goes.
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

// Unique returns p, or p with -2, -3, … before the extension if p exists.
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

// fileSize returns a file's size, or 0.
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
