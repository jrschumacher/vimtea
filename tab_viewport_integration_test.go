package vimtea

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Tab Handling End-to-End Tests

func TestTabHandling_InsertAndRender(t *testing.T) {
	tests := []struct {
		name           string
		initialContent string
		insertPos      Cursor
		expectedText   string
		expectedCursor Cursor
	}{
		{
			name:           "Insert tab at start of line",
			initialContent: "hello",
			insertPos:      newCursor(0, 0),
			expectedText:   "\thello",
			expectedCursor: newCursor(0, 1),
		},
		{
			name:           "Insert tab in middle of line",
			initialContent: "hello world",
			insertPos:      newCursor(0, 5),
			expectedText:   "hello\t world",
			expectedCursor: newCursor(0, 6),
		},
		{
			name:           "Insert tab at end of line",
			initialContent: "hello",
			insertPos:      newCursor(0, 5),
			expectedText:   "hello\t",
			expectedCursor: newCursor(0, 6),
		},
		{
			name:           "Insert multiple tabs",
			initialContent: "test",
			insertPos:      newCursor(0, 2),
			expectedText:   "te\t\tst",
			expectedCursor: newCursor(0, 4),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			editor := NewEditor(WithContent(tt.initialContent))
			model := editor.(*editorModel)
			model.cursor = tt.insertPos
			model.mode = ModeInsert

			// Insert first tab
			handleInsertTab(model)

			// For multiple tabs test, insert second tab
			if strings.Contains(tt.name, "multiple") {
				handleInsertTab(model)
			}

			assert.Equal(t, tt.expectedText, model.buffer.text(), "Buffer text should match expected")
			assert.Equal(t, tt.expectedCursor, model.cursor, "Cursor position should match expected")

			// Verify tab renders as spaces (tabWidth = 4)
			view := model.View()
			assert.NotContains(t, view, "\t", "View should not contain raw tab characters")
			// The tab should be expanded to spaces in the view
			if strings.Contains(tt.expectedText, "\t") {
				assert.Contains(t, view, "    ", "View should contain expanded tab spaces")
			}
		})
	}
}

func TestTabHandling_CursorMovement(t *testing.T) {
	tests := []struct {
		name           string
		content        string
		startCursor    Cursor
		movement       string
		expectedCursor Cursor
	}{
		{
			name:           "Move right across tab",
			content:        "a\tb",
			startCursor:    newCursor(0, 0),
			movement:       "l",
			expectedCursor: newCursor(0, 1),
		},
		{
			name:           "Move left across tab",
			content:        "a\tb",
			startCursor:    newCursor(0, 2),
			movement:       "h",
			expectedCursor: newCursor(0, 1),
		},
		{
			name:           "Move to start of line with tabs",
			content:        "\t\thello",
			startCursor:    newCursor(0, 4),
			movement:       "0",
			expectedCursor: newCursor(0, 0),
		},
		{
			name:           "Move to end of line with tabs",
			content:        "hello\t\t",
			startCursor:    newCursor(0, 0),
			movement:       "$",
			expectedCursor: newCursor(0, 6),
		},
		{
			name:           "Move to first non-whitespace with tabs",
			content:        "\t\thello",
			startCursor:    newCursor(0, 4),
			movement:       "^",
			expectedCursor: newCursor(0, 2),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			editor := NewEditor(WithContent(tt.content))
			model := editor.(*editorModel)
			model.cursor = tt.startCursor
			model.mode = ModeNormal

			// Execute movement command
			binding := model.registry.FindExact(tt.movement, ModeNormal)
			require.NotNil(t, binding, "Movement binding should exist")
			_ = binding.Command(model)

			assert.Equal(t, tt.expectedCursor, model.cursor, "Cursor position should match expected after movement")
		})
	}
}

func TestTabHandling_VisualSelection(t *testing.T) {
	tests := []struct {
		name         string
		content      string
		startCursor  Cursor
		endCursor    Cursor
		expectedText string
	}{
		{
			name:         "Select text containing tab",
			content:      "hello\tworld",
			startCursor:  newCursor(0, 0),
			endCursor:    newCursor(0, 10),
			expectedText: "hello\tworld",
		},
		{
			name:         "Select only tab character",
			content:      "a\tb",
			startCursor:  newCursor(0, 1),
			endCursor:    newCursor(0, 1),
			expectedText: "\t",
		},
		{
			name:         "Select across multiple tabs",
			content:      "\t\ttest\t\t",
			startCursor:  newCursor(0, 0),
			endCursor:    newCursor(0, 5),
			expectedText: "\t\ttest", // Visual selection is inclusive of end, so 0-5 is 6 chars
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			editor := NewEditor(WithContent(tt.content))
			model := editor.(*editorModel)
			model.mode = ModeVisual
			model.visualStart = tt.startCursor
			model.cursor = tt.endCursor

			selStart, selEnd := model.GetSelectionBoundary()
			selectedText := model.buffer.getRange(selStart, selEnd)

			assert.Equal(t, tt.expectedText, selectedText, "Selected text should match expected")

			// Verify visual selection renders correctly
			view := model.View()
			assert.NotContains(t, view, "\t", "View should not contain raw tab characters")
		})
	}
}

func TestTabHandling_DeleteWithTabs(t *testing.T) {
	tests := []struct {
		name            string
		content         string
		cursor          Cursor
		command         string
		expectedContent string
		expectedCursor  Cursor
	}{
		{
			name:            "Delete character at tab position",
			content:         "hello\tworld",
			cursor:          newCursor(0, 5),
			command:         "x",
			expectedContent: "helloworld",
			expectedCursor:  newCursor(0, 5),
		},
		{
			name:            "Delete line with tabs",
			content:         "\thello\t",
			cursor:          newCursor(0, 2),
			command:         "dd",
			expectedContent: "",
			expectedCursor:  newCursor(0, 0),
		},
		{
			name:            "Delete to end of line with tabs",
			content:         "hello\tworld\t",
			cursor:          newCursor(0, 5),
			command:         "D",
			expectedContent: "hello",
			expectedCursor:  newCursor(0, 5), // Cursor stays at tab position after deletion
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			editor := NewEditor(WithContent(tt.content))
			model := editor.(*editorModel)
			model.cursor = tt.cursor
			model.mode = ModeNormal

			binding := model.registry.FindExact(tt.command, ModeNormal)
			require.NotNil(t, binding, "Delete binding should exist")
			binding.Command(model)

			assert.Equal(t, tt.expectedContent, model.buffer.text(), "Buffer content should match expected")
			assert.Equal(t, tt.expectedCursor, model.cursor, "Cursor position should match expected")
		})
	}
}

func TestTabHandling_YankPasteWithTabs(t *testing.T) {
	tests := []struct {
		name            string
		content         string
		yankCursor      Cursor
		yankCommand     string
		pasteCursor     Cursor
		pasteCommand    string
		expectedContent string
	}{
		{
			name:            "Yank and paste line with tabs",
			content:         "\thello\tworld\n",
			yankCursor:      newCursor(0, 2),
			yankCommand:     "yy",
			pasteCursor:     newCursor(0, 5),
			pasteCommand:    "p",
			expectedContent: "\thello\tworld\n\thello\tworld\n",
		},
		{
			name:            "Yank word containing tab and paste",
			content:         "test\t",
			yankCursor:      newCursor(0, 0),
			yankCommand:     "yy",
			pasteCursor:     newCursor(0, 0),
			pasteCommand:    "p",
			expectedContent: "test\t\ntest\t", // Paste adds newline before but not after
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			editor := NewEditor(WithContent(tt.content))
			model := editor.(*editorModel)
			model.cursor = tt.yankCursor
			model.mode = ModeNormal

			// Execute yank command
			yankBinding := model.registry.FindExact(tt.yankCommand, ModeNormal)
			require.NotNil(t, yankBinding, "Yank binding should exist")
			yankBinding.Command(model)

			// Move cursor to paste position
			model.cursor = tt.pasteCursor

			// Execute paste command
			pasteBinding := model.registry.FindExact(tt.pasteCommand, ModeNormal)
			require.NotNil(t, pasteBinding, "Paste binding should exist")
			pasteBinding.Command(model)

			assert.Equal(t, tt.expectedContent, model.buffer.text(), "Buffer content should match expected after paste")
			// Verify yanked content contains tabs
			if strings.Contains(tt.content, "\t") {
				assert.Contains(t, model.yankBuffer, "\t", "Yank buffer should preserve tabs")
			}
		})
	}
}

// Viewport Scrolling Tests

func TestViewport_ScrollDown(t *testing.T) {
	// Create content with many lines
	lines := make([]string, 50)
	for i := 0; i < 50; i++ {
		lines[i] = "Line " + string(rune('A'+i%26))
	}
	content := strings.Join(lines, "\n")

	editor := NewEditor(WithContent(content))
	model := editor.(*editorModel)
	model.width = 80
	model.height = 10
	model.viewport.Width = 80
	model.viewport.Height = 10

	// Start at top
	model.cursor = newCursor(0, 0)
	model.viewport.YOffset = 0

	// Move cursor down past viewport bottom
	for i := 0; i < 15; i++ {
		moveCursorDown(model)
		model.ensureCursorVisible()
	}

	// Cursor should be at line 15
	assert.Equal(t, 15, model.cursor.Row, "Cursor should be at row 15")

	// Viewport should have scrolled to keep cursor visible
	assert.LessOrEqual(t, model.viewport.YOffset, model.cursor.Row, "Viewport should be scrolled to show cursor")
	assert.GreaterOrEqual(t, model.viewport.YOffset+model.height, model.cursor.Row+1, "Cursor should be within viewport")
}

func TestViewport_ScrollUp(t *testing.T) {
	// Create content with many lines
	lines := make([]string, 50)
	for i := 0; i < 50; i++ {
		lines[i] = "Line " + string(rune('A'+i%26))
	}
	content := strings.Join(lines, "\n")

	editor := NewEditor(WithContent(content))
	model := editor.(*editorModel)
	model.width = 80
	model.height = 10
	model.viewport.Width = 80
	model.viewport.Height = 10

	// Start at bottom
	model.cursor = newCursor(30, 0)
	model.viewport.YOffset = 25

	// Move cursor up past viewport top
	for i := 0; i < 15; i++ {
		moveCursorUp(model)
		model.ensureCursorVisible()
	}

	// Cursor should be at line 15
	assert.Equal(t, 15, model.cursor.Row, "Cursor should be at row 15")

	// Viewport should have scrolled to keep cursor visible
	assert.LessOrEqual(t, model.viewport.YOffset, model.cursor.Row, "Cursor should be at or after viewport start")
	assert.GreaterOrEqual(t, model.viewport.YOffset+model.height, model.cursor.Row+1, "Cursor should be within viewport")
}

func TestViewport_CursorAtTopEdge(t *testing.T) {
	// Create content with many lines
	lines := make([]string, 50)
	for i := 0; i < 50; i++ {
		lines[i] = "Line " + string(rune('A'+i%26))
	}
	content := strings.Join(lines, "\n")

	editor := NewEditor(WithContent(content))
	model := editor.(*editorModel)
	model.width = 80
	model.height = 10
	model.viewport.Width = 80
	model.viewport.Height = 10

	// Position cursor at viewport top edge
	model.viewport.YOffset = 20
	model.cursor = newCursor(20, 0)
	model.ensureCursorVisible()

	assert.Equal(t, 20, model.viewport.YOffset, "Viewport should not scroll when cursor is at top edge")
	assert.Equal(t, 20, model.cursor.Row, "Cursor should remain at row 20")
}

func TestViewport_CursorAtBottomEdge(t *testing.T) {
	// Create content with many lines
	lines := make([]string, 50)
	for i := 0; i < 50; i++ {
		lines[i] = "Line " + string(rune('A'+i%26))
	}
	content := strings.Join(lines, "\n")

	editor := NewEditor(WithContent(content))
	model := editor.(*editorModel)
	model.width = 80
	model.height = 10
	model.viewport.Width = 80
	model.viewport.Height = 10

	// Position cursor at viewport bottom edge
	model.viewport.YOffset = 20
	model.cursor = newCursor(29, 0) // YOffset (20) + height (10) - 1
	model.ensureCursorVisible()

	assert.Equal(t, 20, model.viewport.YOffset, "Viewport should not scroll when cursor is at bottom edge")
	assert.Equal(t, 29, model.cursor.Row, "Cursor should remain at row 29")
}

func TestViewport_JumpCommands(t *testing.T) {
	// Create content with many lines
	lines := make([]string, 50)
	for i := 0; i < 50; i++ {
		lines[i] = "Line " + string(rune('A'+i%26))
	}
	content := strings.Join(lines, "\n")

	tests := []struct {
		name               string
		command            string
		expectedCursorRow  int
		checkViewportBound bool
	}{
		{
			name:               "Jump to start with gg",
			command:            "gg",
			expectedCursorRow:  0,
			checkViewportBound: true,
		},
		{
			name:               "Jump to end with G",
			command:            "G",
			expectedCursorRow:  49,
			checkViewportBound: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			editor := NewEditor(WithContent(content))
			model := editor.(*editorModel)
			model.width = 80
			model.height = 10
			model.viewport.Width = 80
			model.viewport.Height = 10

			// Start in middle
			model.cursor = newCursor(25, 0)
			model.viewport.YOffset = 20

			// Execute jump command
			binding := model.registry.FindExact(tt.command, ModeNormal)
			require.NotNil(t, binding, "Jump command binding should exist")
			binding.Command(model)

			assert.Equal(t, tt.expectedCursorRow, model.cursor.Row, "Cursor should be at expected row")

			if tt.checkViewportBound {
				// Verify cursor is within viewport bounds
				assert.GreaterOrEqual(t, model.cursor.Row, model.viewport.YOffset, "Cursor should be at or after viewport start")
				assert.Less(t, model.cursor.Row, model.viewport.YOffset+model.height, "Cursor should be within viewport")
			}
		})
	}
}

// Edge Cases Tests

func TestEmptyBuffer_Operations(t *testing.T) {
	tests := []struct {
		name    string
		command string
		mode    EditorMode
	}{
		{"Move left on empty buffer", "h", ModeNormal},
		{"Move right on empty buffer", "l", ModeNormal},
		{"Move down on empty buffer", "j", ModeNormal},
		{"Move up on empty buffer", "k", ModeNormal},
		{"Delete on empty buffer", "x", ModeNormal},
		{"Delete line on empty buffer", "dd", ModeNormal},
		{"Yank line on empty buffer", "yy", ModeNormal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			editor := NewEditor(WithContent(""))
			model := editor.(*editorModel)
			model.mode = tt.mode

			// This should not panic
			binding := model.registry.FindExact(tt.command, tt.mode)
			if binding != nil {
				assert.NotPanics(t, func() {
					binding.Command(model)
				}, "Operation should not panic on empty buffer")
			}

			// Cursor should remain at origin
			assert.Equal(t, 0, model.cursor.Row, "Cursor row should remain at 0")
			assert.Equal(t, 0, model.cursor.Col, "Cursor column should remain at 0")
		})
	}
}

func TestSingleCharBuffer_Operations(t *testing.T) {
	tests := []struct {
		name            string
		command         string
		mode            EditorMode
		expectedContent string
		expectedCursor  Cursor
	}{
		{
			name:            "Delete single char",
			command:         "x",
			mode:            ModeNormal,
			expectedContent: "",
			expectedCursor:  newCursor(0, 0),
		},
		{
			name:            "Move right from single char",
			command:         "l",
			mode:            ModeNormal,
			expectedContent: "a",
			expectedCursor:  newCursor(0, 0), // Can't move right past single char in normal mode
		},
		{
			name:            "Move left from single char",
			command:         "h",
			mode:            ModeNormal,
			expectedContent: "a",
			expectedCursor:  newCursor(0, 0), // Already at start
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			editor := NewEditor(WithContent("a"))
			model := editor.(*editorModel)
			model.mode = tt.mode
			model.cursor = newCursor(0, 0)

			binding := model.registry.FindExact(tt.command, tt.mode)
			require.NotNil(t, binding, "Command binding should exist")

			assert.NotPanics(t, func() {
				binding.Command(model)
			}, "Operation should not panic on single char buffer")

			assert.Equal(t, tt.expectedContent, model.buffer.text(), "Buffer content should match expected")
			assert.Equal(t, tt.expectedCursor, model.cursor, "Cursor should be at expected position")
		})
	}
}

func TestVeryLongLine_Rendering(t *testing.T) {
	// Create a line longer than typical viewport width
	longLine := strings.Repeat("abcdefghij", 20) // 200 characters
	editor := NewEditor(WithContent(longLine))
	model := editor.(*editorModel)
	model.width = 80
	model.height = 10
	model.viewport.Width = 80
	model.viewport.Height = 10

	// Position cursor at various points in the long line
	positions := []int{0, 50, 100, 150, 199}

	for _, pos := range positions {
		t.Run("Cursor at position "+string(rune('0'+pos/10)), func(t *testing.T) {
			model.cursor = newCursor(0, pos)

			// Should not panic when rendering
			assert.NotPanics(t, func() {
				view := model.View()
				assert.NotEmpty(t, view, "View should not be empty")
			}, "Rendering very long line should not panic")
		})
	}
}

func TestVeryLongLine_WithTabs(t *testing.T) {
	// Create a line with tabs that expands beyond viewport
	lineWithTabs := strings.Repeat("text\t", 30) // Each tab expands to 4 spaces
	editor := NewEditor(WithContent(lineWithTabs))
	model := editor.(*editorModel)
	model.width = 80
	model.height = 10
	model.viewport.Width = 80
	model.viewport.Height = 10

	// Should not panic when rendering
	assert.NotPanics(t, func() {
		view := model.View()
		assert.NotEmpty(t, view, "View should not be empty")
		assert.NotContains(t, view, "\t", "View should not contain raw tab characters")
	}, "Rendering very long line with tabs should not panic")

	// Move cursor across tabs
	model.cursor = newCursor(0, 10)
	assert.NotPanics(t, func() {
		moveCursorRight(model)
		moveCursorLeft(model)
	}, "Moving cursor in long line with tabs should not panic")
}
