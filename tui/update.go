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
				m.textarea, _ = m.textarea.Update(msg)
				return m, nil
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
		m.addMessage(Message{Role: "system", Type: "error", FinalText: "Agent error: " + msg.Err.Error()})
		m.updateViewport()

	}

	var vpCmd tea.Cmd
	var taCmd tea.Cmd

	m.viewport, vpCmd = m.viewport.Update(msg)
	m.textarea, taCmd = m.textarea.Update(msg)
	cmds = append(cmds, vpCmd, taCmd)

	if _, ok := msg.(tea.MouseWheelMsg); ok {
		if m.viewport.AtBottom() {
			m.autoScroll = true
		} else {
			m.autoScroll = false
		}
	}

	return m, tea.Batch(cmds...)
}

func (m *Model) updateViewport() {
	width := m.viewport.Width()
	if width <= 0 {
		return
	}

	total := max(0, m.viewport.TotalLineCount())
	visible := max(1, m.viewport.VisibleLineCount())
	offset := max(0, m.viewport.YOffset())

	if total < visible {
		m.viewport.SetContent(strings.Repeat("\n", visible-1))
		return
	}

	distanceFromBottom := total - offset - visible
	if distanceFromBottom < 0 {
		distanceFromBottom = 0
	}

	var b strings.Builder
	for i := range m.messages {
		msg := &m.messages[i]

		source := "final"
		text := msg.FinalText
		if text == "" && msg.StreamText != "" {
			source = "stream"
			text = msg.StreamText
		}

		cacheKey := msg.Role + "|" + source + "|" + text
		if msg.renderedCache != "" && msg.renderedWidth == width && msg.renderedKey == cacheKey {
			b.WriteString(msg.renderedCache)
			continue
		}

		var label, rendered string
		switch msg.Role {
		case "user":
			label = m.styles.UserLabel.Render("You: ")
		case "agent":
			label = m.styles.AgentLabel.Render("Agent: ")
		}

		if source == "stream" {
			if label != "" {
				rendered = label + text + "\n"
			} else {
				rendered = m.styles.Thinking.Render(text) + "\n"
			}
		} else {
			if msg.Role == "system" {
				rendered = m.styles.Thinking.Render(text) + "\n"
			} else {
				body, err := m.styles.GlamourRenderer(width).Render(text)
				if err != nil {
					body = text + "\n"
				}
				rendered = label + body
			}
		}

		msg.renderedCache = rendered
		msg.renderedWidth = width
		msg.renderedFrom = source
		msg.renderedKey = cacheKey

		b.WriteString(rendered)
	}

	m.viewport.SetContent(b.String())

	if !m.autoScroll {
		newTotal := m.viewport.TotalLineCount()
		newVisible := m.viewport.VisibleLineCount()
		newYOffset := newTotal - newVisible - distanceFromBottom
		if newYOffset < 0 {
			newYOffset = 0
		}
		if newYOffset > newTotal-newVisible {
			newYOffset = newTotal - newVisible
		}
		m.viewport.SetYOffset(newYOffset)
	}
}
