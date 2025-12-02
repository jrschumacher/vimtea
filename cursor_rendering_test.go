package vimtea

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// ============================================================================
// Cursor Rendering Tests
// ============================================================================

func TestRenderCursor_NormalMode(t *testing.T) {
	editor := NewEditor(WithContent("Hello"))
	model := editor.(*editorModel)

	// Normal mode should use cursorStyle
	model.mode = ModeNormal
	model.cursorBlink = true

	result := model.renderCursor("A")

	// The cursorStyle is applied via lipgloss
	// We just verify that the character is present and the function doesn't panic
	assert.Contains(t, result, "A", "Cursor should contain the character")
	// In a real terminal, this would have ANSI codes, but in tests it may not
	// The important thing is that renderCursor is called with the right mode logic
}

func TestRenderCursor_InsertMode(t *testing.T) {
	editor := NewEditor(WithContent("Hello"))
	model := editor.(*editorModel)

	// Insert mode should use underline style
	model.mode = ModeInsert
	model.cursorBlink = true

	result := model.renderCursor("B")

	// The underline style is applied via lipgloss
	assert.Contains(t, result, "B", "Cursor should contain the character")
	// In insert mode, lipgloss underline is applied which may add ANSI codes
	// The important thing is that the mode is checked correctly
}

func TestRenderCursor_CommandMode(t *testing.T) {
	editor := NewEditor(WithContent("Hello"))
	model := editor.(*editorModel)

	// Command mode should return char without special styling
	model.mode = ModeCommand
	model.cursorBlink = true

	result := model.renderCursor("C")

	assert.Equal(t, "C", result, "Command mode should return character without styling")
}

func TestRenderCursor_BlinkOff(t *testing.T) {
	editor := NewEditor(WithContent("Hello"))
	model := editor.(*editorModel)

	// When cursorBlink is false, should return char without styling
	model.mode = ModeNormal
	model.cursorBlink = false

	result := model.renderCursor("D")

	assert.Equal(t, "D", result, "When cursorBlink is false, should return character without styling")
}

// ============================================================================
// Regular Cursor Line Rendering Tests
// ============================================================================

func TestRenderRegularCursorLine_Basic(t *testing.T) {
	editor := NewEditor(WithContent("Hello World"))
	model := editor.(*editorModel)

	model.mode = ModeNormal
	model.cursor = newCursor(0, 6) // Cursor on 'W'
	model.cursorBlink = true

	result := model.renderRegularCursorLine("Hello World")

	// Should contain the text with cursor styling on 'W'
	assert.Contains(t, result, "Hello ", "Should contain text before cursor")
	assert.Contains(t, result, "orld", "Should contain text after cursor")
}

func TestRenderRegularCursorLine_WithTabs(t *testing.T) {
	editor := NewEditor(WithContent("Hello\tWorld"))
	model := editor.(*editorModel)

	model.mode = ModeNormal
	model.cursor = newCursor(0, 0) // Cursor on 'H'
	model.cursorBlink = true

	result := model.renderRegularCursorLine("Hello\tWorld")

	// Tabs should expand correctly
	// Cursor on 'H', then tab should expand after "Hello"
	assert.Contains(t, result, "ello", "Should contain text after cursor")
	assert.Contains(t, result, "World", "Should contain text after tab")
}

func TestRenderRegularCursorLine_CursorOnTab(t *testing.T) {
	editor := NewEditor(WithContent("Hello\tWorld"))
	model := editor.(*editorModel)

	model.mode = ModeNormal
	model.cursor = newCursor(0, 5) // Cursor on tab character
	model.cursorBlink = true

	result := model.renderRegularCursorLine("Hello\tWorld")

	// Tab character under cursor should show first space highlighted
	assert.Contains(t, result, "Hello", "Should contain text before tab")
	// The tab should be rendered as spaces with first space highlighted
	assert.Contains(t, result, "World", "Should contain text after tab")
}

func TestRenderRegularCursorLine_CursorAtEnd(t *testing.T) {
	editor := NewEditor(WithContent("Hello"))
	model := editor.(*editorModel)

	model.mode = ModeNormal
	model.cursor = newCursor(0, 5) // Cursor past last char
	model.cursorBlink = true

	result := model.renderRegularCursorLine("Hello")

	// Cursor at end should show a space
	assert.Contains(t, result, "Hello", "Should contain the text")
	// The cursor should render a space at the end
}

func TestRenderRegularCursorLine_EmptyLine(t *testing.T) {
	editor := NewEditor(WithContent(""))
	model := editor.(*editorModel)

	model.mode = ModeNormal
	model.cursor = newCursor(0, 0) // Cursor at col 0 on empty line
	model.cursorBlink = true

	result := model.renderRegularCursorLine("")

	// Empty line with cursor should just render cursor on space
	assert.NotEmpty(t, result, "Should render cursor even on empty line")
}

// ============================================================================
// Backspace Handling Tests
// ============================================================================

func TestInsertBackspace_MiddleOfLine(t *testing.T) {
	editor := NewEditor(WithContent("Hello World"))
	model := editor.(*editorModel)

	model.mode = ModeInsert
	model.cursor = newCursor(0, 6) // After "Hello "

	handleInsertBackspace(model)

	assert.Equal(t, "HelloWorld", model.buffer.text(), "Should delete space")
	assert.Equal(t, 5, model.cursor.Col, "Cursor should move left by 1")
}

func TestInsertBackspace_StartOfLine(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2"))
	model := editor.(*editorModel)

	model.mode = ModeInsert
	model.cursor = newCursor(1, 0) // Start of "Line 2"

	handleInsertBackspace(model)

	assert.Equal(t, "Line 1Line 2", model.buffer.text(), "Should join lines")
	assert.Equal(t, 0, model.cursor.Row, "Cursor should move to previous line")
	assert.Equal(t, 6, model.cursor.Col, "Cursor should be at end of previous line")
}

func TestInsertBackspace_EmptyLine(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\n\nLine 3"))
	model := editor.(*editorModel)

	model.mode = ModeInsert
	model.cursor = newCursor(2, 0) // Start of "Line 3"

	handleInsertBackspace(model)

	// Should join with empty line above (delete the empty line)
	assert.Equal(t, "Line 1\nLine 3", model.buffer.text(), "Should delete empty line")
	assert.Equal(t, 1, model.cursor.Row, "Cursor should move to previous line")
	assert.Equal(t, 0, model.cursor.Col, "Cursor should be at end of previous empty line")
}

func TestInsertBackspace_FirstLine(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2"))
	model := editor.(*editorModel)

	model.mode = ModeInsert
	model.cursor = newCursor(0, 0) // Start of first line

	handleInsertBackspace(model)

	// No-op at start of buffer
	assert.Equal(t, "Line 1\nLine 2", model.buffer.text(), "Should not modify buffer")
	assert.Equal(t, 0, model.cursor.Row, "Cursor should stay at row 0")
	assert.Equal(t, 0, model.cursor.Col, "Cursor should stay at col 0")
}

func TestInsertBackspace_AfterTab(t *testing.T) {
	editor := NewEditor(WithContent("Hello\tWorld"))
	model := editor.(*editorModel)

	model.mode = ModeInsert
	model.cursor = newCursor(0, 6) // After the tab

	handleInsertBackspace(model)

	// Tab should be deleted as a single character
	assert.Equal(t, "HelloWorld", model.buffer.text(), "Tab should be deleted")
	assert.Equal(t, 5, model.cursor.Col, "Cursor should move to position before tab")
}

// ============================================================================
// Edge Case Tests
// ============================================================================

func TestRenderRegularCursorLine_TabsBeforeAndAfterCursor(t *testing.T) {
	editor := NewEditor(WithContent("\tHello\tWorld"))
	model := editor.(*editorModel)

	model.mode = ModeNormal
	model.cursor = newCursor(0, 6) // Between the two tabs
	model.cursorBlink = true

	result := model.renderRegularCursorLine("\tHello\tWorld")

	// Both tabs should expand correctly
	assert.Contains(t, result, "Hello", "Should contain text between tabs")
}

func TestRenderRegularCursorLine_CursorOnFirstChar(t *testing.T) {
	editor := NewEditor(WithContent("ABC"))
	model := editor.(*editorModel)

	model.mode = ModeNormal
	model.cursor = newCursor(0, 0) // On 'A'
	model.cursorBlink = true

	result := model.renderRegularCursorLine("ABC")

	assert.Contains(t, result, "BC", "Should contain text after cursor")
}

func TestRenderRegularCursorLine_CursorOnLastChar(t *testing.T) {
	editor := NewEditor(WithContent("ABC"))
	model := editor.(*editorModel)

	model.mode = ModeNormal
	model.cursor = newCursor(0, 2) // On 'C'
	model.cursorBlink = true

	result := model.renderRegularCursorLine("ABC")

	assert.Contains(t, result, "AB", "Should contain text before cursor")
}

func TestInsertBackspace_MultipleBackspaces(t *testing.T) {
	editor := NewEditor(WithContent("Hello"))
	model := editor.(*editorModel)

	model.mode = ModeInsert
	model.cursor = newCursor(0, 5) // After "Hello"

	// Delete 3 characters
	handleInsertBackspace(model)
	handleInsertBackspace(model)
	handleInsertBackspace(model)

	assert.Equal(t, "He", model.buffer.text(), "Should delete 3 characters")
	assert.Equal(t, 2, model.cursor.Col, "Cursor should be at position 2")
}

func TestInsertBackspace_JoinMultipleLinesSequentially(t *testing.T) {
	editor := NewEditor(WithContent("A\nB\nC"))
	model := editor.(*editorModel)

	model.mode = ModeInsert

	// Start at beginning of line 2 (B)
	model.cursor = newCursor(1, 0)
	handleInsertBackspace(model)
	assert.Equal(t, "AB\nC", model.buffer.text(), "First backspace should join A and B")
	assert.Equal(t, 0, model.cursor.Row, "Cursor should be on first line")
	assert.Equal(t, 1, model.cursor.Col, "Cursor should be after A")

	// Now at position after "A", move to next line
	model.cursor = newCursor(1, 0)
	handleInsertBackspace(model)
	assert.Equal(t, "ABC", model.buffer.text(), "Second backspace should join all lines")
	assert.Equal(t, 0, model.cursor.Row, "Cursor should be on first line")
	assert.Equal(t, 2, model.cursor.Col, "Cursor should be after AB")
}

// ============================================================================
// Visual Mode Cursor Rendering Tests (for completeness)
// ============================================================================

func TestRenderCursor_VisualMode(t *testing.T) {
	editor := NewEditor(WithContent("Hello"))
	model := editor.(*editorModel)

	// Visual mode should use cursorStyle (falls through to default)
	model.mode = ModeVisual
	model.cursorBlink = true

	result := model.renderCursor("V")

	// Should use the default cursor style
	assert.Contains(t, result, "V", "Cursor should contain the character")
	// Visual mode falls through to default case and uses cursorStyle
}
