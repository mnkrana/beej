package tui

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/exp/teatest/v2"
)

func TestQuit(t *testing.T) {
	m := NewModel()
	tm := teatest.NewTestModel(t, m, teatest.WithInitialTermSize(80, 24))

	tm.Send(tea.KeyPressMsg{Code: 'q'})
	tm.WaitFinished(t, teatest.WithFinalTimeout(3*time.Second))
}

func TestPageUpDown(t *testing.T) {
	m := NewModel()
	tm := teatest.NewTestModel(t, m, teatest.WithInitialTermSize(80, 24))

	// Send PageUp and PageDown keys
	tm.Send(tea.KeyPressMsg{Code: tea.KeyPgUp})
	tm.Send(tea.KeyPressMsg{Code: tea.KeyPgDown})

	tm.Send(tea.KeyPressMsg{Code: 'q'})
	tm.WaitFinished(t, teatest.WithFinalTimeout(3*time.Second))
}

func TestFocusToggle(t *testing.T) {
	m := NewModel()
	tm := teatest.NewTestModel(t, m, teatest.WithInitialTermSize(80, 24))

	// Toggle focus with esc
	tm.Send(tea.KeyPressMsg{Code: tea.KeyEsc})
	tm.Send(tea.KeyPressMsg{Code: tea.KeyEsc})

	tm.Send(tea.KeyPressMsg{Code: 'q'})
	tm.WaitFinished(t, teatest.WithFinalTimeout(3*time.Second))
}

func TestSendMessage(t *testing.T) {
	m := NewModel()
	tm := teatest.NewTestModel(t, m, teatest.WithInitialTermSize(80, 24))

	// Type a message and press enter
	for _, r := range []rune{'H', 'e', 'l', 'l', 'o'} {
		tm.Send(tea.KeyPressMsg{Code: r})
	}
	tm.Send(tea.KeyPressMsg{Code: tea.KeyEnter})

	tm.Send(tea.KeyPressMsg{Code: 'q'})
	tm.WaitFinished(t, teatest.WithFinalTimeout(3*time.Second))
}
