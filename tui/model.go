package tui

import (
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func NewModel() Model {
	ta := textarea.New()
	ta.Placeholder = "Send a message..."
	ta.SetVirtualCursor(false)
	ta.Focus()

	ta.Prompt = "┃ "
	ta.CharLimit = 280

	ta.SetWidth(60)
	ta.SetHeight(3)

	s := ta.Styles()
	s.Focused.CursorLine = lipgloss.NewStyle()
	s.Focused.Placeholder = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	s.Focused.Text = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	ta.SetStyles(s)

	ta.ShowLineNumbers = false
	ta.KeyMap.InsertNewline.SetEnabled(false)

	vp := viewport.New(viewport.WithWidth(60), viewport.WithHeight(10))
	welcomeMsg := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86")).Render("Welcome to BeeJ Chat!"),
		lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("Type a message and press Enter to send."),
		lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("Press ctrl+c to quit, esc to toggle focus."),
	)
	vp.SetContent(welcomeMsg)
	vp.KeyMap.Left.SetEnabled(false)
	vp.KeyMap.Right.SetEnabled(false)

	return Model{
		textarea:     ta,
		viewport:     vp,
		messages:     []string{},
		senderStyle:  lipgloss.NewStyle().Foreground(lipgloss.Color("5")),
		systemStyle:  lipgloss.NewStyle().Foreground(lipgloss.Color("8")),
		helpStyle:    lipgloss.NewStyle().Foreground(lipgloss.Color("240")),
		errStyle:     lipgloss.NewStyle().Foreground(lipgloss.Color("1")),
		err:          nil,
	}
}

type Model struct {
	textarea     textarea.Model
	viewport     viewport.Model
	messages     []string
	senderStyle  lipgloss.Style
	systemStyle   lipgloss.Style
	helpStyle    lipgloss.Style
	errStyle     lipgloss.Style
	err          error
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		textarea.Blink,
		tea.RequestBackgroundColor,
	)
}
