package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m *Model) View() tea.View {
	v := tea.NewView("")
	v.AltScreen = true
	v.WindowTitle = "pixel"
	if m.w == 0 {
		return v
	}
	w := min(m.w-4, 96)
	var body, help string
	switch m.scr {
	case sHome:
		body, help = m.home.view(m.st, w, m.inputs), m.st.help("↑↓", "move", "type", "filter", "enter", "select", "q", "quit")
	case sPick:
		body, help = m.pick.view(m.st, w, m.h-8, m.op), m.pick.help(m.st)
	case sForm:
		body, help = m.form.view(m.st, w), m.st.help("↑↓", "move", "←→", "change", "enter", "next / run", "esc", "back")
	case sRun:
		body, help = m.run.view(m.st, w, m.tick), m.st.help("esc", "cancel")
		pct := int(m.run.pct() * 100)
		state := tea.ProgressBarDefault
		if m.run.pct() < 0 {
			state = tea.ProgressBarIndeterminate
		}
		v.ProgressBar = tea.NewProgressBar(state, pct)
	case sDone:
		body = m.run.doneView(m.st, w)
		if m.run.err != nil {
			help = m.st.help("enter", "edit options", "c", "copy command", "q", "quit")
		} else {
			help = m.st.help("o", "open", "f", "show in folder", "n", "use as next input", "c", "copy cmd", "r", "again", "q", "quit")
		}
	case sInfo:
		body, help = m.info.view(m.st, w, m.h-8), m.st.help("↑↓", "scroll", "esc", "back", "q", "quit")
	}
	header := m.header(w)
	footer := help
	if m.toast != "" {
		footer = m.st.Accent.Render("● ") + m.st.Fg.Render(truncate(m.toast, w-4))
	}
	page := lipgloss.JoinVertical(lipgloss.Left, header, "", body)
	gap := m.h - lipgloss.Height(page) - 3
	if gap < 1 {
		gap = 1
	}
	page += strings.Repeat("\n", gap) + footer
	v.Content = lipgloss.NewStyle().Padding(1, 2).Render(page)
	return v
}

func (m *Model) header(w int) string {
	dot := m.st.Accent.Render("●")
	if m.scr == sRun && m.tick%8 >= 4 {
		dot = lipgloss.NewStyle().Foreground(m.st.p.AccentDim).Render("●")
	}
	left := dot + " " + m.st.Bold.Render("pixel")
	if m.op != nil && m.scr != sHome {
		left += m.st.Faint.Render("  /  ") + m.st.Muted.Render(m.op.Name)
	}
	right := m.st.Faint.Render("magick ") + m.st.Muted.Render(m.ver) + " " + m.st.OK.Render("✓")
	if m.ver == "" {
		right = m.st.Err.Render("ImageMagick not found · brew install imagemagick")
	}
	pad := w - lipgloss.Width(left) - lipgloss.Width(right)
	if pad < 2 {
		pad = 2
	}
	return left + strings.Repeat(" ", pad) + right
}

func truncate(s string, w int) string {
	s = strings.ReplaceAll(s, "\n", " · ")
	r := []rune(s)
	if w > 1 && len(r) > w {
		return string(r[:w-1]) + "…"
	}
	return s
}
