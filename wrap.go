// Package vimtea provides a Vim-like text editor component for terminal applications
package vimtea

import (
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
)

// runeSubstring returns a substring using character (rune) indices, not byte indices.
// This is safe for multi-byte UTF-8 characters.
func runeSubstring(s string, start, end int) string {
	runes := []rune(s)
	if start < 0 {
		start = 0
	}
	if end > len(runes) {
		end = len(runes)
	}
	if start >= end {
		return ""
	}
	return string(runes[start:end])
}

// runeLen returns the number of runes (characters) in a string.
func runeLen(s string) int {
	return utf8.RuneCountInString(s)
}

// runeWidth returns the display width of a rune in terminal cells.
// Wide characters (CJK, emojis) return 2, normal characters return 1.
// Uses go-runewidth for accurate terminal width calculation.
func runeWidth(r rune) int {
	// Tabs are handled separately by the caller
	if r == '\t' {
		return 1 // Placeholder, tabs handled elsewhere
	}
	return runewidth.RuneWidth(r)
}

// stringWidth returns the display width of a string in terminal cells.
func stringWidth(s string) int {
	return runewidth.StringWidth(s)
}

// runeToByteIndex converts a rune index to a byte index in a string.
// If runeIdx is beyond the string length, returns the byte length.
func runeToByteIndex(s string, runeIdx int) int {
	if runeIdx <= 0 {
		return 0
	}

	byteIdx := 0
	runeCount := 0
	for byteIdx < len(s) && runeCount < runeIdx {
		_, size := utf8.DecodeRuneInString(s[byteIdx:])
		byteIdx += size
		runeCount++
	}
	return byteIdx
}

// byteToRuneIndex converts a byte index to a rune index in a string.
// If byteIdx is in the middle of a multi-byte character, returns the rune index
// of that character (rounds down to the start of the character).
func byteToRuneIndex(s string, byteIdx int) int {
	if byteIdx <= 0 {
		return 0
	}
	if byteIdx >= len(s) {
		return utf8.RuneCountInString(s)
	}

	// Iterate through the string, tracking byte position and rune index.
	// Return the rune index when we find the rune that contains byteIdx.
	runeIdx := 0
	currentBytePos := 0
	for _, r := range s {
		runeSize := utf8.RuneLen(r)
		// If byteIdx falls within this rune's byte range, return this rune index
		if byteIdx >= currentBytePos && byteIdx < currentBytePos+runeSize {
			return runeIdx
		}
		currentBytePos += runeSize
		runeIdx++
	}
	return runeIdx
}

// runeAt returns the rune at the given rune index in a string.
// Returns utf8.RuneError if the index is out of bounds.
func runeAt(s string, runeIdx int) rune {
	if runeIdx < 0 {
		return utf8.RuneError
	}

	runeCount := 0
	for _, r := range s {
		if runeCount == runeIdx {
			return r
		}
		runeCount++
	}
	return utf8.RuneError
}

// BufferPos represents a position in the actual text buffer
type BufferPos struct {
	Row int // Line number in buffer (0-indexed)
	Col int // Character offset in line
}

// ScreenPos represents a position on the rendered screen
type ScreenPos struct {
	Row int // Visual row on screen (0-indexed, includes wrapped portions)
	Col int // Visual column on screen
}

// WrapInfo holds wrap information for a single buffer line
type WrapInfo struct {
	BufferLine  int   // Which buffer line this represents
	ScreenLines int   // How many screen lines this buffer line occupies
	BreakPoints []int // Column positions where wraps occur (visual positions)
}

// wrapConfig holds configuration for wrap calculations
type wrapConfig struct {
	width    int // Wrap width (viewport width or fixed width)
	tabWidth int // Tab width for visual calculations
}

// defaultWrapConfig returns the default wrap configuration
func defaultWrapConfig(width int) wrapConfig {
	return wrapConfig{
		width:    width,
		tabWidth: tabWidth, // Use the global tabWidth from view.go
	}
}

// calculateLineWraps calculates wrap points for a single line given a width.
// Returns a slice of character indices where wraps should occur.
// For example, if a line wraps at visual positions 80 and 160,
// BreakPoints would contain the character indices corresponding to those positions.
func calculateLineWraps(line string, width int, tw int) []int {
	if width <= 0 {
		return nil
	}

	var breakPoints []int
	visualCol := 0
	charIdx := 0

	for _, r := range line {
		var charWidth int
		if r == '\t' {
			// Tab advances to the next tab stop
			charWidth = tw - (visualCol % tw)
		} else {
			// Use proper width for wide characters (CJK, emojis)
			charWidth = runeWidth(r)
		}

		// Check if this character would push us past the wrap width
		if visualCol+charWidth > width && visualCol > 0 {
			// Record the character index where the wrap occurs
			breakPoints = append(breakPoints, charIdx)
			visualCol = charWidth // Start new line with this character's width
		} else {
			visualCol += charWidth
		}

		charIdx++
	}

	return breakPoints
}

// buildWrapMap builds a wrap map for the entire buffer.
// Each entry in the returned slice corresponds to one buffer line.
func buildWrapMap(buf *buffer, width int, tw int) []WrapInfo {
	if width <= 0 {
		// No wrapping when width is invalid
		wrapMap := make([]WrapInfo, buf.lineCount())
		for i := 0; i < buf.lineCount(); i++ {
			wrapMap[i] = WrapInfo{
				BufferLine:  i,
				ScreenLines: 1,
				BreakPoints: nil,
			}
		}
		return wrapMap
	}

	wrapMap := make([]WrapInfo, buf.lineCount())
	for i := 0; i < buf.lineCount(); i++ {
		line := buf.Line(i)
		breakPoints := calculateLineWraps(line, width, tw)
		screenLines := len(breakPoints) + 1 // Number of screen lines = breaks + 1

		wrapMap[i] = WrapInfo{
			BufferLine:  i,
			ScreenLines: screenLines,
			BreakPoints: breakPoints,
		}
	}

	return wrapMap
}

// bufferToScreen converts a buffer position to a screen position.
// The screen position accounts for all wrapped lines above the given position.
func bufferToScreen(pos BufferPos, wrapMap []WrapInfo, buf *buffer, tw int) ScreenPos {
	if len(wrapMap) == 0 {
		return ScreenPos{Row: pos.Row, Col: pos.Col}
	}

	// Count screen rows for all buffer lines before this one
	screenRow := 0
	for i := 0; i < pos.Row && i < len(wrapMap); i++ {
		screenRow += wrapMap[i].ScreenLines
	}

	// Now determine which screen row within this buffer line
	if pos.Row >= len(wrapMap) {
		return ScreenPos{Row: screenRow, Col: pos.Col}
	}

	info := wrapMap[pos.Row]
	line := ""
	if pos.Row < buf.lineCount() {
		line = buf.Line(pos.Row)
	}

	// Calculate visual column position
	visualCol := bufferToVisualPosition(line, pos.Col)

	// Find which wrap segment we're in
	wrapIdx := 0
	prevBreak := 0
	for i, bp := range info.BreakPoints {
		bpVisual := bufferToVisualPosition(line, bp)
		if pos.Col < bp {
			break
		}
		wrapIdx = i + 1
		prevBreak = bpVisual
	}

	// Calculate column within the wrapped segment
	screenCol := visualCol - prevBreak

	return ScreenPos{
		Row: screenRow + wrapIdx,
		Col: screenCol,
	}
}

// screenToBuffer converts a screen position to a buffer position.
// Returns the buffer position that corresponds to the given screen coordinates.
func screenToBuffer(pos ScreenPos, wrapMap []WrapInfo, buf *buffer, tw int) BufferPos {
	if len(wrapMap) == 0 {
		return BufferPos{Row: pos.Row, Col: pos.Col}
	}

	// Find which buffer line this screen row belongs to
	screenRow := 0
	for bufRow, info := range wrapMap {
		if screenRow+info.ScreenLines > pos.Row {
			// This is the buffer line
			wrapIdx := pos.Row - screenRow

			line := ""
			if bufRow < buf.lineCount() {
				line = buf.Line(bufRow)
			}

			// Calculate the buffer column from the screen column
			bufCol := screenColToBufferCol(line, wrapIdx, pos.Col, info, tw)

			return BufferPos{
				Row: bufRow,
				Col: bufCol,
			}
		}
		screenRow += info.ScreenLines
	}

	// If we're past all content, return end of buffer
	lastRow := len(wrapMap) - 1
	if lastRow < 0 {
		lastRow = 0
	}
	lastCol := 0
	if lastRow < buf.lineCount() {
		lastCol = buf.lineLength(lastRow)
	}

	return BufferPos{Row: lastRow, Col: lastCol}
}

// screenColToBufferCol converts a screen column to a buffer column.
// Takes into account the wrap index and tab expansion.
// Uses character (rune) indices, safe for multi-byte UTF-8 characters.
func screenColToBufferCol(line string, wrapIdx int, screenCol int, info WrapInfo, tw int) int {
	// Calculate the starting buffer column for this wrap segment
	startCol := 0
	if wrapIdx > 0 && wrapIdx-1 < len(info.BreakPoints) {
		startCol = info.BreakPoints[wrapIdx-1]
	}

	// Calculate the ending buffer column for this wrap segment
	lineRuneLen := runeLen(line)
	endCol := lineRuneLen
	if wrapIdx < len(info.BreakPoints) {
		endCol = info.BreakPoints[wrapIdx]
	}

	// Convert line to runes for safe iteration
	runes := []rune(line)

	// Find the buffer column that corresponds to the screen column
	visualCol := 0
	for i := startCol; i < endCol && i < len(runes); i++ {
		r := runes[i]
		var charWidth int
		if r == '\t' {
			charWidth = tw - (visualCol % tw)
		} else {
			charWidth = runeWidth(r)
		}

		if visualCol+charWidth > screenCol {
			return i
		}

		visualCol += charWidth
	}

	// Return end of segment if we couldn't find exact position
	if endCol > lineRuneLen {
		return lineRuneLen
	}
	return endCol
}

// totalScreenLines returns the total number of screen lines for the entire document.
func totalScreenLines(wrapMap []WrapInfo) int {
	total := 0
	for _, info := range wrapMap {
		total += info.ScreenLines
	}
	return total
}

// screenRowToBufferLine returns the buffer line index for a given screen row.
func screenRowToBufferLine(screenRow int, wrapMap []WrapInfo) (bufferLine int, wrapIndex int) {
	currentScreenRow := 0
	for i, info := range wrapMap {
		if currentScreenRow+info.ScreenLines > screenRow {
			return i, screenRow - currentScreenRow
		}
		currentScreenRow += info.ScreenLines
	}

	// Past end of document
	if len(wrapMap) > 0 {
		return len(wrapMap) - 1, wrapMap[len(wrapMap)-1].ScreenLines - 1
	}
	return 0, 0
}

// bufferLineToScreenRow returns the first screen row for a given buffer line.
func bufferLineToScreenRow(bufferLine int, wrapMap []WrapInfo) int {
	screenRow := 0
	for i := 0; i < bufferLine && i < len(wrapMap); i++ {
		screenRow += wrapMap[i].ScreenLines
	}
	return screenRow
}

// getWrapSegmentContent returns the content of a specific wrap segment of a buffer line.
// Uses character (rune) indices, safe for multi-byte UTF-8 characters.
func getWrapSegmentContent(line string, wrapIdx int, info WrapInfo) string {
	if len(info.BreakPoints) == 0 {
		return line
	}

	startCol := 0
	if wrapIdx > 0 && wrapIdx-1 < len(info.BreakPoints) {
		startCol = info.BreakPoints[wrapIdx-1]
	}

	lineRuneLen := runeLen(line)
	endCol := lineRuneLen
	if wrapIdx < len(info.BreakPoints) {
		endCol = info.BreakPoints[wrapIdx]
	}

	return runeSubstring(line, startCol, endCol)
}

// isFirstWrapSegment returns true if the screen row is the first row of its buffer line.
func isFirstWrapSegment(screenRow int, wrapMap []WrapInfo) bool {
	_, wrapIdx := screenRowToBufferLine(screenRow, wrapMap)
	return wrapIdx == 0
}
