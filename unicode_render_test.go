// Package vimtea provides comprehensive Unicode rendering tests
package vimtea

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// TestRenderCursorInSegment_Unicode tests cursor rendering with multi-byte characters
func TestRenderCursorInSegment_Unicode(t *testing.T) {
	tests := []struct {
		name      string
		segment   string
		cursorCol int
		// We check that the output contains the cursor-styled character
		// and doesn't contain corrupted bytes like "è" from slicing Chinese chars
	}{
		{
			name:      "Cursor on ASCII in mixed content",
			segment:   "Hello世界",
			cursorCol: 0, // 'H'
		},
		{
			name:      "Cursor on first Chinese char",
			segment:   "Hello世界",
			cursorCol: 5, // '世'
		},
		{
			name:      "Cursor on second Chinese char",
			segment:   "Hello世界",
			cursorCol: 6, // '界'
		},
		{
			name:      "Cursor on emoji",
			segment:   "Hi😀there",
			cursorCol: 2, // '😀'
		},
		{
			name:      "Cursor after emoji",
			segment:   "Hi😀there",
			cursorCol: 3, // 't'
		},
		{
			name:      "Japanese text cursor",
			segment:   "こんにちは",
			cursorCol: 2, // 'に'
		},
		{
			name:      "Arabic text cursor",
			segment:   "مرحبا",
			cursorCol: 2,
		},
		{
			name:      "Mixed emoji and CJK",
			segment:   "🎉你好🌍世界",
			cursorCol: 3, // '🌍'
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := createTestEditor("test content")

			result := m.renderCursorInSegment(tt.segment, tt.cursorCol)

			// Check for corrupted UTF-8 sequences - these appear when byte-slicing
			// multi-byte characters incorrectly
			corruptedPatterns := []string{
				"è", "é", "ê", "ë", // Common when slicing Chinese UTF-8
				"ä", "å", "æ", // Other corruption patterns
				"\xef\xbf\xbd", // Unicode replacement character
			}

			for _, pattern := range corruptedPatterns {
				if strings.Contains(result, pattern) && !strings.Contains(tt.segment, pattern) {
					t.Errorf("Detected corrupted UTF-8 in output: found %q pattern\nInput: %q\nOutput: %q",
						pattern, tt.segment, result)
				}
			}

			// Verify the segment runes are preserved (accounting for cursor styling)
			segmentRunes := []rune(tt.segment)
			for i, r := range segmentRunes {
				if i != tt.cursorCol { // Skip cursor position as it's styled
					if !strings.ContainsRune(result, r) {
						t.Errorf("Missing rune %q (index %d) from output\nInput: %q\nOutput: %q",
							string(r), i, tt.segment, result)
					}
				}
			}
		})
	}
}

// TestRenderRegularCursorLine_Unicode tests full line rendering with Unicode
func TestRenderRegularCursorLine_Unicode(t *testing.T) {
	tests := []struct {
		name      string
		line      string
		cursorCol int
	}{
		{
			name:      "Chinese text line",
			line:      "这是一段中文文字",
			cursorCol: 3,
		},
		{
			name:      "Japanese hiragana",
			line:      "ひらがなテスト",
			cursorCol: 4,
		},
		{
			name:      "Korean text",
			line:      "안녕하세요",
			cursorCol: 2,
		},
		{
			name:      "Emoji sequence",
			line:      "🌟✨💫⭐🌙",
			cursorCol: 2,
		},
		{
			name:      "Mixed scripts",
			line:      "Hello世界こんにちは🌍",
			cursorCol: 7, // 'ん'
		},
		{
			name:      "Arabic RTL",
			line:      "مرحبا بالعالم",
			cursorCol: 5,
		},
		{
			name:      "Hebrew",
			line:      "שלום עולם",
			cursorCol: 3,
		},
		{
			name:      "Thai script",
			line:      "สวัสดี",
			cursorCol: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := createTestEditor(tt.line)
			m.cursor.Col = tt.cursorCol

			result := m.renderRegularCursorLine(tt.line)

			// Check for byte-slice corruption
			if containsCorruptedUTF8(result, tt.line) {
				t.Errorf("Detected corrupted UTF-8 in rendered line\nInput: %q\nOutput: %q",
					tt.line, result)
			}

			// Check all non-cursor runes are present
			lineRunes := []rune(tt.line)
			for i, r := range lineRunes {
				if i != tt.cursorCol {
					if !strings.ContainsRune(result, r) {
						t.Errorf("Missing rune %q (index %d)\nInput: %q\nOutput: %q",
							string(r), i, tt.line, result)
					}
				}
			}
		})
	}
}

// TestCursorNavigationUnicode tests that cursor navigation through Unicode is consistent
func TestCursorNavigationUnicode(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{"Chinese", "你好世界测试文字"},
		{"Japanese mixed", "ひらがなカタカナ漢字"},
		{"Emoji line", "🎉🌟✨💫⭐🌙☀️🌈"},
		{"Mixed CJK and emoji", "Hello世界🌍こんにちは"},
		{"Arabic", "مرحبا بالعالم"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := createTestEditor(tt.content)
			lineRunes := []rune(tt.content)

			// Navigate through each position and verify rendering
			for col := 0; col < len(lineRunes); col++ {
				m.cursor.Col = col
				result := m.renderRegularCursorLine(tt.content)

				if containsCorruptedUTF8(result, tt.content) {
					t.Errorf("Corruption at cursor position %d\nContent: %q\nOutput: %q",
						col, tt.content, result)
				}
			}
		})
	}
}

// TestVisualColumnTracking tests that visual column calculation is correct for wide chars
func TestVisualColumnTracking(t *testing.T) {
	tests := []struct {
		name          string
		line          string
		bufferCol     int
		expectedWidth int // Expected visual position
	}{
		{
			name:          "ASCII only",
			line:          "Hello",
			bufferCol:     5,
			expectedWidth: 5,
		},
		{
			name:          "Chinese chars (width 2 each)",
			line:          "你好",
			bufferCol:     2,
			expectedWidth: 4, // 2 chars * 2 width
		},
		{
			name:          "Mixed ASCII and Chinese",
			line:          "Hi你好",
			bufferCol:     4,
			expectedWidth: 6, // 2 + (2 * 2)
		},
		{
			name:          "Emoji (width 2)",
			line:          "A😀B",
			bufferCol:     3,
			expectedWidth: 4, // 1 + 2 + 1
		},
		{
			name:          "Japanese hiragana (width 2 each)",
			line:          "あいう",
			bufferCol:     3,
			expectedWidth: 6,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := bufferToVisualPosition(tt.line, tt.bufferCol)
			if result != tt.expectedWidth {
				t.Errorf("bufferToVisualPosition(%q, %d) = %d, want %d",
					tt.line, tt.bufferCol, result, tt.expectedWidth)
			}
		})
	}
}

// TestWrapCalculationUnicode tests wrap point calculation with Unicode
func TestWrapCalculationUnicode(t *testing.T) {
	tests := []struct {
		name           string
		line           string
		width          int
		expectedBreaks int
	}{
		{
			name:           "Chinese at width 10",
			line:           "你好世界测试", // 6 chars * 2 width = 12 visual
			width:          10,
			expectedBreaks: 1,
		},
		{
			name:           "Mixed content wrapping",
			line:           "Hello你好World", // 5 + 4 + 5 = 14 visual
			width:          8,
			expectedBreaks: 1,
		},
		{
			name:           "Emoji wrapping",
			line:           "🎉🌟✨💫⭐", // 5 * 2 = 10 visual
			width:          6,
			expectedBreaks: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			breaks := calculateLineWraps(tt.line, tt.width, tabWidth)
			if len(breaks) != tt.expectedBreaks {
				t.Errorf("calculateLineWraps(%q, %d) got %d breaks, want %d\nBreaks: %v",
					tt.line, tt.width, len(breaks), tt.expectedBreaks, breaks)
			}
		})
	}
}

// TestWrapSegmentContentUnicode tests extracting wrapped segments with Unicode
func TestWrapSegmentContentUnicode(t *testing.T) {
	line := "Hello你好World世界"
	width := 10
	breaks := calculateLineWraps(line, width, tabWidth)

	info := WrapInfo{
		BufferLine:  0,
		ScreenLines: len(breaks) + 1,
		BreakPoints: breaks,
	}

	// Get each segment and verify no corruption
	for wrapIdx := 0; wrapIdx <= len(breaks); wrapIdx++ {
		segment := getWrapSegmentContent(line, wrapIdx, info)

		if containsCorruptedUTF8(segment, line) {
			t.Errorf("Segment %d has corrupted UTF-8\nLine: %q\nSegment: %q",
				wrapIdx, line, segment)
		}

		// Verify segment contains valid runes from original
		for _, r := range segment {
			if !strings.ContainsRune(line, r) {
				t.Errorf("Segment %d contains rune %q not in original line",
					wrapIdx, string(r))
			}
		}
	}
}

// TestBufferScreenPositionRoundTrip tests buffer→screen→buffer conversion
func TestBufferScreenPositionRoundTrip(t *testing.T) {
	tests := []struct {
		name    string
		content string
		width   int
	}{
		{
			name:    "Chinese text",
			content: "这是一段很长的中文文字用于测试换行功能",
			width:   20,
		},
		{
			name:    "Japanese",
			content: "これは日本語のテストテキストです",
			width:   15,
		},
		{
			name:    "Mixed emoji and text",
			content: "Hello🌍World🎉Test✨End",
			width:   12,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := newBuffer(tt.content)
			wrapMap := buildWrapMap(buf, tt.width, tabWidth)

			lineRunes := []rune(tt.content)

			// Test round-trip for each buffer position
			for col := 0; col <= len(lineRunes); col++ {
				bufPos := BufferPos{Row: 0, Col: col}
				screenPos := bufferToScreen(bufPos, wrapMap, buf, tabWidth)
				backToBuffer := screenToBuffer(screenPos, wrapMap, buf, tabWidth)

				// Allow for end-of-line clamping
				expectedCol := col
				if expectedCol > len(lineRunes) {
					expectedCol = len(lineRunes)
				}

				if backToBuffer.Row != 0 {
					t.Errorf("Col %d: round-trip row mismatch: got %d, want 0",
						col, backToBuffer.Row)
				}

				// The round-trip should preserve the column (or clamp to line length)
				if backToBuffer.Col != expectedCol && backToBuffer.Col != col {
					t.Errorf("Col %d: round-trip col mismatch: got %d, want %d or %d",
						col, backToBuffer.Col, expectedCol, col)
				}
			}
		})
	}
}

// TestVisualSelectionUnicode tests visual selection rendering with Unicode
func TestVisualSelectionUnicode(t *testing.T) {
	tests := []struct {
		name     string
		line     string
		selStart int
		selEnd   int
	}{
		{
			name:     "Select Chinese chars",
			line:     "你好世界",
			selStart: 1,
			selEnd:   3,
		},
		{
			name:     "Select across mixed content",
			line:     "Hello世界Test",
			selStart: 3,
			selEnd:   8,
		},
		{
			name:     "Select emoji",
			line:     "A🎉B🌟C",
			selStart: 1,
			selEnd:   4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := createTestEditor(tt.line)
			m.mode = ModeVisual
			m.visualStart = Cursor{Row: 0, Col: tt.selStart}
			m.cursor = Cursor{Row: 0, Col: tt.selEnd}

			selStart, selEnd := m.GetSelectionBoundary()
			result := m.renderLineInVisualSelectionPlain(tt.line, 0, selStart, selEnd)

			if containsCorruptedUTF8(result, tt.line) {
				t.Errorf("Visual selection has corrupted UTF-8\nLine: %q\nOutput: %q",
					tt.line, result)
			}

			// All original runes should be present
			for _, r := range tt.line {
				if !strings.ContainsRune(result, r) {
					t.Errorf("Missing rune %q in selection output", string(r))
				}
			}
		})
	}
}

// containsCorruptedUTF8 checks if result contains byte-slice corruption
// that wasn't in the original string
func containsCorruptedUTF8(result, original string) bool {
	// Common corruption patterns from byte-slicing multi-byte UTF-8
	corruptionPatterns := []string{
		// These appear when Chinese UTF-8 (3 bytes) is byte-sliced
		"è", "é", "ê", "ë", "ì", "í", "î", "ï",
		// UTF-8 continuation bytes appearing alone
		"\x80", "\x81", "\x82", "\x83", "\x84", "\x85",
		// Replacement character
		"\ufffd",
	}

	for _, pattern := range corruptionPatterns {
		// Only flag if pattern is in result but NOT in original
		if strings.Contains(result, pattern) && !strings.Contains(original, pattern) {
			return true
		}
	}

	return false
}

// createTestEditor creates a minimal editor for testing
func createTestEditor(content string) *editorModel {
	m := &editorModel{
		buffer:        newBuffer(content),
		cursor:        Cursor{Row: 0, Col: 0},
		mode:          ModeNormal,
		cursorBlink:   true,
		cursorStyle:   lipgloss.NewStyle().Background(lipgloss.Color("7")),
		selectedStyle: lipgloss.NewStyle().Background(lipgloss.Color("4")),
	}
	return m
}
