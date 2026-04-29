package tui

import (
	"os"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"charm.land/glamour/v2/styles"
	"charm.land/lipgloss/v2"
)

type chatSession struct {
	messages []string
	viewport viewport.Model
}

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
	ta.KeyMap.InsertNewline.SetEnabled(true)

	welcomeMsg := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86")).Render("Welcome to BeeJ Chat!"),
		lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("Type a message and press Enter to send."),
		lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("Press ctrl+c to quit, esc to toggle focus."),
	)

	vp := viewport.New(viewport.WithWidth(60), viewport.WithHeight(10))
	vp.SetContent(welcomeMsg)
	vp.KeyMap.Left.SetEnabled(false)
	vp.KeyMap.Right.SetEnabled(false)

	isDark := lipgloss.HasDarkBackground(os.Stdin, os.Stdout)
	renderer := newGlamourRenderer(isDark, 60)
	pwd, _ := os.Getwd()

	return Model{
		textarea:       ta,
		sessions:       []chatSession{{messages: []string{}, viewport: vp}},
		activeTab:      0,
		tabCounter:     1,
		senderStyle:    lipgloss.NewStyle().Foreground(lipgloss.Color("5")),
		systemStyle:    lipgloss.NewStyle().Foreground(lipgloss.Color("8")),
		helpStyle:      lipgloss.NewStyle().Foreground(lipgloss.Color("240")),
		errStyle:       lipgloss.NewStyle().Foreground(lipgloss.Color("1")),
		tabStyle:       lipgloss.NewStyle().Foreground(lipgloss.Color("240")),
		activeTabStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("86")).Bold(true),
		pwd:            pwd,
		err:            nil,
		keys:           newKeyMap(),
		help:           help.New(),
		glamour:        renderer,
	}
}

func newGlamourRenderer(isDark bool, width int) *glamour.TermRenderer {
	style := styles.DarkStyleConfig
	if !isDark {
		style = styles.LightStyleConfig
	}
	renderer, _ := glamour.NewTermRenderer(
		glamour.WithStyles(style),
		glamour.WithWordWrap(width),
	)
	return renderer
}

type keyMap struct {
	quit        key.Binding
	nextTab     key.Binding
	prevTab     key.Binding
	newTab      key.Binding
	closeTab    key.Binding
	toggleFocus key.Binding
	scrollUp    key.Binding
	scrollDown  key.Binding
	shiftEnter  key.Binding
}

func newKeyMap() keyMap {
	return keyMap{
		quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q/ctrl+c", "quit"),
		),
		nextTab: key.NewBinding(
			key.WithKeys("right", "l", "tab"),
			key.WithHelp("→/l/tab", "next tab"),
		),
		prevTab: key.NewBinding(
			key.WithKeys("left", "h", "shift+tab"),
			key.WithHelp("←/h/shift+tab", "prev tab"),
		),
		newTab: key.NewBinding(
			key.WithKeys("ctrl+t"),
			key.WithHelp("ctrl+t", "new tab"),
		),
		closeTab: key.NewBinding(
			key.WithKeys("ctrl+w"),
			key.WithHelp("ctrl+w", "close tab"),
		),
		toggleFocus: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "toggle focus"),
		),
		scrollUp: key.NewBinding(
			key.WithKeys("pgup"),
			key.WithHelp("pgup", "scroll up"),
		),
		scrollDown: key.NewBinding(
			key.WithKeys("pgdown"),
			key.WithHelp("pgdown", "scroll down"),
		),
		shiftEnter: key.NewBinding(
			key.WithKeys("shift+enter"),
			key.WithHelp("shift+enter", "new line"),
		),
	}
}

type Model struct {
	textarea       textarea.Model
	sessions       []chatSession
	activeTab      int
	tabCounter     int
	senderStyle    lipgloss.Style
	systemStyle    lipgloss.Style
	helpStyle      lipgloss.Style
	tabStyle       lipgloss.Style
	activeTabStyle lipgloss.Style
	errStyle       lipgloss.Style
	pwd            string
	err            error
	keys           keyMap
	help           help.Model
	glamour        *glamour.TermRenderer
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		textarea.Blink,
		tea.RequestBackgroundColor,
	)
}
