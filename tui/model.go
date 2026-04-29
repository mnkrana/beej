package tui

import (
	"context"
	"os"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/google/uuid"
	"github.com/mnkrana/beej/agent"
)

type Message struct {
	ID            string
	Role          string
	Type          string
	FinalText     string
	StreamText    string
	renderedCache string
	renderedWidth int
	renderedFrom  string
	renderedKey   string
}

type Model struct {
	styles       Styles
	pwd          string
	keys         keyMap
	messages     []Message
	messageIndex map[string]int
	textarea     textarea.Model
	viewport     viewport.Model
	help         help.Model
	ctx          context.Context
	agent        agent.Agent
	agentState   AgentState
	cancel       func()
	streamID     string
	streamCh     chan tea.Msg
	autoScroll   bool
}

func NewModel() Model {
	return Model{
		styles:       newStyles(),
		pwd:          mustGetwd(),
		keys:         newKeyMap(),
		messages:     []Message{},
		messageIndex: map[string]int{},
		textarea:     createTextArea(),
		viewport:     createViewport(newStyles()),
		help:         help.New(),
		ctx:          context.Background(),
		agentState:   Idle,
		autoScroll:   true,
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

func createViewport(s Styles) viewport.Model {
	vp := viewport.New()
	vp.Style = s.ViewportBorder
	vp.MouseWheelEnabled = true
	return vp
}
