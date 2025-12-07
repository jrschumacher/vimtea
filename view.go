package vimtea

import (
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

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
