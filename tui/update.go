package tui

import (
	"context"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/google/uuid"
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
		if m.autoScroll {
			m.viewport.GotoBottom()
		}

	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, m.keys.quit):
			if m.cancel != nil {
				m.cancel()
			}
			return m, tea.Quit

		case key.Matches(msg, m.keys.toggleFocus):
			if m.textarea.Focused() {
				m.textarea.Blur()
			} else {
				m.textarea.Focus()
			}
			return m, nil

		case key.Matches(msg, m.keys.send):
			if m.textarea.Focused() && m.textarea.Value() != "" && m.agentState == Idle && m.agent != nil {
				if m.cancel != nil {
					m.cancel()
				}

				ctx, cancel := context.WithCancel(m.ctx)
				m.cancel = cancel
				m.streamID = uuid.New().String()
				m.agentState = Streaming
				m.autoScroll = true

				userInput := m.textarea.Value()
				m.addMessage(Message{Role: "user", FinalText: userInput})

				agentID := uuid.New().String()
				m.addMessage(Message{ID: agentID, Role: "agent", StreamText: "⠋ thinking..."})

				m.textarea.Reset()
				m.updateViewport()
				m.viewport.GotoBottom()

				return m, streamFromAgent(ctx, m.agent, userInput, m.streamID, agentID)
			}

		default:
			if m.textarea.Focused() {
				m.textarea, cmd = m.textarea.Update(msg)
				return m, cmd
			}
		}

	case AgentSessionReadyMsg:
		if msg.Err != nil {
			m.agentState = Error
			m.addMessage(Message{Role: "system", Type: "status", FinalText: "Agent init failed: " + msg.Err.Error()})
		} else {
			m.agent = msg.Agent
			m.agentState = Idle
			m.addMessage(Message{Role: "system", Type: "status", FinalText: "Agent ready"})
		}
		m.updateViewport()

	case StreamStartedMsg:
		m.streamCh = msg.Ch
		m.updateViewport()
		return m, readNextStreamMsg(m.streamCh)

	case AgentStreamMsg:
		if msg.StreamID != m.streamID {
			return m, nil
		}
		switch msg.Type {
		case "tool":
			name := msg.Meta["name"]
			if name == "" {
				name = "unknown"
			}
			m.addMessage(Message{Role: "system", Type: "tool", FinalText: toolMessageText(name)})
		case "text":
			i, ok := m.messageIndex[msg.MessageID]
			if ok {
				m.messages[i].StreamText = msg.Text
			}
		}
		m.updateViewport()
		if m.autoScroll {
			m.viewport.GotoBottom()
		}
		return m, readNextStreamMsg(m.streamCh)

	case AgentResponseMsg:
		if msg.StreamID != m.streamID {
			return m, nil
		}
		i, ok := m.messageIndex[msg.MessageID]
		if ok {
			m.messages[i].FinalText = msg.FinalText
			m.messages[i].StreamText = ""
		}
		m.agentState = Idle
		m.cancel = nil
		m.streamCh = nil
		m.updateViewport()
		if m.autoScroll {
			m.viewport.GotoBottom()
		}

	case AgentErrorMsg:
		if msg.StreamID != m.streamID {
			return m, nil
		}
		i, ok := m.messageIndex[msg.MessageID]
		if ok {
			m.messages[i].FinalText = "Error: " + msg.Err.Error()
			m.messages[i].StreamText = ""
		}
		m.agentState = Idle
		m.cancel = nil
		m.streamCh = nil
		m.updateViewport()

	case tea.MouseWheelMsg:
		if msg.Y < 0 {
			m.viewport.ScrollUp(3)
			m.autoScroll = false
		} else {
			m.viewport.ScrollDown(3)
			if m.viewport.AtBottom() {
				m.autoScroll = true
			}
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
		text := msg.FinalText
		if text == "" && msg.StreamText != "" {
			text = msg.StreamText
		}
		switch msg.Role {
		case "user":
			text = m.styles.UserLabel.Render("You: ") + text
		case "agent":
			text = m.styles.AgentLabel.Render("Agent: ") + text
		case "system":
			text = m.styles.Thinking.Render(text)
		}
		rendered, err := m.styles.GlamourRenderer(m.viewport.Width()).Render(text)
		if err != nil {
			b.WriteString(text + "\n")
		} else {
			b.WriteString(rendered)
		}
	}
	m.viewport.SetContent(b.String())
}
