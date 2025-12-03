package vimtea

import (
	"strings"
	"testing"
)

func TestCalculateLineWraps_NoWrap(t *testing.T) {
	// Short line that doesn't need wrapping
	line := "Hello, World!"
	breaks := calculateLineWraps(line, 80, 4)

	if len(breaks) != 0 {
		t.Errorf("Expected no breaks for short line, got %v", breaks)
	}
}

func TestCalculateLineWraps_SingleWrap(t *testing.T) {
	// Line that wraps once at width 20
	line := "Hello, this is a long line that should wrap"
	breaks := calculateLineWraps(line, 20, 4)

	if len(breaks) < 1 {
		t.Errorf("Expected at least one break, got %v", breaks)
	}

	// First break should be at or before position 20
	if breaks[0] > 20 {
		t.Errorf("Expected first break at or before 20, got %d", breaks[0])
	}
}

func TestCalculateLineWraps_MultipleWraps(t *testing.T) {
	// Long line that wraps multiple times
	line := strings.Repeat("a", 100)
	breaks := calculateLineWraps(line, 20, 4)

	// 100 chars at width 20 = 5 lines = 4 breaks
	expectedBreaks := 4
	if len(breaks) != expectedBreaks {
		t.Errorf("Expected %d breaks for 100 char line at width 20, got %d", expectedBreaks, len(breaks))
	}

	// Verify break positions
	for i, bp := range breaks {
		expected := (i + 1) * 20
		if bp != expected {
			t.Errorf("Break %d: expected at %d, got %d", i, expected, bp)
		}
	}
}

func TestCalculateLineWraps_ExactWidth(t *testing.T) {
	// Line exactly matches wrap width
	line := strings.Repeat("a", 20)
	breaks := calculateLineWraps(line, 20, 4)

	// Should have no breaks since it fits exactly
	if len(breaks) != 0 {
		t.Errorf("Expected no breaks for line matching exact width, got %v", breaks)
	}
}

func TestCalculateLineWraps_EmptyLine(t *testing.T) {
	line := ""
	breaks := calculateLineWraps(line, 20, 4)

	if len(breaks) != 0 {
		t.Errorf("Expected no breaks for empty line, got %v", breaks)
	}
}

func TestCalculateLineWraps_WithTabs(t *testing.T) {
	// Tab at start takes 4 visual spaces (assuming tabWidth=4)
	line := "\tHello"
	breaks := calculateLineWraps(line, 10, 4)

	// "\t" = 4 visual spaces, "Hello" = 5 chars = 9 total
	// Should not wrap
	if len(breaks) != 0 {
		t.Errorf("Expected no breaks, got %v", breaks)
	}

	// Now with a narrower width
	breaks = calculateLineWraps(line, 8, 4)
	// Should wrap after the tab (4 spaces) since "Hello" won't fit
	if len(breaks) != 1 {
		t.Errorf("Expected 1 break for tab+text at width 8, got %d", len(breaks))
	}
}

func TestCalculateLineWraps_ZeroWidth(t *testing.T) {
	line := "Hello"
	breaks := calculateLineWraps(line, 0, 4)

	// Zero width should return nil
	if breaks != nil {
		t.Errorf("Expected nil breaks for zero width, got %v", breaks)
	}
}

func TestBuildWrapMap_SingleLine(t *testing.T) {
	buf := newBuffer("Hello, World!")
	wrapMap := buildWrapMap(buf, 80, 4)

	if len(wrapMap) != 1 {
		t.Errorf("Expected 1 entry in wrap map, got %d", len(wrapMap))
	}

	if wrapMap[0].ScreenLines != 1 {
		t.Errorf("Expected 1 screen line, got %d", wrapMap[0].ScreenLines)
	}
}

func TestBuildWrapMap_MultipleLines(t *testing.T) {
	buf := newBuffer("Line 1\nLine 2\nLine 3")
	wrapMap := buildWrapMap(buf, 80, 4)

	if len(wrapMap) != 3 {
		t.Errorf("Expected 3 entries in wrap map, got %d", len(wrapMap))
	}

	for i, info := range wrapMap {
		if info.BufferLine != i {
			t.Errorf("Entry %d: expected BufferLine %d, got %d", i, i, info.BufferLine)
		}
		if info.ScreenLines != 1 {
			t.Errorf("Entry %d: expected 1 screen line, got %d", i, info.ScreenLines)
		}
	}
}

func TestBuildWrapMap_WithWrapping(t *testing.T) {
	// First line wraps, second doesn't
	buf := newBuffer(strings.Repeat("a", 50) + "\nShort")
	wrapMap := buildWrapMap(buf, 20, 4)

	if len(wrapMap) != 2 {
		t.Errorf("Expected 2 entries, got %d", len(wrapMap))
	}

	// First line: 50 chars at width 20 = 3 screen lines (2 breaks)
	if wrapMap[0].ScreenLines != 3 {
		t.Errorf("Expected 3 screen lines for first line, got %d", wrapMap[0].ScreenLines)
	}

	// Second line: "Short" = 1 screen line
	if wrapMap[1].ScreenLines != 1 {
		t.Errorf("Expected 1 screen line for second line, got %d", wrapMap[1].ScreenLines)
	}
}

func TestTotalScreenLines(t *testing.T) {
	buf := newBuffer(strings.Repeat("a", 50) + "\nShort\n" + strings.Repeat("b", 30))
	wrapMap := buildWrapMap(buf, 20, 4)

	total := totalScreenLines(wrapMap)
	// Line 1: 50 chars = 3 screen lines
	// Line 2: 5 chars = 1 screen line
	// Line 3: 30 chars = 2 screen lines
	// Total = 6
	expected := 6
	if total != expected {
		t.Errorf("Expected %d total screen lines, got %d", expected, total)
	}
}

func TestBufferToScreen_NoWrapping(t *testing.T) {
	buf := newBuffer("Line 1\nLine 2\nLine 3")
	wrapMap := buildWrapMap(buf, 80, 4)

	// Position at start of line 2
	pos := BufferPos{Row: 1, Col: 0}
	screen := bufferToScreen(pos, wrapMap, buf, 4)

	if screen.Row != 1 || screen.Col != 0 {
		t.Errorf("Expected (1, 0), got (%d, %d)", screen.Row, screen.Col)
	}

	// Position in middle of line 3
	pos = BufferPos{Row: 2, Col: 3}
	screen = bufferToScreen(pos, wrapMap, buf, 4)

	if screen.Row != 2 || screen.Col != 3 {
		t.Errorf("Expected (2, 3), got (%d, %d)", screen.Row, screen.Col)
	}
}

func TestBufferToScreen_WithWrapping(t *testing.T) {
	buf := newBuffer(strings.Repeat("a", 50) + "\nShort")
	wrapMap := buildWrapMap(buf, 20, 4)

	// Position at start of wrapped line
	pos := BufferPos{Row: 0, Col: 0}
	screen := bufferToScreen(pos, wrapMap, buf, 4)
	if screen.Row != 0 || screen.Col != 0 {
		t.Errorf("Expected (0, 0), got (%d, %d)", screen.Row, screen.Col)
	}

	// Position in second wrap segment of first line (col 25)
	pos = BufferPos{Row: 0, Col: 25}
	screen = bufferToScreen(pos, wrapMap, buf, 4)
	if screen.Row != 1 {
		t.Errorf("Expected screen row 1 for buffer col 25, got %d", screen.Row)
	}
	if screen.Col != 5 {
		t.Errorf("Expected screen col 5 (25-20), got %d", screen.Col)
	}

	// Position at start of second buffer line
	pos = BufferPos{Row: 1, Col: 0}
	screen = bufferToScreen(pos, wrapMap, buf, 4)
	// First buffer line takes 3 screen lines, so second starts at row 3
	if screen.Row != 3 {
		t.Errorf("Expected screen row 3 for second buffer line, got %d", screen.Row)
	}
}

func TestScreenToBuffer_NoWrapping(t *testing.T) {
	buf := newBuffer("Line 1\nLine 2\nLine 3")
	wrapMap := buildWrapMap(buf, 80, 4)

	// Screen position (1, 2)
	pos := ScreenPos{Row: 1, Col: 2}
	bufPos := screenToBuffer(pos, wrapMap, buf, 4)

	if bufPos.Row != 1 || bufPos.Col != 2 {
		t.Errorf("Expected (1, 2), got (%d, %d)", bufPos.Row, bufPos.Col)
	}
}

func TestScreenToBuffer_WithWrapping(t *testing.T) {
	buf := newBuffer(strings.Repeat("a", 50) + "\nShort")
	wrapMap := buildWrapMap(buf, 20, 4)

	// Screen row 1 (second segment of first buffer line)
	pos := ScreenPos{Row: 1, Col: 5}
	bufPos := screenToBuffer(pos, wrapMap, buf, 4)

	if bufPos.Row != 0 {
		t.Errorf("Expected buffer row 0, got %d", bufPos.Row)
	}
	// Col should be 20 + 5 = 25
	if bufPos.Col != 25 {
		t.Errorf("Expected buffer col 25, got %d", bufPos.Col)
	}

	// Screen row 3 (second buffer line)
	pos = ScreenPos{Row: 3, Col: 2}
	bufPos = screenToBuffer(pos, wrapMap, buf, 4)

	if bufPos.Row != 1 {
		t.Errorf("Expected buffer row 1, got %d", bufPos.Row)
	}
	if bufPos.Col != 2 {
		t.Errorf("Expected buffer col 2, got %d", bufPos.Col)
	}
}

func TestScreenRowToBufferLine(t *testing.T) {
	buf := newBuffer(strings.Repeat("a", 50) + "\nShort")
	wrapMap := buildWrapMap(buf, 20, 4)

	tests := []struct {
		screenRow  int
		wantBufRow int
		wantWrapIdx int
	}{
		{0, 0, 0}, // First segment of first line
		{1, 0, 1}, // Second segment of first line
		{2, 0, 2}, // Third segment of first line
		{3, 1, 0}, // First segment of second line
	}

	for _, tc := range tests {
		bufRow, wrapIdx := screenRowToBufferLine(tc.screenRow, wrapMap)
		if bufRow != tc.wantBufRow || wrapIdx != tc.wantWrapIdx {
			t.Errorf("screenRow %d: expected (%d, %d), got (%d, %d)",
				tc.screenRow, tc.wantBufRow, tc.wantWrapIdx, bufRow, wrapIdx)
		}
	}
}

func TestBufferLineToScreenRow(t *testing.T) {
	buf := newBuffer(strings.Repeat("a", 50) + "\nShort\n" + strings.Repeat("b", 30))
	wrapMap := buildWrapMap(buf, 20, 4)

	tests := []struct {
		bufferLine    int
		wantScreenRow int
	}{
		{0, 0}, // First buffer line starts at screen row 0
		{1, 3}, // Second buffer line starts at screen row 3 (after 3 screen rows)
		{2, 4}, // Third buffer line starts at screen row 4
	}

	for _, tc := range tests {
		screenRow := bufferLineToScreenRow(tc.bufferLine, wrapMap)
		if screenRow != tc.wantScreenRow {
			t.Errorf("bufferLine %d: expected screen row %d, got %d",
				tc.bufferLine, tc.wantScreenRow, screenRow)
		}
	}
}

func TestGetWrapSegmentContent(t *testing.T) {
	line := "abcdefghij1234567890ABCDEFGHIJ"
	info := WrapInfo{
		BufferLine:  0,
		ScreenLines: 3,
		BreakPoints: []int{10, 20},
	}

	// First segment
	content := getWrapSegmentContent(line, 0, info)
	if content != "abcdefghij" {
		t.Errorf("Segment 0: expected 'abcdefghij', got '%s'", content)
	}

	// Second segment
	content = getWrapSegmentContent(line, 1, info)
	if content != "1234567890" {
		t.Errorf("Segment 1: expected '1234567890', got '%s'", content)
	}

	// Third segment
	content = getWrapSegmentContent(line, 2, info)
	if content != "ABCDEFGHIJ" {
		t.Errorf("Segment 2: expected 'ABCDEFGHIJ', got '%s'", content)
	}
}

func TestIsFirstWrapSegment(t *testing.T) {
	buf := newBuffer(strings.Repeat("a", 50) + "\nShort")
	wrapMap := buildWrapMap(buf, 20, 4)

	tests := []struct {
		screenRow int
		wantFirst bool
	}{
		{0, true},  // First segment of first line
		{1, false}, // Second segment of first line
		{2, false}, // Third segment of first line
		{3, true},  // First segment of second line
	}

	for _, tc := range tests {
		isFirst := isFirstWrapSegment(tc.screenRow, wrapMap)
		if isFirst != tc.wantFirst {
			t.Errorf("screenRow %d: expected isFirst=%v, got %v",
				tc.screenRow, tc.wantFirst, isFirst)
		}
	}
}

func TestRoundTrip_BufferScreenBuffer(t *testing.T) {
	// Test that converting buffer -> screen -> buffer gives back original
	buf := newBuffer(strings.Repeat("a", 50) + "\nShort\n" + strings.Repeat("b", 30))
	wrapMap := buildWrapMap(buf, 20, 4)

	testPositions := []BufferPos{
		{0, 0},
		{0, 10},
		{0, 25},
		{0, 45},
		{1, 0},
		{1, 3},
		{2, 0},
		{2, 15},
	}

	for _, origPos := range testPositions {
		screenPos := bufferToScreen(origPos, wrapMap, buf, 4)
		resultPos := screenToBuffer(screenPos, wrapMap, buf, 4)

		if resultPos.Row != origPos.Row || resultPos.Col != origPos.Col {
			t.Errorf("Round trip failed: orig (%d, %d) -> screen (%d, %d) -> result (%d, %d)",
				origPos.Row, origPos.Col, screenPos.Row, screenPos.Col, resultPos.Row, resultPos.Col)
		}
	}
}

// UTF-8 Multi-byte Character Tests

func TestCalculateLineWraps_UTF8_Emoji(t *testing.T) {
	// Emoji characters (4 bytes in UTF-8, but 1 character)
	// Line with emojis that should count as 1 character each
	line := "Hello 👋 World 🌍 Test"
	// "Hello " (6) + "👋" (1) + " World " (7) + "🌍" (1) + " Test" (5) = 20 chars
	breaks := calculateLineWraps(line, 15, 4)

	// Should wrap since we have 20 chars at width 15
	if len(breaks) < 1 {
		t.Errorf("Expected at least 1 break for emoji line at width 15, got %d", len(breaks))
	}
}

func TestCalculateLineWraps_UTF8_Chinese(t *testing.T) {
	// Chinese characters (3 bytes in UTF-8, but 2 terminal cells each)
	line := "你好世界Hello"
	// "你好世界" (4 chars × 2 = 8 cells) + "Hello" (5 cells) = 13 cells total
	// At width 8, should wrap after "你好世界" (8 cells) since "H" would make 9
	breaks := calculateLineWraps(line, 8, 4)

	// Should wrap once
	if len(breaks) != 1 {
		t.Errorf("Expected 1 break for Chinese+English line at width 8, got %d", len(breaks))
	}
	// First break should be at character index 4 (after 4 Chinese chars = 8 cells)
	if len(breaks) > 0 && breaks[0] != 4 {
		t.Errorf("Expected break at character 4, got %d", breaks[0])
	}
}

func TestCalculateLineWraps_UTF8_MixedScript(t *testing.T) {
	// Mixed script: English, emoji, Japanese
	line := "Hello🌸こんにちは"
	// "Hello" (5 cells) + "🌸" (2 cells) + "こんにちは" (5 × 2 = 10 cells) = 17 cells total
	// At width 7, should wrap after "Hello🌸" (7 cells exactly)
	breaks := calculateLineWraps(line, 7, 4)

	// Should wrap twice: after "Hello🌸" (7 cells), then Japanese wraps again
	// Japanese: "こん" = 4 cells, "に" would make 6, "ち" would make 8 > 7, wrap at char 8
	// Then "ちは" = 4 cells
	if len(breaks) < 1 {
		t.Errorf("Expected at least 1 break for mixed script at width 7, got %d", len(breaks))
	}
	// First break at char 6 (after "Hello🌸")
	if len(breaks) > 0 && breaks[0] != 6 {
		t.Errorf("Expected first break at character 6, got %d", breaks[0])
	}
}

func TestGetWrapSegmentContent_UTF8(t *testing.T) {
	// Test segment extraction with multi-byte characters
	line := "Hello🌍World🚀Test"
	// Characters: H e l l o 🌍 W o r l d 🚀 T e s t
	// Indices:    0 1 2 3 4 5  6 7 8 9 10 11 12 13 14 15

	info := WrapInfo{
		BufferLine:  0,
		ScreenLines: 2,
		BreakPoints: []int{6}, // Break after "Hello🌍"
	}

	// First segment: "Hello🌍"
	content := getWrapSegmentContent(line, 0, info)
	if content != "Hello🌍" {
		t.Errorf("Segment 0: expected 'Hello🌍', got '%s'", content)
	}

	// Second segment: "World🚀Test"
	content = getWrapSegmentContent(line, 1, info)
	if content != "World🚀Test" {
		t.Errorf("Segment 1: expected 'World🚀Test', got '%s'", content)
	}
}

func TestBufferToScreen_UTF8(t *testing.T) {
	// Test buffer to screen conversion with multi-byte characters
	// "Hello" (5 cells) + "🌍" (2 cells) + "World" (5 cells) = 12 cells
	line := "Hello🌍World"
	buf := newBuffer(line)
	wrapMap := buildWrapMap(buf, 7, 4) // Wrap at width 7

	// "Hello🌍" = 7 cells exactly, then wrap
	// Position at character index 6 = 'W' should be on second screen row
	pos := BufferPos{Row: 0, Col: 6}
	screen := bufferToScreen(pos, wrapMap, buf, 4)

	// Should be on second screen row, col 0 (start of "World")
	if screen.Row != 1 {
		t.Errorf("Expected screen row 1 for 'W' after wrap, got %d", screen.Row)
	}
	if screen.Col != 0 {
		t.Errorf("Expected screen col 0, got %d", screen.Col)
	}
}

func TestScreenToBuffer_UTF8(t *testing.T) {
	// Test screen to buffer conversion with multi-byte characters
	// "Hello" (5 cells) + "🌍" (2 cells) + "World" (5 cells) = 12 cells
	line := "Hello🌍World"
	buf := newBuffer(line)
	wrapMap := buildWrapMap(buf, 7, 4) // Wrap at width 7

	// "Hello🌍" = 7 cells exactly, wrap at char index 6
	// Second screen row starts at char 6 ('W')
	// Screen col 2 means 2 cells into "World" = char index 8 (the 'r')
	pos := ScreenPos{Row: 1, Col: 2}
	bufPos := screenToBuffer(pos, wrapMap, buf, 4)

	if bufPos.Row != 0 {
		t.Errorf("Expected buffer row 0, got %d", bufPos.Row)
	}
	// Char 6 (start of second segment) + 2 = 8
	if bufPos.Col != 8 {
		t.Errorf("Expected buffer col 8, got %d", bufPos.Col)
	}
}

func TestRoundTrip_UTF8(t *testing.T) {
	// Test round-trip conversion with multi-byte characters
	// Use a simple line to verify round-trip works
	line := "Hello🌍World"
	buf := newBuffer(line)
	wrapMap := buildWrapMap(buf, 7, 4) // Wrap at width 7, break at char 6

	testPositions := []BufferPos{
		{0, 0},  // 'H' (first segment)
		{0, 4},  // 'o' (first segment)
		{0, 5},  // '🌍' (first segment)
		{0, 6},  // 'W' (second segment, first char)
		{0, 9},  // 'l' (second segment)
		{0, 10}, // 'd' (second segment, last char)
	}

	for _, origPos := range testPositions {
		screenPos := bufferToScreen(origPos, wrapMap, buf, 4)
		resultPos := screenToBuffer(screenPos, wrapMap, buf, 4)

		if resultPos.Row != origPos.Row || resultPos.Col != origPos.Col {
			t.Errorf("UTF-8 round trip failed: orig (%d, %d) -> screen (%d, %d) -> result (%d, %d)",
				origPos.Row, origPos.Col, screenPos.Row, screenPos.Col, resultPos.Row, resultPos.Col)
		}
	}
}

func TestRuneSubstring(t *testing.T) {
	tests := []struct {
		input    string
		start    int
		end      int
		expected string
	}{
		{"Hello", 0, 5, "Hello"},
		{"Hello", 1, 4, "ell"},
		{"Hello🌍World", 5, 7, "🌍W"},
		{"你好世界", 1, 3, "好世"},
		{"Hello🌍World", 0, 6, "Hello🌍"},
		{"", 0, 0, ""},
		{"Hello", 0, 10, "Hello"}, // end beyond length
		{"Hello", -1, 3, "Hel"},   // negative start
		{"Hello", 3, 2, ""},       // start > end
	}

	for _, tc := range tests {
		result := runeSubstring(tc.input, tc.start, tc.end)
		if result != tc.expected {
			t.Errorf("runeSubstring(%q, %d, %d): expected %q, got %q",
				tc.input, tc.start, tc.end, tc.expected, result)
		}
	}
}

func TestRuneLen(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"Hello", 5},
		{"你好", 2},
		{"Hello🌍World", 11},
		{"", 0},
		{"🌍🚀✨", 3},
	}

	for _, tc := range tests {
		result := runeLen(tc.input)
		if result != tc.expected {
			t.Errorf("runeLen(%q): expected %d, got %d", tc.input, tc.expected, result)
		}
	}
}
