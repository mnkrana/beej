package tui

import tea "charm.land/bubbletea/v2"

func (m Model) View() tea.View {
	return tea.NewView(m.viewport.View() + "\n" + m.textarea.View())
}
