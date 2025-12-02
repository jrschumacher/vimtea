package vimtea

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCommandExecution(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Test yank line command (find binding in registry)
	binding := model.registry.FindExact("yy", ModeNormal)
	require.NotNil(t, binding, "Binding for 'yy' not found")

	model.cursor = newCursor(1, 0)
	binding.Command(model)

	assert.Contains(t, model.yankBuffer, "Line 2", "yankLine should set yankBuffer to contain 'Line 2'")

	// Test delete line command
	deleteBinding := model.registry.FindExact("dd", ModeNormal)
	require.NotNil(t, deleteBinding, "Binding for 'dd' not found")

	model.cursor = newCursor(1, 0)
	deleteBinding.Command(model)

	assert.Equal(t, 2, model.buffer.lineCount(), "deleteLine should remove a line")
	assert.Equal(t, "Line 3", model.buffer.Line(1), "After deletion, line 1 should be 'Line 3'")
}

func TestPasteCommands(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Set up yankBuffer
	model.yankBuffer = "Yanked content"

	// Test paste after command
	pasteAfterBinding := model.registry.FindExact("p", ModeNormal)
	require.NotNil(t, pasteAfterBinding, "Binding for 'p' not found")

	model.cursor = newCursor(0, 5)
	pasteAfterBinding.Command(model)

	expectedContent := "Line 1Yanked content\nLine 2\nLine 3"
	assert.Equal(t, expectedContent, model.buffer.text(), "pasteAfter should insert at cursor position")

	// Test paste before command
	pasteBeforeBinding := model.registry.FindExact("P", ModeNormal)
	require.NotNil(t, pasteBeforeBinding, "Binding for 'P' not found")

	// Reset buffer
	model.buffer.lines = []string{"Line 1", "Line 2", "Line 3"}
	model.cursor = newCursor(0, 5)
	pasteBeforeBinding.Command(model)

	expectedContent = "Line Yanked content1\nLine 2\nLine 3"
	assert.Equal(t, expectedContent, model.buffer.text(), "pasteBefore should insert at cursor position")

	// Test line-wise paste
	// Reset buffer
	model.buffer.lines = []string{"Line 1", "Line 2", "Line 3"}
	model.yankBuffer = "\nYanked line"
	model.cursor = newCursor(1, 0)
	pasteAfterBinding.Command(model)

	expectedContent = "Line 1\nLine 2\nYanked line\nLine 3"
	assert.Equal(t, expectedContent, model.buffer.text(), "pasteAfter with line-wise content should insert as new line")
}

func TestInsertModeCommands(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2"))
	model := editor.(*editorModel)

	// Test insert at beginning of line (I command)
	insertStartBinding := model.registry.FindExact("I", ModeNormal)
	require.NotNil(t, insertStartBinding, "Binding for 'I' not found")

	model.cursor = newCursor(1, 2)
	insertStartBinding.Command(model)

	assert.Equal(t, 0, model.cursor.Col, "I command should move cursor to col 0")
	assert.Equal(t, ModeInsert, model.mode, "I command should switch to insert mode")

	// Test insert at end of line (A command)
	appendEndBinding := model.registry.FindExact("A", ModeNormal)
	require.NotNil(t, appendEndBinding, "Binding for 'A' not found")

	model.mode = ModeNormal
	model.cursor = newCursor(1, 2)
	appendEndBinding.Command(model)

	assert.Equal(t, 6, model.cursor.Col, "A command should move cursor to end of line")
	assert.Equal(t, ModeInsert, model.mode, "A command should switch to insert mode")

	// Test insert new line below (o command)
	openBelowBinding := model.registry.FindExact("o", ModeNormal)
	require.NotNil(t, openBelowBinding, "Binding for 'o' not found")

	model.mode = ModeNormal
	model.cursor = newCursor(0, 0)
	openBelowBinding.Command(model)

	assert.Equal(t, 3, model.buffer.lineCount(), "o command should add a new line")
	assert.Equal(t, 1, model.cursor.Row, "o command should position cursor at new line row")
	assert.Equal(t, 0, model.cursor.Col, "o command should position cursor at start of new line")
}

func TestCursorMovementCommands(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Test move down (j)
	downBinding := model.registry.FindExact("j", ModeNormal)
	require.NotNil(t, downBinding, "Binding for 'j' not found")

	model.cursor = newCursor(0, 0)
	downBinding.Command(model)

	assert.Equal(t, 1, model.cursor.Row, "j command should increase row by 1")

	// Test move up (k)
	upBinding := model.registry.FindExact("k", ModeNormal)
	require.NotNil(t, upBinding, "Binding for 'k' not found")

	upBinding.Command(model)

	assert.Equal(t, 0, model.cursor.Row, "k command should decrease row by 1")

	// Test move right (l)
	rightBinding := model.registry.FindExact("l", ModeNormal)
	require.NotNil(t, rightBinding, "Binding for 'l' not found")

	rightBinding.Command(model)

	assert.Equal(t, 1, model.cursor.Col, "l command should increase col by 1")

	// Test move left (h)
	leftBinding := model.registry.FindExact("h", ModeNormal)
	require.NotNil(t, leftBinding, "Binding for 'h' not found")

	leftBinding.Command(model)

	assert.Equal(t, 0, model.cursor.Col, "h command should decrease col by 1")
}

func TestWrappedMovementCommands(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Test move to beginning of line (0)
	startBinding := model.registry.FindExact("0", ModeNormal)
	require.NotNil(t, startBinding, "Binding for '0' not found")

	model.cursor = newCursor(1, 3)
	startBinding.Command(model)

	assert.Equal(t, 0, model.cursor.Col, "0 command should set col to 0")

	// Test move to end of line ($)
	endBinding := model.registry.FindExact("$", ModeNormal)
	require.NotNil(t, endBinding, "Binding for '$' not found")

	endBinding.Command(model)

	assert.Equal(t, 5, model.cursor.Col, "$ command should move to end of line")

	// Test space (advance cursor)
	spaceBinding := model.registry.FindExact(" ", ModeNormal)
	require.NotNil(t, spaceBinding, "Binding for space not found")

	// Position cursor at second-to-last position of first line
	model.cursor = newCursor(0, 4)
	spaceBinding.Command(model)

	// Should move to last column
	assert.Equal(t, 5, model.cursor.Col, "Space should move right by 1")

	// One more space should wrap to next line
	spaceBinding.Command(model)

	assert.Equal(t, 1, model.cursor.Row, "Space at end of line should wrap to next line (row)")
	assert.Equal(t, 0, model.cursor.Col, "Space at end of line should wrap to col 0")
}

func TestJumpCommands(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3\nLine 4\nLine 5"))
	model := editor.(*editorModel)

	// Test move to first line (gg)
	startDocBinding := model.registry.FindExact("gg", ModeNormal)
	require.NotNil(t, startDocBinding, "Binding for 'gg' not found")

	model.cursor = newCursor(3, 0)
	startDocBinding.Command(model)

	assert.Equal(t, 0, model.cursor.Row, "gg command should set row to 0")

	// Test move to last line (G)
	endDocBinding := model.registry.FindExact("G", ModeNormal)
	require.NotNil(t, endDocBinding, "Binding for 'G' not found")

	endDocBinding.Command(model)

	assert.Equal(t, 4, model.cursor.Row, "G command should move to last line (4)")
}

func TestCommandLineCommands(t *testing.T) {
	editor := NewEditor()
	model := editor.(*editorModel)

	// Register test command
	cmdExecuted := false
	model.commands.Register("test", func(m *editorModel) tea.Cmd {
		cmdExecuted = true
		return nil
	})

	// Set up command mode
	model.mode = ModeCommand
	model.commandBuffer = "test"

	// Get the execute command binding
	execBinding := model.registry.FindExact("enter", ModeCommand)
	require.NotNil(t, execBinding, "Binding for 'enter' in command mode not found")

	cmd := execBinding.Command(model)
	model.Update(cmd())

	assert.True(t, cmdExecuted, "Command execution should run registered command")
	assert.Equal(t, ModeNormal, model.mode, "After command execution, mode should be Normal")
}

// ============================================================================
// Visual Selection Tests - Critical for word wrap support
// ============================================================================

func TestVisualModeEntry(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Test entering character-wise visual mode (v)
	visualBinding := model.registry.FindExact("v", ModeNormal)
	require.NotNil(t, visualBinding, "Binding for 'v' not found")

	model.cursor = newCursor(1, 2)
	visualBinding.Command(model)

	assert.Equal(t, ModeVisual, model.mode, "v command should enter visual mode")
	assert.Equal(t, 1, model.visualStart.Row, "Visual start row should match cursor row")
	assert.Equal(t, 2, model.visualStart.Col, "Visual start col should match cursor col")
	assert.False(t, model.isVisualLine, "v command should NOT be line-wise visual")
}

func TestVisualLineModeEntry(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Test entering line-wise visual mode (V)
	visualLineBinding := model.registry.FindExact("V", ModeNormal)
	require.NotNil(t, visualLineBinding, "Binding for 'V' not found")

	model.cursor = newCursor(1, 3)
	visualLineBinding.Command(model)

	assert.Equal(t, ModeVisual, model.mode, "V command should enter visual mode")
	assert.Equal(t, 1, model.visualStart.Row, "Visual start row should match cursor row")
	assert.Equal(t, 0, model.visualStart.Col, "V command should set visual start col to 0")
	assert.True(t, model.isVisualLine, "V command SHOULD be line-wise visual")
}

func TestVisualModeExit(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Enter visual mode first
	model.mode = ModeVisual
	model.visualStart = newCursor(0, 0)

	// Test exiting visual mode with Escape
	escBinding := model.registry.FindExact("esc", ModeVisual)
	require.NotNil(t, escBinding, "Binding for 'esc' in visual mode not found")

	escBinding.Command(model)

	assert.Equal(t, ModeNormal, model.mode, "esc should exit visual mode to normal mode")
}

func TestVisualYank(t *testing.T) {
	editor := NewEditor(WithContent("Hello World\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Enter visual mode and select "World"
	model.mode = ModeVisual
	model.visualStart = newCursor(0, 6) // Start at 'W'
	model.cursor = newCursor(0, 10)     // End at 'd' (inclusive)
	model.isVisualLine = false

	// Yank the selection
	yankBinding := model.registry.FindExact("y", ModeVisual)
	require.NotNil(t, yankBinding, "Binding for 'y' in visual mode not found")

	yankBinding.Command(model)

	assert.Equal(t, "World", model.yankBuffer, "Visual yank should capture 'World'")
	assert.Equal(t, ModeNormal, model.mode, "After visual yank, should return to normal mode")
}

func TestVisualYankMultiLine(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Enter visual mode and select from end of line 1 to beginning of line 2
	model.mode = ModeVisual
	model.visualStart = newCursor(0, 5) // Start at '1'
	model.cursor = newCursor(1, 3)      // End at 'e' in "Line"
	model.isVisualLine = false

	yankBinding := model.registry.FindExact("y", ModeVisual)
	require.NotNil(t, yankBinding, "Binding for 'y' in visual mode not found")

	yankBinding.Command(model)

	assert.Contains(t, model.yankBuffer, "1\nLine", "Multi-line visual yank should span lines")
	assert.Equal(t, ModeNormal, model.mode, "After visual yank, should return to normal mode")
}

func TestVisualLineYank(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Enter line-wise visual mode
	model.mode = ModeVisual
	model.visualStart = newCursor(1, 0) // Start at line 2
	model.cursor = newCursor(1, 3)      // Still on line 2
	model.isVisualLine = true

	yankBinding := model.registry.FindExact("y", ModeVisual)
	require.NotNil(t, yankBinding, "Binding for 'y' in visual mode not found")

	yankBinding.Command(model)

	// Line-wise yank should have newline prefix
	assert.True(t, len(model.yankBuffer) > 0, "Visual line yank should have content")
	assert.Contains(t, model.yankBuffer, "Line 2", "Visual line yank should contain the line")
}

func TestVisualDelete(t *testing.T) {
	editor := NewEditor(WithContent("Hello World\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Enter visual mode and select "World"
	model.mode = ModeVisual
	model.visualStart = newCursor(0, 6) // Start at 'W'
	model.cursor = newCursor(0, 10)     // End at 'd' (inclusive)
	model.isVisualLine = false

	deleteBinding := model.registry.FindExact("d", ModeVisual)
	require.NotNil(t, deleteBinding, "Binding for 'd' in visual mode not found")

	deleteBinding.Command(model)

	assert.Equal(t, "World", model.yankBuffer, "Visual delete should yank deleted text")
	assert.Equal(t, "Hello \nLine 2\nLine 3", model.buffer.text(), "Visual delete should remove selected text")
	assert.Equal(t, ModeNormal, model.mode, "After visual delete, should return to normal mode")
}

func TestVisualDeleteMultiLine(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Select from middle of line 1 to middle of line 2
	model.mode = ModeVisual
	model.visualStart = newCursor(0, 3) // Start at 'e' in Line
	model.cursor = newCursor(1, 2)      // End at 'n' in Line
	model.isVisualLine = false

	deleteBinding := model.registry.FindExact("d", ModeVisual)
	require.NotNil(t, deleteBinding, "Binding for 'd' in visual mode not found")

	deleteBinding.Command(model)

	// Should delete from position 3 on line 0 through position 2 on line 1
	assert.Equal(t, 2, model.buffer.lineCount(), "After multi-line delete, should have 2 lines")
	assert.Equal(t, ModeNormal, model.mode, "After visual delete, should return to normal mode")
}

func TestVisualCursorMovementExtends(t *testing.T) {
	editor := NewEditor(WithContent("Hello World\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Set up viewport
	model.width = 40
	model.height = 10

	// Enter visual mode
	model.mode = ModeVisual
	model.visualStart = newCursor(0, 0)
	model.cursor = newCursor(0, 0)

	// Move cursor right - selection should extend
	rightBinding := model.registry.FindExact("l", ModeVisual)
	require.NotNil(t, rightBinding, "Binding for 'l' in visual mode not found")

	rightBinding.Command(model)

	assert.Equal(t, 0, model.visualStart.Col, "Visual start should NOT move")
	assert.Equal(t, 1, model.cursor.Col, "Cursor should move right")

	// The selection now spans from col 0 to col 1
	start, end := model.GetSelectionBoundary()
	assert.Equal(t, 0, start.Col, "Selection start should be at col 0")
	assert.Equal(t, 1, end.Col, "Selection end should be at col 1")
}

// ============================================================================
// Word Motion Tests - Critical for text navigation
// ============================================================================

func TestWordMotionForward(t *testing.T) {
	editor := NewEditor(WithContent("hello world test"))
	model := editor.(*editorModel)

	model.cursor = newCursor(0, 0) // Start at 'h'

	wordBinding := model.registry.FindExact("w", ModeNormal)
	require.NotNil(t, wordBinding, "Binding for 'w' not found")

	wordBinding.Command(model)
	assert.Equal(t, 6, model.cursor.Col, "w should move to start of 'world'")

	wordBinding.Command(model)
	assert.Equal(t, 12, model.cursor.Col, "w should move to start of 'test'")
}

func TestWordMotionBackward(t *testing.T) {
	editor := NewEditor(WithContent("hello world test"))
	model := editor.(*editorModel)

	model.cursor = newCursor(0, 12) // Start at 't' in 'test'

	wordBackBinding := model.registry.FindExact("b", ModeNormal)
	require.NotNil(t, wordBackBinding, "Binding for 'b' not found")

	wordBackBinding.Command(model)
	assert.Equal(t, 6, model.cursor.Col, "b should move to start of 'world'")

	wordBackBinding.Command(model)
	assert.Equal(t, 0, model.cursor.Col, "b should move to start of 'hello'")
}

func TestWordMotionAcrossLines(t *testing.T) {
	editor := NewEditor(WithContent("end\nstart"))
	model := editor.(*editorModel)

	model.cursor = newCursor(0, 0)

	wordBinding := model.registry.FindExact("w", ModeNormal)
	require.NotNil(t, wordBinding, "Binding for 'w' not found")

	// First w moves to end of line (no more words on this line)
	wordBinding.Command(model)
	assert.Equal(t, 0, model.cursor.Row, "First w stays on same line")
	assert.Equal(t, 2, model.cursor.Col, "First w moves to end of 'end'")

	// Second w should wrap to next line
	wordBinding.Command(model)
	assert.Equal(t, 1, model.cursor.Row, "Second w should wrap to next line")
	assert.Equal(t, 0, model.cursor.Col, "Second w should position at start of next line")
}

func TestWordMotionBackwardAcrossLines(t *testing.T) {
	editor := NewEditor(WithContent("end\nstart"))
	model := editor.(*editorModel)

	model.cursor = newCursor(1, 0) // Start at beginning of "start"

	wordBackBinding := model.registry.FindExact("b", ModeNormal)
	require.NotNil(t, wordBackBinding, "Binding for 'b' not found")

	wordBackBinding.Command(model)
	assert.Equal(t, 0, model.cursor.Row, "b should wrap to previous line")
}

func TestWordBoundaryDetection(t *testing.T) {
	editor := NewEditor(WithContent("hello.world (test)"))
	model := editor.(*editorModel)

	// Test word boundary with punctuation
	model.cursor = newCursor(0, 0)
	start, end := getWordBoundary(model)
	assert.Equal(t, 0, start, "Word start should be 0")
	assert.Equal(t, 5, end, "Word end should be 5 (before '.')")

	// Test on punctuation itself
	model.cursor = newCursor(0, 5) // On the '.'
	start, end = getWordBoundary(model)
	assert.Equal(t, 5, start, "Punctuation start should be 5")
	assert.Equal(t, 6, end, "Punctuation end should be 6")
}

// ============================================================================
// Inner Word Operations Tests
// ============================================================================

func TestDeleteInnerWord(t *testing.T) {
	editor := NewEditor(WithContent("hello world test"))
	model := editor.(*editorModel)

	model.cursor = newCursor(0, 7) // On 'o' in 'world'

	diwBinding := model.registry.FindExact("diw", ModeNormal)
	require.NotNil(t, diwBinding, "Binding for 'diw' not found")

	diwBinding.Command(model)

	assert.Equal(t, "world", model.yankBuffer, "diw should yank the word")
	assert.Equal(t, "hello  test", model.buffer.text(), "diw should delete the word")
}

func TestYankInnerWord(t *testing.T) {
	editor := NewEditor(WithContent("hello world test"))
	model := editor.(*editorModel)

	model.cursor = newCursor(0, 7) // On 'o' in 'world'

	yiwBinding := model.registry.FindExact("yiw", ModeNormal)
	require.NotNil(t, yiwBinding, "Binding for 'yiw' not found")

	yiwBinding.Command(model)

	assert.Equal(t, "world", model.yankBuffer, "yiw should yank the word")
	assert.Equal(t, "hello world test", model.buffer.text(), "yiw should NOT modify buffer")
}

func TestChangeInnerWord(t *testing.T) {
	editor := NewEditor(WithContent("hello world test"))
	model := editor.(*editorModel)

	model.cursor = newCursor(0, 7) // On 'o' in 'world'

	ciwBinding := model.registry.FindExact("ciw", ModeNormal)
	require.NotNil(t, ciwBinding, "Binding for 'ciw' not found")

	ciwBinding.Command(model)

	assert.Equal(t, "world", model.yankBuffer, "ciw should yank the word")
	assert.Equal(t, "hello  test", model.buffer.text(), "ciw should delete the word")
	assert.Equal(t, ModeInsert, model.mode, "ciw should enter insert mode")
}

// ============================================================================
// Core Editing Operations Tests
// ============================================================================

func TestUndoCommand(t *testing.T) {
	editor := NewEditor(WithContent("Original text"))
	model := editor.(*editorModel)

	// Make a change
	model.buffer.saveUndoState(model.cursor)
	model.buffer.setLine(0, "Modified text")
	assert.Equal(t, "Modified text", model.buffer.text(), "Buffer should be modified")

	// Undo via command - the binding returns a tea.Cmd that we need to execute
	undoBinding := model.registry.FindExact("u", ModeNormal)
	require.NotNil(t, undoBinding, "Binding for 'u' not found")

	cmd := undoBinding.Command(model)
	require.NotNil(t, cmd, "Undo command should return a Cmd")

	// Execute the cmd to actually perform the undo
	msg := cmd()
	undoMsg, ok := msg.(UndoRedoMsg)
	require.True(t, ok, "Message should be UndoRedoMsg")
	assert.True(t, undoMsg.Success, "Undo should succeed")

	assert.Equal(t, "Original text", model.buffer.text(), "Undo should restore original text")
}

func TestRedoCommand(t *testing.T) {
	editor := NewEditor(WithContent("Original text"))
	model := editor.(*editorModel)

	// Make a change
	model.buffer.saveUndoState(model.cursor)
	model.buffer.setLine(0, "Modified text")

	// Undo (execute the returned cmd)
	undoCmd := model.buffer.undo(model.cursor)
	undoCmd() // Execute to perform undo
	assert.Equal(t, "Original text", model.buffer.text(), "Should be at original state")

	// Redo via command - the binding returns a tea.Cmd that we need to execute
	redoBinding := model.registry.FindExact("ctrl+r", ModeNormal)
	require.NotNil(t, redoBinding, "Binding for 'ctrl+r' not found")

	cmd := redoBinding.Command(model)
	require.NotNil(t, cmd, "Redo command should return a Cmd")

	// Execute the cmd to actually perform the redo
	msg := cmd()
	redoMsg, ok := msg.(UndoRedoMsg)
	require.True(t, ok, "Message should be UndoRedoMsg")
	assert.True(t, redoMsg.Success, "Redo should succeed")

	assert.Equal(t, "Modified text", model.buffer.text(), "Redo should restore modified text")
}

func TestDeleteCharAtCursor(t *testing.T) {
	editor := NewEditor(WithContent("Hello"))
	model := editor.(*editorModel)

	model.cursor = newCursor(0, 2) // On 'l'

	xBinding := model.registry.FindExact("x", ModeNormal)
	require.NotNil(t, xBinding, "Binding for 'x' not found")

	xBinding.Command(model)

	assert.Equal(t, "Helo", model.buffer.text(), "x should delete character at cursor")
}

func TestDeleteToEndOfLine(t *testing.T) {
	editor := NewEditor(WithContent("Hello World"))
	model := editor.(*editorModel)

	model.cursor = newCursor(0, 5) // On the space

	dBinding := model.registry.FindExact("D", ModeNormal)
	require.NotNil(t, dBinding, "Binding for 'D' not found")

	dBinding.Command(model)

	assert.Equal(t, "Hello", model.buffer.text(), "D should delete to end of line")
	assert.Equal(t, " World", model.yankBuffer, "D should yank deleted text")
}

// ============================================================================
// Insert Mode Operations Tests
// ============================================================================

func TestInsertTab(t *testing.T) {
	editor := NewEditor(WithContent("Hello"))
	model := editor.(*editorModel)

	model.mode = ModeInsert
	model.cursor = newCursor(0, 2)

	tabBinding := model.registry.FindExact("tab", ModeInsert)
	require.NotNil(t, tabBinding, "Binding for 'tab' in insert mode not found")

	tabBinding.Command(model)

	assert.Contains(t, model.buffer.text(), "\t", "Tab should insert tab character")
	assert.Equal(t, 3, model.cursor.Col, "Cursor should advance after tab")
}

func TestInsertEnter(t *testing.T) {
	editor := NewEditor(WithContent("Hello World"))
	model := editor.(*editorModel)

	model.mode = ModeInsert
	model.cursor = newCursor(0, 5) // After "Hello"

	enterBinding := model.registry.FindExact("enter", ModeInsert)
	require.NotNil(t, enterBinding, "Binding for 'enter' in insert mode not found")

	enterBinding.Command(model)

	assert.Equal(t, 2, model.buffer.lineCount(), "Enter should create new line")
	assert.Equal(t, "Hello", model.buffer.Line(0), "First line should be 'Hello'")
	assert.Equal(t, " World", model.buffer.Line(1), "Second line should be ' World'")
	assert.Equal(t, 1, model.cursor.Row, "Cursor should be on new line")
	assert.Equal(t, 0, model.cursor.Col, "Cursor should be at start of new line")
}

func TestOpenLineAbove(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2"))
	model := editor.(*editorModel)

	model.cursor = newCursor(1, 0) // On Line 2

	oBinding := model.registry.FindExact("O", ModeNormal)
	require.NotNil(t, oBinding, "Binding for 'O' not found")

	oBinding.Command(model)

	assert.Equal(t, 3, model.buffer.lineCount(), "O should add new line")
	assert.Equal(t, "", model.buffer.Line(1), "New line should be empty")
	assert.Equal(t, 1, model.cursor.Row, "Cursor should be on new line")
	assert.Equal(t, ModeInsert, model.mode, "O should enter insert mode")
}

func TestAppendAfterCursor(t *testing.T) {
	editor := NewEditor(WithContent("Hello"))
	model := editor.(*editorModel)

	model.cursor = newCursor(0, 2) // On 'l'

	aBinding := model.registry.FindExact("a", ModeNormal)
	require.NotNil(t, aBinding, "Binding for 'a' not found")

	aBinding.Command(model)

	assert.Equal(t, 3, model.cursor.Col, "a should move cursor right by 1")
	assert.Equal(t, ModeInsert, model.mode, "a should enter insert mode")
}

// ============================================================================
// Additional Movement Tests
// ============================================================================

func TestMoveToFirstNonWhitespace(t *testing.T) {
	editor := NewEditor(WithContent("   Hello"))
	model := editor.(*editorModel)

	model.cursor = newCursor(0, 0)

	caretBinding := model.registry.FindExact("^", ModeNormal)
	require.NotNil(t, caretBinding, "Binding for '^' not found")

	caretBinding.Command(model)

	assert.Equal(t, 3, model.cursor.Col, "^ should move to first non-whitespace")
}

// ============================================================================
// Paste Operation Tests - Comprehensive coverage
// ============================================================================

// TestPasteAfter_SingleChar tests pasting a single character after cursor
func TestPasteAfter_SingleChar(t *testing.T) {
	editor := NewEditor(WithContent("Hello"))
	model := editor.(*editorModel)

	model.yankBuffer = "X"
	model.cursor = newCursor(0, 2) // On 'l'

	pasteBinding := model.registry.FindExact("p", ModeNormal)
	require.NotNil(t, pasteBinding, "Binding for 'p' not found")

	pasteBinding.Command(model)

	assert.Equal(t, "HelXlo", model.buffer.text(), "Should paste 'X' after position 2")
	assert.Equal(t, 3, model.cursor.Col, "Cursor should be on the pasted character")
}

// TestPasteAfter_AtEndOfLine tests pasting at the last column
func TestPasteAfter_AtEndOfLine(t *testing.T) {
	editor := NewEditor(WithContent("Hello"))
	model := editor.(*editorModel)

	model.yankBuffer = "X"
	model.cursor = newCursor(0, 4) // On 'o' (last char)

	pasteBinding := model.registry.FindExact("p", ModeNormal)
	require.NotNil(t, pasteBinding, "Binding for 'p' not found")

	pasteBinding.Command(model)

	assert.Equal(t, "HelloX", model.buffer.text(), "Should paste 'X' after last position")
	assert.Equal(t, 5, model.cursor.Col, "Cursor should be at end")
}

// TestPasteAfter_MultiLine tests pasting multi-line content after cursor
func TestPasteAfter_MultiLine(t *testing.T) {
	editor := NewEditor(WithContent("Hello"))
	model := editor.(*editorModel)

	model.yankBuffer = "line1\nline2"
	model.cursor = newCursor(0, 2) // On 'l'

	pasteBinding := model.registry.FindExact("p", ModeNormal)
	require.NotNil(t, pasteBinding, "Binding for 'p' not found")

	pasteBinding.Command(model)

	expectedLines := []string{
		"Helline1",
		"line2lo",
	}
	assert.Equal(t, expectedLines[0], model.buffer.Line(0), "First line should be correct")
	assert.Equal(t, expectedLines[1], model.buffer.Line(1), "Second line should be correct")
	assert.Equal(t, 2, model.buffer.lineCount(), "Should have 2 lines")
	assert.Equal(t, 1, model.cursor.Row, "Cursor should be on second line")
	assert.Equal(t, 4, model.cursor.Col, "Cursor should be at end of pasted content")
}

// TestPasteAfter_EmptyYankBuffer tests that pasting with empty buffer falls back to clipboard
func TestPasteAfter_EmptyYankBuffer(t *testing.T) {
	editor := NewEditor(WithContent("Hello"))
	model := editor.(*editorModel)

	model.yankBuffer = ""
	// Note: The paste functions fall back to system clipboard when yankBuffer is empty
	// We can't reliably test this without mocking the clipboard
	// This test just ensures no crash occurs

	pasteBinding := model.registry.FindExact("p", ModeNormal)
	require.NotNil(t, pasteBinding, "Binding for 'p' not found")

	// Should not panic
	pasteBinding.Command(model)
}

// TestPasteAfter_CursorPositioning verifies cursor position after paste
func TestPasteAfter_CursorPositioning(t *testing.T) {
	editor := NewEditor(WithContent("Hello"))
	model := editor.(*editorModel)

	model.yankBuffer = "ABC"
	model.cursor = newCursor(0, 1) // On 'e'

	pasteBinding := model.registry.FindExact("p", ModeNormal)
	require.NotNil(t, pasteBinding, "Binding for 'p' not found")

	pasteBinding.Command(model)

	assert.Equal(t, "HeABCllo", model.buffer.text(), "Should paste correctly")
	assert.Equal(t, 4, model.cursor.Col, "Cursor should be at end of pasted text")
}

// TestPasteBefore_SingleChar tests pasting a single character before cursor
func TestPasteBefore_SingleChar(t *testing.T) {
	editor := NewEditor(WithContent("Hello"))
	model := editor.(*editorModel)

	model.yankBuffer = "X"
	model.cursor = newCursor(0, 2) // On 'l'

	pasteBinding := model.registry.FindExact("P", ModeNormal)
	require.NotNil(t, pasteBinding, "Binding for 'P' not found")

	pasteBinding.Command(model)

	assert.Equal(t, "HeXllo", model.buffer.text(), "Should paste 'X' before position 2")
	assert.Equal(t, 2, model.cursor.Col, "Cursor should be on the pasted character")
}

// TestPasteBefore_AtStartOfLine tests pasting at column 0
func TestPasteBefore_AtStartOfLine(t *testing.T) {
	editor := NewEditor(WithContent("Hello"))
	model := editor.(*editorModel)

	model.yankBuffer = "X"
	model.cursor = newCursor(0, 0) // At start

	pasteBinding := model.registry.FindExact("P", ModeNormal)
	require.NotNil(t, pasteBinding, "Binding for 'P' not found")

	pasteBinding.Command(model)

	assert.Equal(t, "XHello", model.buffer.text(), "Should paste 'X' before position 0")
	assert.Equal(t, 0, model.cursor.Col, "Cursor should be at position 0")
}

// TestPasteBefore_MultiLine tests pasting multi-line content before cursor
func TestPasteBefore_MultiLine(t *testing.T) {
	editor := NewEditor(WithContent("Hello"))
	model := editor.(*editorModel)

	model.yankBuffer = "line1\nline2"
	model.cursor = newCursor(0, 2) // On 'l'

	pasteBinding := model.registry.FindExact("P", ModeNormal)
	require.NotNil(t, pasteBinding, "Binding for 'P' not found")

	pasteBinding.Command(model)

	expectedLines := []string{
		"Heline1",
		"line2llo",
	}
	assert.Equal(t, expectedLines[0], model.buffer.Line(0), "First line should be correct")
	assert.Equal(t, expectedLines[1], model.buffer.Line(1), "Second line should be correct")
	assert.Equal(t, 2, model.buffer.lineCount(), "Should have 2 lines")
	assert.Equal(t, 0, model.cursor.Row, "Cursor should still be on first line")
	// Cursor should be at position 2 (insertPos) + 5 (len("line1")) - 1 (normal mode) = 6
	assert.Equal(t, 6, model.cursor.Col, "Cursor should be at end of first pasted line")
}

// TestPasteBefore_EmptyYankBuffer tests that pasting with empty buffer falls back to clipboard
func TestPasteBefore_EmptyYankBuffer(t *testing.T) {
	editor := NewEditor(WithContent("Hello"))
	model := editor.(*editorModel)

	model.yankBuffer = ""
	// Note: The paste functions fall back to system clipboard when yankBuffer is empty
	// We can't reliably test this without mocking the clipboard
	// This test just ensures no crash occurs

	pasteBinding := model.registry.FindExact("P", ModeNormal)
	require.NotNil(t, pasteBinding, "Binding for 'P' not found")

	// Should not panic
	pasteBinding.Command(model)
}

// TestPasteBefore_CursorPositioning verifies cursor position after paste
func TestPasteBefore_CursorPositioning(t *testing.T) {
	editor := NewEditor(WithContent("Hello"))
	model := editor.(*editorModel)

	model.yankBuffer = "ABC"
	model.cursor = newCursor(0, 3) // On second 'l'

	pasteBinding := model.registry.FindExact("P", ModeNormal)
	require.NotNil(t, pasteBinding, "Binding for 'P' not found")

	pasteBinding.Command(model)

	assert.Equal(t, "HelABClo", model.buffer.text(), "Should paste correctly")
	assert.Equal(t, 5, model.cursor.Col, "Cursor should be at end of pasted text")
}

// TestPasteLineBefore_SingleLine tests inserting a single line above current
func TestPasteLineBefore_SingleLine(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	model.yankBuffer = "\nNew line"
	model.cursor = newCursor(1, 0) // On Line 2

	pasteBinding := model.registry.FindExact("P", ModeNormal)
	require.NotNil(t, pasteBinding, "Binding for 'P' not found")

	pasteBinding.Command(model)

	expectedLines := []string{
		"Line 1",
		"New line",
		"Line 2",
		"Line 3",
	}
	assert.Equal(t, 4, model.buffer.lineCount(), "Should have 4 lines")
	assert.Equal(t, expectedLines[0], model.buffer.Line(0), "Line 0 should be correct")
	assert.Equal(t, expectedLines[1], model.buffer.Line(1), "Line 1 should be 'New line'")
	assert.Equal(t, expectedLines[2], model.buffer.Line(2), "Line 2 should be 'Line 2'")
	assert.Equal(t, 0, model.cursor.Col, "Cursor should be at col 0")
}

// TestPasteLineBefore_MultipleLines tests inserting multiple lines above current
func TestPasteLineBefore_MultipleLines(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	model.yankBuffer = "\nNew line 1\nNew line 2"
	model.cursor = newCursor(1, 0) // On Line 2

	pasteBinding := model.registry.FindExact("P", ModeNormal)
	require.NotNil(t, pasteBinding, "Binding for 'P' not found")

	pasteBinding.Command(model)

	assert.Equal(t, 5, model.buffer.lineCount(), "Should have 5 lines")
	assert.Equal(t, "Line 1", model.buffer.Line(0), "Line 0 should be unchanged")
	assert.Equal(t, "New line 1", model.buffer.Line(1), "Line 1 should be 'New line 1'")
	assert.Equal(t, "New line 2", model.buffer.Line(2), "Line 2 should be 'New line 2'")
	assert.Equal(t, "Line 2", model.buffer.Line(3), "Line 3 should be 'Line 2'")
	assert.Equal(t, 0, model.cursor.Col, "Cursor should be at col 0")
}

// TestPasteLineBefore_AtFirstLine tests inserting above row 0
func TestPasteLineBefore_AtFirstLine(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2"))
	model := editor.(*editorModel)

	model.yankBuffer = "\nNew first line"
	model.cursor = newCursor(0, 0) // At first line

	pasteBinding := model.registry.FindExact("P", ModeNormal)
	require.NotNil(t, pasteBinding, "Binding for 'P' not found")

	pasteBinding.Command(model)

	assert.Equal(t, 3, model.buffer.lineCount(), "Should have 3 lines")
	assert.Equal(t, "New first line", model.buffer.Line(0), "First line should be 'New first line'")
	assert.Equal(t, "Line 1", model.buffer.Line(1), "Second line should be 'Line 1'")
}

// TestPasteLineBefore_CursorPosition tests cursor positioning after line paste
func TestPasteLineBefore_CursorPosition(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	model.yankBuffer = "\nInserted"
	model.cursor = newCursor(1, 3) // Middle of Line 2

	pasteBinding := model.registry.FindExact("P", ModeNormal)
	require.NotNil(t, pasteBinding, "Binding for 'P' not found")

	pasteBinding.Command(model)

	assert.Equal(t, 0, model.cursor.Col, "Cursor should be at col 0 after line paste")
	// Cursor row should remain at 1 (the first inserted line)
}

// TestPasteLineAfter_SingleLine tests inserting a single line below current
func TestPasteLineAfter_SingleLine(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	model.yankBuffer = "\nNew line"
	model.cursor = newCursor(1, 0) // On Line 2

	pasteBinding := model.registry.FindExact("p", ModeNormal)
	require.NotNil(t, pasteBinding, "Binding for 'p' not found")

	pasteBinding.Command(model)

	expectedLines := []string{
		"Line 1",
		"Line 2",
		"New line",
		"Line 3",
	}
	assert.Equal(t, 4, model.buffer.lineCount(), "Should have 4 lines")
	assert.Equal(t, expectedLines[0], model.buffer.Line(0), "Line 0 should be correct")
	assert.Equal(t, expectedLines[1], model.buffer.Line(1), "Line 1 should be 'Line 2'")
	assert.Equal(t, expectedLines[2], model.buffer.Line(2), "Line 2 should be 'New line'")
	assert.Equal(t, 2, model.cursor.Row, "Cursor should move to new line")
	assert.Equal(t, 0, model.cursor.Col, "Cursor should be at col 0")
}

// TestPasteLineAfter_MultipleLines tests inserting multiple lines below current
func TestPasteLineAfter_MultipleLines(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	model.yankBuffer = "\nNew line 1\nNew line 2"
	model.cursor = newCursor(0, 0) // On Line 1

	pasteBinding := model.registry.FindExact("p", ModeNormal)
	require.NotNil(t, pasteBinding, "Binding for 'p' not found")

	pasteBinding.Command(model)

	assert.Equal(t, 5, model.buffer.lineCount(), "Should have 5 lines")
	assert.Equal(t, "Line 1", model.buffer.Line(0), "Line 0 should be unchanged")
	assert.Equal(t, "New line 1", model.buffer.Line(1), "Line 1 should be 'New line 1'")
	assert.Equal(t, "New line 2", model.buffer.Line(2), "Line 2 should be 'New line 2'")
	assert.Equal(t, "Line 2", model.buffer.Line(3), "Line 3 should be 'Line 2'")
	assert.Equal(t, 1, model.cursor.Row, "Cursor should be on first inserted line")
	assert.Equal(t, 0, model.cursor.Col, "Cursor should be at col 0")
}

// TestPasteLineAfter_AtLastLine tests inserting below the last line
func TestPasteLineAfter_AtLastLine(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2"))
	model := editor.(*editorModel)

	model.yankBuffer = "\nNew last line"
	model.cursor = newCursor(1, 0) // At last line

	pasteBinding := model.registry.FindExact("p", ModeNormal)
	require.NotNil(t, pasteBinding, "Binding for 'p' not found")

	pasteBinding.Command(model)

	assert.Equal(t, 3, model.buffer.lineCount(), "Should have 3 lines")
	assert.Equal(t, "Line 1", model.buffer.Line(0), "First line should be unchanged")
	assert.Equal(t, "Line 2", model.buffer.Line(1), "Second line should be unchanged")
	assert.Equal(t, "New last line", model.buffer.Line(2), "Last line should be 'New last line'")
	assert.Equal(t, 2, model.cursor.Row, "Cursor should be on new line")
	assert.Equal(t, 0, model.cursor.Col, "Cursor should be at col 0")
}

// TestPasteLineAfter_CursorPosition tests cursor positioning after line paste
func TestPasteLineAfter_CursorPosition(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	model.yankBuffer = "\nInserted"
	model.cursor = newCursor(1, 3) // Middle of Line 2

	pasteBinding := model.registry.FindExact("p", ModeNormal)
	require.NotNil(t, pasteBinding, "Binding for 'p' not found")

	pasteBinding.Command(model)

	assert.Equal(t, 0, model.cursor.Col, "Cursor should be at col 0 after line paste")
	assert.Equal(t, 2, model.cursor.Row, "Cursor should be at row 2 (inserted line)")
}

// ============================================================================
// Insert Mode Arrow Key Tests - Coverage for handleArrowKeys
// ============================================================================

func TestHandleArrowKeys_Up(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Enter insert mode
	model.mode = ModeInsert
	model.cursor = newCursor(1, 2) // On Line 2, column 2
	model.desiredCol = 2            // Set desired column for vertical movement

	// Get the up arrow binding for insert mode
	upBinding := model.registry.FindExact("up", ModeInsert)
	require.NotNil(t, upBinding, "Binding for 'up' in insert mode not found")

	upBinding.Command(model)

	assert.Equal(t, 0, model.cursor.Row, "Up arrow should move cursor up one row")
	assert.Equal(t, 2, model.cursor.Col, "Column should be preserved when moving up")
}

func TestHandleArrowKeys_Down(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Enter insert mode
	model.mode = ModeInsert
	model.cursor = newCursor(1, 2) // On Line 2, column 2
	model.desiredCol = 2            // Set desired column for vertical movement

	// Get the down arrow binding for insert mode
	downBinding := model.registry.FindExact("down", ModeInsert)
	require.NotNil(t, downBinding, "Binding for 'down' in insert mode not found")

	downBinding.Command(model)

	assert.Equal(t, 2, model.cursor.Row, "Down arrow should move cursor down one row")
	assert.Equal(t, 2, model.cursor.Col, "Column should be preserved when moving down")
}

func TestHandleArrowKeys_Left(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Enter insert mode
	model.mode = ModeInsert
	model.cursor = newCursor(1, 2) // On Line 2, column 2

	// Get the left arrow binding for insert mode
	leftBinding := model.registry.FindExact("left", ModeInsert)
	require.NotNil(t, leftBinding, "Binding for 'left' in insert mode not found")

	leftBinding.Command(model)

	assert.Equal(t, 1, model.cursor.Row, "Row should remain the same")
	assert.Equal(t, 1, model.cursor.Col, "Left arrow should move cursor left one column")
}

func TestHandleArrowKeys_Right(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Enter insert mode
	model.mode = ModeInsert
	model.cursor = newCursor(1, 2) // On Line 2, column 2

	// Get the right arrow binding for insert mode
	rightBinding := model.registry.FindExact("right", ModeInsert)
	require.NotNil(t, rightBinding, "Binding for 'right' in insert mode not found")

	rightBinding.Command(model)

	assert.Equal(t, 1, model.cursor.Row, "Row should remain the same")
	assert.Equal(t, 3, model.cursor.Col, "Right arrow should move cursor right one column")
}

func TestHandleArrowKeys_UpAtFirstLine(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Enter insert mode at first line
	model.mode = ModeInsert
	model.cursor = newCursor(0, 2) // On Line 1, column 2
	model.desiredCol = 2            // Set desired column for vertical movement

	// Get the up arrow binding for insert mode
	upBinding := model.registry.FindExact("up", ModeInsert)
	require.NotNil(t, upBinding, "Binding for 'up' in insert mode not found")

	upBinding.Command(model)

	assert.Equal(t, 0, model.cursor.Row, "Up arrow at first line should be no-op (stay at row 0)")
	assert.Equal(t, 2, model.cursor.Col, "Column should remain unchanged")
}

func TestHandleArrowKeys_DownAtLastLine(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Enter insert mode at last line
	model.mode = ModeInsert
	model.cursor = newCursor(2, 2) // On Line 3 (last line), column 2
	model.desiredCol = 2            // Set desired column for vertical movement

	// Get the down arrow binding for insert mode
	downBinding := model.registry.FindExact("down", ModeInsert)
	require.NotNil(t, downBinding, "Binding for 'down' in insert mode not found")

	downBinding.Command(model)

	assert.Equal(t, 2, model.cursor.Row, "Down arrow at last line should be no-op (stay at row 2)")
	assert.Equal(t, 2, model.cursor.Col, "Column should remain unchanged")
}

func TestHandleArrowKeys_LeftAtStartOfLine(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Enter insert mode at start of line
	model.mode = ModeInsert
	model.cursor = newCursor(1, 0) // On Line 2, column 0

	// Get the left arrow binding for insert mode
	leftBinding := model.registry.FindExact("left", ModeInsert)
	require.NotNil(t, leftBinding, "Binding for 'left' in insert mode not found")

	leftBinding.Command(model)

	assert.Equal(t, 1, model.cursor.Row, "Row should remain unchanged")
	assert.Equal(t, 0, model.cursor.Col, "Left arrow at start of line should be no-op (stay at col 0)")
}

func TestHandleArrowKeys_RightAtEndOfLine(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Enter insert mode at end of line
	model.mode = ModeInsert
	// Line 2 is "Line 2" (6 characters, last index is 5)
	model.cursor = newCursor(1, 5) // On Line 2, at last valid position

	// Get the right arrow binding for insert mode
	rightBinding := model.registry.FindExact("right", ModeInsert)
	require.NotNil(t, rightBinding, "Binding for 'right' in insert mode not found")

	rightBinding.Command(model)

	// In normal mode, right arrow is constrained to lineLength - 1
	// But the exact behavior depends on moveCursorRight implementation
	assert.Equal(t, 1, model.cursor.Row, "Row should remain unchanged")
	// The cursor should not move beyond the end of the line (lineLength - 1 = 5)
	assert.Equal(t, 5, model.cursor.Col, "Right arrow at end of line should be no-op")
}
