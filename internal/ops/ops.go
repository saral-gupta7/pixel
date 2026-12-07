// Package ops defines every action pixel can perform. Each op describes its
// options once; the TUI turns them into a form and the CLI into flags.
package ops

import (
	"github.com/saral-gupta7/pixel/internal/img"
)

type Kind int

const (
	Text Kind = iota
	Choice
)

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

func (f Field) Visible(v Values) bool { return f.Show == nil || f.Show(v) }

type Values map[string]string

type Op struct {
	Name      string
	Desc      string
	Fields    []Field
	MinInputs int
	Single    bool
	Inspect   bool // info: shows details instead of running
	Build     func(in []*img.Info, v Values) (*Plan, error)
}

func (o *Op) Defaults() Values {
	v := Values{}
	for _, f := range o.Fields {
		v[f.Key] = f.Default
	}
	return v
}

func Find(name string) *Op {
	for _, o := range All {
		if o.Name == name {
			return o
		}
	}
	return nil
}
