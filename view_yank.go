package vimtea

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m *editorModel) isLineInYankHighlight(rowIdx int) bool {
	return m.yankHighlight.Active &&
		rowIdx >= m.yankHighlight.Start.Row && rowIdx <= m.yankHighlight.End.Row
}

func (m *editorModel) getYankHighlightBounds(rowIdx int) (int, int) {
	if !m.yankHighlight.Active || !m.isLineInYankHighlight(rowIdx) {
		return -1, -1
	}

	start := 0
	end := m.buffer.lineLength(rowIdx)

	if !m.yankHighlight.IsLinewise {
		if rowIdx == m.yankHighlight.Start.Row {
			start = m.yankHighlight.Start.Col
		}

		if rowIdx == m.yankHighlight.End.Row {
			end = m.yankHighlight.End.Col + 1
		}
	}

	return start, end
}

func (m *editorModel) renderLineWithYankHighlight(line string, rowIdx int) string {
	var sb strings.Builder
	highlightStyle := lipgloss.NewStyle().Background(lipgloss.Color("7"))
	runes := []rune(line)

	start, end := m.getYankHighlightBounds(rowIdx)
	if start < 0 || end < 0 {
		return renderLineWithTabs(line)
	}

	start = max(0, min(start, len(runes)))
	end = max(0, min(end, len(runes)))

	// Process the line with proper tab rendering
	curVisualPos := 0
	for i, r := range runes {
		// Handle character before highlight start
		if i < start {
			if r == '\t' {
				spaces := tabWidth - (curVisualPos % tabWidth)
				sb.WriteString(strings.Repeat(" ", spaces))
				curVisualPos += spaces
			} else {
				sb.WriteRune(r)
				curVisualPos += runeWidth(r)
			}
			continue
		}

		// Handle cursor character within highlight
		if i == m.cursor.Col && rowIdx == m.cursor.Row && i >= start && i < end {
			// Get appropriate character display
			var cursorChar string
			if r == '\t' {
				cursorChar = " " // Show first space of tab
			} else {
				cursorChar = string(r)
			}

			if m.cursorBlink {
				sb.WriteString(m.cursorStyle.Render(cursorChar))
			} else {
				sb.WriteString(highlightStyle.Render(cursorChar))
			}

			// Handle remaining spaces for tab
			if r == '\t' {
				spaces := tabWidth - 1 - (curVisualPos % tabWidth)
				if spaces > 0 {
					sb.WriteString(highlightStyle.Render(strings.Repeat(" ", spaces)))
				}
				curVisualPos += tabWidth - (curVisualPos % tabWidth)
			} else {
				curVisualPos += runeWidth(r)
			}
			continue
		}

		// Handle highlighted character (non-cursor)
		if i < end {
			if r == '\t' {
				spaces := tabWidth - (curVisualPos % tabWidth)
				sb.WriteString(highlightStyle.Render(strings.Repeat(" ", spaces)))
				curVisualPos += spaces
			} else {
				sb.WriteString(highlightStyle.Render(string(r)))
				curVisualPos += runeWidth(r)
			}
			continue
		}

		// Handle character after highlight end
		if r == '\t' {
			spaces := tabWidth - (curVisualPos % tabWidth)
			sb.WriteString(strings.Repeat(" ", spaces))
			curVisualPos += spaces
		} else {
			sb.WriteRune(r)
			curVisualPos += runeWidth(r)
		}
	}

	return sb.String()
}
