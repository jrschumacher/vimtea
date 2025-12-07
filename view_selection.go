package vimtea

import (
	"strings"
)

func (m *editorModel) renderLineWithCursorInVisualSelection(line string, rowIdx int, selStart, selEnd Cursor) string {
	var sb strings.Builder

	// Get selection boundaries in buffer coordinates (rune indices)
	selBegin := 0
	if rowIdx == selStart.Row {
		selBegin = selStart.Col
	}

	selEndCol := runeLen(line)
	if rowIdx == selEnd.Row {
		selEndCol = selEnd.Col + 1
	}

	// First, expand tabs to get the display line
	displayLine := renderLineWithTabs(line)

	// Apply syntax highlighting if enabled
	var highlightedLine string
	if m.highlighter != nil && m.highlighter.enabled {
		highlightedLine = m.highlighter.HighlightLine(displayLine)
	} else {
		highlightedLine = displayLine
	}

	// If we're dealing with just plain text without highlighting, use the original rendering method
	if highlightedLine == displayLine {
		return m.renderLineWithCursorInVisualSelectionPlain(line, rowIdx, selStart, selEnd)
	}

	// When we have syntax highlighting, we need to modify our approach
	// Extract ANSI escape sequences in the highlighted text
	ansiMatches := ansiRegex.FindAllStringIndex(highlightedLine, -1)

	// Convert buffer positions to visual positions
	visSelBegin := bufferToVisualPosition(line, selBegin)
	visSelEnd := bufferToVisualPosition(line, selEndCol)
	visCursorPos := bufferToVisualPosition(line, m.cursor.Col)

	// Now render with proper selection and cursor highlighting
	// We need to iterate by runes, not bytes, to correctly handle multi-byte UTF-8
	// visPos tracks the visual (screen cell) position, accounting for wide characters
	visPos := 0
	inSelection := false
	ansiStyling := "\x1b[0m" // Start with reset

	// Process highlighting while preserving ANSI codes
	highlightedBytes := []byte(highlightedLine)
	i := 0
	for i < len(highlightedBytes) {
		// Check if we're at an ANSI sequence
		isAnsi := false
		for _, match := range ansiMatches {
			if match[0] == i {
				ansiStyling = highlightedLine[match[0]:match[1]]
				i = match[1]
				isAnsi = true
				break
			}
		}

		if isAnsi {
			continue
		}

		// Visual position transitions
		if visPos == visSelBegin {
			inSelection = true
		}

		if visPos == visSelEnd {
			inSelection = false
		}

		// Decode the rune at this position
		r, size := decodeRuneAt(highlightedLine, i)
		char := string(r)
		charWidth := runeWidth(r)

		// Handle cursor character with priority
		if visPos == visCursorPos {
			if m.cursorBlink {
				sb.WriteString("\x1b[0m") // Reset all formatting
				sb.WriteString(m.cursorStyle.Render(char))
				sb.WriteString("\x1b[0m") // Reset again
			} else {
				sb.WriteString("\x1b[0m") // Reset all formatting
				sb.WriteString(m.selectedStyle.Render(char))
				sb.WriteString("\x1b[0m") // Reset again
			}
		} else if inSelection {
			// In selection but not at cursor
			sb.WriteString("\x1b[0m") // Reset all formatting
			sb.WriteString(m.selectedStyle.Render(char))
			sb.WriteString("\x1b[0m") // Reset again
		} else {
			// Not in selection, use syntax highlighting
			sb.WriteString(ansiStyling) // Apply current styling
			sb.WriteString(char)
		}

		visPos += charWidth // Increment by visual width, not by 1
		i += size           // Advance by the rune's byte width

		// Restore ANSI styling for next character
		if !inSelection && visPos != visCursorPos {
			sb.WriteString(ansiStyling)
		}
	}

	return sb.String()
}

// renderLineWithCursorInVisualSelectionPlain handles rendering a line with a cursor in visual selection
// when no syntax highlighting is applied.
// All column indices (selStart.Col, selEnd.Col, m.cursor.Col) are rune indices.
func (m *editorModel) renderLineWithCursorInVisualSelectionPlain(line string, rowIdx int, selStart, selEnd Cursor) string {
	var sb strings.Builder
	runes := []rune(line)

	// Get selection boundaries in buffer coordinates (rune indices)
	selBegin := 0
	if rowIdx == selStart.Row {
		selBegin = selStart.Col
	}

	selEndCol := len(runes)
	if rowIdx == selEnd.Row {
		selEndCol = selEnd.Col + 1
	}

	// Process the line with proper tab rendering
	curVisualPos := 0
	for i, r := range runes {
		// Handle character before selection start
		if i < selBegin {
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

		// Handle cursor character
		if i == m.cursor.Col {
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
				sb.WriteString(m.selectedStyle.Render(cursorChar))
			}

			// Handle remaining spaces for tab
			if r == '\t' {
				spaces := tabWidth - 1 - (curVisualPos % tabWidth)
				if spaces > 0 {
					sb.WriteString(m.selectedStyle.Render(strings.Repeat(" ", spaces)))
				}
				curVisualPos += tabWidth - (curVisualPos % tabWidth)
			} else {
				curVisualPos += runeWidth(r)
			}
			continue
		}

		// Handle selection (non-cursor)
		if i < selEndCol {
			if r == '\t' {
				spaces := tabWidth - (curVisualPos % tabWidth)
				sb.WriteString(m.selectedStyle.Render(strings.Repeat(" ", spaces)))
				curVisualPos += spaces
			} else {
				sb.WriteString(m.selectedStyle.Render(string(r)))
				curVisualPos += runeWidth(r)
			}
			continue
		}

		// Handle character after selection end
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

func (m *editorModel) renderLineInVisualSelection(line string, rowIdx int, selStart, selEnd Cursor) string {
	var sb strings.Builder

	// Get selection boundaries in buffer coordinates (rune indices)
	selBegin := 0
	if rowIdx == selStart.Row {
		selBegin = selStart.Col
	}

	selEndCol := runeLen(line)
	if rowIdx == selEnd.Row {
		selEndCol = selEnd.Col + 1
	}

	// First, expand tabs to get the display line
	displayLine := renderLineWithTabs(line)

	// Apply syntax highlighting if enabled
	var highlightedLine string
	if m.highlighter != nil && m.highlighter.enabled {
		highlightedLine = m.highlighter.HighlightLine(displayLine)
	} else {
		highlightedLine = displayLine
	}

	// If we're dealing with just plain text without highlighting, use the simplified method
	if highlightedLine == displayLine {
		return m.renderLineInVisualSelectionPlain(line, rowIdx, selStart, selEnd)
	}

	// When we have syntax highlighting, we need to modify our approach
	// Extract ANSI escape sequences in the highlighted text
	ansiMatches := ansiRegex.FindAllStringIndex(highlightedLine, -1)

	// Convert buffer positions to visual positions
	visSelBegin := bufferToVisualPosition(line, selBegin)
	visSelEnd := bufferToVisualPosition(line, selEndCol)

	// Now render with proper selection highlighting
	// We need to iterate by runes, not bytes, to correctly handle multi-byte UTF-8
	// visPos tracks the visual (screen cell) position, accounting for wide characters
	visPos := 0
	inSelection := false
	ansiStyling := "\x1b[0m" // Start with reset

	// Process highlighting while preserving ANSI codes
	highlightedBytes := []byte(highlightedLine)
	i := 0
	for i < len(highlightedBytes) {
		// Check if we're at an ANSI sequence
		isAnsi := false
		for _, match := range ansiMatches {
			if match[0] == i {
				ansiStyling = highlightedLine[match[0]:match[1]]
				i = match[1]
				isAnsi = true
				break
			}
		}

		if isAnsi {
			continue
		}

		// Visual position transitions
		if visPos == visSelBegin {
			inSelection = true
		}

		if visPos == visSelEnd {
			inSelection = false
		}

		// Decode the rune at this position
		r, size := decodeRuneAt(highlightedLine, i)
		char := string(r)

		if inSelection {
			// In selection
			sb.WriteString("\x1b[0m") // Reset all formatting
			sb.WriteString(m.selectedStyle.Render(char))
			sb.WriteString("\x1b[0m") // Reset again
		} else {
			// Not in selection, use syntax highlighting
			sb.WriteString(ansiStyling) // Apply current styling
			sb.WriteString(char)
		}

		visPos += runeWidth(r) // Increment by visual width, not by 1
		i += size              // Advance by the rune's byte width

		// Restore ANSI styling for next character
		if !inSelection {
			sb.WriteString(ansiStyling)
		}
	}

	return sb.String()
}

// renderLineInVisualSelectionPlain handles rendering a line in visual selection
// when no syntax highlighting is applied.
// All column indices (selStart.Col, selEnd.Col) are rune indices.
func (m *editorModel) renderLineInVisualSelectionPlain(line string, rowIdx int, selStart, selEnd Cursor) string {
	var sb strings.Builder
	runes := []rune(line)

	// Get selection boundaries in buffer coordinates (rune indices)
	selBegin := 0
	if rowIdx == selStart.Row {
		selBegin = selStart.Col
	}

	selEndCol := len(runes)
	if rowIdx == selEnd.Row {
		selEndCol = selEnd.Col + 1
	}

	// Process the line with proper tab rendering
	curVisualPos := 0
	for i, r := range runes {
		// Handle character before selection start
		if i < selBegin {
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

		// Handle selection
		if i < selEndCol {
			if r == '\t' {
				spaces := tabWidth - (curVisualPos % tabWidth)
				sb.WriteString(m.selectedStyle.Render(strings.Repeat(" ", spaces)))
				curVisualPos += spaces
			} else {
				sb.WriteString(m.selectedStyle.Render(string(r)))
				curVisualPos += runeWidth(r)
			}
			continue
		}

		// Handle character after selection end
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
