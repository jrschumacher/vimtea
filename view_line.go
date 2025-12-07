package vimtea

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m *editorModel) renderLine(line string, rowIdx int, inVisualSelection bool, selStart, selEnd Cursor) string {
	displayLine := renderLineWithTabs(line)

	if m.mode == ModeVisual && m.isVisualLine && inVisualSelection {
		return m.selectedStyle.Render(displayLine)
	}

	if m.mode != ModeVisual && m.yankHighlight.Active && m.isLineInYankHighlight(rowIdx) {
		return m.renderLineWithYankHighlight(line, rowIdx)
	}

	var highlightedLine string
	if m.highlighter != nil && m.highlighter.enabled {
		highlightedLine = m.highlighter.HighlightLine(displayLine)
	} else {
		highlightedLine = displayLine
	}

	if rowIdx == m.cursor.Row {
		lineRuneLen := runeLen(line)
		if lineRuneLen == 0 {
			if m.cursor.Col == 0 {
				return m.renderCursor(" ")
			}
			return ""
		}

		if m.cursor.Col >= lineRuneLen {
			return highlightedLine + m.renderCursor(" ")
		}

		if m.mode == ModeVisual && !m.isVisualLine && inVisualSelection {
			return m.renderLineWithCursorInVisualSelection(line, rowIdx, selStart, selEnd)
		}

		if m.highlighter != nil && m.highlighter.enabled && displayLine != highlightedLine {
			return m.renderSyntaxHighlightedCursorLine(highlightedLine, line)
		}

		return m.renderRegularCursorLine(line)
	}

	if m.mode == ModeVisual && !m.isVisualLine && inVisualSelection {
		return m.renderLineInVisualSelection(line, rowIdx, selStart, selEnd)
	}

	return highlightedLine
}

func (m *editorModel) renderCursor(char string) string {
	if !m.cursorBlink {
		return char
	}

	switch m.mode {
	case ModeInsert:
		return lipgloss.NewStyle().Underline(true).Render(char)
	case ModeCommand:
		return char
	default:
		return m.cursorStyle.Render(char)
	}
}

func (m *editorModel) renderLineNumber(lineNum int, rowIdx int) string {
	if rowIdx < 0 || rowIdx >= m.buffer.lineCount() {
		return m.lineNumberStyle.Render("    ")
	}

	if rowIdx == m.cursor.Row {
		return m.currentLineNumberStyle.Render(fmt.Sprintf("%4d", lineNum))
	}

	if m.relativeNumbers {
		distance := abs(rowIdx - m.cursor.Row)
		return m.lineNumberStyle.Render(fmt.Sprintf("%4d", distance))
	}

	return m.lineNumberStyle.Render(fmt.Sprintf("%4d", lineNum))
}

func (m *editorModel) renderRegularCursorLine(line string) string {
	var sb strings.Builder
	visualCol := 0
	runes := []rune(line)

	// Process characters up to the cursor position
	for i := 0; i < m.cursor.Col && i < len(runes); i++ {
		r := runes[i]
		if r == '\t' {
			spaces := tabWidth - (visualCol % tabWidth)
			sb.WriteString(strings.Repeat(" ", spaces))
			visualCol += spaces
		} else {
			sb.WriteRune(r)
			visualCol += runeWidth(r)
		}
	}

	// Handle cursor character
	if m.cursor.Col < len(runes) {
		cursorRune := runes[m.cursor.Col]
		if cursorRune == '\t' {
			// For tab, just highlight the first space
			sb.WriteString(m.renderCursor(" "))

			// Write the remaining spaces
			spaces := tabWidth - 1 - (visualCol % tabWidth)
			if spaces > 0 {
				sb.WriteString(strings.Repeat(" ", spaces))
			}
			visualCol += tabWidth - (visualCol % tabWidth)
		} else {
			sb.WriteString(m.renderCursor(string(cursorRune)))
			visualCol += runeWidth(cursorRune)
		}
	} else {
		// Cursor at end of line
		sb.WriteString(m.renderCursor(" "))
		visualCol++
	}

	// Process remaining characters after cursor
	for i := m.cursor.Col + 1; i < len(runes); i++ {
		r := runes[i]
		if r == '\t' {
			spaces := tabWidth - (visualCol % tabWidth)
			sb.WriteString(strings.Repeat(" ", spaces))
			visualCol += spaces
		} else {
			sb.WriteRune(r)
			visualCol += runeWidth(r)
		}
	}

	return sb.String()
}

func (m *editorModel) renderSyntaxHighlightedCursorLine(highlightedLine, plainLine string) string {
	// For syntax highlighting with tabs, we need to:
	// 1. Render the plain line with proper tab expansion
	// 2. Apply cursor highlighting at the correct position

	plainRunes := []rune(plainLine)

	// If the cursor is at the end, just append it
	if m.cursor.Col >= len(plainRunes) {
		return highlightedLine + m.renderCursor(" ")
	}

	// Calculate the visual position of the cursor
	visualCursorPos := bufferToVisualPosition(plainLine, m.cursor.Col)

	// Get the character at the cursor position
	var cursorChar string
	if m.cursor.Col < len(plainRunes) {
		if plainRunes[m.cursor.Col] == '\t' {
			cursorChar = " " // Show first space of tab
		} else {
			cursorChar = string(plainRunes[m.cursor.Col])
		}
	} else {
		cursorChar = " "
	}

	// If we're dealing with a tab at cursor position, we need special handling
	if m.cursor.Col < len(plainRunes) && plainRunes[m.cursor.Col] == '\t' {
		return m.renderRegularCursorLine(plainLine)
	}

	// For non-tab characters, we can try to locate the cursor position in the highlighted line
	// Find all ANSI escape sequences in the highlighted line
	ansiMatches := ansiRegex.FindAllStringIndex(highlightedLine, -1)

	// Match the visual position in the highlighted line
	// We need to iterate by runes, not bytes, to correctly handle multi-byte UTF-8
	// visibleIdx tracks the visual (screen cell) position, accounting for wide characters
	visibleIdx := 0
	cursorHighlightBytePos := -1
	cursorRuneWidth := 1

	highlightedBytes := []byte(highlightedLine)
	i := 0
	for i < len(highlightedBytes) {
		// Check if we're at an ANSI escape sequence
		isAnsi := false
		for _, match := range ansiMatches {
			if match[0] == i {
				i = match[1]
				isAnsi = true
				break
			}
		}

		if isAnsi {
			continue
		}

		if visibleIdx == visualCursorPos {
			cursorHighlightBytePos = i
			// Decode the rune at this position to know how many bytes to skip
			r, size := decodeRuneAt(highlightedLine, i)
			cursorRuneWidth = size
			_ = r // We already have cursorChar from the plain line
			break
		}

		// Decode the rune at this position to advance correctly
		r, size := decodeRuneAt(highlightedLine, i)
		visibleIdx += runeWidth(r) // Increment by visual width, not by 1
		i += size
	}

	// If we couldn't find the cursor position in the highlighted output,
	// fall back to regular cursor line rendering
	if cursorHighlightBytePos == -1 {
		return m.renderRegularCursorLine(plainLine)
	}

	// Extract ANSI codes that should be active before the cursor
	var ansiBeforeCursor string
	for _, match := range ansiMatches {
		if match[0] < cursorHighlightBytePos {
			ansiBeforeCursor += highlightedLine[match[0]:match[1]]
		}
	}

	// Build the final output with the cursor properly highlighted
	var sb strings.Builder
	sb.WriteString(highlightedLine[:cursorHighlightBytePos])
	sb.WriteString("\x1b[0m") // Reset all ANSI formatting

	sb.WriteString(m.renderCursor(cursorChar))

	// Restore ANSI formatting for text after the cursor
	sb.WriteString(ansiBeforeCursor)

	afterCursorStart := cursorHighlightBytePos + cursorRuneWidth
	if afterCursorStart < len(highlightedLine) {
		// Skip any ANSI sequences immediately after the cursor
		for _, match := range ansiMatches {
			if afterCursorStart >= match[0] && afterCursorStart < match[1] {
				afterCursorStart = match[1]
				break
			}
		}

		sb.WriteString(highlightedLine[afterCursorStart:])
	}

	return sb.String()
}
