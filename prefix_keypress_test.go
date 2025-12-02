package vimtea

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/assert"
)

// createKeyMsg creates a tea.KeyMsg from a string
func createKeyMsg(key string) tea.KeyMsg {
	// Handle special keys
	switch key {
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "backspace":
		return tea.KeyMsg{Type: tea.KeyBackspace}
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "left":
		return tea.KeyMsg{Type: tea.KeyLeft}
	case "right":
		return tea.KeyMsg{Type: tea.KeyRight}
	default:
		// Handle regular keys and control sequences
		if len(key) >= 5 && key[:5] == "ctrl+" {
			return tea.KeyMsg{Type: tea.KeyCtrlR}
		}
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
	}
}

// TestHandlePrefixKeypress_SingleKey tests single key execution like "j"
func TestHandlePrefixKeypress_SingleKey(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Press 'j' to move down
	keyMsg := createKeyMsg("j")
	handler := model.handlePrefixKeypress(ModeNormal)
	updatedModel, _ := handler(keyMsg)
	m := updatedModel.(*editorModel)

	assert.Equal(t, 1, m.cursor.Row, "Cursor should move to row 1")
	assert.Empty(t, m.keySequence, "Key sequence should be cleared after single key execution")
	assert.Equal(t, 1, m.countPrefix, "Count prefix should be reset to 1")
}

// TestHandlePrefixKeypress_TwoKeySequence tests two-key sequences like "dd" (delete line)
func TestHandlePrefixKeypress_TwoKeySequence(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	handler := model.handlePrefixKeypress(ModeNormal)

	// Press first 'd'
	keyMsg := createKeyMsg("d")
	updatedModel, _ := handler(keyMsg)
	m := updatedModel.(*editorModel)

	assert.Len(t, m.keySequence, 1, "Key sequence should contain 1 key after first 'd'")
	assert.Equal(t, "d", m.keySequence[0], "First key in sequence should be 'd'")

	// Press second 'd' to complete 'dd'
	handler = m.handlePrefixKeypress(ModeNormal)
	updatedModel, _ = handler(keyMsg)
	m = updatedModel.(*editorModel)

	assert.Empty(t, m.keySequence, "Key sequence should be cleared after 'dd' execution")
	assert.Equal(t, 2, m.buffer.lineCount(), "Buffer should have 2 lines after deleting one")
	assert.Equal(t, "Line 2", m.buffer.Line(0), "First line should now be 'Line 2'")
}

// TestHandlePrefixKeypress_TwoKeySequence_gg tests "gg" (go to top)
func TestHandlePrefixKeypress_TwoKeySequence_gg(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3\nLine 4\nLine 5"))
	model := editor.(*editorModel)

	// Move cursor to line 3
	model.cursor = newCursor(3, 0)

	handler := model.handlePrefixKeypress(ModeNormal)

	// Press first 'g'
	keyMsg := createKeyMsg("g")
	updatedModel, _ := handler(keyMsg)
	m := updatedModel.(*editorModel)

	assert.Len(t, m.keySequence, 1, "Key sequence should contain 1 key after first 'g'")

	// Press second 'g' to complete 'gg'
	handler = m.handlePrefixKeypress(ModeNormal)
	updatedModel, _ = handler(keyMsg)
	m = updatedModel.(*editorModel)

	assert.Empty(t, m.keySequence, "Key sequence should be cleared after 'gg' execution")
	assert.Equal(t, 0, m.cursor.Row, "Cursor should move to row 0 (top of document)")
}

// TestHandlePrefixKeypress_ThreeKeySequence tests three-key sequences like "diw" (delete inner word)
func TestHandlePrefixKeypress_ThreeKeySequence(t *testing.T) {
	editor := NewEditor(WithContent("hello world test"))
	model := editor.(*editorModel)

	// Position cursor in the middle of "world"
	model.cursor = newCursor(0, 7)

	handler := model.handlePrefixKeypress(ModeNormal)

	// Press 'd'
	keyMsg := createKeyMsg("d")
	updatedModel, _ := handler(keyMsg)
	m := updatedModel.(*editorModel)

	assert.Len(t, m.keySequence, 1, "Key sequence should contain 1 key")
	assert.Equal(t, "d", m.keySequence[0], "First key should be 'd'")

	// Press 'i'
	handler = m.handlePrefixKeypress(ModeNormal)
	keyMsg = createKeyMsg("i")
	updatedModel, _ = handler(keyMsg)
	m = updatedModel.(*editorModel)

	assert.Len(t, m.keySequence, 2, "Key sequence should contain 2 keys")
	assert.Equal(t, "i", m.keySequence[1], "Second key should be 'i'")

	// Press 'w' to complete 'diw'
	handler = m.handlePrefixKeypress(ModeNormal)
	keyMsg = createKeyMsg("w")
	updatedModel, _ = handler(keyMsg)
	m = updatedModel.(*editorModel)

	assert.Empty(t, m.keySequence, "Key sequence should be cleared after 'diw' execution")
	assert.Equal(t, "hello  test", m.buffer.text(), "Word 'world' should be deleted")
}

// TestHandlePrefixKeypress_NumericPrefix tests numeric prefixes like "5j" (move down 5 lines)
func TestHandlePrefixKeypress_NumericPrefix(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3\nLine 4\nLine 5\nLine 6"))
	model := editor.(*editorModel)

	handler := model.handlePrefixKeypress(ModeNormal)

	// Press '5'
	keyMsg := createKeyMsg("5")
	updatedModel, _ := handler(keyMsg)
	m := updatedModel.(*editorModel)

	assert.Equal(t, 5, m.countPrefix, "Count prefix should be 5")
	assert.Len(t, m.keySequence, 1, "Key sequence should contain the digit")

	// Press 'j' to move down 5 lines
	handler = m.handlePrefixKeypress(ModeNormal)
	keyMsg = createKeyMsg("j")
	updatedModel, _ = handler(keyMsg)
	m = updatedModel.(*editorModel)

	assert.Equal(t, 5, m.cursor.Row, "Cursor should move to row 5")
	assert.Empty(t, m.keySequence, "Key sequence should be cleared after execution")
	assert.Equal(t, 1, m.countPrefix, "Count prefix should be reset to 1")
}

// TestHandlePrefixKeypress_MultiDigitPrefix tests multi-digit prefixes like "15j" (move down 15 lines)
func TestHandlePrefixKeypress_MultiDigitPrefix(t *testing.T) {
	// Create content with enough lines
	lines := make([]string, 20)
	for i := range lines {
		lines[i] = "Line " + string(rune('A'+i))
	}
	content := ""
	for i, line := range lines {
		if i > 0 {
			content += "\n"
		}
		content += line
	}

	editor := NewEditor(WithContent(content))
	model := editor.(*editorModel)

	handler := model.handlePrefixKeypress(ModeNormal)

	// Press '1'
	keyMsg := createKeyMsg("1")
	updatedModel, _ := handler(keyMsg)
	m := updatedModel.(*editorModel)

	assert.Equal(t, 1, m.countPrefix, "Count prefix should be 1")

	// Press '5'
	handler = m.handlePrefixKeypress(ModeNormal)
	keyMsg = createKeyMsg("5")
	updatedModel, _ = handler(keyMsg)
	m = updatedModel.(*editorModel)

	assert.Equal(t, 15, m.countPrefix, "Count prefix should be 15")
	assert.Len(t, m.keySequence, 2, "Key sequence should contain 2 digits")

	// Press 'j' to move down 15 lines
	handler = m.handlePrefixKeypress(ModeNormal)
	keyMsg = createKeyMsg("j")
	updatedModel, _ = handler(keyMsg)
	m = updatedModel.(*editorModel)

	assert.Equal(t, 15, m.cursor.Row, "Cursor should move to row 15")
	assert.Empty(t, m.keySequence, "Key sequence should be cleared after execution")
	assert.Equal(t, 1, m.countPrefix, "Count prefix should be reset to 1")
}

// TestHandlePrefixKeypress_InvalidSequence tests that unknown sequences reset the state
func TestHandlePrefixKeypress_InvalidSequence(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	handler := model.handlePrefixKeypress(ModeNormal)

	// Press 'z' (not a valid command in our basic bindings)
	keyMsg := createKeyMsg("z")
	updatedModel, _ := handler(keyMsg)
	m := updatedModel.(*editorModel)

	// Key sequence should be reset since 'z' doesn't match any binding
	assert.Empty(t, m.keySequence, "Key sequence should be reset after invalid key")
	assert.Equal(t, 1, m.countPrefix, "Count prefix should be reset")

	// Test invalid two-key sequence
	handler = m.handlePrefixKeypress(ModeNormal)
	keyMsg = createKeyMsg("d")
	updatedModel, _ = handler(keyMsg)
	m = updatedModel.(*editorModel)

	assert.Len(t, m.keySequence, 1, "Key sequence should contain 'd'")

	// Press 'z' after 'd' - invalid sequence
	handler = m.handlePrefixKeypress(ModeNormal)
	keyMsg = createKeyMsg("z")
	updatedModel, _ = handler(keyMsg)
	m = updatedModel.(*editorModel)

	// After 'dz' which is invalid, the sequence should be reset
	assert.Empty(t, m.keySequence, "Key sequence should be reset after invalid sequence")
}

// TestHandlePrefixKeypress_PartialMatch tests that partial matches wait for more input
func TestHandlePrefixKeypress_PartialMatch(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	handler := model.handlePrefixKeypress(ModeNormal)

	// Press 'd' which is a prefix of 'dd', 'diw', etc.
	keyMsg := createKeyMsg("d")
	updatedModel, _ := handler(keyMsg)
	m := updatedModel.(*editorModel)

	assert.Len(t, m.keySequence, 1, "Key sequence should contain 'd'")
	assert.Equal(t, "d", m.keySequence[0], "Key should be 'd'")

	// Verify that the registry recognizes 'd' as a prefix
	assert.True(t, m.registry.IsPrefix("d", ModeNormal), "'d' should be recognized as a prefix")

	// Press 'i' to continue building 'diw'
	handler = m.handlePrefixKeypress(ModeNormal)
	keyMsg = createKeyMsg("i")
	updatedModel, _ = handler(keyMsg)
	m = updatedModel.(*editorModel)

	assert.Len(t, m.keySequence, 2, "Key sequence should contain 2 keys")
	assert.Equal(t, "di", m.keySequence[0]+m.keySequence[1], "Sequence should be 'di'")

	// Verify 'di' is also a prefix
	assert.True(t, m.registry.IsPrefix("di", ModeNormal), "'di' should be recognized as a prefix")
}

// TestHandlePrefixKeypress_SequenceReset tests that keySequence resets after execution
func TestHandlePrefixKeypress_SequenceReset(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	handler := model.handlePrefixKeypress(ModeNormal)

	// Execute a complete command sequence 'dd'
	keyMsg := createKeyMsg("d")
	updatedModel, _ := handler(keyMsg)
	m := updatedModel.(*editorModel)

	handler = m.handlePrefixKeypress(ModeNormal)
	keyMsg = createKeyMsg("d")
	updatedModel, _ = handler(keyMsg)
	m = updatedModel.(*editorModel)

	assert.Empty(t, m.keySequence, "Key sequence should be empty after 'dd' execution")

	// Start a new sequence - should work independently
	handler = m.handlePrefixKeypress(ModeNormal)
	keyMsg = createKeyMsg("j")
	updatedModel, _ = handler(keyMsg)
	m = updatedModel.(*editorModel)

	assert.Equal(t, 1, m.cursor.Row, "Cursor should move to row 1")
	assert.Empty(t, m.keySequence, "Key sequence should be empty after 'j' execution")
}

// TestHandlePrefixKeypress_NumericPrefixWithCommand tests that count prefix persists
// across keystrokes when building a command sequence
func TestHandlePrefixKeypress_NumericPrefixWithCommand(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3\nLine 4\nLine 5"))
	model := editor.(*editorModel)

	handler := model.handlePrefixKeypress(ModeNormal)

	// Press '2'
	keyMsg := createKeyMsg("2")
	updatedModel, _ := handler(keyMsg)
	m := updatedModel.(*editorModel)

	assert.Equal(t, 2, m.countPrefix, "Count prefix should be 2")
	assert.Len(t, m.keySequence, 1, "Key sequence should contain '2'")

	// Press 'k' to move up 2 lines (but we're at row 0, so stays at 0)
	// First set cursor to row 3 to test movement
	m.cursor = newCursor(3, 0)

	handler = m.handlePrefixKeypress(ModeNormal)
	keyMsg = createKeyMsg("k")
	updatedModel, _ = handler(keyMsg)
	m = updatedModel.(*editorModel)

	// After "2k", cursor should move up 2 lines from row 3 to row 1
	assert.Equal(t, 1, m.cursor.Row, "Cursor should be at row 1 after 2k")
	assert.Empty(t, m.keySequence, "Key sequence should be cleared after execution")
	assert.Equal(t, 1, m.countPrefix, "Count prefix should be reset to 1")
}

// TestHandlePrefixKeypress_VisualMode tests that prefix handling works in visual mode
func TestHandlePrefixKeypress_VisualMode(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	// Enter visual mode
	model.mode = ModeVisual
	model.visualStart = model.cursor

	handler := model.handlePrefixKeypress(ModeVisual)

	// Press 'j' to move down in visual mode
	keyMsg := createKeyMsg("j")
	updatedModel, _ := handler(keyMsg)
	m := updatedModel.(*editorModel)

	assert.Equal(t, 1, m.cursor.Row, "Cursor should move to row 1")
	assert.Equal(t, ModeVisual, m.mode, "Should still be in visual mode")
	assert.Empty(t, m.keySequence, "Key sequence should be cleared")
}

// TestHandlePrefixKeypress_CountPrefixReset tests that count prefix resets properly
func TestHandlePrefixKeypress_CountPrefixReset(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3\nLine 4\nLine 5"))
	model := editor.(*editorModel)

	handler := model.handlePrefixKeypress(ModeNormal)

	// Press '3'
	keyMsg := createKeyMsg("3")
	updatedModel, _ := handler(keyMsg)
	m := updatedModel.(*editorModel)

	assert.Equal(t, 3, m.countPrefix, "Count prefix should be 3")

	// Press 'j' to execute
	handler = m.handlePrefixKeypress(ModeNormal)
	keyMsg = createKeyMsg("j")
	updatedModel, _ = handler(keyMsg)
	m = updatedModel.(*editorModel)

	assert.Equal(t, 1, m.countPrefix, "Count prefix should be reset to 1 after execution")

	// Execute another command without prefix
	handler = m.handlePrefixKeypress(ModeNormal)
	keyMsg = createKeyMsg("j")
	updatedModel, _ = handler(keyMsg)
	m = updatedModel.(*editorModel)

	assert.Equal(t, 4, m.cursor.Row, "Cursor should move down 1 line to row 4")
	assert.Equal(t, 1, m.countPrefix, "Count prefix should still be 1")
}

// TestHandlePrefixKeypress_ZeroNotAllowedAsFirstDigit tests that "0" is not allowed as first count digit
func TestHandlePrefixKeypress_ZeroNotAllowedAsFirstDigit(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	handler := model.handlePrefixKeypress(ModeNormal)

	// Press '0' - should execute "move to start of line" not start a count
	keyMsg := createKeyMsg("0")
	updatedModel, _ := handler(keyMsg)
	m := updatedModel.(*editorModel)

	// '0' is a command to move to start of line, not a count prefix
	assert.Equal(t, 0, m.cursor.Col, "Cursor should move to column 0")
	assert.Equal(t, 1, m.countPrefix, "Count prefix should still be 1")
}

// TestHandlePrefixKeypress_Timeout tests sequence timeout handling
func TestHandlePrefixKeypress_Timeout(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3"))
	model := editor.(*editorModel)

	handler := model.handlePrefixKeypress(ModeNormal)

	// Press 'd' and wait for timeout
	keyMsg := createKeyMsg("d")
	updatedModel, _ := handler(keyMsg)
	m := updatedModel.(*editorModel)

	assert.Len(t, m.keySequence, 1, "Key sequence should contain 'd'")

	// Simulate timeout by setting lastKeyTime to past
	m.lastKeyTime = m.lastKeyTime.Add(-1 * time.Second)

	// Press another key after timeout
	handler = m.handlePrefixKeypress(ModeNormal)
	keyMsg = createKeyMsg("j")
	updatedModel, _ = handler(keyMsg)
	m = updatedModel.(*editorModel)

	// The timeout should have reset the sequence, so 'j' executes independently
	assert.Equal(t, 1, m.cursor.Row, "Cursor should move down to row 1")
	assert.Empty(t, m.keySequence, "Key sequence should be cleared after timeout and execution")
}

// TestHandlePrefixKeypress_MixedNumericAndCommand tests edge cases with numeric prefixes
func TestHandlePrefixKeypress_MixedNumericAndCommand(t *testing.T) {
	editor := NewEditor(WithContent("Line 1\nLine 2\nLine 3\nLine 4\nLine 5"))
	model := editor.(*editorModel)

	handler := model.handlePrefixKeypress(ModeNormal)

	// Build sequence "12" (multi-digit count)
	keyMsg := createKeyMsg("1")
	updatedModel, _ := handler(keyMsg)
	m := updatedModel.(*editorModel)

	handler = m.handlePrefixKeypress(ModeNormal)
	keyMsg = createKeyMsg("2")
	updatedModel, _ = handler(keyMsg)
	m = updatedModel.(*editorModel)

	assert.Equal(t, 12, m.countPrefix, "Count prefix should be 12")
	assert.Len(t, m.keySequence, 2, "Key sequence should contain '1' and '2'")

	// Now press a zero to continue the count (should work since it's not the first digit)
	handler = m.handlePrefixKeypress(ModeNormal)
	keyMsg = createKeyMsg("0")
	updatedModel, _ = handler(keyMsg)
	m = updatedModel.(*editorModel)

	assert.Equal(t, 120, m.countPrefix, "Count prefix should be 120")
	assert.Len(t, m.keySequence, 3, "Key sequence should contain '1', '2', '0'")
}
