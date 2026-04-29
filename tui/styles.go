package tui

import (
	"os"

	"charm.land/glamour/v2"
	"charm.land/glamour/v2/styles"
	"charm.land/lipgloss/v2"
)

type Styles struct {
	UserLabel       lipgloss.Style
	AgentLabel      lipgloss.Style
	Help            lipgloss.Style
	Tab             lipgloss.Style
	ActiveTab       lipgloss.Style
	ViewportBorder  lipgloss.Style
	TextareaCursor  lipgloss.Style
	TextareaPlace   lipgloss.Style
	TextareaText    lipgloss.Style
	Thinking        lipgloss.Style
	GlamourRenderer func(width int) *glamour.TermRenderer
}

func newStyles() Styles {
	isDark := lipgloss.HasDarkBackground(os.Stdin, os.Stdout)

	return Styles{
		UserLabel:  lipgloss.NewStyle().Foreground(lipgloss.Color("5")),
		AgentLabel: lipgloss.NewStyle().Foreground(lipgloss.Color("8")),
		Help:       lipgloss.NewStyle().Foreground(lipgloss.Color("240")),
		Tab:        lipgloss.NewStyle().Foreground(lipgloss.Color("240")),
		ActiveTab:  lipgloss.NewStyle().Foreground(lipgloss.Color("86")).Bold(true),
		ViewportBorder: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62")).
			PaddingRight(2),
		TextareaCursor:  lipgloss.NewStyle(),
		TextareaPlace:   lipgloss.NewStyle().Foreground(lipgloss.Color("240")),
		TextareaText:    lipgloss.NewStyle().Foreground(lipgloss.Color("252")),
		Thinking:        lipgloss.NewStyle().Foreground(lipgloss.Color("220")),
		GlamourRenderer: newGlamourRenderer(isDark),
	}
}

func newGlamourRenderer(isDark bool) func(width int) *glamour.TermRenderer {
	base := styles.DarkStyleConfig
	if !isDark {
		base = styles.LightStyleConfig
	}
	return func(width int) *glamour.TermRenderer {
		r, _ := glamour.NewTermRenderer(
			glamour.WithStyles(base),
			glamour.WithWordWrap(width),
		)
		return r
	}
}
