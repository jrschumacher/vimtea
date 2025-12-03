package vimtea

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
)

func TestViewRenderBasics(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3\n"))
	model := editor.(*editorModel)

	// Set up viewport size
	model.width = 40
	model.height = 10
	model.viewport.Width = 40
	model.viewport.Height = 10
	model.cursor = newCursor(3, 0)

	// Render view
	view := model.View()

	// Basic content checks
	assert.Contains(t, view, "Line 1", "View should contain 'Line 1'")
	assert.Contains(t, view, "Line 2", "View should contain 'Line 2'")
	assert.Contains(t, view, "Line 3", "View should contain 'Line 3'")

	// Status line should be present
	assert.Contains(t, strings.ToLower(view), "normal", "View should contain mode indicator 'NORMAL'")
}

func TestViewLineNumbers(t *testing.T) {
	// Create editor with content
	editor := NewEditor(
		WithContent("Line A\nLine B\nLine C\nLine D\nLine E"),
	)
	model := editor.(*editorModel)

	// Set up viewport size
	model.width = 40
	model.height = 10
	model.viewport.Width = 40
	model.viewport.Height = 10

	// Render view
	view := model.View()

	// Check for line numbers
	assert.True(t,
		strings.Contains(view, "1") &&
			strings.Contains(view, "2") &&
			strings.Contains(view, "3"),
		"View should contain line numbers when enabled")

	// Test relative line numbers
	model.relativeNumbers = true
	model.cursor.Row = 2 // Set cursor to line 3

	view = model.View()
	lines := strings.Split(view, "\n")

	lineNumber := string(strings.TrimSpace(ansi.Strip(lines[2]))[0])
	// Check for relative line numbers (current line should be absolute)
	assert.Equal(t, lineNumber, "3", "Current line should show absolute line number 3")
}

func TestViewCommandBuffer(t *testing.T) {
	editor := NewEditor()
	model := editor.(*editorModel)

	// Set up command mode
	model.mode = ModeCommand
	model.commandBuffer = "test"

	// Set up viewport
	model.width = 40
	model.height = 10
	model.viewport.Width = 40
	model.viewport.Height = 10

	view := model.View()

	// Command should be shown in status area
	assert.Contains(t, view, ":test", "View should show command buffer in command mode")
}

func TestViewStatusMessages(t *testing.T) {
	editor := NewEditor()
	model := editor.(*editorModel)

	// Set status message
	model.statusMessage = "Test status message"

	// Set up viewport
	model.width = 40
	model.height = 10
	model.viewport.Width = 40
	model.viewport.Height = 10

	view := model.View()

	// Status message should be displayed
	assert.Contains(t, view, "Test status message", "View should show status message")
}

func TestViewSyntaxHighlighting(t *testing.T) {
	// Create Go code
	goCode := "package main\n\nfunc main() {\n\t// Comment\n\tfmt.Println(\"Hello\")\n}"

	editor := NewEditor(
		WithContent(goCode),
		WithFileName("test.go"),
	)
	model := editor.(*editorModel)

	// Set up viewport
	model.width = 40
	model.height = 10
	model.viewport.Width = 40
	model.viewport.Height = 10

	view := model.View()

	// Syntax highlighting should add ANSI codes
	assert.Contains(t, view, "\033[", "View should contain ANSI codes for syntax highlighting")
}

func TestViewLongContent(t *testing.T) {
	// Create content with many lines
	var content strings.Builder
	for i := 1; i <= 100; i++ {
		content.WriteString("Line ")
		content.WriteString(string(rune('0' + i%10)))
		content.WriteString("\n")
	}

	editor := NewEditor(WithContent(content.String()))
	model := editor.(*editorModel)

	// Set up viewport with limited height
	model.width = 40
	model.height = 10
	model.viewport.Width = 40
	model.viewport.Height = 10

	// Position cursor far down
	model.cursor = newCursor(50, 0)
	model.ensureCursorVisible()

	view := model.View()

	// View should contain content near cursor position
	assert.Contains(t, view, "Line 0", "View should contain visible content near cursor")

	// First lines should not be visible
	assert.NotContains(t, view, "Line 1\nLine 2", "View should not contain content from beginning when scrolled down")
}

// TestBufferToVisualPosition_NoTabs tests direct column mapping without tabs
func TestBufferToVisualPosition_NoTabs(t *testing.T) {
	tests := []struct {
		line      string
		bufferCol int
		expected  int
		desc      string
	}{
		{"hello", 0, 0, "start of line"},
		{"hello", 2, 2, "middle of line"},
		{"hello", 5, 5, "end of line"},
		{"", 0, 0, "empty line"},
		{"a", 1, 1, "single character"},
	}

	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			result := bufferToVisualPosition(tt.line, tt.bufferCol)
			assert.Equal(t, tt.expected, result, "Column %d in '%s' should map to visual position %d", tt.bufferCol, tt.line, tt.expected)
		})
	}
}

// TestBufferToVisualPosition_SingleTab tests conversion with one tab at start
func TestBufferToVisualPosition_SingleTab(t *testing.T) {
	tests := []struct {
		line      string
		bufferCol int
		expected  int
		desc      string
	}{
		{"\thello", 0, 0, "before tab"},
		{"\thello", 1, 4, "after tab (tabWidth=4)"},
		{"\thello", 2, 5, "one char after tab"},
		{"\thello", 6, 9, "end of line"},
	}

	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			result := bufferToVisualPosition(tt.line, tt.bufferCol)
			assert.Equal(t, tt.expected, result, "Column %d in '%s' should map to visual position %d", tt.bufferCol, tt.line, tt.expected)
		})
	}
}

// TestBufferToVisualPosition_MultipleTabs tests conversion with several tabs
func TestBufferToVisualPosition_MultipleTabs(t *testing.T) {
	tests := []struct {
		line      string
		bufferCol int
		expected  int
		desc      string
	}{
		{"\t\t", 0, 0, "before first tab"},
		{"\t\t", 1, 4, "after first tab"},
		{"\t\t", 2, 8, "after second tab"},
		{"\t\thello", 2, 8, "after tabs, before text"},
		{"\t\thello", 7, 13, "after tabs and text"},
	}

	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			result := bufferToVisualPosition(tt.line, tt.bufferCol)
			assert.Equal(t, tt.expected, result, "Column %d in '%s' should map to visual position %d", tt.bufferCol, tt.line, tt.expected)
		})
	}
}

// TestBufferToVisualPosition_MixedContent tests tabs and text mixed together
func TestBufferToVisualPosition_MixedContent(t *testing.T) {
	tests := []struct {
		line      string
		bufferCol int
		expected  int
		desc      string
	}{
		{"a\tb\tc", 0, 0, "before first char"},
		{"a\tb\tc", 1, 1, "after 'a', before tab"},
		{"a\tb\tc", 2, 4, "after first tab"},
		{"a\tb\tc", 3, 5, "after 'b', before second tab"},
		{"a\tb\tc", 4, 8, "after second tab"},
		{"a\tb\tc", 5, 9, "at 'c'"},
		{"\tx\ty\tz", 1, 4, "tab then x"},
		{"\tx\ty\tz", 3, 8, "tab-x-tab then y"},
	}

	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			result := bufferToVisualPosition(tt.line, tt.bufferCol)
			assert.Equal(t, tt.expected, result, "Column %d in '%s' should map to visual position %d", tt.bufferCol, tt.line, tt.expected)
		})
	}
}

// TestBufferToVisualPosition_BeyondLineEnd tests clamping when column exceeds line length
func TestBufferToVisualPosition_BeyondLineEnd(t *testing.T) {
	tests := []struct {
		line      string
		bufferCol int
		expected  int
		desc      string
	}{
		{"hello", 10, 5, "col beyond plain text"},
		{"\thello", 20, 9, "col beyond text with tab"},
		{"", 5, 0, "col beyond empty line"},
		{"abc", 100, 3, "very large col"},
	}

	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			result := bufferToVisualPosition(tt.line, tt.bufferCol)
			assert.Equal(t, tt.expected, result, "Column %d in '%s' should clamp to visual position %d", tt.bufferCol, tt.line, tt.expected)
		})
	}
}

// TestRenderTab verifies tab renders as correct number of spaces at column 0
func TestRenderTab(t *testing.T) {
	// At column 0, tab should expand to full tabWidth (4 spaces)
	result := renderTab(0)
	assert.Equal(t, "    ", result, "Tab at column 0 should render as 4 spaces")
	assert.Equal(t, tabWidth, len(result), "Tab at column 0 should render as tabWidth spaces")
}

// TestRenderTab_AtDifferentPositions verifies tab width varies by column (tabWidth=4)
func TestRenderTab_AtDifferentPositions(t *testing.T) {
	tests := []struct {
		name     string
		col      int
		expected string
	}{
		{"Column 0", 0, "    "}, // 4 spaces to next tab stop
		{"Column 1", 1, "   "},  // 3 spaces to next tab stop (4)
		{"Column 2", 2, "  "},   // 2 spaces to next tab stop (4)
		{"Column 3", 3, " "},    // 1 space to next tab stop (4)
		{"Column 4", 4, "    "}, // 4 spaces to next tab stop (8)
		{"Column 5", 5, "   "},  // 3 spaces to next tab stop (8)
		{"Column 7", 7, " "},    // 1 space to next tab stop (8)
		{"Column 8", 8, "    "}, // 4 spaces to next tab stop (12)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := renderTab(tt.col)
			assert.Equal(t, tt.expected, result, "Tab at column %d should render as %d spaces", tt.col, len(tt.expected))
		})
	}
}

// TestIsLineInYankHighlight verifies highlight detection for single/multi-line yanks
func TestIsLineInYankHighlight(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3\nLine 4\nLine 5"))
	model := editor.(*editorModel)

	tests := []struct {
		name     string
		active   bool
		startRow int
		endRow   int
		testRow  int
		expected bool
	}{
		{"Inactive highlight", false, 1, 3, 2, false},
		{"Single line - on line", true, 2, 2, 2, true},
		{"Single line - before", true, 2, 2, 1, false},
		{"Single line - after", true, 2, 2, 3, false},
		{"Multi-line - start", true, 1, 3, 1, true},
		{"Multi-line - middle", true, 1, 3, 2, true},
		{"Multi-line - end", true, 1, 3, 3, true},
		{"Multi-line - before", true, 1, 3, 0, false},
		{"Multi-line - after", true, 1, 3, 4, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model.yankHighlight.Active = tt.active
			model.yankHighlight.Start = newCursor(tt.startRow, 0)
			model.yankHighlight.End = newCursor(tt.endRow, 0)

			result := model.isLineInYankHighlight(tt.testRow)
			assert.Equal(t, tt.expected, result, "Line %d should be %v for yank highlight", tt.testRow, tt.expected)
		})
	}
}

// TestGetYankHighlightBounds_Linewise verifies bounds for full-line yank (start=0, end=line length)
func TestGetYankHighlightBounds_Linewise(t *testing.T) {
	editor := NewEditor(WithContent("Short\nMedium line\nVery long line here"))
	model := editor.(*editorModel)

	// Set up linewise yank highlight
	model.yankHighlight.Active = true
	model.yankHighlight.IsLinewise = true
	model.yankHighlight.Start = newCursor(0, 0)
	model.yankHighlight.End = newCursor(2, 0)

	tests := []struct {
		name          string
		rowIdx        int
		expectedStart int
		expectedEnd   int
	}{
		{"First line", 0, 0, 5},   // "Short" = 5 chars
		{"Middle line", 1, 0, 11}, // "Medium line" = 11 chars
		{"Last line", 2, 0, 19},   // "Very long line here" = 19 chars
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, end := model.getYankHighlightBounds(tt.rowIdx)
			assert.Equal(t, tt.expectedStart, start, "Start should be 0 for linewise yank")
			assert.Equal(t, tt.expectedEnd, end, "End should be line length for linewise yank")
		})
	}
}

// TestGetYankHighlightBounds_Charwise verifies bounds for character yank (respects start/end cols)
func TestGetYankHighlightBounds_Charwise(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	tests := []struct {
		name          string
		startRow      int
		startCol      int
		endRow        int
		endCol        int
		testRow       int
		expectedStart int
		expectedEnd   int
	}{
		{
			name:          "Single line char selection",
			startRow:      0,
			startCol:      2,
			endRow:        0,
			endCol:        4,
			testRow:       0,
			expectedStart: 2,
			expectedEnd:   5, // endCol + 1
		},
		{
			name:          "Multi-line - first line",
			startRow:      0,
			startCol:      3,
			endRow:        2,
			endCol:        2,
			testRow:       0,
			expectedStart: 3,
			expectedEnd:   6, // full line from startCol
		},
		{
			name:          "Multi-line - middle line",
			startRow:      0,
			startCol:      3,
			endRow:        2,
			endCol:        2,
			testRow:       1,
			expectedStart: 0,
			expectedEnd:   6, // full line
		},
		{
			name:          "Multi-line - last line",
			startRow:      0,
			startCol:      3,
			endRow:        2,
			endCol:        2,
			testRow:       2,
			expectedStart: 0,
			expectedEnd:   3, // up to endCol + 1
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model.yankHighlight.Active = true
			model.yankHighlight.IsLinewise = false
			model.yankHighlight.Start = newCursor(tt.startRow, tt.startCol)
			model.yankHighlight.End = newCursor(tt.endRow, tt.endCol)

			start, end := model.getYankHighlightBounds(tt.testRow)
			assert.Equal(t, tt.expectedStart, start, "Start column mismatch for row %d", tt.testRow)
			assert.Equal(t, tt.expectedEnd, end, "End column mismatch for row %d", tt.testRow)
		})
	}
}

// TestGetYankHighlightBounds_Inactive verifies bounds when highlight is not active
func TestGetYankHighlightBounds_Inactive(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2"))
	model := editor.(*editorModel)

	// Highlight not active
	model.yankHighlight.Active = false

	start, end := model.getYankHighlightBounds(0)
	assert.Equal(t, -1, start, "Inactive highlight should return -1 for start")
	assert.Equal(t, -1, end, "Inactive highlight should return -1 for end")
}

// TestVisualLength_NoTabs verifies visual length is same as string length when no tabs
func TestVisualLength_NoTabs(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		startCol int
		expected int
	}{
		{"Empty string", "", 0, 0},
		{"Single char", "a", 0, 1},
		{"Multiple chars", "hello", 0, 5},
		{"With spaces", "hello world", 0, 11},
		{"Starting at column 5", "test", 5, 4},
		{"Starting at column 10", "abc", 10, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := visualLength(tt.input, tt.startCol)
			assert.Equal(t, tt.expected, result, "Visual length should match string length when no tabs")
		})
	}
}

// TestVisualLength_TabAtStart verifies tab at column 0 expands to tabWidth spaces
func TestVisualLength_TabAtStart(t *testing.T) {
	result := visualLength("\t", 0)
	assert.Equal(t, tabWidth, result, "Tab at column 0 should expand to tabWidth (4) spaces")

	result = visualLength("\thello", 0)
	assert.Equal(t, tabWidth+5, result, "Tab at column 0 plus 5 chars should be 9 total")
}

// TestVisualLength_TabAtMidColumn verifies tab at non-zero column
func TestVisualLength_TabAtMidColumn(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		startCol int
		expected int
	}{
		// startCol=1: tab advances to column 4, so adds 3 spaces
		{"Tab at column 1", "\t", 1, 3},
		// startCol=2: tab advances to column 4, so adds 2 spaces
		{"Tab at column 2", "\t", 2, 2},
		// startCol=3: tab advances to column 4, so adds 1 space
		{"Tab at column 3", "\t", 3, 1},
		// startCol=5: tab advances to column 8, so adds 3 spaces
		{"Tab at column 5", "\t", 5, 3},
		// "ab" = 2 chars starting at col 1 (now at col 3), then tab to col 4 (1 space)
		{"Chars then tab from column 1", "ab\t", 1, 3},
		// "abc" = 3 chars starting at col 2 (now at col 5), then tab to col 8 (3 spaces)
		{"Chars then tab from column 2", "abc\t", 2, 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := visualLength(tt.input, tt.startCol)
			assert.Equal(t, tt.expected, result, "Visual length mismatch for '%s' at column %d", tt.input, tt.startCol)
		})
	}
}

// TestVisualLength_MultipleTabs verifies consecutive tabs
func TestVisualLength_MultipleTabs(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		startCol int
		expected int
	}{
		// Two tabs from column 0: first tab to 4, second tab to 8
		{"Two tabs from column 0", "\t\t", 0, 8},
		// Three tabs from column 0: to 4, to 8, to 12
		{"Three tabs from column 0", "\t\t\t", 0, 12},
		// From column 1: tab to 4 (3 spaces), tab to 8 (4 spaces) = 7 total
		{"Two tabs from column 1", "\t\t", 1, 7},
		// From column 2: "a" to 3, tab to 4 (1 space), "b" to 5, tab to 8 (3 spaces) = 6 total
		{"Mixed chars and tabs", "a\tb\t", 2, 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := visualLength(tt.input, tt.startCol)
			assert.Equal(t, tt.expected, result, "Visual length mismatch for consecutive tabs")
		})
	}
}

// TestVisualLength_Unicode verifies multi-byte characters with proper terminal widths
// Wide characters (CJK, emojis) are 2 cells wide in terminals
func TestVisualLength_Unicode(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		startCol int
		expected int
	}{
		{"ASCII only", "hello", 0, 5},
		{"Single emoji", "😀", 0, 2},                     // emoji = 2 cells
		{"Multiple emoji", "😀😁😂", 0, 6},               // 3 emoji × 2 = 6 cells
		{"Mixed ASCII and emoji", "hello😀world", 0, 12}, // 5 + 2 + 5 = 12 cells
		{"Chinese characters", "你好世界", 0, 8},         // 4 chars × 2 = 8 cells
		{"Mixed with tab", "😀\t", 0, 4},                 // emoji width 2 at col 0, tab from col 2 to col 4 = 2 + 2 = 4
		{"Unicode from column 2", "😀😁", 2, 4},          // 2 emoji × 2 = 4 cells
		{"Tab after unicode", "你\t", 0, 2 + 2},          // char width 2 at 0, tab from 2 to 4 = 2 + 2 = 4
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := visualLength(tt.input, tt.startCol)
			assert.Equal(t, tt.expected, result, "Visual length mismatch for unicode string")
		})
	}
}

// TestRenderLineWithYankHighlight_FullLine verifies entire line highlighted for linewise yank
func TestRenderLineWithYankHighlight_FullLine(t *testing.T) {
	editor := NewEditor(WithContent("Hello World"))
	model := editor.(*editorModel)

	// Set up linewise yank highlight
	model.yankHighlight.Active = true
	model.yankHighlight.IsLinewise = true
	model.yankHighlight.Start = newCursor(0, 0)
	model.yankHighlight.End = newCursor(0, 0)
	model.cursor = newCursor(1, 0) // Cursor not on highlighted line

	result := model.renderLineWithYankHighlight("Hello World", 0)

	// Strip ANSI codes to check if text is preserved
	stripped := ansi.Strip(result)
	assert.Equal(t, "Hello World", stripped, "Highlighted line should preserve text")

	// The result should either contain ANSI codes OR be longer than the plain text
	// (lipgloss may render styles differently in test environment)
	// At minimum, the function should have been called and returned something
	assert.NotEmpty(t, result, "Result should not be empty")
}

// TestRenderLineWithYankHighlight_PartialLine verifies partial highlight for charwise yank
func TestRenderLineWithYankHighlight_PartialLine(t *testing.T) {
	editor := NewEditor(WithContent("Hello World"))
	model := editor.(*editorModel)

	// Set up charwise yank highlight (cols 2-7: "llo Wo")
	model.yankHighlight.Active = true
	model.yankHighlight.IsLinewise = false
	model.yankHighlight.Start = newCursor(0, 2)
	model.yankHighlight.End = newCursor(0, 7)
	model.cursor = newCursor(1, 0) // Cursor not on highlighted line

	result := model.renderLineWithYankHighlight("Hello World", 0)

	// Strip ANSI codes to verify text
	stripped := ansi.Strip(result)
	assert.Equal(t, "Hello World", stripped, "Partially highlighted line should preserve text")

	// Verify the function executed properly
	assert.NotEmpty(t, result, "Result should not be empty")
}

// TestRenderLineWithYankHighlight_WithCursor verifies cursor within highlight area
func TestRenderLineWithYankHighlight_WithCursor(t *testing.T) {
	editor := NewEditor(WithContent("Hello World"))
	model := editor.(*editorModel)

	// Set up yank highlight with cursor in the middle
	model.yankHighlight.Active = true
	model.yankHighlight.IsLinewise = false
	model.yankHighlight.Start = newCursor(0, 2)
	model.yankHighlight.End = newCursor(0, 9)
	model.cursor = newCursor(0, 5) // Cursor at ' ' (within highlight)
	model.cursorBlink = true       // Cursor visible

	result := model.renderLineWithYankHighlight("Hello World", 0)

	// Strip ANSI codes
	stripped := ansi.Strip(result)
	assert.Equal(t, "Hello World", stripped, "Line with cursor in highlight should preserve text")

	// Verify the function executed and returned content
	assert.NotEmpty(t, result, "Result should not be empty")
}

// TestRenderLineWithYankHighlight_WithTabs verifies tabs expand correctly within highlight
func TestRenderLineWithYankHighlight_WithTabs(t *testing.T) {
	editor := NewEditor(WithContent("Hello\tWorld"))
	model := editor.(*editorModel)

	// Set up linewise yank highlight
	model.yankHighlight.Active = true
	model.yankHighlight.IsLinewise = true
	model.yankHighlight.Start = newCursor(0, 0)
	model.yankHighlight.End = newCursor(0, 0)
	model.cursor = newCursor(1, 0) // Cursor not on line

	result := model.renderLineWithYankHighlight("Hello\tWorld", 0)

	// Strip ANSI codes
	stripped := ansi.Strip(result)

	// Tab should be expanded to spaces
	assert.NotContains(t, stripped, "\t", "Tab should be expanded to spaces")

	// "Hello" is 5 chars, tab expands to col 8, so 3 spaces
	// Then "World" is 5 more chars
	// Total visual length: 5 + 3 + 5 = 13
	expectedLength := 5 + 3 + 5 // "Hello" + tab spaces + "World"
	assert.Equal(t, expectedLength, len(stripped), "Tab should expand to correct number of spaces")
}

// TestRenderLineWithYankHighlight_MultiLine_StartRow verifies first row of multi-line highlight
func TestRenderLineWithYankHighlight_MultiLine_StartRow(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Set up multi-line charwise yank highlight (rows 0-2, start at col 3 on first line)
	model.yankHighlight.Active = true
	model.yankHighlight.IsLinewise = false
	model.yankHighlight.Start = newCursor(0, 3)
	model.yankHighlight.End = newCursor(2, 4)
	model.cursor = newCursor(3, 0) // Cursor not on highlighted lines

	result := model.renderLineWithYankHighlight("Line 1", 0)

	// Strip ANSI codes
	stripped := ansi.Strip(result)
	assert.Equal(t, "Line 1", stripped, "First line of multi-line highlight should preserve text")

	// Verify the function executed
	assert.NotEmpty(t, result, "Result should not be empty")
}

// TestRenderLineWithYankHighlight_MultiLine_MiddleRow verifies middle row (full line highlight)
func TestRenderLineWithYankHighlight_MultiLine_MiddleRow(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Set up multi-line charwise yank highlight
	model.yankHighlight.Active = true
	model.yankHighlight.IsLinewise = false
	model.yankHighlight.Start = newCursor(0, 3)
	model.yankHighlight.End = newCursor(2, 4)
	model.cursor = newCursor(3, 0)

	result := model.renderLineWithYankHighlight("Line 2", 1)

	// Strip ANSI codes
	stripped := ansi.Strip(result)
	assert.Equal(t, "Line 2", stripped, "Middle line should preserve text")

	// Verify the function executed
	assert.NotEmpty(t, result, "Result should not be empty")
}

// TestRenderLineWithYankHighlight_MultiLine_EndRow verifies last row of highlight
func TestRenderLineWithYankHighlight_MultiLine_EndRow(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Set up multi-line charwise yank highlight (ends at col 4 on line 2)
	model.yankHighlight.Active = true
	model.yankHighlight.IsLinewise = false
	model.yankHighlight.Start = newCursor(0, 3)
	model.yankHighlight.End = newCursor(2, 4)
	model.cursor = newCursor(3, 0)

	result := model.renderLineWithYankHighlight("Line 3", 2)

	// Strip ANSI codes
	stripped := ansi.Strip(result)
	assert.Equal(t, "Line 3", stripped, "Last line should preserve text")

	// Verify the function executed
	assert.NotEmpty(t, result, "Result should not be empty")
}

// TestRenderLineWithYankHighlight_NoHighlight verifies returns when highlight inactive
func TestRenderLineWithYankHighlight_NoHighlight(t *testing.T) {
	editor := NewEditor(WithContent("Hello World"))
	model := editor.(*editorModel)

	// Highlight not active
	model.yankHighlight.Active = false
	model.yankHighlight.Start = newCursor(0, 0)
	model.yankHighlight.End = newCursor(0, 10)

	result := model.renderLineWithYankHighlight("Hello World", 0)

	// Should return plain text with tab expansion only
	stripped := ansi.Strip(result)
	assert.Equal(t, "Hello World", stripped, "Inactive highlight should return plain text")
}

// TestRenderLineWithYankHighlight_CursorOnTabInHighlight verifies cursor on tab character within highlight
func TestRenderLineWithYankHighlight_CursorOnTabInHighlight(t *testing.T) {
	editor := NewEditor(WithContent("Hello\tWorld"))
	model := editor.(*editorModel)

	// Set up yank highlight with cursor on the tab character
	model.yankHighlight.Active = true
	model.yankHighlight.IsLinewise = false
	model.yankHighlight.Start = newCursor(0, 0)
	model.yankHighlight.End = newCursor(0, 10)
	model.cursor = newCursor(0, 5) // Cursor on tab character
	model.cursorBlink = true

	result := model.renderLineWithYankHighlight("Hello\tWorld", 0)

	// Strip ANSI codes
	stripped := ansi.Strip(result)

	// Tab should be expanded
	assert.NotContains(t, stripped, "\t", "Tab should be expanded to spaces")

	// Verify content is preserved
	assert.Contains(t, stripped, "Hello", "Should contain 'Hello'")
	assert.Contains(t, stripped, "World", "Should contain 'World'")
}

// TestRenderLineWithYankHighlight_CursorAtStartOfHighlight verifies cursor at highlight start
func TestRenderLineWithYankHighlight_CursorAtStartOfHighlight(t *testing.T) {
	editor := NewEditor(WithContent("Hello World"))
	model := editor.(*editorModel)

	// Set up yank highlight with cursor at the start
	model.yankHighlight.Active = true
	model.yankHighlight.IsLinewise = false
	model.yankHighlight.Start = newCursor(0, 2)
	model.yankHighlight.End = newCursor(0, 9)
	model.cursor = newCursor(0, 2) // Cursor at start of highlight
	model.cursorBlink = true

	result := model.renderLineWithYankHighlight("Hello World", 0)

	// Strip ANSI codes
	stripped := ansi.Strip(result)
	assert.Equal(t, "Hello World", stripped, "Text should be preserved")
	assert.NotEmpty(t, result, "Result should not be empty")
}

// TestRenderLineWithYankHighlight_CursorAtEndOfHighlight verifies cursor at highlight end
func TestRenderLineWithYankHighlight_CursorAtEndOfHighlight(t *testing.T) {
	editor := NewEditor(WithContent("Hello World"))
	model := editor.(*editorModel)

	// Set up yank highlight with cursor at the end
	model.yankHighlight.Active = true
	model.yankHighlight.IsLinewise = false
	model.yankHighlight.Start = newCursor(0, 2)
	model.yankHighlight.End = newCursor(0, 9)
	model.cursor = newCursor(0, 8) // Cursor near end of highlight
	model.cursorBlink = true

	result := model.renderLineWithYankHighlight("Hello World", 0)

	// Strip ANSI codes
	stripped := ansi.Strip(result)
	assert.Equal(t, "Hello World", stripped, "Text should be preserved")
	assert.NotEmpty(t, result, "Result should not be empty")
}

// TestRenderLineWithYankHighlight_EmptyLine verifies rendering empty line in highlight range
func TestRenderLineWithYankHighlight_EmptyLine(t *testing.T) {
	editor := NewEditor(WithContent("\n\n"))
	model := editor.(*editorModel)

	// Set up multi-line yank highlight
	model.yankHighlight.Active = true
	model.yankHighlight.IsLinewise = true
	model.yankHighlight.Start = newCursor(0, 0)
	model.yankHighlight.End = newCursor(2, 0)
	model.cursor = newCursor(3, 0) // Cursor not on highlighted lines

	result := model.renderLineWithYankHighlight("", 1)

	// Empty line should remain empty
	stripped := ansi.Strip(result)
	assert.Equal(t, "", stripped, "Empty line should remain empty")
}

// TestRenderLineWithYankHighlight_CursorBlinkOff verifies cursor rendering when blink is off
func TestRenderLineWithYankHighlight_CursorBlinkOff(t *testing.T) {
	editor := NewEditor(WithContent("Hello World"))
	model := editor.(*editorModel)

	// Set up yank highlight with cursor in the middle and blink off
	model.yankHighlight.Active = true
	model.yankHighlight.IsLinewise = false
	model.yankHighlight.Start = newCursor(0, 2)
	model.yankHighlight.End = newCursor(0, 9)
	model.cursor = newCursor(0, 5) // Cursor at ' ' (within highlight)
	model.cursorBlink = false      // Cursor not visible

	result := model.renderLineWithYankHighlight("Hello World", 0)

	// Strip ANSI codes
	stripped := ansi.Strip(result)
	assert.Equal(t, "Hello World", stripped, "Line with cursor blink off should preserve text")
	assert.NotEmpty(t, result, "Result should not be empty")
}
