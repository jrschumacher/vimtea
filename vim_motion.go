package vimtea

// Motion represents a cursor movement in the buffer.
// Motions can be combined with operators (d, y, c) to act on text ranges.
type Motion interface {
	// Apply calculates the destination cursor position from a starting position.
	// The buffer is provided for context (line lengths, content, etc.)
	Apply(cursor Cursor, buf Buffer) Cursor

	// IsLinewise returns true if this motion operates on whole lines.
	// Linewise motions affect entire lines regardless of cursor column.
	IsLinewise() bool

	// IsInclusive returns true if the destination character is included.
	// For example, 'e' is inclusive (includes the last char), 'w' is exclusive.
	IsInclusive() bool
}

// MotionDef defines a registered motion with metadata for help generation.
type MotionDef struct {
	Key         string
	Motion      Motion
	Description string
}

// --- Motion Implementations ---

// WordMotion moves to word boundaries.
type WordMotion struct {
	Forward bool // true for 'w', false for 'b'
}

func (m WordMotion) Apply(cursor Cursor, buf Buffer) Cursor {
	line := buf.Line(cursor.Row)
	runes := []rune(line)

	if m.Forward {
		// Move to next word start
		startPos := cursor.Col + 1
		if startPos >= len(runes) {
			// Move to next line
			if cursor.Row < buf.LineCount()-1 {
				return Cursor{Row: cursor.Row + 1, Col: 0}
			}
			return cursor
		}

		for i := startPos; i < len(runes); i++ {
			prevIsWordSep := i == 0 || isWordSeparatorRune(runes[i-1])
			currIsWordSep := isWordSeparatorRune(runes[i])
			if prevIsWordSep && !currIsWordSep {
				return Cursor{Row: cursor.Row, Col: i}
			}
		}
		return Cursor{Row: cursor.Row, Col: max(0, len(runes)-1)}
	}

	// Move to previous word start
	if cursor.Col <= 0 {
		if cursor.Row > 0 {
			prevLineLen := runeLen(buf.Line(cursor.Row - 1))
			return Cursor{Row: cursor.Row - 1, Col: max(0, prevLineLen-1)}
		}
		return cursor
	}

	for i := cursor.Col - 1; i >= 0; i-- {
		prevIsWordSep := i == 0 || isWordSeparatorRune(runes[i-1])
		currIsWordSep := isWordSeparatorRune(runes[i])
		if prevIsWordSep && !currIsWordSep {
			return Cursor{Row: cursor.Row, Col: i}
		}
	}
	return Cursor{Row: cursor.Row, Col: 0}
}

func (m WordMotion) IsLinewise() bool  { return false }
func (m WordMotion) IsInclusive() bool { return false }

// LineStartMotion moves to the start of the line (0).
type LineStartMotion struct{}

func (m LineStartMotion) Apply(cursor Cursor, buf Buffer) Cursor {
	return Cursor{Row: cursor.Row, Col: 0}
}

func (m LineStartMotion) IsLinewise() bool  { return false }
func (m LineStartMotion) IsInclusive() bool { return false }

// LineEndMotion moves to the end of the line ($).
type LineEndMotion struct{}

func (m LineEndMotion) Apply(cursor Cursor, buf Buffer) Cursor {
	lineLen := runeLen(buf.Line(cursor.Row))
	if lineLen > 0 {
		return Cursor{Row: cursor.Row, Col: lineLen - 1}
	}
	return Cursor{Row: cursor.Row, Col: 0}
}

func (m LineEndMotion) IsLinewise() bool  { return false }
func (m LineEndMotion) IsInclusive() bool { return true }

// FirstNonWhitespaceMotion moves to first non-whitespace character (^).
type FirstNonWhitespaceMotion struct{}

func (m FirstNonWhitespaceMotion) Apply(cursor Cursor, buf Buffer) Cursor {
	line := buf.Line(cursor.Row)
	for i, char := range line {
		if char != ' ' && char != '\t' {
			return Cursor{Row: cursor.Row, Col: i}
		}
	}
	return cursor
}

func (m FirstNonWhitespaceMotion) IsLinewise() bool  { return false }
func (m FirstNonWhitespaceMotion) IsInclusive() bool { return false }

// DocumentStartMotion moves to the start of the document (gg).
type DocumentStartMotion struct{}

func (m DocumentStartMotion) Apply(cursor Cursor, buf Buffer) Cursor {
	return Cursor{Row: 0, Col: 0}
}

func (m DocumentStartMotion) IsLinewise() bool  { return true }
func (m DocumentStartMotion) IsInclusive() bool { return false }

// DocumentEndMotion moves to the end of the document (G).
type DocumentEndMotion struct{}

func (m DocumentEndMotion) Apply(cursor Cursor, buf Buffer) Cursor {
	lastRow := buf.LineCount() - 1
	if lastRow < 0 {
		lastRow = 0
	}
	return Cursor{Row: lastRow, Col: 0}
}

func (m DocumentEndMotion) IsLinewise() bool  { return true }
func (m DocumentEndMotion) IsInclusive() bool { return false }

// CharMotion moves left or right by one character (h, l).
type CharMotion struct {
	Forward bool // true for 'l', false for 'h'
}

func (m CharMotion) Apply(cursor Cursor, buf Buffer) Cursor {
	lineLen := runeLen(buf.Line(cursor.Row))

	if m.Forward {
		if lineLen > 0 && cursor.Col < lineLen-1 {
			return Cursor{Row: cursor.Row, Col: cursor.Col + 1}
		}
	} else {
		if cursor.Col > 0 {
			return Cursor{Row: cursor.Row, Col: cursor.Col - 1}
		}
	}
	return cursor
}

func (m CharMotion) IsLinewise() bool  { return false }
func (m CharMotion) IsInclusive() bool { return false }

// LineMotion moves up or down by one line (j, k).
type LineMotion struct {
	Down       bool
	DesiredCol int // Preserved column for vertical movement
}

func (m LineMotion) Apply(cursor Cursor, buf Buffer) Cursor {
	newRow := cursor.Row
	if m.Down {
		if cursor.Row < buf.LineCount()-1 {
			newRow = cursor.Row + 1
		}
	} else {
		if cursor.Row > 0 {
			newRow = cursor.Row - 1
		}
	}

	if newRow == cursor.Row {
		return cursor
	}

	// Clamp column to new line length
	lineLen := runeLen(buf.Line(newRow))
	newCol := min(m.DesiredCol, max(0, lineLen-1))

	return Cursor{Row: newRow, Col: newCol}
}

func (m LineMotion) IsLinewise() bool  { return true }
func (m LineMotion) IsInclusive() bool { return false }
