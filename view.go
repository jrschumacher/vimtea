// Package vimtea provides a Vim-like text editor component for terminal applications
package vimtea

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
)

// decodeRuneAt decodes a rune at the given byte offset in a string.
// Returns the rune and its byte width.
func decodeRuneAt(s string, byteOffset int) (rune, int) {
	if byteOffset >= len(s) {
		return utf8.RuneError, 0
	}
	return utf8.DecodeRuneInString(s[byteOffset:])
}

// Regular expression for matching ANSI escape sequences
// Used to correctly calculate visible text length with syntax highlighting
var ansiRegex = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

// renderTab renders a tab character with visual representation using spaces
func renderTab(col int) string {
	spaces := tabWidth - (col % tabWidth)
	return strings.Repeat(" ", spaces)
}

// visualLength calculates the visual length of a string, counting tabs as tabWidth spaces
// and wide characters (CJK, emojis) as 2 cells
func visualLength(s string, startCol int) int {
	length := 0
	for _, r := range s {
		if r == '\t' {
			// Tab advances to the next tab stop
			spaces := tabWidth - ((startCol + length) % tabWidth)
			length += spaces
		} else {
			// Use proper width for wide characters
			length += runeWidth(r)
		}
	}
	return length
}

// bufferToVisualPosition converts a buffer position to a visual position
// This accounts for tabs and wide characters (CJK, emojis) that visually occupy multiple columns.
// bufferCol is a character (rune) index, safe for multi-byte UTF-8 characters.
func bufferToVisualPosition(line string, bufferCol int) int {
	runes := []rune(line)
	if bufferCol > len(runes) {
		bufferCol = len(runes)
	}

	visualCol := 0
	for i := 0; i < bufferCol && i < len(runes); i++ {
		r := runes[i]
		if r == '\t' {
			spaces := tabWidth - (visualCol % tabWidth)
			visualCol += spaces
		} else {
			// Use proper width for wide characters (CJK, emojis)
			visualCol += runeWidth(r)
		}
	}
	return visualCol
}

// renderLineWithTabs renders a line with proper tab expansion
func renderLineWithTabs(line string) string {
	var sb strings.Builder
	visualCol := 0

	for _, r := range line {
		if r == '\t' {
			spaces := tabWidth - (visualCol % tabWidth)
			sb.WriteString(strings.Repeat(" ", spaces))
			visualCol += spaces
		} else {
			sb.WriteRune(r)
			visualCol += runeWidth(r) // Account for wide characters (CJK, emojis)
		}
	}

	return sb.String()
}

// View renders the editor and returns it as a string
// This is part of the bubbletea.Model interface
func (m *editorModel) View() string {
	// Build components from top to bottom
	components := []string{
		m.renderContent(), // Main editor content
	}
	if m.enableStatusBar {
		components = append(components, m.renderStatusLine()) // Status bar and command line
	}

	// Join all components vertically
	return lipgloss.JoinVertical(
		lipgloss.Top,
		components...,
	)
}

func (m *editorModel) renderContent() string {
	// Use wrapped rendering if word wrap is enabled
	if m.wordWrap && len(m.wrapMap) > 0 {
		return m.renderContentWrapped()
	}

	var sb strings.Builder

	var selStart, selEnd Cursor
	if m.mode == ModeVisual {
		selStart, selEnd = m.GetSelectionBoundary()
	}

	visibleContent := m.getVisibleContent()

	for i, line := range visibleContent {
		lineNum := i + m.viewport.YOffset + 1
		rowIdx := lineNum - 1

		sb.WriteString(m.renderLineNumber(lineNum, rowIdx))

		if rowIdx >= m.buffer.lineCount() {
			sb.WriteString("\n")
			continue
		}

		inVisualSelection := m.mode == ModeVisual && rowIdx >= selStart.Row && rowIdx <= selEnd.Row
		sb.WriteString(m.renderLine(line, rowIdx, inVisualSelection, selStart, selEnd))
		sb.WriteString("\n")
	}

	return sb.String()
}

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

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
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

func (m editorModel) getVisibleContent() []string {
	startLine := m.viewport.YOffset
	endLine := startLine + m.height

	if startLine < 0 {
		startLine = 0
	}

	contentLines := []string{}

	for i := startLine; i < min(endLine, m.buffer.lineCount()); i++ {
		contentLines = append(contentLines, m.buffer.Line(i))
	}

	emptyLinesNeeded := m.height - len(contentLines)
	for range emptyLinesNeeded {
		contentLines = append(contentLines, "")
	}

	return contentLines
}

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
