package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/viewport"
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
		vpWidth := msg.Width
		m.textarea.SetWidth(msg.Width)
		m.sessions[m.activeTab].viewport.SetWidth(vpWidth)
		m.sessions[m.activeTab].viewport.SetHeight(msg.Height - m.textarea.Height() - lipgloss.Height(m.helpView()) - lipgloss.Height(m.tabView()) - 1)

		m = renderMessages(m)
		m.sessions[m.activeTab].viewport.GotoBottom()

	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, m.keys.quit):
			return m, tea.Quit
		case key.Matches(msg, m.keys.nextTab):
			m.activeTab = min(m.activeTab+1, len(m.sessions)-1)
			return m, nil
		case key.Matches(msg, m.keys.prevTab):
			m.activeTab = max(m.activeTab-1, 0)
			return m, nil
		case key.Matches(msg, m.keys.newTab):
			m.tabCounter++
			newVp := viewport.New(viewport.WithWidth(60), viewport.WithHeight(10))
			newVp.KeyMap.Left.SetEnabled(false)
			newVp.KeyMap.Right.SetEnabled(false)
			welcomeMsg := lipgloss.JoinVertical(lipgloss.Left,
				lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86")).Render(fmt.Sprintf("Chat %d", m.tabCounter)),
				lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("Type a message and press Enter to send."),
			)
			newVp.SetContent(welcomeMsg)
			m.sessions = append(m.sessions, chatSession{messages: []string{}, viewport: newVp})
			m.activeTab = len(m.sessions) - 1
			return m, nil
		case key.Matches(msg, m.keys.closeTab):
			if len(m.sessions) > 1 {
				m.sessions = append(m.sessions[:m.activeTab], m.sessions[m.activeTab+1:]...)
				if m.activeTab >= len(m.sessions) {
					m.activeTab = len(m.sessions) - 1
				}
			}
			return m, nil
		case key.Matches(msg, m.keys.toggleFocus):
			if m.textarea.Focused() {
				m.textarea.Blur()
			} else {
				m.textarea.Focus()
			}
			return m, nil
		case key.Matches(msg, m.keys.scrollUp):
			m.sessions[m.activeTab].viewport.ScrollUp(1)
			return m, nil
		case key.Matches(msg, m.keys.scrollDown):
			m.sessions[m.activeTab].viewport.ScrollDown(1)
			return m, nil
		case key.Matches(msg, m.keys.shiftEnter):
			// Allow newline in textarea
			m.textarea, cmd = m.textarea.Update(msg)
			return m, cmd
		case msg.String() == "enter":
			if m.textarea.Focused() && m.textarea.Value() != "" {
				userMsg := m.senderStyle.Render("You: ") + m.textarea.Value()
				m.sessions[m.activeTab].messages = append(m.sessions[m.activeTab].messages, userMsg)
				// Simulate agent response (TODO: connect to actual agent)
				agentMsg := m.systemStyle.Render("Agent: ") + "Thanks for your message! (Agent integration pending)"
				m.sessions[m.activeTab].messages = append(m.sessions[m.activeTab].messages, agentMsg)
				m = renderMessages(m)
				m.textarea.Reset()
				m.sessions[m.activeTab].viewport.GotoBottom()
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
				m.sessions[m.activeTab].viewport.ScrollUp(3)
			} else {
				m.sessions[m.activeTab].viewport.ScrollDown(3)
			}
		}
	}

	m.sessions[m.activeTab].viewport, cmd = m.sessions[m.activeTab].viewport.Update(msg)
	cmds = append(cmds, cmd)

	m.textarea, cmd = m.textarea.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func renderMessages(m Model) Model {
	var content strings.Builder
	for _, msg := range m.sessions[m.activeTab].messages {
		// Try to render with glamour for markdown
		rendered, err := m.glamour.Render(msg)
		if err != nil {
			content.WriteString(msg + "\n")
		} else {
			content.WriteString(rendered)
		}
	}
	m.sessions[m.activeTab].viewport.SetContent(content.String())
	return m
}

func (m Model) helpView() string {
	return m.helpStyle.Render("ctrl+c: quit • ctrl+t: new tab • ctrl+w: close tab • enter: send • shift+enter: new line • esc: toggle focus • pgup/pgdown: scroll")
}
