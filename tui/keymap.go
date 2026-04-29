package tui

import "charm.land/bubbles/v2/key"

type keyMap struct {
	send        key.Binding
	quit        key.Binding
	toggleFocus key.Binding
}

func newKeyMap() keyMap {
	return keyMap{
		send: key.NewBinding(
			key.WithKeys("shift+enter"),
			key.WithHelp("shift+enter", "send"),
		),

		quit: key.NewBinding(
			key.WithKeys("ctrl+c"),
			key.WithHelp("ctrl+c", "quit"),
		),

		toggleFocus: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "toggle focus"),
		),
	}
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.send, k.quit, k.toggleFocus}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{k.ShortHelp()}
}
