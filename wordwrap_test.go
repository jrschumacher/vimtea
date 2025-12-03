package vimtea

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWordWrapEnabled(t *testing.T) {
	editor := NewEditor(
		WithContent("Hello, World!"),
		WithWordWrap(true),
	)

	model := editor.(*editorModel)
	assert.True(t, model.wordWrap, "Word wrap should be enabled")
}

func TestWordWrapDisabledByDefault(t *testing.T) {
	editor := NewEditor(
		WithContent("Hello, World!"),
	)

	model := editor.(*editorModel)
	assert.False(t, model.wordWrap, "Word wrap should be disabled by default")
}

func TestWordWrapWidth(t *testing.T) {
	editor := NewEditor(
		WithContent("Hello, World!"),
		WithWordWrap(true),
		WithWrapWidth(40),
	)

	model := editor.(*editorModel)
	assert.Equal(t, 40, model.wrapWidth)
}

func TestWrapMapBuiltOnResize(t *testing.T) {
	// Create a long line that will wrap
	longLine := strings.Repeat("a", 100)
	editor := NewEditor(
		WithContent(longLine),
		WithWordWrap(true),
	)

	model := editor.(*editorModel)

	// Set size to trigger wrap map build
	model.SetSize(40, 20)

	// Verify wrap map was built
	assert.NotNil(t, model.wrapMap)
	assert.Equal(t, 1, len(model.wrapMap), "Should have one entry for one line")

	// With width of 40 and line gutter of 5, effective width is 35
	// 100 chars at 35 width = ~3 screen lines
	assert.Greater(t, model.wrapMap[0].ScreenLines, 1, "Long line should wrap")
}

func TestCursorMovementWithWrap(t *testing.T) {
	// Create content that will wrap
	longLine := strings.Repeat("a", 100)
	editor := NewEditor(
		WithContent(longLine + "\nShort"),
		WithWordWrap(true),
	)

	model := editor.(*editorModel)
	model.SetSize(40, 20)

	// Start at first buffer line, first column
	assert.Equal(t, 0, model.cursor.Row)
	assert.Equal(t, 0, model.cursor.Col)

	// Move down - should stay in same buffer line but move to next screen row
	moveCursorDown(model)

	// With wrap enabled, we should still be in buffer line 0
	// but at a position in the second wrap segment
	assert.Equal(t, 0, model.cursor.Row, "Should still be on first buffer line")
	assert.Greater(t, model.cursor.Col, 0, "Column should have moved forward")
}

func TestWrapMapRebuiltOnInsert(t *testing.T) {
	editor := NewEditor(
		WithContent("Hello"),
		WithWordWrap(true),
	)

	model := editor.(*editorModel)
	model.SetSize(20, 10)

	// Get initial wrap info
	initialScreenLines := model.wrapMap[0].ScreenLines

	// Insert many characters to cause a wrap
	model.mode = ModeInsert
	for i := 0; i < 30; i++ {
		insertCharacter(model, "x")
	}

	// Wrap map should be rebuilt and show more screen lines
	assert.Greater(t, model.wrapMap[0].ScreenLines, initialScreenLines,
		"Line should wrap after inserting many characters")
}

func TestWrapMapRebuiltOnDelete(t *testing.T) {
	longLine := strings.Repeat("a", 100)
	editor := NewEditor(
		WithContent(longLine),
		WithWordWrap(true),
	)

	model := editor.(*editorModel)
	model.SetSize(40, 20)

	// Get initial wrap info
	initialScreenLines := model.wrapMap[0].ScreenLines
	require.Greater(t, initialScreenLines, 1, "Line should initially wrap")

	// Delete the line
	deleteLine(model)

	// Now we should have an empty buffer with one line
	assert.Equal(t, 1, model.buffer.lineCount())
	assert.Equal(t, 1, model.wrapMap[0].ScreenLines, "Empty line should not wrap")
}

func TestWrapWithTabs(t *testing.T) {
	// Tab followed by text
	editor := NewEditor(
		WithContent("\tHello, World! This is a test of tab handling."),
		WithWordWrap(true),
	)

	model := editor.(*editorModel)
	model.SetSize(30, 10)

	// Should have wrap map built
	assert.NotNil(t, model.wrapMap)
	assert.Equal(t, 1, len(model.wrapMap))
}

func TestViewportScrollingWithWrap(t *testing.T) {
	// Create multiple long lines that will wrap
	var lines []string
	for i := 0; i < 5; i++ {
		lines = append(lines, strings.Repeat("a", 100))
	}
	content := strings.Join(lines, "\n")

	editor := NewEditor(
		WithContent(content),
		WithWordWrap(true),
	)

	model := editor.(*editorModel)
	model.SetSize(40, 10) // Small viewport

	// Total screen lines should be more than viewport height
	totalLines := totalScreenLines(model.wrapMap)
	assert.Greater(t, totalLines, 10, "Total screen lines should exceed viewport")

	// Move cursor to last line
	for i := 0; i < totalLines-1; i++ {
		moveCursorDown(model)
	}

	// Viewport should have scrolled
	assert.Greater(t, model.viewport.YOffset, 0, "Viewport should have scrolled")
}

func TestBufferToScreenConversion(t *testing.T) {
	longLine := strings.Repeat("a", 100)
	editor := NewEditor(
		WithContent(longLine + "\nShort"),
		WithWordWrap(true),
	)

	model := editor.(*editorModel)
	model.SetSize(40, 20)

	// Position at start of first line
	screen := bufferToScreen(BufferPos{Row: 0, Col: 0}, model.wrapMap, model.buffer, tabWidth)
	assert.Equal(t, 0, screen.Row)
	assert.Equal(t, 0, screen.Col)

	// Position at start of second buffer line should be after all wrap segments of first line
	screen = bufferToScreen(BufferPos{Row: 1, Col: 0}, model.wrapMap, model.buffer, tabWidth)
	assert.Equal(t, model.wrapMap[0].ScreenLines, screen.Row,
		"Second buffer line should start after all wrap segments of first line")
}

func TestScreenToBufferConversion(t *testing.T) {
	longLine := strings.Repeat("a", 100)
	editor := NewEditor(
		WithContent(longLine + "\nShort"),
		WithWordWrap(true),
	)

	model := editor.(*editorModel)
	model.SetSize(40, 20)

	// Screen row 0 should map to buffer row 0
	buf := screenToBuffer(ScreenPos{Row: 0, Col: 0}, model.wrapMap, model.buffer, tabWidth)
	assert.Equal(t, 0, buf.Row)
	assert.Equal(t, 0, buf.Col)

	// Screen row after first line's wraps should map to buffer row 1
	screenRowForLine2 := model.wrapMap[0].ScreenLines
	buf = screenToBuffer(ScreenPos{Row: screenRowForLine2, Col: 0}, model.wrapMap, model.buffer, tabWidth)
	assert.Equal(t, 1, buf.Row)
	assert.Equal(t, 0, buf.Col)
}

func TestWrapWithEmptyLines(t *testing.T) {
	content := "Line 1\n\nLine 3"
	editor := NewEditor(
		WithContent(content),
		WithWordWrap(true),
	)

	model := editor.(*editorModel)
	model.SetSize(40, 10)

	// Should have 3 entries in wrap map
	assert.Equal(t, 3, len(model.wrapMap))

	// Empty line should have 1 screen line
	assert.Equal(t, 1, model.wrapMap[1].ScreenLines, "Empty line should have 1 screen line")
}

func TestNoWrapWhenDisabled(t *testing.T) {
	longLine := strings.Repeat("a", 100)
	editor := NewEditor(
		WithContent(longLine),
		WithWordWrap(false), // Explicitly disabled
	)

	model := editor.(*editorModel)
	model.SetSize(40, 20)

	// Wrap map should be nil or empty when wrap is disabled
	assert.Nil(t, model.wrapMap, "Wrap map should be nil when wrap is disabled")
}

func TestWrapUndoRedo(t *testing.T) {
	editor := NewEditor(
		WithContent("Hello"),
		WithWordWrap(true),
	)

	model := editor.(*editorModel)
	model.SetSize(20, 10)

	// Initial state - "Hello" should not wrap at width 15 (20 - 5 for gutter)
	initialScreenLines := model.wrapMap[0].ScreenLines
	assert.Equal(t, 1, initialScreenLines, "Initial content should not wrap")

	// Delete the line (which saves undo state before deletion)
	deleteLine(model)

	// Now we have an empty line
	assert.Equal(t, 1, model.buffer.lineCount())
	assert.Equal(t, "", model.buffer.Line(0))

	// Undo - should restore "Hello"
	cmd := undo(model)
	if cmd != nil {
		msg := cmd()
		if undoMsg, ok := msg.(UndoRedoMsg); ok {
			// Simulate what Update does
			if undoMsg.Success {
				model.cursor = undoMsg.NewCursor
				if model.wordWrap {
					model.rebuildWrapMap()
				}
			}
		}
	}

	// After undo, we should be back to "Hello"
	assert.Equal(t, "Hello", model.buffer.Line(0), "Should restore original content")
	assert.Equal(t, 1, model.wrapMap[0].ScreenLines, "Restored line should not wrap")
}

// Test to verify key bindings work correctly in tea.Model interface
func TestWordWrapWithKeyMsg(t *testing.T) {
	longLine := strings.Repeat("a", 100)
	editor := NewEditor(
		WithContent(longLine + "\nShort"),
		WithWordWrap(true),
	)

	model := editor.(*editorModel)
	model.SetSize(40, 20)

	// Test 'j' key for moving down
	initialRow := model.cursor.Row
	initialCol := model.cursor.Col

	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})

	// With word wrap, 'j' should move down one screen row
	// which means staying in the same buffer line but moving column
	assert.Equal(t, 0, model.cursor.Row, "Should still be on first buffer line")

	// 'k' should move back up
	model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})
	assert.Equal(t, initialRow, model.cursor.Row)
	assert.Equal(t, initialCol, model.cursor.Col)
}
