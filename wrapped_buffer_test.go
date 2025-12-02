package vimtea

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWrappedBuffer(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)
	wrapped := model.GetBuffer()

	assert.Equal(t, "Line 1\nLine 2\nLine 3", wrapped.Text(), "WrappedBuffer Text() should return underlying buffer content")
	assert.Equal(t, 3, wrapped.LineCount(), "WrappedBuffer LineCount() should be 3")

	lines := wrapped.Lines()
	assert.Equal(t, "Line 2", lines[1], "WrappedBuffer Lines()[1] should return 'Line 2'")
	assert.Equal(t, 6, wrapped.LineLength(2), "WrappedBuffer LineLength(2) should be 6")
}

func TestWrappedBufferModifications(t *testing.T) {
	editor := NewEditor(WithContent("Initial content"))
	model := editor.(*editorModel)
	wrapped := model.GetBuffer()

	wrapped.InsertAt(0, 7, " modified")
	assert.Equal(t, "Initial modified content", wrapped.Text(), "WrappedBuffer InsertAt should modify content correctly")

	wrapped.DeleteAt(0, 7, 0, 15)
	assert.Equal(t, "Initial content", wrapped.Text(), "WrappedBuffer DeleteAt should remove text correctly")

	// Test delete range through the Buffer interface
	model.buffer.insertLine(1, "New line")
	assert.Equal(t, 2, wrapped.LineCount(), "Buffer LineCount should be 2 after insertLine")

	lines := wrapped.Lines()
	assert.Equal(t, "New line", lines[1], "Lines()[1] should be 'New line'")

	model.buffer.deleteLine(1)
	assert.Equal(t, 1, wrapped.LineCount(), "Buffer LineCount should be 1 after deleteLine")
}

func TestWrappedBufferUndoRedo(t *testing.T) {
	editor := NewEditor(WithContent("First line\nSecond line\nThird line"))
	model := editor.(*editorModel)
	wrapped := model.GetBuffer()

	// Get range from underlying buffer
	selection := model.buffer.getRange(newCursor(0, 0), newCursor(1, 5))
	assert.Equal(t, "First line\nSecond", selection, "buffer.getRange should return correct text selection")

	// Test undo/redo through the wrapped buffer
	model.cursor = newCursor(0, 0)
	wrapped.InsertAt(0, 0, "Test ")

	assert.True(t, strings.HasPrefix(wrapped.Text(), "Test First"), "InsertAt should add text at beginning")

	// Undo the insertion
	cmd := wrapped.Undo()
	msg := cmd().(UndoRedoMsg)

	assert.True(t, msg.Success, "Undo should succeed")
	assert.True(t, strings.HasPrefix(wrapped.Text(), "First"), "Undo should restore original text")

	// Redo the insertion
	cmd = wrapped.Redo()
	msg = cmd().(UndoRedoMsg)

	assert.True(t, msg.Success, "Redo should succeed")
	assert.True(t, strings.HasPrefix(wrapped.Text(), "Test First"), "Redo should reapply changes")
}

func TestWrappedBufferCanUndoRedo(t *testing.T) {
	editor := NewEditor(WithContent("Initial state"))
	model := editor.(*editorModel)
	wrapped := model.GetBuffer()

	// Test CanUndo, CanRedo
	assert.False(t, wrapped.CanUndo(), "CanUndo should be false initially")

	// Make a change
	model.cursor = newCursor(0, 0)
	model.buffer.saveUndoState(model.cursor)
	wrapped.InsertAt(0, 0, "Test ")

	assert.True(t, wrapped.CanUndo(), "CanUndo should be true after making changes")
	assert.False(t, wrapped.CanRedo(), "CanRedo should be false before undoing")

	// Undo
	wrapped.Undo()()

	assert.True(t, wrapped.CanRedo(), "CanRedo should be true after undoing")

	// Redo
	wrapped.Redo()()

	assert.False(t, wrapped.CanRedo(), "CanRedo should be false after redoing")
	assert.True(t, wrapped.CanUndo(), "CanUndo should be true after redo")
}

// TestWrappedBuffer_VisualLineLength verifies visual length calculation with tabs via interface
func TestWrappedBuffer_VisualLineLength(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		row      int
		expected int
		desc     string
	}{
		{
			name:     "plain text",
			content:  "hello\nworld",
			row:      0,
			expected: 5,
			desc:     "plain text should have visual length equal to string length",
		},
		{
			name:     "single tab",
			content:  "\thello\nworld",
			row:      0,
			expected: 9, // tab (4) + "hello" (5)
			desc:     "tab at start should count as 4 spaces (tabWidth)",
		},
		{
			name:     "multiple tabs",
			content:  "\t\thello",
			row:      0,
			expected: 13, // tab (4) + tab (4) + "hello" (5)
			desc:     "multiple tabs should each count as 4 spaces",
		},
		{
			name:     "mixed content",
			content:  "a\tb\tc",
			row:      0,
			expected: 9, // "a" (1) + tab (3 to align) + "b" (1) + tab (3 to align) + "c" (1)
			desc:     "mixed tabs and text should align to tab stops",
		},
		{
			name:     "empty line",
			content:  "\n",
			row:      0,
			expected: 0,
			desc:     "empty line should have visual length 0",
		},
		{
			name:     "second line with tab",
			content:  "first\n\tsecond",
			row:      1,
			expected: 10, // tab (4) + "second" (6)
			desc:     "should correctly get visual length of non-first line",
		},
		{
			name:     "invalid row",
			content:  "hello",
			row:      10,
			expected: 0,
			desc:     "out of bounds row should return 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			editor := NewEditor(WithContent(tt.content))
			model := editor.(*editorModel)
			wrapped := model.GetBuffer()

			result := wrapped.VisualLineLength(tt.row)
			assert.Equal(t, tt.expected, result, tt.desc)
		})
	}
}

// TestWrappedBuffer_Clear verifies Clear() empties buffer via interface
func TestWrappedBuffer_Clear(t *testing.T) {
	tests := []struct {
		name           string
		initialContent string
		desc           string
	}{
		{
			name:           "single line",
			initialContent: "hello world",
			desc:           "Clear should empty single line content",
		},
		{
			name:           "multiple lines",
			initialContent: "line 1\nline 2\nline 3",
			desc:           "Clear should empty multi-line content",
		},
		{
			name:           "with tabs",
			initialContent: "\thello\n\tworld",
			desc:           "Clear should empty content with tabs",
		},
		{
			name:           "already empty",
			initialContent: "",
			desc:           "Clear should handle already empty buffer",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			editor := NewEditor(WithContent(tt.initialContent))
			model := editor.(*editorModel)
			wrapped := model.GetBuffer()

			// Verify initial state
			if tt.initialContent != "" {
				assert.NotEqual(t, "", wrapped.Text(), "Buffer should have initial content")
			}

			// Clear the buffer
			cmd := wrapped.Clear()
			assert.NotNil(t, cmd, "Clear should return a command")

			// Execute the command
			msg := cmd()
			assert.Nil(t, msg, "Clear command should return nil message")

			// Verify buffer is empty
			assert.Equal(t, "", wrapped.Text(), tt.desc)
			assert.Equal(t, 1, wrapped.LineCount(), "Cleared buffer should have exactly one empty line")
			assert.Equal(t, 0, wrapped.LineLength(0), "Cleared buffer line should have length 0")

			// Verify cursor is reset
			assert.Equal(t, 0, model.cursor.Row, "Cursor row should be reset to 0")
			assert.Equal(t, 0, model.cursor.Col, "Cursor col should be reset to 0")
		})
	}
}
