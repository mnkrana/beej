package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m Model) View() tea.View {
	viewportView := m.viewport.View()
	helpView := m.helpView()

	v := tea.NewView(
		lipgloss.JoinVertical(lipgloss.Left,
			viewportView,
			helpView,
			m.textarea.View(),
		),
	)

	c := m.textarea.Cursor()
	if c != nil {
		c.Y += lipgloss.Height(viewportView) + lipgloss.Height(helpView)
		v.Cursor = c
	}

	if m.err != nil {
		v.Cursor = nil
		return tea.NewView(
			lipgloss.Place(
				m.viewport.Width(),
				m.viewport.Height(),
				lipgloss.Center, lipgloss.Center,
				m.errStyle.Render(fmt.Sprintf("%v", m.err)),
			),
		)
	}

	return v
}
