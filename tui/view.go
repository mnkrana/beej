package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m Model) View() tea.View {
	tabView := m.tabView()
	viewportView := m.sessions[m.activeTab].viewport.View()
	helpView := m.helpView()
	pwdView := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("📁 " + m.pwd)

	v := tea.NewView(
		lipgloss.JoinVertical(lipgloss.Left,
			tabView,
			viewportView,
			helpView,
			m.textarea.View(),
			pwdView,
		),
	)
	v.AltScreen = true

	c := m.textarea.Cursor()
	if c != nil {
		c.Y += lipgloss.Height(tabView) + lipgloss.Height(viewportView) + lipgloss.Height(helpView) + lipgloss.Height(pwdView)
		v.Cursor = c
	}

	if m.err != nil {
		v.Cursor = nil
		errView := tea.NewView(
			lipgloss.Place(
				m.sessions[m.activeTab].viewport.Width(),
				m.sessions[m.activeTab].viewport.Height(),
				lipgloss.Center, lipgloss.Center,
				m.errStyle.Render(fmt.Sprintf("%v", m.err)),
			),
		)
		errView.AltScreen = true
		return errView
	}

	return v
}

func (m Model) tabView() string {
	var tabs []string
	for i := range m.sessions {
		label := fmt.Sprintf("Chat %d", i+1)
		if i == m.activeTab {
			tabs = append(tabs, m.activeTabStyle.Render(label))
		} else {
			tabs = append(tabs, m.tabStyle.Render(label))
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, tabs...) + "\n"
}
