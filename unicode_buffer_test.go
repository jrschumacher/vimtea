// Package vimtea - Unicode buffer operation tests
// These tests verify that buffer operations work correctly with multi-byte UTF-8 characters
package vimtea

import (
	"testing"
)

// =============================================================================
// Helper Function Tests
// =============================================================================

func TestRuneToByteIndex(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		runeIdx  int
		expected int
	}{
		{
			name:     "ASCII only",
			input:    "Hello",
			runeIdx:  2,
			expected: 2,
		},
		{
			name:     "Chinese characters - first char",
			input:    "你好世界",
			runeIdx:  0,
			expected: 0,
		},
		{
			name:     "Chinese characters - second char",
			input:    "你好世界",
			runeIdx:  1,
			expected: 3, // 你 is 3 bytes
		},
		{
			name:     "Chinese characters - third char",
			input:    "你好世界",
			runeIdx:  2,
			expected: 6, // 你好 is 6 bytes
		},
		{
			name:     "Mixed content - after ASCII",
			input:    "Hi你好",
			runeIdx:  2,
			expected: 2, // "Hi" is 2 bytes
		},
		{
			name:     "Mixed content - after Chinese",
			input:    "Hi你好",
			runeIdx:  3,
			expected: 5, // "Hi你" is 2+3=5 bytes
		},
		{
			name:     "Emoji",
			input:    "A🌍B",
			runeIdx:  1,
			expected: 1, // "A" is 1 byte
		},
		{
			name:     "Emoji - after",
			input:    "A🌍B",
			runeIdx:  2,
			expected: 5, // "A🌍" is 1+4=5 bytes
		},
		{
			name:     "Beyond string length",
			input:    "Hi",
			runeIdx:  10,
			expected: 2, // Returns byte length
		},
		{
			name:     "Zero index",
			input:    "你好",
			runeIdx:  0,
			expected: 0,
		},
		{
			name:     "Negative index",
			input:    "你好",
			runeIdx:  -1,
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := runeToByteIndex(tt.input, tt.runeIdx)
			if result != tt.expected {
				t.Errorf("runeToByteIndex(%q, %d) = %d, want %d",
					tt.input, tt.runeIdx, result, tt.expected)
			}
		})
	}
}

func TestByteToRuneIndex(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		byteIdx  int
		expected int
	}{
		{
			name:     "ASCII only",
			input:    "Hello",
			byteIdx:  2,
			expected: 2,
		},
		{
			name:     "Chinese - at start",
			input:    "你好世界",
			byteIdx:  0,
			expected: 0,
		},
		{
			name:     "Chinese - at second char",
			input:    "你好世界",
			byteIdx:  3,
			expected: 1, // byte 3 is start of second char
		},
		{
			name:     "Chinese - middle of char",
			input:    "你好世界",
			byteIdx:  4,
			expected: 1, // byte 4 is middle of second char, rounds to its start
		},
		{
			name:     "Mixed content",
			input:    "Hi你好",
			byteIdx:  2,
			expected: 2, // "Hi" complete
		},
		{
			name:     "Beyond string",
			input:    "Hi",
			byteIdx:  10,
			expected: 2, // Returns rune count
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := byteToRuneIndex(tt.input, tt.byteIdx)
			if result != tt.expected {
				t.Errorf("byteToRuneIndex(%q, %d) = %d, want %d",
					tt.input, tt.byteIdx, result, tt.expected)
			}
		})
	}
}

func TestRuneAt(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		runeIdx  int
		expected rune
	}{
		{"ASCII first", "Hello", 0, 'H'},
		{"ASCII middle", "Hello", 2, 'l'},
		{"Chinese first", "你好世界", 0, '你'},
		{"Chinese second", "你好世界", 1, '好'},
		{"Mixed - Chinese", "Hi你好", 2, '你'},
		{"Emoji", "A🌍B", 1, '🌍'},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := runeAt(tt.input, tt.runeIdx)
			if result != tt.expected {
				t.Errorf("runeAt(%q, %d) = %q, want %q",
					tt.input, tt.runeIdx, string(result), string(tt.expected))
			}
		})
	}
}

// =============================================================================
// Buffer Operation Tests - These demonstrate the bugs
// =============================================================================

func TestLineLength_Unicode(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected int // Expected rune count
	}{
		{
			name:     "ASCII",
			content:  "Hello",
			expected: 5,
		},
		{
			name:     "Chinese",
			content:  "你好世界",
			expected: 4, // 4 characters, not 12 bytes!
		},
		{
			name:     "Mixed",
			content:  "Hi你好",
			expected: 4, // 2 ASCII + 2 Chinese = 4 runes
		},
		{
			name:     "Emoji",
			content:  "A🌍B",
			expected: 3, // 3 characters
		},
		{
			name:     "Japanese",
			content:  "こんにちは",
			expected: 5, // 5 hiragana characters
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := newBuffer(tt.content)
			result := buf.lineLength(0)
			if result != tt.expected {
				t.Errorf("lineLength(%q) = %d, want %d (rune count)",
					tt.content, result, tt.expected)
			}
		})
	}
}

func TestInsertAt_Unicode(t *testing.T) {
	tests := []struct {
		name        string
		initial     string
		row         int
		col         int // Rune index
		insertText  string
		expected    string
	}{
		{
			name:       "Insert at start of Chinese",
			initial:    "你好世界",
			row:        0,
			col:        0,
			insertText: "X",
			expected:   "X你好世界",
		},
		{
			name:       "Insert in middle of Chinese",
			initial:    "你好世界",
			row:        0,
			col:        2, // After 你好
			insertText: "X",
			expected:   "你好X世界",
		},
		{
			name:       "Insert at end of Chinese",
			initial:    "你好世界",
			row:        0,
			col:        4, // After all 4 characters
			insertText: "X",
			expected:   "你好世界X",
		},
		{
			name:       "Insert Chinese into ASCII",
			initial:    "Hello",
			row:        0,
			col:        2,
			insertText: "你好",
			expected:   "He你好llo",
		},
		{
			name:       "Insert after emoji",
			initial:    "A🌍B",
			row:        0,
			col:        2, // After A and 🌍
			insertText: "X",
			expected:   "A🌍XB",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := newBuffer(tt.initial)
			buf.insertAt(tt.row, tt.col, tt.insertText)
			result := buf.Line(tt.row)
			if result != tt.expected {
				t.Errorf("insertAt(%q, %d, %d, %q) = %q, want %q",
					tt.initial, tt.row, tt.col, tt.insertText, result, tt.expected)
			}
		})
	}
}

func TestGetRange_Unicode(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		start    Cursor
		end      Cursor
		expected string
	}{
		{
			name:     "Get Chinese substring",
			content:  "你好世界",
			start:    Cursor{Row: 0, Col: 1},
			end:      Cursor{Row: 0, Col: 2},
			expected: "好世", // Characters at index 1 and 2
		},
		{
			name:     "Get mixed content",
			content:  "Hi你好World",
			start:    Cursor{Row: 0, Col: 2},
			end:      Cursor{Row: 0, Col: 3},
			expected: "你好", // Characters at index 2 and 3
		},
		{
			name:     "Get emoji",
			content:  "A🌍B🎉C",
			start:    Cursor{Row: 0, Col: 1},
			end:      Cursor{Row: 0, Col: 3},
			expected: "🌍B🎉", // Characters at index 1, 2, 3
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := newBuffer(tt.content)
			result := buf.getRange(tt.start, tt.end)
			if result != tt.expected {
				t.Errorf("getRange(%q, %v, %v) = %q, want %q",
					tt.content, tt.start, tt.end, result, tt.expected)
			}
		})
	}
}

func TestDeleteRange_Unicode(t *testing.T) {
	tests := []struct {
		name         string
		content      string
		start        Cursor
		end          Cursor
		expectedLine string
		expectedDel  string
	}{
		{
			name:         "Delete Chinese characters",
			content:      "你好世界",
			start:        Cursor{Row: 0, Col: 1},
			end:          Cursor{Row: 0, Col: 2},
			expectedLine: "你界",   // 好世 deleted
			expectedDel:  "好世",
		},
		{
			name:         "Delete mixed content",
			content:      "Hi你好World",
			start:        Cursor{Row: 0, Col: 2},
			end:          Cursor{Row: 0, Col: 3},
			expectedLine: "HiWorld", // 你好 deleted
			expectedDel:  "你好",
		},
		{
			name:         "Delete single emoji",
			content:      "A🌍B",
			start:        Cursor{Row: 0, Col: 1},
			end:          Cursor{Row: 0, Col: 1},
			expectedLine: "AB",  // 🌍 deleted
			expectedDel:  "🌍",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := newBuffer(tt.content)
			deleted := buf.deleteRange(tt.start, tt.end)
			result := buf.Line(0)

			if result != tt.expectedLine {
				t.Errorf("deleteRange line: got %q, want %q", result, tt.expectedLine)
			}
			if deleted != tt.expectedDel {
				t.Errorf("deleteRange deleted: got %q, want %q", deleted, tt.expectedDel)
			}
		})
	}
}

// =============================================================================
// Word Motion Tests
// =============================================================================

func TestIsWordSeparator_Unicode(t *testing.T) {
	// This test documents that Chinese/Japanese characters should NOT be
	// treated as word separators (they are words themselves)
	tests := []struct {
		name     string
		char     rune
		expected bool
	}{
		{"Space", ' ', true},
		{"Tab", '\t', true},
		{"Comma", ',', true},
		{"Period", '.', true},
		{"ASCII letter", 'a', false},
		{"ASCII digit", '5', false},
		// Unicode characters should not be word separators
		{"Chinese char", '你', false},
		{"Japanese hiragana", 'の', false},
		{"Emoji", '🌍', false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isWordSeparatorRune(tt.char)
			if result != tt.expected {
				t.Errorf("isWordSeparatorRune(%q) = %v, want %v",
					string(tt.char), result, tt.expected)
			}
		})
	}
}

// isWordSeparatorRune is now defined in commands.go

func TestGetWordBoundary_Unicode(t *testing.T) {
	// These tests verify word boundary detection works with Unicode
	tests := []struct {
		name          string
		content       string
		cursorCol     int
		expectedStart int
		expectedEnd   int
	}{
		{
			name:          "Word in ASCII",
			content:       "hello world",
			cursorCol:     2, // On 'l' in "hello"
			expectedStart: 0,
			expectedEnd:   5, // "hello" is 0-4, end is exclusive so 5
		},
		{
			name:          "Chinese word",
			content:       "你好 世界",
			cursorCol:     0, // On 你
			expectedStart: 0,
			expectedEnd:   2, // "你好" is at index 0-1
		},
		{
			name:          "Mixed - cursor on Chinese",
			content:       "Hello你好World",
			cursorCol:     5, // On 你
			expectedStart: 0, // The whole thing is one "word" without spaces
			expectedEnd:   12, // 12 characters total (indices 0-11), end is exclusive
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create editor and set cursor position
			m := &editorModel{
				buffer: newBuffer(tt.content),
				cursor: Cursor{Row: 0, Col: tt.cursorCol},
			}

			start, end := getWordBoundary(m)

			if start != tt.expectedStart || end != tt.expectedEnd {
				t.Errorf("getWordBoundary with cursor at %d: got (%d, %d), want (%d, %d)",
					tt.cursorCol, start, end, tt.expectedStart, tt.expectedEnd)
			}
		})
	}
}

// =============================================================================
// Integration Tests - Full Editor Operations
// =============================================================================

func TestInsertCharacter_Unicode(t *testing.T) {
	// Test that typing a character in insert mode works correctly with Unicode content
	tests := []struct {
		name        string
		initial     string
		cursorCol   int
		insertChar  string
		expected    string
		expectedCol int
	}{
		{
			name:        "Insert after Chinese char",
			initial:     "你好",
			cursorCol:   1, // After 你
			insertChar:  "X",
			expected:    "你X好",
			expectedCol: 2,
		},
		{
			name:        "Insert Chinese into ASCII",
			initial:     "Hello",
			cursorCol:   2,
			insertChar:  "你",
			expected:    "He你llo",
			expectedCol: 3,
		},
		{
			name:        "Insert after emoji",
			initial:     "A🌍B",
			cursorCol:   2, // After 🌍
			insertChar:  "X",
			expected:    "A🌍XB",
			expectedCol: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &editorModel{
				buffer:   newBuffer(tt.initial),
				cursor:   Cursor{Row: 0, Col: tt.cursorCol},
				mode:     ModeInsert,
				wordWrap: false,
			}

			// Simulate insert
			m.buffer.saveUndoState(m.cursor)
			line := m.buffer.Line(0)

			// This is the operation that needs to use rune indices
			byteCol := runeToByteIndex(line, m.cursor.Col)
			newLine := line[:byteCol] + tt.insertChar + line[byteCol:]
			m.buffer.setLine(0, newLine)
			m.cursor.Col++

			result := m.buffer.Line(0)
			if result != tt.expected {
				t.Errorf("Insert result: got %q, want %q", result, tt.expected)
			}
			if m.cursor.Col != tt.expectedCol {
				t.Errorf("Cursor col: got %d, want %d", m.cursor.Col, tt.expectedCol)
			}
		})
	}
}
