// Package tui provides the Bubble Tea terminal interface for beej,
// including message rendering, streaming display, and markdown formatting.
package tui

import (
	"context"
	"os"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/google/uuid"
	"github.com/mnkrana/beej/agent"
)

type ToolCall struct {
	Name   string
	Status string
}

type Message struct {
	ID            string
	Role          string
	Type          string
	FinalText     string
	StreamText    string
	ToolCalls     []ToolCall
	renderedCache string
	renderedWidth int
	renderedFrom  string
	renderedKey   string
}

type Model struct {
	styles            Styles
	pwd               string
	keys              keyMap
	messages          []Message
	messageIndex      map[string]int
	textarea          textarea.Model
	viewport          viewport.Model
	help              help.Model
	ctx               context.Context
	agent             agent.Agent
	agentState        AgentState
	cancel            func()
	streamID          string
	streamCh          chan tea.Msg
	autoScroll        bool
	spinner           spinner.Model
	spinningMessageID string
	width             int
	height            int
	sessionID         string
	logger            *ConversationLogger
	debug             bool
	debugScrollOffset int
	startTime         time.Time
}

func NewModel() Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("69"))

	return Model{
		styles:       newStyles(),
		pwd:          mustGetwd(),
		keys:         newKeyMap(),
		messages:     []Message{},
		messageIndex: map[string]int{},
		textarea:     createTextArea(),
		viewport:     createViewport(),
		help:         help.New(),
		ctx:          context.Background(),
		agentState:   Idle,
		autoScroll:   true,
		spinner:      s,
	}
}

func (m Model) Init() tea.Cmd {
	m.addMessage(Message{Role: "system", Type: "status", FinalText: "Initializing agent..."})
	return tea.Batch(
		textarea.Blink,
		tea.RequestBackgroundColor,
		initAgentSession(),
	)
}

func (m *Model) addMessage(msg Message) {
	if msg.ID == "" {
		msg.ID = uuid.New().String()
	}
	m.messages = append(m.messages, msg)
	m.messageIndex[msg.ID] = len(m.messages) - 1
}

func mustGetwd() string {
	pwd, _ := os.Getwd()
	return pwd
}

func createTextArea() textarea.Model {
	ta := textarea.New()
	ta.Placeholder = "Send a message..."
	ta.SetVirtualCursor(false)
	ta.Focus()
	ta.SetWidth(60)
	ta.ShowLineNumbers = false

	s := ta.Styles()
	s.Focused.CursorLine = lipgloss.NewStyle()
	ta.SetStyles(s)
	return ta
}

func createViewport() viewport.Model {
	vp := viewport.New()
	vp.MouseWheelEnabled = true
	vp.SoftWrap = false
	return vp
}
