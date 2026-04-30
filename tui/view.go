package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m Model) View() tea.View {
	hint := m.helpView()
	info := m.infoView()
	vp := m.styles.ViewportBorder.Render(m.viewport.View())

	content := lipgloss.JoinVertical(lipgloss.Left, info, vp, hint, m.textarea.View())
	if m.debug {
		content = lipgloss.JoinVertical(lipgloss.Left, content, m.debugView())
	}

	v := tea.NewView(content)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion

	c := m.textarea.Cursor()
	if c != nil {
		c.Y += lipgloss.Height(vp) + lipgloss.Height(hint) + lipgloss.Height(info)
		if m.debug {
			c.Y += lipgloss.Height(m.debugView())
		}
		v.Cursor = c
	}

	return v
}

func (m Model) helpView() string {
	return m.help.View(m.keys)
}

func (m Model) infoView() string {
	text := m.pwd
	if m.sessionID != "" {
		text += "  |  session: " + m.sessionID[:8]
	}
	return m.styles.Help.Render(text)
}

const debugHeight = 7

func (m Model) debugView() string {
	var lines []string
	lines = append(lines, "── Debug ───────────────────────────────────────")

	for i := range m.messages {
		msg := &m.messages[i]
		preview := ""
		switch {
		case msg.FinalText != "":
			preview = truncate(msg.FinalText, 50)
		case msg.StreamText != "":
			preview = truncate(msg.StreamText, 50) + " [streaming]"
		case msg.ID == m.spinningMessageID:
			preview = "Generating response..."
		default:
			continue
		}
		tc := ""
		if len(msg.ToolCalls) > 0 {
			var parts []string
			for _, t := range msg.ToolCalls {
				parts = append(parts, fmt.Sprintf("%s:%s", t.Name, t.Status))
			}
			tc = fmt.Sprintf(" tools=[%s]", strings.Join(parts, ", "))
		}
		lines = append(lines, fmt.Sprintf("  [%d] %s %s%s", i, msg.Role, preview, tc))
	}

	if len(lines) <= 1 {
		for i := 1; i < debugHeight; i++ {
			lines = append(lines, "")
		}
		return strings.Join(lines, "\n")
	}

	start := m.debugScrollOffset
	end := start + debugHeight - 1

	if end > len(lines) {
		end = len(lines)
		start = end - debugHeight
		if start < 0 {
			start = 0
		}
	}

	visible := lines[start:end]
	for len(visible) < debugHeight {
		visible = append(visible, "")
	}

	return strings.Join(visible, "\n")
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
