package tui

import tea "charm.land/bubbletea/v2"

type Model struct {
	quitting bool
}

func NewModel() Model {
	return Model{}
}

func (m Model) Init() tea.Cmd {
	return nil
}
