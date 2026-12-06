package tui

import (
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/saral-gupta7/pixel/internal/img"
	"github.com/saral-gupta7/pixel/internal/ops"
)

// TestFlow walks home → form → run → done headlessly. Needs ImageMagick.
func TestFlow(t *testing.T) {
	if img.Version() == "" {
		t.Skip("ImageMagick not installed")
	}
	dir := t.TempDir()
	t.Chdir(dir)
	pic := image.NewRGBA(image.Rect(0, 0, 640, 480))
	for y := 0; y < 480; y++ {
		for x := 0; x < 640; x++ {
			pic.Set(x, y, color.RGBA{uint8(x / 3), uint8(y / 2), 180, 255})
		}
	}
	f, _ := os.Create(filepath.Join(dir, "photo.png"))
	png.Encode(f, pic)
	f.Close()

	m := New(context.Background(), Options{Files: []string{"photo.png"}})
	m.Update(tea.WindowSizeMsg{Width: 92, Height: 26})
	if v := m.View().Content; v == "" {
		t.Fatal("empty home view")
	}
	m.choose(ops.Find("crop"))
	if m.scr != sForm {
		t.Fatalf("expected form, got %d", m.scr)
	}
	plan, err := m.form.plan()
	if err != nil {
		t.Fatal(err)
	}
	m.run = newRun(context.Background(), plan, m.inputs)
	m.scr = sRun
	for msg := range m.run.ch {
		if fin, ok := msg.(finishedMsg); ok {
			m.Update(fin)
			break
		}
	}
	if m.run.err != nil {
		t.Fatal(m.run.err)
	}
	if m.run.result == nil || m.run.result.W != 480 || m.run.result.H != 480 {
		t.Fatalf("expected a 480×480 square crop, got %+v", m.run.result)
	}
	if v := m.View().Content; v == "" {
		t.Fatal("empty done view")
	}
}
