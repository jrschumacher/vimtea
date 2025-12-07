package vimtea

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// renderContentWrapped renders the editor content with word wrapping enabled.
// It iterates over visible screen rows, mapping each back to its buffer line.
func (m *editorModel) renderContentWrapped() string {
	var sb strings.Builder

	var selStart, selEnd Cursor
	if m.mode == ModeVisual {
		selStart, selEnd = m.GetSelectionBoundary()
	}

	// Calculate total screen lines for bounds checking
	totalLines := totalScreenLines(m.wrapMap)

	// Iterate through visible screen rows
	for screenRow := 0; screenRow < m.height; screenRow++ {
		actualScreenRow := screenRow + m.viewport.YOffset

		// Check if we're past the end of content
		if actualScreenRow >= totalLines {
			sb.WriteString(m.renderLineNumber(-1, -1)) // Empty line number
			sb.WriteString("\n")
			continue
		}

		bufLine, wrapIdx := screenRowToBufferLine(actualScreenRow, m.wrapMap)

		// Render line number (only show on first wrap segment)
		sb.WriteString(m.renderWrappedLineNumber(bufLine, wrapIdx))

		// Get the content for this screen row
		line := m.buffer.Line(bufLine)
		wrapInfo := m.wrapMap[bufLine]
		segment := getWrapSegmentContent(line, wrapIdx, wrapInfo)

		// Calculate buffer column range for this segment
		startCol := 0
		if wrapIdx > 0 && wrapIdx-1 < len(wrapInfo.BreakPoints) {
			startCol = wrapInfo.BreakPoints[wrapIdx-1]
		}

		inVisualSelection := m.mode == ModeVisual && bufLine >= selStart.Row && bufLine <= selEnd.Row
		sb.WriteString(m.renderWrappedSegment(segment, bufLine, startCol, wrapIdx, inVisualSelection, selStart, selEnd))
		sb.WriteString("\n")
	}

	return sb.String()
}

// renderWrappedLineNumber renders the line number for a wrapped line.
// Only the first wrap segment shows the actual line number;
// subsequent segments show a continuation marker.
func (m *editorModel) renderWrappedLineNumber(bufLine int, wrapIdx int) string {
	if bufLine < 0 || bufLine >= m.buffer.lineCount() {
		return m.lineNumberStyle.Render("    ")
	}

	if wrapIdx == 0 {
		// First segment - show line number
		lineNum := bufLine + 1
		if bufLine == m.cursor.Row {
			return m.currentLineNumberStyle.Render(fmt.Sprintf("%4d", lineNum))
		}

		if m.relativeNumbers {
			distance := abs(bufLine - m.cursor.Row)
			return m.lineNumberStyle.Render(fmt.Sprintf("%4d", distance))
		}

		return m.lineNumberStyle.Render(fmt.Sprintf("%4d", lineNum))
	}

	// Continuation segment - show wrap marker
	if bufLine == m.cursor.Row {
		return m.currentLineNumberStyle.Render("   ↪")
	}
	return m.lineNumberStyle.Render("   ↪")
}

// renderWrappedSegment renders a single wrap segment of a line.
func (m *editorModel) renderWrappedSegment(segment string, bufLine int, startCol int, wrapIdx int, inVisualSelection bool, selStart, selEnd Cursor) string {
	displaySegment := renderLineWithTabs(segment)

	// Handle visual line selection (entire line highlighted)
	if m.mode == ModeVisual && m.isVisualLine && inVisualSelection {
		return m.selectedStyle.Render(displaySegment)
	}

	// Handle yank highlight
	if m.mode != ModeVisual && m.yankHighlight.Active && m.isLineInYankHighlight(bufLine) {
		return m.renderWrappedSegmentWithYankHighlight(segment, bufLine, startCol)
	}

	// Apply syntax highlighting
	var highlightedSegment string
	if m.highlighter != nil && m.highlighter.enabled {
		highlightedSegment = m.highlighter.HighlightLine(displaySegment)
	} else {
		highlightedSegment = displaySegment
	}

	// Check if cursor is on this line and in this segment
	cursorInSegment := bufLine == m.cursor.Row && m.isCursorInSegment(wrapIdx)

	if cursorInSegment {
		cursorColInSegment := m.cursor.Col - startCol
		segmentRuneLen := runeLen(segment)
		if segmentRuneLen == 0 && cursorColInSegment == 0 {
			return m.renderCursor(" ")
		}

		if cursorColInSegment >= segmentRuneLen {
			return highlightedSegment + m.renderCursor(" ")
		}

		if m.mode == ModeVisual && !m.isVisualLine && inVisualSelection {
			return m.renderWrappedSegmentWithCursorInVisualSelection(segment, bufLine, startCol, selStart, selEnd)
		}

		if m.highlighter != nil && m.highlighter.enabled && displaySegment != highlightedSegment {
			return m.renderSyntaxHighlightedCursorSegment(highlightedSegment, segment, cursorColInSegment)
		}

		return m.renderCursorInSegment(segment, cursorColInSegment)
	}

	// Handle visual selection without cursor
	if m.mode == ModeVisual && !m.isVisualLine && inVisualSelection {
		return m.renderWrappedSegmentInVisualSelection(segment, bufLine, startCol, selStart, selEnd)
	}

	return highlightedSegment
}

// isCursorInSegment checks if the cursor is in the current wrap segment.
func (m *editorModel) isCursorInSegment(wrapIdx int) bool {
	if m.cursor.Row >= len(m.wrapMap) {
		return wrapIdx == 0
	}

	info := m.wrapMap[m.cursor.Row]
	cursorWrapIdx := 0

	for i, bp := range info.BreakPoints {
		if m.cursor.Col < bp {
			break
		}
		cursorWrapIdx = i + 1
	}

	return cursorWrapIdx == wrapIdx
}

// renderCursorInSegment renders a segment with the cursor at a specific column.
// cursorCol is a character (rune) index, not a byte index.
func (m *editorModel) renderCursorInSegment(segment string, cursorCol int) string {
	var sb strings.Builder
	visualCol := 0
	runes := []rune(segment)

	// Process characters up to the cursor position
	for i := 0; i < cursorCol && i < len(runes); i++ {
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
	if cursorCol < len(runes) {
		cursorRune := runes[cursorCol]
		if cursorRune == '\t' {
			sb.WriteString(m.renderCursor(" "))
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
		sb.WriteString(m.renderCursor(" "))
		visualCol++
	}

	// Process remaining characters after cursor
	for i := cursorCol + 1; i < len(runes); i++ {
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

// renderSyntaxHighlightedCursorSegment renders a syntax-highlighted segment with cursor.
// cursorCol is a character (rune) index, not a byte index.
func (m *editorModel) renderSyntaxHighlightedCursorSegment(highlightedSegment, plainSegment string, cursorCol int) string {
	// Use similar logic to renderSyntaxHighlightedCursorLine but for a segment
	plainRunes := []rune(plainSegment)
	if cursorCol >= len(plainRunes) {
		return highlightedSegment + m.renderCursor(" ")
	}

	visualCursorPos := bufferToVisualPosition(plainSegment, cursorCol)

	var cursorChar string
	if cursorCol < len(plainRunes) {
		if plainRunes[cursorCol] == '\t' {
			cursorChar = " "
		} else {
			cursorChar = string(plainRunes[cursorCol])
		}
	} else {
		cursorChar = " "
	}

	if cursorCol < len(plainRunes) && plainRunes[cursorCol] == '\t' {
		return m.renderCursorInSegment(plainSegment, cursorCol)
	}

	ansiMatches := ansiRegex.FindAllStringIndex(highlightedSegment, -1)

	// Match the visual position in the highlighted segment
	// We need to iterate by runes, not bytes, to correctly handle multi-byte UTF-8
	// visibleIdx tracks the visual (screen cell) position, accounting for wide characters
	visibleIdx := 0
	cursorHighlightBytePos := -1
	cursorRuneWidth := 1

	highlightedBytes := []byte(highlightedSegment)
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
			_, size := decodeRuneAt(highlightedSegment, i)
			cursorRuneWidth = size
			break
		}

		// Decode the rune at this position to advance correctly
		r, size := decodeRuneAt(highlightedSegment, i)
		visibleIdx += runeWidth(r) // Increment by visual width, not by 1
		i += size
	}

	if cursorHighlightBytePos == -1 {
		return m.renderCursorInSegment(plainSegment, cursorCol)
	}

	var ansiBeforeCursor string
	for _, match := range ansiMatches {
		if match[0] < cursorHighlightBytePos {
			ansiBeforeCursor += highlightedSegment[match[0]:match[1]]
		}
	}

	var sb strings.Builder
	sb.WriteString(highlightedSegment[:cursorHighlightBytePos])
	sb.WriteString("\x1b[0m")
	sb.WriteString(m.renderCursor(cursorChar))
	sb.WriteString(ansiBeforeCursor)

	afterCursorStart := cursorHighlightBytePos + cursorRuneWidth
	if afterCursorStart < len(highlightedSegment) {
		for _, match := range ansiMatches {
			if afterCursorStart >= match[0] && afterCursorStart < match[1] {
				afterCursorStart = match[1]
				break
			}
		}
		sb.WriteString(highlightedSegment[afterCursorStart:])
	}

	return sb.String()
}

// renderWrappedSegmentWithYankHighlight renders a segment with yank highlighting.
func (m *editorModel) renderWrappedSegmentWithYankHighlight(segment string, bufLine int, startCol int) string {
	// For now, just render with basic yank highlight
	// This could be made more sophisticated to handle partial highlighting
	highlightStyle := lipgloss.NewStyle().Background(lipgloss.Color("7"))
	return highlightStyle.Render(renderLineWithTabs(segment))
}

// renderWrappedSegmentInVisualSelection renders a segment that's part of visual selection.
// startCol and selection columns are character (rune) indices, not byte indices.
func (m *editorModel) renderWrappedSegmentInVisualSelection(segment string, bufLine int, startCol int, selStart, selEnd Cursor) string {
	var sb strings.Builder
	runes := []rune(segment)

	// Get selection boundaries relative to the segment
	segSelStart := 0
	if bufLine == selStart.Row {
		segSelStart = max(0, selStart.Col-startCol)
	}

	segSelEnd := len(runes)
	if bufLine == selEnd.Row {
		segSelEnd = min(len(runes), selEnd.Col-startCol+1)
	}

	// If selection doesn't intersect this segment
	if segSelStart >= len(runes) || segSelEnd <= 0 {
		return renderLineWithTabs(segment)
	}

	curVisualPos := 0
	for i, r := range runes {
		if i < segSelStart {
			if r == '\t' {
				spaces := tabWidth - (curVisualPos % tabWidth)
				sb.WriteString(strings.Repeat(" ", spaces))
				curVisualPos += spaces
			} else {
				sb.WriteRune(r)
				curVisualPos += runeWidth(r)
			}
		} else if i < segSelEnd {
			if r == '\t' {
				spaces := tabWidth - (curVisualPos % tabWidth)
				sb.WriteString(m.selectedStyle.Render(strings.Repeat(" ", spaces)))
				curVisualPos += spaces
			} else {
				sb.WriteString(m.selectedStyle.Render(string(r)))
				curVisualPos += runeWidth(r)
			}
		} else {
			if r == '\t' {
				spaces := tabWidth - (curVisualPos % tabWidth)
				sb.WriteString(strings.Repeat(" ", spaces))
				curVisualPos += spaces
			} else {
				sb.WriteRune(r)
				curVisualPos += runeWidth(r)
			}
		}
	}

	return sb.String()
}

// renderWrappedSegmentWithCursorInVisualSelection renders a segment with cursor in visual selection.
// startCol and cursor/selection columns are character (rune) indices, not byte indices.
func (m *editorModel) renderWrappedSegmentWithCursorInVisualSelection(segment string, bufLine int, startCol int, selStart, selEnd Cursor) string {
	var sb strings.Builder
	runes := []rune(segment)

	// Get selection boundaries relative to the segment
	segSelStart := 0
	if bufLine == selStart.Row {
		segSelStart = max(0, selStart.Col-startCol)
	}

	segSelEnd := len(runes)
	if bufLine == selEnd.Row {
		segSelEnd = min(len(runes), selEnd.Col-startCol+1)
	}

	cursorColInSegment := m.cursor.Col - startCol

	curVisualPos := 0
	for i, r := range runes {
		if i == cursorColInSegment {
			// Render cursor
			var cursorChar string
			if r == '\t' {
				cursorChar = " "
			} else {
				cursorChar = string(r)
			}

			if m.cursorBlink {
				sb.WriteString(m.cursorStyle.Render(cursorChar))
			} else {
				sb.WriteString(m.selectedStyle.Render(cursorChar))
			}

			if r == '\t' {
				spaces := tabWidth - 1 - (curVisualPos % tabWidth)
				if spaces > 0 {
					sb.WriteString(m.selectedStyle.Render(strings.Repeat(" ", spaces)))
				}
				curVisualPos += tabWidth - (curVisualPos % tabWidth)
			} else {
				curVisualPos += runeWidth(r)
			}
		} else if i >= segSelStart && i < segSelEnd {
			if r == '\t' {
				spaces := tabWidth - (curVisualPos % tabWidth)
				sb.WriteString(m.selectedStyle.Render(strings.Repeat(" ", spaces)))
				curVisualPos += spaces
			} else {
				sb.WriteString(m.selectedStyle.Render(string(r)))
				curVisualPos += runeWidth(r)
			}
		} else {
			if r == '\t' {
				spaces := tabWidth - (curVisualPos % tabWidth)
				sb.WriteString(strings.Repeat(" ", spaces))
				curVisualPos += spaces
			} else {
				sb.WriteRune(r)
				curVisualPos += runeWidth(r)
			}
		}
	}

	return sb.String()
}
