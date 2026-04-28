package tui

import (
	"fmt"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.BackgroundColorMsg:
		m.textarea.SetStyles(textarea.DefaultStyles(msg.IsDark()))

	case tea.WindowSizeMsg:
		m.viewport.SetWidth(msg.Width)
		m.textarea.SetWidth(msg.Width)
		m.viewport.SetHeight(msg.Height - m.textarea.Height() - lipgloss.Height(m.helpView()) - 1)

		m.viewport.SetContent(lipgloss.NewStyle().Width(m.viewport.Width()).Render(fmt.Sprintf("%s", m.messages)))
		m.viewport.GotoBottom()

	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, m.keys.quit):
			return m, tea.Quit
		case key.Matches(msg, m.keys.nextTab):
			// Tab functionality for future use
			return m, nil
		case key.Matches(msg, m.keys.prevTab):
			// Shift+Tab functionality for future use
			return m, nil
		case key.Matches(msg, m.keys.toggleFocus):
			if m.textarea.Focused() {
				m.textarea.Blur()
			} else {
				m.textarea.Focus()
			}
			return m, nil
		case key.Matches(msg, m.keys.scrollUp):
			m.viewport.ScrollUp(1)
			return m, nil
		case key.Matches(msg, m.keys.scrollDown):
			m.viewport.ScrollDown(1)
			return m, nil
		case key.Matches(msg, m.keys.shiftEnter):
			// Allow newline in textarea
			m.textarea, cmd = m.textarea.Update(msg)
			return m, cmd
		case msg.String() == "enter":
			if m.textarea.Focused() && m.textarea.Value() != "" {
				msg := m.senderStyle.Render("You: ") + m.textarea.Value()
				m.messages = append(m.messages, msg)
				m.viewport.SetContent(lipgloss.NewStyle().Width(m.viewport.Width()).Render(fmt.Sprintf("%s", m.messages)))
				m.textarea.Reset()
				m.viewport.GotoBottom()
			}
			return m, nil
		default:
			if m.textarea.Focused() {
				m.textarea, cmd = m.textarea.Update(msg)
				return m, cmd
			}
		}

	case tea.MouseMsg:
		switch msg := msg.(type) {
		case tea.MouseWheelMsg:
			if msg.Y < 0 {
				m.viewport.ScrollUp(3)
			} else {
				m.viewport.ScrollDown(3)
			}
		}
	}

	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	m.textarea, cmd = m.textarea.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m Model) helpView() string {
	return m.helpStyle.Render("ctrl+c: quit • enter: send • shift+enter: new line • esc: toggle focus • pgup/pgdown: scroll")
}
