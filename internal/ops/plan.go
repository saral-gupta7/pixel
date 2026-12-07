package ops

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/saral-gupta7/pixel/internal/img"
)

type Job struct {
	In    string
	Out   string
	Steps [][]string
	Temps []string // files removed afterwards
	After func() error
}

type Plan struct {
	Jobs   []Job
	Output string // what to show as the result: a file, or a folder
	MkDir  bool
}

func (p *Plan) Cmd() [][]string {
	if len(p.Jobs) == 0 {
		return nil
	}
	return p.Jobs[0].Steps
}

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

func (p *Plan) Outputs() []string {
	var out []string
	for _, j := range p.Jobs {
		if j.Out != "" {
			out = append(out, j.Out)
		}
	}
	return out
}
