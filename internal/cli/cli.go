package cli

import (
	"errors"
	"fmt"
	"os"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	"github.com/saral-gupta7/pixel/internal/img"
	"github.com/saral-gupta7/pixel/internal/ops"
	"github.com/saral-gupta7/pixel/internal/tui"
)

var (
	accent = lipgloss.NewStyle().Foreground(lipgloss.Color("#7C9CFF"))
	faint  = lipgloss.NewStyle().Foreground(lipgloss.Color("#5B5E68"))
	bold   = lipgloss.NewStyle().Bold(true)
	okS    = lipgloss.NewStyle().Foreground(lipgloss.Color("#8FD6A0"))
	errS   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF7A6B"))
)

func NewRoot(version string) *cobra.Command {
	root := &cobra.Command{
		Use:   "pixel [images…]",
		Short: "Images, sorted.",
		Long: "pixel is a calm terminal UI for everyday image jobs: web-ready exports,\n" +
			"resizing, compression, crops, stripping location data, favicons and more,\n" +
			"for one image or a whole folder. Run it bare for the UI, or script it.",
		Example: "  pixel                              # open the UI\n" +
			"  pixel *.jpg                        # open the UI with images ready\n" +
			"  pixel web photos/*.jpg --width 1920\n" +
			"  pixel strip IMG_2041.heic\n" +
			"  pixel favicon logo.png",
		Args:          cobra.ArbitraryArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := needMagick(); err != nil {
				return err
			}
			return tui.Run(cmd.Context(), tui.Options{Files: args, Version: version})
		},
	}
	root.AddGroup(&cobra.Group{ID: "ops", Title: "Operations"}, &cobra.Group{ID: "misc", Title: "More"})
	for _, op := range ops.All {
		root.AddCommand(opCommand(op))
	}
	root.AddCommand(doctorCmd())
	return root
}

func needMagick() error {
	if img.Version() == "" {
		return errors.New("pixel needs ImageMagick: brew install imagemagick (or see https://imagemagick.org)")
	}
	return nil
}

func interactive() bool {
	return term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stdout.Fd())
}

func doctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "doctor",
		Short:   "check ImageMagick and the optional helpers",
		GroupID: "misc",
		RunE: func(cmd *cobra.Command, args []string) error {
			check := func(ok bool, name, note string) {
				mark := okS.Render("✓")
				if !ok {
					mark = errS.Render("·")
				}
				fmt.Printf("  %s %-13s %s\n", mark, name, faint.Render(note))
			}
			fmt.Println(accent.Render("●") + bold.Render(" pixel doctor") + "\n")
			v := img.Version()
			check(v != "", "imagemagick", map[bool]string{true: v + " · does the work", false: "required · brew install imagemagick"}[v != ""])
			check(img.Can("WEBP"), "webp", "web and convert --format webp")
			check(img.Can("AVIF") || img.Has("avifenc"), "avif", "via ImageMagick or avifenc · brew install libavif")
			check(img.Can("HEIC") || img.HasSips(), "heic", "iPhone photos, via ImageMagick or macOS sips")
			check(img.Has("exiftool"), "exiftool", "lossless strip, and location-only · brew install exiftool")
			if v == "" {
				return errors.New("ImageMagick is required")
			}
			return nil
		},
	}
}
