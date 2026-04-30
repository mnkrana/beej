package tui

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textarea"
	"charm.land/lipgloss/v2"
	"github.com/google/uuid"
)

var numberedListItem = regexp.MustCompile(`^\d+\.\s+\S`)

type SpinnerStopMsg struct{}

func delaySpinnerStop(d time.Duration) tea.Cmd {
	return func() tea.Msg {
		time.Sleep(d)
		return SpinnerStopMsg{}
	}
}

func upsertToolCall(msg *Message, name string) {
	for i := range msg.ToolCalls {
		if msg.ToolCalls[i].Name == name {
			msg.ToolCalls[i].Status = "running"
			return
		}
	}
	msg.ToolCalls = append(msg.ToolCalls, ToolCall{Name: name, Status: "running"})
}

func renderToolCalls(tcs []ToolCall) string {
	var b strings.Builder
	for _, tc := range tcs {
		icon := "▸"
		if tc.Status == "done" {
			icon = "✓"
		}
		b.WriteString("  " + icon + " " + tc.Name + "\n")
	}
	return b.String()
}

func formatMarkdown(s string) string {
	lines := strings.Split(s, "\n")
	var out []string
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if numberedListItem.MatchString(l) {
			if len(out) > 0 && out[len(out)-1] != "" {
				out = append(out, "")
			}
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.BackgroundColorMsg:
		m.textarea.SetStyles(textarea.DefaultStyles(msg.IsDark()))

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.recalcLayout()

		for i := range m.messages {
			m.messages[i].renderedCache = ""
			m.messages[i].renderedKey = ""
			m.messages[i].renderedWidth = 0
		}

		m.updateViewport()
		m.viewport.GotoBottom()

	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, m.keys.quit):
			if m.cancel != nil {
				m.cancel()
			}
			if m.logger != nil {
				m.logger.Close(len(m.messages), time.Since(m.startTime))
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
				m.logger.Log("user", userInput, nil)
				m.addMessage(Message{Role: "user", FinalText: userInput})

				agentID := uuid.New().String()
				m.addMessage(Message{ID: agentID, Role: "agent"})

				m.spinningMessageID = agentID

				m.textarea.Reset()
				m.updateViewport()
				m.viewport.GotoBottom()

				return m, tea.Batch(streamFromAgent(ctx, m.agent, userInput, m.streamID, agentID), m.spinner.Tick)
			}

		case key.Matches(msg, m.keys.toggleDebug):
			m.debug = !m.debug
			m.debugScrollOffset = 0
			m.recalcLayout()
			m.updateViewport()
			return m, nil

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
			m.sessionID = msg.SessionID
			m.startTime = time.Now()
			m.logger, _ = NewConversationLogger(m.sessionID)
			m.logger.Log("stream_start", "", map[string]any{"status": "session_started"})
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
			m.logger.Log("tool", "", map[string]any{"name": name})
			i, ok := m.messageIndex[m.spinningMessageID]
			if ok {
				upsertToolCall(&m.messages[i], name)
			}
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
		return m, tea.Batch(readNextStreamMsg(m.streamCh), m.spinner.Tick)

	case AgentResponseMsg:
		if msg.StreamID != m.streamID {
			return m, nil
		}
		i, ok := m.messageIndex[msg.MessageID]
		if ok {
			for j := range m.messages[i].ToolCalls {
				m.messages[i].ToolCalls[j].Status = "done"
			}
			m.messages[i].FinalText = formatMarkdown(msg.FinalText)
			m.messages[i].StreamText = ""
			var toolNames []string
			for _, tc := range m.messages[i].ToolCalls {
				toolNames = append(toolNames, tc.Name)
			}
			meta := map[string]any{}
			if len(toolNames) > 0 {
				meta["tool_calls"] = toolNames
			}
			m.logger.Log("response", msg.FinalText, meta)
		}
		m.agentState = Idle
		m.cancel = nil
		m.streamCh = nil
		m.updateViewport()
		if m.autoScroll {
			m.viewport.GotoBottom()
		}
		return m, delaySpinnerStop(120 * time.Millisecond)

	case AgentErrorMsg:
		if msg.StreamID != m.streamID {
			return m, nil
		}
		i, ok := m.messageIndex[msg.MessageID]
		if ok {
			m.messages[i].FinalText = "Error: " + msg.Err.Error()
			m.messages[i].StreamText = ""
		}
		m.logger.Log("error", msg.Err.Error(), nil)
		m.agentState = Idle
		m.cancel = nil
		m.streamCh = nil
		m.addMessage(Message{Role: "system", Type: "error", FinalText: "Agent error: " + msg.Err.Error()})
		m.updateViewport()
		return m, delaySpinnerStop(120 * time.Millisecond)

	case SpinnerStopMsg:
		m.spinningMessageID = ""
		m.updateViewport()

	case spinner.TickMsg:
		if m.spinningMessageID != "" {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			cmds = append(cmds, cmd, m.spinner.Tick)
		}
	}

	var vpCmd tea.Cmd
	var taCmd tea.Cmd

	m.viewport, vpCmd = m.viewport.Update(msg)
	m.textarea, taCmd = m.textarea.Update(msg)
	cmds = append(cmds, vpCmd, taCmd)

	if wheel, ok := msg.(tea.MouseWheelMsg); ok {
		if m.debug {
			if wheel.Button == tea.MouseWheelUp {
				m.debugScrollOffset--
				if m.debugScrollOffset < 0 {
					m.debugScrollOffset = 0
				}
			} else if wheel.Button == tea.MouseWheelDown {
				m.debugScrollOffset++
			}
		} else if m.viewport.AtBottom() {
			m.autoScroll = true
		} else {
			m.autoScroll = false
		}
	}

	return m, tea.Batch(cmds...)
}

func (m *Model) updateViewport() {
	if m.width <= 0 {
		return
	}
	glamourWidth := m.width
	if glamourWidth < 20 {
		glamourWidth = 20
	}

	total := max(0, m.viewport.TotalLineCount())
	visible := max(1, m.viewport.VisibleLineCount())
	offset := max(0, m.viewport.YOffset())

	distanceFromBottom := total - offset - visible
	if distanceFromBottom < 0 {
		distanceFromBottom = 0
	}

	var b strings.Builder
	for i := range m.messages {
		msg := &m.messages[i]

		var text string
		var source string
		if msg.FinalText != "" {
			text = msg.FinalText
			source = "final"
		} else {
			text = msg.StreamText
			source = "stream"
		}

		var label string
		switch msg.Role {
		case "user":
			label = "You"
		case "agent":
			label = "Agent"
		}

		if source == "stream" {
			rendered := label + ":\n"
			if msg.ID == m.spinningMessageID {
				rendered += m.spinner.View() + " Generating response...\n"
			}
			if len(msg.ToolCalls) > 0 {
				rendered += "\n" + renderToolCalls(msg.ToolCalls)
			}
			b.WriteString(rendered + "\n")
			continue
		}

		var tcState strings.Builder
		for _, tc := range msg.ToolCalls {
			tcState.WriteString(tc.Name + ":" + tc.Status + "|")
		}
		cacheKey := label + "|" + source + "|" + text + "|" + tcState.String() + "|" + strconv.Itoa(glamourWidth)

		if msg.renderedCache != "" && msg.renderedWidth == glamourWidth && msg.renderedKey == cacheKey {
			b.WriteString(msg.renderedCache)
			continue
		}

		var rendered string
		if msg.Role == "system" {
			rendered = m.styles.Thinking.Render(text) + "\n\n"
		} else {
			text = formatMarkdown(text)

			body, err := m.styles.GlamourRenderer(glamourWidth).Render(text)
			if err != nil {
				body = text + "\n"
			}
			rendered = label + ":\n\n" + body + "\n"
		}

		if len(msg.ToolCalls) > 0 {
			rendered += "\n" + renderToolCalls(msg.ToolCalls)
		}

		rendered += "\n"

		msg.renderedCache = rendered
		msg.renderedWidth = glamourWidth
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

func (m *Model) recalcLayout() {
	helpH := lipgloss.Height(m.helpView())
	infoH := lipgloss.Height(m.infoView())
	taHeight := 7
	vpHeight := m.height - taHeight - helpH - infoH - 1
	if m.debug {
		vpHeight -= debugHeight
	}

	m.textarea.SetWidth(m.width)
	m.textarea.SetHeight(taHeight)
	m.viewport.SetWidth(m.width)
	m.viewport.SetHeight(vpHeight)
}
