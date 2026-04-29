// Package tui provides the entry point for the application.
package tui

import (
	"os"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type Model struct {
	styles   Styles
	pwd      string
	keys     keyMap
	messages []string
	textarea textarea.Model
	viewport viewport.Model
	help     help.Model
}

func NewModel() Model {
	model := Model{}
	model.styles = newStyles()
	pwd, _ := os.Getwd()
	model.pwd = pwd
	model.keys = newKeyMap()
	model.messages = []string{}
	model.textarea = model.createTextArea()
	model.viewport = model.createViewport()
	model.help = help.New()
	return model
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		textarea.Blink,
		tea.RequestBackgroundColor,
	)
}

func (m Model) createTextArea() textarea.Model {
	ta := textarea.New()
	ta.DynamicHeight = true
	ta.MinHeight = 6
	ta.MaxHeight = 15
	ta.MaxContentHeight = 1000
	ta.ScrollPercent()
	ta.Focus()
	ta.SetWidth(60)
	ta.SetVirtualCursor(false)
	ta.ShowLineNumbers = false

	s := ta.Styles()
	s.Focused.CursorLine = lipgloss.NewStyle()
	ta.SetStyles(s)
	return ta
}

func (m Model) createViewport() viewport.Model {
	vp := viewport.New()
	vp.Style = m.styles.ViewportBorder
	return vp
}
