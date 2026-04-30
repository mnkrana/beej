package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m Model) View() tea.View {
	hint := m.helpView()
	info := m.infoView()
	vp := m.styles.ViewportBorder.Render(m.viewport.View())

	v := tea.NewView(
		lipgloss.JoinVertical(lipgloss.Left,
			info,
			vp,
			hint,
			m.textarea.View(),
		),
	)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion

	c := m.textarea.Cursor()
	if c != nil {
		c.Y += lipgloss.Height(vp) + lipgloss.Height(hint) + lipgloss.Height(info)
		v.Cursor = c
	}

	return v
}

func (m Model) helpView() string {
	return m.help.View(m.keys)
}

func (m Model) infoView() string {
	return m.styles.Help.Render(m.pwd)
}
