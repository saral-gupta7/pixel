package tui

import (
	"strings"

	"github.com/saral-gupta7/pixel/internal/img"
)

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
