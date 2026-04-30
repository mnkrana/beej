// Package main provides the entry point for the beej CLI application,
// supporting both a terminal-based TUI mode and a headless agent mode.
package main

import (
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/mnkrana/beej/agent"
	"github.com/mnkrana/beej/tui"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "tui" {
		p := tea.NewProgram(tui.NewModel())
		if _, err := p.Run(); err != nil {
			panic(err)
		}
		return
	}

	agent.Run()
}
