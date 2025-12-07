package vimtea

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m *editorModel) renderStatusLine() string {
	status := m.getStatusText()
	cursorPos := fmt.Sprintf(" %d:%d ", m.cursor.Row+1, m.cursor.Col+1)

	padding := max(m.width-lipgloss.Width(status)-lipgloss.Width(cursorPos), 0)

	return m.statusStyle.Render(status + strings.Repeat(" ", padding) + cursorPos)
}

func (m *editorModel) getStatusText() string {
	if m.mode == ModeCommand {
		return ":" + m.commandBuffer
	}

	status := fmt.Sprintf(" %s", m.mode)
	if len(m.keySequence) > 0 {
		status += fmt.Sprintf(" | %s", strings.Join(m.keySequence, ""))
	}

	if m.statusMessage != "" {
		status += fmt.Sprintf(" | %s", m.statusMessage)
	}

	return status
}
