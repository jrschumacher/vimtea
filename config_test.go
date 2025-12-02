package vimtea

import (
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/assert"
)

// TestWithDefaultSyntaxTheme verifies that the syntax theme is applied to the highlighter
func TestWithDefaultSyntaxTheme(t *testing.T) {
	testTheme := "monokai"
	editor := NewEditor(WithDefaultSyntaxTheme(testTheme))
	model := editor.(*editorModel)

	assert.NotNil(t, model.highlighter, "Syntax highlighter should be initialized")
	assert.Equal(t, testTheme, model.highlighter.syntaxTheme, "Theme should be set to the specified value")
}

// TestWithTextStyle verifies that the text style is stored correctly
func TestWithTextStyle(t *testing.T) {
	customStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF0000"))
	editor := NewEditor(WithTextStyle(customStyle))
	model := editor.(*editorModel)

	assert.Equal(t, customStyle, model.textStyle, "Text style should match the custom style")
}

// TestWithLineNumberStyle verifies that the line number style is applied
func TestWithLineNumberStyle(t *testing.T) {
	customStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#00FF00"))
	editor := NewEditor(WithLineNumberStyle(customStyle))
	model := editor.(*editorModel)

	assert.Equal(t, customStyle, model.lineNumberStyle, "Line number style should match the custom style")
}

// TestWithCurrentLineNumberStyle verifies that the current line number style is applied
func TestWithCurrentLineNumberStyle(t *testing.T) {
	customStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#0000FF")).Bold(true)
	editor := NewEditor(WithCurrentLineNumberStyle(customStyle))
	model := editor.(*editorModel)

	assert.Equal(t, customStyle, model.currentLineNumberStyle, "Current line number style should match the custom style")
}

// TestWithStatusStyle verifies that the status bar style is applied
func TestWithStatusStyle(t *testing.T) {
	customStyle := lipgloss.NewStyle().Background(lipgloss.Color("#FFFF00"))
	editor := NewEditor(WithStatusStyle(customStyle))
	model := editor.(*editorModel)

	assert.Equal(t, customStyle, model.statusStyle, "Status style should match the custom style")
}

// TestWithCursorStyle verifies that the cursor style is applied
func TestWithCursorStyle(t *testing.T) {
	customStyle := lipgloss.NewStyle().Background(lipgloss.Color("#FF00FF"))
	editor := NewEditor(WithCursorStyle(customStyle))
	model := editor.(*editorModel)

	assert.Equal(t, customStyle, model.cursorStyle, "Cursor style should match the custom style")
}

// TestWithCommandStyle verifies that the command line style is applied
func TestWithCommandStyle(t *testing.T) {
	customStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#00FFFF"))
	editor := NewEditor(WithCommandStyle(customStyle))
	model := editor.(*editorModel)

	assert.Equal(t, customStyle, model.commandStyle, "Command style should match the custom style")
}

// TestWithSelectedStyle verifies that the selection style is applied
func TestWithSelectedStyle(t *testing.T) {
	customStyle := lipgloss.NewStyle().Background(lipgloss.Color("#888888"))
	editor := NewEditor(WithSelectedStyle(customStyle))
	model := editor.(*editorModel)

	assert.Equal(t, customStyle, model.selectedStyle, "Selected style should match the custom style")
}

// TestWithBlinkInterval verifies that the blink interval is set correctly
func TestWithBlinkInterval(t *testing.T) {
	customInterval := 500 * time.Millisecond
	editor := NewEditor(WithBlinkInterval(customInterval))
	model := editor.(*editorModel)

	assert.Equal(t, customInterval, model.blinkInterval, "Blink interval should match the custom interval")
}

// TestToggleRelativeLineNumbers verifies that :zr toggles relative line numbers
func TestToggleRelativeLineNumbers(t *testing.T) {
	editor := NewEditor()
	model := editor.(*editorModel)

	// Verify initial state (should be false by default)
	assert.False(t, model.relativeNumbers, "Relative line numbers should be disabled by default")

	// Toggle on
	cmd := toggleRelativeLineNumbers(model)
	assert.NotNil(t, cmd, "Toggle command should return a status message command")

	// Execute the status message command
	msg := cmd()
	assert.Equal(t, statusMessageMsg("relative line numbers: on"), msg, "Status message should indicate relative numbers are on")
	assert.True(t, model.relativeNumbers, "Relative line numbers should be enabled after toggle")

	// Toggle off
	cmd = toggleRelativeLineNumbers(model)
	assert.NotNil(t, cmd, "Toggle command should return a status message command")

	// Execute the status message command
	msg = cmd()
	assert.Equal(t, statusMessageMsg("relative line numbers: off"), msg, "Status message should indicate relative numbers are off")
	assert.False(t, model.relativeNumbers, "Relative line numbers should be disabled after second toggle")
}

// TestClearBuffer verifies that :clear empties the buffer and resets the cursor
func TestClearBuffer(t *testing.T) {
	initialContent := "Line 1\nLine 2\nLine 3"
	editor := NewEditor(WithContent(initialContent))
	model := editor.(*editorModel)

	// Verify initial state
	assert.Equal(t, 3, model.buffer.lineCount(), "Buffer should have 3 lines initially")
	assert.Equal(t, "Line 1", model.buffer.Line(0), "First line should be 'Line 1'")

	// Move cursor to test position
	model.cursor.Row = 2
	model.cursor.Col = 5

	// Clear buffer
	cmd := clearBuffer(model)
	assert.NotNil(t, cmd, "Clear command should return a status message command")

	// Execute the status message command
	msg := cmd()
	assert.Equal(t, statusMessageMsg("buffer cleared"), msg, "Status message should indicate buffer was cleared")

	// Verify buffer is cleared
	assert.Equal(t, 1, model.buffer.lineCount(), "Buffer should have 1 empty line after clear")
	assert.Equal(t, "", model.buffer.Line(0), "First line should be empty after clear")

	// Verify cursor is reset
	assert.Equal(t, 0, model.cursor.Row, "Cursor row should be reset to 0")
	assert.Equal(t, 0, model.cursor.Col, "Cursor column should be reset to 0")
}

// TestResetEditor verifies that :reset restores the initial content
func TestResetEditor(t *testing.T) {
	initialContent := "Initial Line 1\nInitial Line 2"
	editor := NewEditor(WithContent(initialContent))
	model := editor.(*editorModel)

	// Verify initial state
	assert.Equal(t, initialContent, model.buffer.text(), "Buffer should contain initial content")

	// Modify the buffer
	model.buffer.setLine(0, "Modified Line 1")
	model.buffer.insertLine(1, "New Line")
	model.cursor.Row = 1
	model.cursor.Col = 5
	model.mode = ModeInsert
	model.yankBuffer = "test yank"
	model.commandBuffer = "test command"
	model.keySequence = []string{"d", "d"}
	model.desiredCol = 10

	// Verify buffer was modified
	assert.NotEqual(t, initialContent, model.buffer.text(), "Buffer should be modified")

	// Reset editor
	cmd := resetEditor(model)
	assert.NotNil(t, cmd, "Reset command should return a command")

	// Execute the reset command (which calls model.Reset())
	msg := cmd()
	assert.Equal(t, statusMessageMsg("Editor reset"), msg, "Status message should indicate editor was reset")

	// Verify buffer is restored to initial content
	assert.Equal(t, initialContent, model.buffer.text(), "Buffer should be restored to initial content")

	// Verify cursor is reset
	assert.Equal(t, 0, model.cursor.Row, "Cursor row should be reset to 0")
	assert.Equal(t, 0, model.cursor.Col, "Cursor column should be reset to 0")

	// Verify editor state is reset
	assert.Equal(t, ModeNormal, model.mode, "Mode should be reset to Normal")
	assert.Equal(t, "", model.yankBuffer, "Yank buffer should be cleared")
	assert.Equal(t, "", model.commandBuffer, "Command buffer should be cleared")
	assert.Empty(t, model.keySequence, "Key sequence should be cleared")
	assert.Equal(t, 0, model.desiredCol, "Desired column should be reset")
	assert.Equal(t, 1, model.countPrefix, "Count prefix should be reset to 1")
}

// TestToggleRelativeLineNumbersViaCommand verifies the command can be executed via command mode
func TestToggleRelativeLineNumbersViaCommand(t *testing.T) {
	editor := NewEditor()
	model := editor.(*editorModel)

	// Enter command mode
	model.mode = ModeCommand
	model.commandBuffer = "zr"

	// Execute command
	cmdMsg := CommandMsg{Command: "zr"}
	updated, cmd := model.Update(cmdMsg)
	model = updated.(*editorModel)

	// Verify command was executed
	assert.NotNil(t, cmd, "Command should return a tea.Cmd")
	assert.True(t, model.relativeNumbers, "Relative line numbers should be enabled")
	assert.Equal(t, ModeNormal, model.mode, "Mode should return to Normal after command execution")
	assert.Equal(t, "", model.commandBuffer, "Command buffer should be cleared")
}

// TestClearBufferViaCommand verifies the clear command can be executed via command mode
func TestClearBufferViaCommand(t *testing.T) {
	initialContent := "Test Line 1\nTest Line 2"
	editor := NewEditor(WithContent(initialContent))
	model := editor.(*editorModel)

	// Enter command mode
	model.mode = ModeCommand
	model.commandBuffer = "clear"

	// Execute command
	cmdMsg := CommandMsg{Command: "clear"}
	updated, cmd := model.Update(cmdMsg)
	model = updated.(*editorModel)

	// Verify command was executed
	assert.NotNil(t, cmd, "Command should return a tea.Cmd")
	assert.Equal(t, 1, model.buffer.lineCount(), "Buffer should have 1 empty line")
	assert.Equal(t, "", model.buffer.Line(0), "Line should be empty")
	assert.Equal(t, 0, model.cursor.Row, "Cursor should be at row 0")
	assert.Equal(t, 0, model.cursor.Col, "Cursor should be at column 0")
	assert.Equal(t, ModeNormal, model.mode, "Mode should return to Normal")
}

// TestResetEditorViaCommand verifies the reset command can be executed via command mode
func TestResetEditorViaCommand(t *testing.T) {
	initialContent := "Original Content"
	editor := NewEditor(WithContent(initialContent))
	model := editor.(*editorModel)

	// Modify the buffer
	model.buffer.setLine(0, "Modified Content")

	// Enter command mode
	model.mode = ModeCommand
	model.commandBuffer = "reset"

	// Execute command
	cmdMsg := CommandMsg{Command: "reset"}
	updated, cmd := model.Update(cmdMsg)
	model = updated.(*editorModel)

	// Verify command was executed
	assert.NotNil(t, cmd, "Command should return a tea.Cmd")
	assert.Equal(t, initialContent, model.buffer.text(), "Buffer should be restored to initial content")
	assert.Equal(t, ModeNormal, model.mode, "Mode should return to Normal")
}

// TestMultipleStyleOptions verifies that multiple style options can be applied together
func TestMultipleStyleOptions(t *testing.T) {
	textStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF0000"))
	lineNumberStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#00FF00"))
	cursorStyle := lipgloss.NewStyle().Background(lipgloss.Color("#0000FF"))
	statusStyle := lipgloss.NewStyle().Background(lipgloss.Color("#FFFF00"))

	editor := NewEditor(
		WithTextStyle(textStyle),
		WithLineNumberStyle(lineNumberStyle),
		WithCursorStyle(cursorStyle),
		WithStatusStyle(statusStyle),
	)
	model := editor.(*editorModel)

	assert.Equal(t, textStyle, model.textStyle, "Text style should be applied")
	assert.Equal(t, lineNumberStyle, model.lineNumberStyle, "Line number style should be applied")
	assert.Equal(t, cursorStyle, model.cursorStyle, "Cursor style should be applied")
	assert.Equal(t, statusStyle, model.statusStyle, "Status style should be applied")
}

// TestDefaultSyntaxThemeWithFileName verifies that both theme and filename can be set
func TestDefaultSyntaxThemeWithFileName(t *testing.T) {
	testTheme := "dracula"
	testFileName := "test.go"

	editor := NewEditor(
		WithDefaultSyntaxTheme(testTheme),
		WithFileName(testFileName),
	)
	model := editor.(*editorModel)

	assert.NotNil(t, model.highlighter, "Syntax highlighter should be initialized")
	assert.Equal(t, testTheme, model.highlighter.syntaxTheme, "Theme should be set correctly")
	assert.Equal(t, testFileName, model.highlighter.filename, "Filename should be set correctly")
}

// TestBlinkIntervalEdgeCases verifies edge cases for blink interval
func TestBlinkIntervalEdgeCases(t *testing.T) {
	// Test with very short interval
	shortInterval := 10 * time.Millisecond
	editor := NewEditor(WithBlinkInterval(shortInterval))
	model := editor.(*editorModel)
	assert.Equal(t, shortInterval, model.blinkInterval, "Short blink interval should be set correctly")

	// Test with very long interval
	longInterval := 10 * time.Second
	editor = NewEditor(WithBlinkInterval(longInterval))
	model = editor.(*editorModel)
	assert.Equal(t, longInterval, model.blinkInterval, "Long blink interval should be set correctly")

	// Test with zero interval
	zeroInterval := 0 * time.Second
	editor = NewEditor(WithBlinkInterval(zeroInterval))
	model = editor.(*editorModel)
	assert.Equal(t, zeroInterval, model.blinkInterval, "Zero blink interval should be set correctly")
}

// TestClearBufferPreservesUndoHistory verifies that clear buffer saves undo state
func TestClearBufferPreservesUndoHistory(t *testing.T) {
	initialContent := "Line 1\nLine 2\nLine 3"
	editor := NewEditor(WithContent(initialContent))
	model := editor.(*editorModel)

	// Clear buffer
	clearBuffer(model)

	// Verify buffer is cleared
	assert.Equal(t, 1, model.buffer.lineCount(), "Buffer should have 1 empty line")
	assert.Equal(t, "", model.buffer.Line(0), "Line should be empty")

	// Undo the clear operation
	undoCmd := model.buffer.undo(model.cursor)
	assert.NotNil(t, undoCmd, "Undo command should be returned")

	// Execute the undo command
	msg := undoCmd()
	undoMsg := msg.(UndoRedoMsg)
	assert.True(t, undoMsg.Success, "Undo should succeed")

	// Verify buffer is restored
	assert.Equal(t, 3, model.buffer.lineCount(), "Buffer should have 3 lines after undo")
	assert.Equal(t, "Line 1", model.buffer.Line(0), "First line should be restored")
}

// TestStyleOptionsDefaults verifies that default styles are set when options are not provided
func TestStyleOptionsDefaults(t *testing.T) {
	editor := NewEditor()
	model := editor.(*editorModel)

	// Verify default styles are not nil
	assert.NotNil(t, model.textStyle, "Default text style should be set")
	assert.NotNil(t, model.lineNumberStyle, "Default line number style should be set")
	assert.NotNil(t, model.currentLineNumberStyle, "Default current line number style should be set")
	assert.NotNil(t, model.statusStyle, "Default status style should be set")
	assert.NotNil(t, model.cursorStyle, "Default cursor style should be set")
	assert.NotNil(t, model.commandStyle, "Default command style should be set")
	assert.NotNil(t, model.selectedStyle, "Default selected style should be set")
}

// TestResetEditorWithEmptyInitialContent verifies reset works with empty initial content
func TestResetEditorWithEmptyInitialContent(t *testing.T) {
	editor := NewEditor(WithContent(""))
	model := editor.(*editorModel)

	// Add some content
	model.buffer.setLine(0, "Added content")
	assert.Equal(t, "Added content", model.buffer.text(), "Buffer should contain added content")

	// Reset
	cmd := resetEditor(model)
	assert.NotNil(t, cmd, "Reset command should return a command")

	// Verify buffer is empty again
	assert.Equal(t, "", model.buffer.text(), "Buffer should be empty after reset")
}
