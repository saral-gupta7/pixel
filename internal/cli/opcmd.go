package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	"github.com/saral-gupta7/pixel/internal/img"
	"github.com/saral-gupta7/pixel/internal/ops"
	"github.com/saral-gupta7/pixel/internal/tui"
)

func opCommand(op *ops.Op) *cobra.Command {
	use := op.Name + " <image> [image…]"
	if op.Single {
		use = op.Name + " <image>"
	}
	var dry, force bool
	vals := map[string]*string{}
	cmd := &cobra.Command{
		Use:     use,
		Short:   op.Desc,
		GroupID: "ops",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := needMagick(); err != nil {
				return err
			}
			if len(args) == 0 {
				if !interactive() {
					return fmt.Errorf("give %s an image", op.Name)
				}
				return tui.Run(cmd.Context(), tui.Options{Op: op.Name})
			}
			if len(args) < max(1, op.MinInputs) {
				return fmt.Errorf("%s needs at least %d images", op.Name, op.MinInputs)
			}
			if op.Single && len(args) > 1 {
				for _, a := range args {
					if err := runOp(cmd.Context(), op, []string{a}, vals, dry, force); err != nil {
						return err
					}
				}
				return nil
			}
			return runOp(cmd.Context(), op, args, vals, dry, force)
		},
	}
	if op.Inspect {
		cmd.RunE = func(cmd *cobra.Command, args []string) error {
			if err := needMagick(); err != nil {
				return err
			}
			if len(args) == 0 {
				return errors.New("give info an image")
			}
			for n, a := range args {
				info, err := img.Probe(cmd.Context(), a)
				if err != nil {
					return err
				}
				if n > 0 {
					fmt.Println()
				}
				for k, s := range info.Describe() {
					if k > 0 {
						fmt.Println()
					}
					fmt.Println(accent.Render(s.Title))
					for _, r := range s.Rows {
						fmt.Println("  " + faint.Render(fmt.Sprintf("%-12s", r[0])) + r[1])
					}
				}
			}
			return nil
		}
		return cmd
	}
	for _, f := range op.Fields {
		v := new(string)
		vals[f.Key] = v
		usage := f.Label
		if len(f.Options) > 0 {
			usage += " (" + strings.Join(f.Options, " | ") + ")"
		}
		if f.Hint != "" {
			usage += ": " + f.Hint
		}
		if f.Key == "output" {
			cmd.Flags().StringVarP(v, "output", "o", "", "output file, or a folder when doing several (default: beside each original)")
			continue
		}
		cmd.Flags().StringVar(v, f.Key, f.Default, usage)
	}
	cmd.Flags().BoolVarP(&dry, "dry-run", "n", false, "print the commands instead of running them")
	cmd.Flags().BoolVarP(&force, "yes", "y", false, "overwrite the output if it exists")
	return cmd
}

func runOp(ctx context.Context, op *ops.Op, files []string, flags map[string]*string, dry, force bool) error {
	var inputs []*img.Info
	var inSize int64
	for _, f := range files {
		info, err := img.Probe(ctx, f)
		if err != nil {
			return err
		}
		inputs = append(inputs, info)
		inSize += info.Size
	}
	v := ops.Values{}
	for k, p := range flags {
		v[k] = *p
	}
	for _, f := range op.Fields {
		if f.Kind == ops.Choice && !f.Free && f.Visible(v) && !contains(f.Options, v[f.Key]) {
			return fmt.Errorf("--%s must be one of: %s", f.Key, strings.Join(f.Options, ", "))
		}
	}
	plan, err := op.Build(inputs, v)
	if err != nil {
		return err
	}
	if dry {
		for _, j := range plan.Jobs {
			for _, s := range j.Steps {
				fmt.Println(img.Command(s))
			}
		}
		return nil
	}
	if len(inputs) == 1 && v["output"] != "" && !force && !plan.MkDir {
		if _, err := os.Stat(plan.Output); err == nil {
			return fmt.Errorf("%s already exists (use -y to overwrite)", plan.Output)
		}
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt)
	defer stop()
	tty := term.IsTerminal(os.Stderr.Fd())
	start := time.Now()
	total := len(plan.Jobs)
	err = plan.Run(ctx, func(n int) {
		if tty && total > 1 {
			const w = 24
			fill := n * w / total
			fmt.Fprintf(os.Stderr, "\r\033[K%s %s %s%s %s", accent.Render("●"), op.Name,
				accent.Render(strings.Repeat("━", fill)), faint.Render(strings.Repeat("━", w-fill)), faint.Render(fmt.Sprintf("%d/%d", n, total)))
		}
	})
	if tty {
		fmt.Fprint(os.Stderr, "\r\033[K")
	}
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return errors.New("canceled")
		}
		return err
	}
	var outSize int64
	for _, o := range plan.Outputs() {
		if st, err := os.Stat(o); err == nil {
			outSize += st.Size()
		}
	}
	detail := ""
	switch {
	case plan.MkDir:
		des, _ := os.ReadDir(plan.Output)
		detail = faint.Render(fmt.Sprintf("  %d files", len(des)))
	case outSize > 0:
		detail = faint.Render("  "+img.HumanSize(inSize)+" → ") + bold.Render(img.HumanSize(outSize))
	}
	label := plan.Output
	if len(plan.Jobs) > 1 && !plan.MkDir {
		label = fmt.Sprintf("%d images", len(plan.Jobs))
		if d := filepath.Clean(plan.Output); d != "." {
			label += " → " + d
		}
	}
	fmt.Fprintln(os.Stderr, okS.Render("✓ ")+bold.Render(label)+detail+faint.Render("  "+time.Since(start).Round(10*time.Millisecond).String()))
	return nil
}

func contains(xs []string, x string) bool {
	for _, s := range xs {
		if s == x {
			return true
		}
	}
	return false
}
