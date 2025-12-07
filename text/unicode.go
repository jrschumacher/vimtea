// Package text provides text manipulation utilities for the vimtea editor.
// This package contains pure functions with no dependencies on the editor model.
package text

import (
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
)

// RuneSubstring returns a substring using character (rune) indices, not byte indices.
// This is safe for multi-byte UTF-8 characters.
func RuneSubstring(s string, start, end int) string {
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

// RuneLen returns the number of runes (characters) in a string.
func RuneLen(s string) int {
	return utf8.RuneCountInString(s)
}

// RuneWidth returns the display width of a rune in terminal cells.
// Wide characters (CJK, emojis) return 2, normal characters return 1.
// Uses go-runewidth for accurate terminal width calculation.
func RuneWidth(r rune) int {
	// Tabs are handled separately by the caller
	if r == '\t' {
		return 1 // Placeholder, tabs handled elsewhere
	}
	return runewidth.RuneWidth(r)
}

// StringWidth returns the display width of a string in terminal cells.
func StringWidth(s string) int {
	return runewidth.StringWidth(s)
}

// RuneToByteIndex converts a rune index to a byte index in a string.
// If runeIdx is beyond the string length, returns the byte length.
func RuneToByteIndex(s string, runeIdx int) int {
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

// ByteToRuneIndex converts a byte index to a rune index in a string.
// If byteIdx is in the middle of a multi-byte character, returns the rune index
// of that character (rounds down to the start of the character).
func ByteToRuneIndex(s string, byteIdx int) int {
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

// RuneAt returns the rune at the given rune index in a string.
// Returns utf8.RuneError if the index is out of bounds.
func RuneAt(s string, runeIdx int) rune {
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
