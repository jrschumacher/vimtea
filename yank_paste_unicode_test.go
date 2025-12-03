package vimtea

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestVisualYankPasteWithUnicode tests yank and paste operations with Unicode characters
func TestVisualYankPasteWithUnicode(t *testing.T) {
	tests := []struct {
		name           string
		initialContent string
		operations     []func(*editorModel)
		expectedText   string
		description    string
	}{
		{
			name:           "Visual yank and paste CJK characters",
			initialContent: "Hello世界Test",
			operations: func() []func(*editorModel) {
				return []func(*editorModel){
					// Move cursor to position 5 (at '世')
					func(m *editorModel) { m.cursor.Col = 5 },
					// Enter visual mode
					func(m *editorModel) { beginVisualSelection(m) },
					// Move to position 6 to select "世界" (positions 5-6)
					func(m *editorModel) { m.cursor.Col = 6 },
					// Yank selection
					func(m *editorModel) { yankVisualSelection(m) },
					// Move to end of line (position 10 = 't')
					func(m *editorModel) { m.cursor.Col = 10 },
					// Paste after cursor
					func(m *editorModel) { pasteAfter(m) },
				}
			}(),
			expectedText: "Hello世界Test世界",
			description:  "Should paste '世界' at end of line",
		},
		{
			name:           "Visual yank and paste emoji",
			initialContent: "Hi😀World",
			operations: func() []func(*editorModel) {
				return []func(*editorModel){
					// Move cursor to position 2 (at '😀')
					func(m *editorModel) { m.cursor.Col = 2 },
					// Enter visual mode - selecting just position 2
					func(m *editorModel) { beginVisualSelection(m) },
					// Stay at position 2 to select only "😀" (single char)
					// Yank selection
					func(m *editorModel) { yankVisualSelection(m) },
					// Move to end of line (position 7 = 'd')
					func(m *editorModel) { m.cursor.Col = 7 },
					// Paste after cursor
					func(m *editorModel) { pasteAfter(m) },
				}
			}(),
			expectedText: "Hi😀World😀",
			description:  "Should paste '😀' at end of line",
		},
		{
			name:           "Visual yank and paste before with CJK",
			initialContent: "Test世界End",
			operations: func() []func(*editorModel) {
				return []func(*editorModel){
					// Move cursor to position 4 (at '世')
					func(m *editorModel) { m.cursor.Col = 4 },
					// Enter visual mode
					func(m *editorModel) { beginVisualSelection(m) },
					// Move to position 5 to select "世界" (positions 4-5)
					func(m *editorModel) { m.cursor.Col = 5 },
					// Yank selection
					func(m *editorModel) { yankVisualSelection(m) },
					// Move to position 0
					func(m *editorModel) { m.cursor.Col = 0 },
					// Paste before cursor
					func(m *editorModel) { pasteBefore(m) },
				}
			}(),
			expectedText: "世界Test世界End",
			description:  "Should paste '世界' at beginning of line",
		},
		{
			name:           "Visual yank and paste mixed Unicode",
			initialContent: "ABC日本語XYZ",
			operations: func() []func(*editorModel) {
				return []func(*editorModel){
					// Move cursor to position 3 (at '日')
					func(m *editorModel) { m.cursor.Col = 3 },
					// Enter visual mode
					func(m *editorModel) { beginVisualSelection(m) },
					// Move to position 5 to select "日本語" (positions 3-5)
					func(m *editorModel) { m.cursor.Col = 5 },
					// Yank selection
					func(m *editorModel) { yankVisualSelection(m) },
					// Move to position 1 (at 'B')
					func(m *editorModel) { m.cursor.Col = 1 },
					// Paste after cursor
					func(m *editorModel) { pasteAfter(m) },
				}
			}(),
			expectedText: "AB日本語C日本語XYZ",
			description:  "Should paste '日本語' in the middle of ASCII text",
		},
		{
			name:           "Paste CJK at position after CJK",
			initialContent: "中文English",
			operations: func() []func(*editorModel) {
				return []func(*editorModel){
					// Move cursor to position 0 (at '中')
					func(m *editorModel) { m.cursor.Col = 0 },
					// Enter visual mode
					func(m *editorModel) { beginVisualSelection(m) },
					// Move to position 1 to select "中文" (positions 0-1)
					func(m *editorModel) { m.cursor.Col = 1 },
					// Yank selection
					func(m *editorModel) { yankVisualSelection(m) },
					// Move to position 1 (at '文')
					func(m *editorModel) { m.cursor.Col = 1 },
					// Paste after cursor (after '文')
					func(m *editorModel) { pasteAfter(m) },
				}
			}(),
			expectedText: "中文中文English",
			description:  "Should paste '中文' after itself",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create editor with initial content
			editor := NewEditor(WithContent(tt.initialContent))
			m := editor.(*editorModel)

			// Execute operations
			for _, op := range tt.operations {
				op(m)
			}

			// Check result
			got := m.buffer.text()
			if got != tt.expectedText {
				t.Errorf("%s\nGot:      %q\nExpected: %q\n%s",
					tt.name, got, tt.expectedText, tt.description)

				// Show byte-by-byte comparison for debugging
				t.Logf("Got bytes:      % x", []byte(got))
				t.Logf("Expected bytes: % x", []byte(tt.expectedText))
			}
		})
	}
}

// TestPasteAfterWithUnicodePositions tests paste after cursor with various Unicode positions
func TestPasteAfterWithUnicodePositions(t *testing.T) {
	tests := []struct {
		name         string
		initialText  string
		yankText     string
		cursorCol    int
		expectedText string
	}{
		{
			name:         "Paste after ASCII before CJK",
			initialText:  "ABC世界",
			yankText:     "XYZ",
			cursorCol:    2, // After 'C'
			expectedText: "ABCXYZ世界",
		},
		{
			name:         "Paste CJK after ASCII",
			initialText:  "ABC",
			yankText:     "世界",
			cursorCol:    1, // After 'B'
			expectedText: "AB世界C",
		},
		{
			name:         "Paste CJK after CJK",
			initialText:  "世界Test",
			yankText:     "日本",
			cursorCol:    1, // After '界'
			expectedText: "世界日本Test",
		},
		{
			name:         "Paste emoji after CJK",
			initialText:  "中文",
			yankText:     "😀😎",
			cursorCol:    1, // After '文'
			expectedText: "中文😀😎",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create editor
			editor := NewEditor(WithContent(tt.initialText))
			m := editor.(*editorModel)

			// Set yank buffer
			m.yankBuffer = tt.yankText

			// Position cursor
			m.cursor.Col = tt.cursorCol

			// Paste after
			pasteAfter(m)

			// Check result
			got := m.buffer.text()
			if got != tt.expectedText {
				t.Errorf("%s\nGot:      %q\nExpected: %q",
					tt.name, got, tt.expectedText)
				t.Logf("Got bytes:      % x", []byte(got))
				t.Logf("Expected bytes: % x", []byte(tt.expectedText))
			}
		})
	}
}

// TestPasteBeforeWithUnicodePositions tests paste before cursor with various Unicode positions
func TestPasteBeforeWithUnicodePositions(t *testing.T) {
	tests := []struct {
		name         string
		initialText  string
		yankText     string
		cursorCol    int
		expectedText string
	}{
		{
			name:         "Paste before CJK",
			initialText:  "ABC世界",
			yankText:     "XYZ",
			cursorCol:    3, // Before '世'
			expectedText: "ABCXYZ世界",
		},
		{
			name:         "Paste CJK before ASCII",
			initialText:  "Test",
			yankText:     "世界",
			cursorCol:    2, // Before 's'
			expectedText: "Te世界st",
		},
		{
			name:         "Paste emoji before CJK",
			initialText:  "中文",
			yankText:     "😀",
			cursorCol:    1, // Before '文'
			expectedText: "中😀文",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create editor
			editor := NewEditor(WithContent(tt.initialText))
			m := editor.(*editorModel)

			// Set yank buffer
			m.yankBuffer = tt.yankText

			// Position cursor
			m.cursor.Col = tt.cursorCol

			// Paste before
			pasteBefore(m)

			// Check result
			got := m.buffer.text()
			if got != tt.expectedText {
				t.Errorf("%s\nGot:      %q\nExpected: %q",
					tt.name, got, tt.expectedText)
				t.Logf("Got bytes:      % x", []byte(got))
				t.Logf("Expected bytes: % x", []byte(tt.expectedText))
			}
		})
	}
}

// Helper to simulate key presses (for more realistic testing)
func simulateKeypress(m *editorModel, key string) {
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
	m.handleKeypress(msg)
}
