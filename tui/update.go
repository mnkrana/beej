package tui

import (
	"strings"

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
		helpH := lipgloss.Height(m.helpView())
		infoH := lipgloss.Height(m.infoView())
		taHeight := 7
		vpHeight := msg.Height - taHeight - helpH - infoH - 1

		m.textarea.SetWidth(msg.Width)
		m.textarea.SetHeight(taHeight)
		m.viewport.SetWidth(msg.Width)
		m.viewport.SetHeight(vpHeight)
		m.updateViewport()
		m.viewport.GotoBottom()

	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, m.keys.quit):
			return m, tea.Quit

		case key.Matches(msg, m.keys.toggleFocus):
			if m.textarea.Focused() {
				m.textarea.Blur()
			} else {
				m.textarea.Focus()
			}
			return m, nil

		case key.Matches(msg, m.keys.send):
			if m.textarea.Focused() && m.textarea.Value() != "" {
				m.messages = append(m.messages,
					m.styles.UserLabel.Render("You: ")+m.textarea.Value(),
					m.styles.AgentLabel.Render("Agent: ")+"Thanks for your message! (Agent integration pending)",
				)
				m.updateViewport()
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

	case tea.MouseWheelMsg:
		if msg.Y < 0 {
			m.viewport.ScrollUp(3)
		} else {
			m.viewport.ScrollDown(3)
		}
	}

	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	m.textarea, cmd = m.textarea.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m *Model) updateViewport() {
	var b strings.Builder
	for _, msg := range m.messages {
		rendered, err := m.styles.GlamourRenderer(m.viewport.Width()).Render(msg)
		if err != nil {
			b.WriteString(msg + "\n")
		} else {
			b.WriteString(rendered)
		}
	}
	m.viewport.SetContent(b.String())
}
