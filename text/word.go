package text

// IsWordSeparatorRune checks if a rune is a word separator.
// Non-ASCII letters (Chinese, Japanese, etc.) are NOT separators.
func IsWordSeparatorRune(r rune) bool {
	switch r {
	case ' ', '\t', '.', ',', ';', ':', '!', '?',
		'(', ')', '[', ']', '{', '}', '<', '>',
		'/', '\\', '+', '-', '*', '&', '^', '%',
		'$', '#', '@', '=', '|', '`', '~', '"', '\'':
		return true
	default:
		return false
	}
}

// IsWordSeparator checks if a byte is a word separator.
// Deprecated: Use IsWordSeparatorRune for proper Unicode support.
func IsWordSeparator(ch byte) bool {
	return IsWordSeparatorRune(rune(ch))
}

// GetWordBoundary returns the start and end positions (rune indices) of the word
// at the given column position in the line. The end position is exclusive.
// This is a pure function that operates on a string and column position.
func GetWordBoundary(line string, col int) (start, end int) {
	runes := []rune(line)
	if len(runes) == 0 {
		return 0, 0
	}

	if col >= len(runes) {
		col = len(runes) - 1
	}
	if col < 0 {
		col = 0
	}

	start = col

	// Use rune-based word boundary detection for proper Unicode handling
	if IsWordSeparatorRune(runes[col]) {
		for start > 0 && IsWordSeparatorRune(runes[start-1]) {
			start--
		}
	} else {
		for start > 0 && !IsWordSeparatorRune(runes[start-1]) {
			start--
		}
	}

	end = col

	if IsWordSeparatorRune(runes[col]) {
		for end < len(runes)-1 && IsWordSeparatorRune(runes[end+1]) {
			end++
		}
	} else {
		for end < len(runes)-1 && !IsWordSeparatorRune(runes[end+1]) {
			end++
		}
	}

	return start, end + 1
}
