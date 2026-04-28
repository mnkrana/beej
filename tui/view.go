package tui

import tea "charm.land/bubbletea/v2"

func (m Model) View() tea.View {
	if m.quitting {
		return tea.NewView("Goodbye!\n")
	}
	return tea.NewView("BeeJ Ready\nPress 'q' to quit\n")
}
