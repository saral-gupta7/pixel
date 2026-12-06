package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/saral-gupta7/pixel/internal/img"
	"github.com/saral-gupta7/pixel/internal/ops"
)

type progressMsg struct{ n int }
type finishedMsg struct{ err error }

type runState struct {
	plan     *ops.Plan
	inputs   []*img.Info
	done     int
	ch       chan tea.Msg
	cancel   context.CancelFunc
	started  time.Time
	elapsed  time.Duration
	err      error
	inSize   int64
	outSize  int64
	files    int
	canceled bool
	result   *img.Info
}

func newRun(parent context.Context, plan *ops.Plan, inputs []*img.Info) runState {
	ctx, cancel := context.WithCancel(parent)
	r := runState{plan: plan, inputs: inputs, cancel: cancel, ch: make(chan tea.Msg, 64), started: time.Now()}
	for _, i := range inputs {
		r.inSize += i.Size
	}
	ch := r.ch
	go func() {
		err := plan.Run(ctx, func(n int) {
			select {
			case ch <- progressMsg{n}:
			default:
			}
		})
		ch <- finishedMsg{err}
	}()
	return r
}

func (r *runState) begin() tea.Cmd { return r.wait() }

func (r *runState) wait() tea.Cmd {
	ch := r.ch
	return func() tea.Msg { return <-ch }
}

// pct is the share of images finished, or -1 for a single image.
func (r *runState) pct() float64 {
	if r.plan == nil || len(r.plan.Jobs) <= 1 {
		return -1
	}
	return float64(r.done) / float64(len(r.plan.Jobs))
}

func (r *runState) stop() {
	if r.cancel != nil {
		r.canceled = true
		r.cancel()
	}
}

func (r *runState) finish(err error) {
	r.elapsed = time.Since(r.started)
	r.err = err
	if r.canceled && err != nil {
		r.err = errors.New("canceled")
	}
	if err != nil {
		return
	}
	if r.plan.MkDir {
		filepath.WalkDir(r.plan.Output, func(_ string, d os.DirEntry, _ error) error {
			if d != nil && !d.IsDir() {
				if i, err := d.Info(); err == nil {
					r.outSize += i.Size()
					r.files++
				}
			}
			return nil
		})
		return
	}
	for _, o := range r.plan.Outputs() {
		if st, err := os.Stat(o); err == nil {
			r.outSize += st.Size()
			r.files++
		}
	}
	if len(r.plan.Jobs) == 1 {
		r.result, _ = img.Probe(context.Background(), r.plan.Output)
	}
}

func (r *runState) view(st styles, w, tick int) string {
	var b strings.Builder
	title := filepath.Base(r.inputs[0].Path)
	if len(r.inputs) > 1 {
		title = fmt.Sprintf("%d images", len(r.inputs))
	}
	b.WriteString(st.Title.Render(title) + "\n")
	b.WriteString(st.Faint.Render("→ "+filepath.Base(r.plan.Output)) + "\n\n")
	barW := min(w, 64)
	if p := r.pct(); p >= 0 {
		b.WriteString(st.bar(barW, p) + "  " + st.Bold.Render(fmt.Sprintf("%d/%d", r.done, len(r.plan.Jobs))))
	} else {
		pos := tick % (barW * 2)
		if pos >= barW {
			pos = barW*2 - pos - 1
		}
		seg := 8
		b.WriteString(st.Faint.Render(strings.Repeat("━", max(0, pos-seg/2))) +
			st.Accent.Render(strings.Repeat("━", min(seg, barW))) +
			st.Faint.Render(strings.Repeat("━", max(0, barW-max(0, pos-seg/2)-seg))))
	}
	b.WriteString("\n\n" + st.Faint.Render(time.Since(r.started).Truncate(100*time.Millisecond).String()))
	return b.String()
}

func (r *runState) doneView(st styles, w int) string {
	var b strings.Builder
	if r.err != nil {
		if r.canceled {
			b.WriteString(st.Muted.Render("✕ canceled") + "\n\n")
		} else {
			b.WriteString(st.Err.Render("✕ that didn't work") + "\n\n")
			b.WriteString(st.Cmd.Width(w).BorderForeground(st.p.Err).Render(st.Fg.Render(r.err.Error())) + "\n\n")
		}
		b.WriteString(st.Cmd.Width(w).Render(planView(st, r.plan, w-4)))
		return b.String()
	}
	b.WriteString(st.OK.Render("✓ done") + st.Faint.Render(" in "+human(r.elapsed)) + "\n\n")
	out := tildify(absPath(r.plan.Output))
	if r.plan.MkDir {
		out += string(os.PathSeparator)
	}
	switch {
	case r.plan.MkDir:
		b.WriteString(st.Faint.Render("saved   ") + st.Bold.Render(out) + "\n")
		b.WriteString(st.Faint.Render("files   ") + st.Fg.Render(fmt.Sprint(r.files)) + st.Faint.Render(" · "+img.HumanSize(r.outSize)) + "\n")
	case len(r.plan.Jobs) > 1:
		b.WriteString(st.Faint.Render("saved   ") + st.Bold.Render(fmt.Sprintf("%d images", r.files)) + st.Faint.Render(" beside the originals") + "\n")
	default:
		b.WriteString(st.Faint.Render("saved   ") + st.Bold.Render(out) + "\n")
	}
	if !r.plan.MkDir && r.outSize > 0 {
		line := st.Faint.Render("size    ") + st.Fg.Render(img.HumanSize(r.inSize)) + st.Faint.Render(" → ") + st.Bold.Render(img.HumanSize(r.outSize))
		if r.inSize > 0 {
			d := (float64(r.outSize)/float64(r.inSize) - 1) * 100
			pct := fmt.Sprintf("  %+.0f%%", d)
			if d <= 0 {
				line += st.OK.Render(pct)
			} else {
				line += st.Muted.Render(pct)
			}
		}
		b.WriteString(line + "\n")
	}
	if r.result != nil {
		b.WriteString(st.Faint.Render("result  ") + st.Fg.Render(r.result.Summary()) + "\n")
	}
	b.WriteString("\n" + st.Cmd.Width(w).Render(planView(st, r.plan, w-4)))
	return b.String()
}

func human(d time.Duration) string {
	if d < time.Second {
		return d.Round(time.Millisecond).String()
	}
	return d.Round(100 * time.Millisecond).String()
}

// ---- info -------------------------------------------------------------------------

type infoModel struct {
	info   *img.Info
	offset int
}

func (m *infoModel) key(k string) {
	switch k {
	case "up", "k":
		m.offset = max(0, m.offset-1)
	case "down", "j":
		m.offset++
	}
}

func (m *infoModel) view(st styles, w, h int) string {
	lines := strings.Split(renderSections(st, m.info.Describe(), w), "\n")
	if m.offset > max(0, len(lines)-h) {
		m.offset = max(0, len(lines)-h)
	}
	return strings.Join(lines[m.offset:min(len(lines), m.offset+max(1, h))], "\n")
}

var _ = lipgloss.Width
