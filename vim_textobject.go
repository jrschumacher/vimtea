package vimtea

// TextObject represents a selection of text around the cursor.
// Text objects are used with operators (d, y, c) to act on semantic regions.
// Examples: iw (inner word), aw (a word), ip (inner paragraph).
type TextObject interface {
	// GetRange returns the start and end cursors for the text object.
	// The range is inclusive of both start and end positions.
	GetRange(cursor Cursor, buf Buffer) (start, end Cursor)

	// IsLinewise returns true if this text object operates on whole lines.
	IsLinewise() bool
}

// TextObjectDef defines a registered text object with metadata.
type TextObjectDef struct {
	Key         string
	TextObject  TextObject
	Description string
}

// --- TextObject Implementations ---

// InnerWord selects the word under the cursor, excluding surrounding whitespace.
type InnerWord struct{}

func (t InnerWord) GetRange(cursor Cursor, buf Buffer) (start, end Cursor) {
	line := buf.Line(cursor.Row)
	runes := []rune(line)
	if len(runes) == 0 {
		return cursor, cursor
	}

	col := cursor.Col
	if col >= len(runes) {
		col = len(runes) - 1
	}

	startCol := col
	endCol := col

	// Expand backward
	if isWordSeparatorRune(runes[col]) {
		for startCol > 0 && isWordSeparatorRune(runes[startCol-1]) {
			startCol--
		}
	} else {
		for startCol > 0 && !isWordSeparatorRune(runes[startCol-1]) {
			startCol--
		}
	}

	// Expand forward
	if isWordSeparatorRune(runes[col]) {
		for endCol < len(runes)-1 && isWordSeparatorRune(runes[endCol+1]) {
			endCol++
		}
	} else {
		for endCol < len(runes)-1 && !isWordSeparatorRune(runes[endCol+1]) {
			endCol++
		}
	}

	return Cursor{Row: cursor.Row, Col: startCol},
		Cursor{Row: cursor.Row, Col: endCol}
}

func (t InnerWord) IsLinewise() bool { return false }

// AroundWord selects the word under the cursor, including trailing whitespace.
type AroundWord struct{}

func (t AroundWord) GetRange(cursor Cursor, buf Buffer) (start, end Cursor) {
	line := buf.Line(cursor.Row)
	runes := []rune(line)
	if len(runes) == 0 {
		return cursor, cursor
	}

	col := cursor.Col
	if col >= len(runes) {
		col = len(runes) - 1
	}

	// First get inner word boundaries
	startCol := col
	endCol := col

	// Expand backward to word start
	for startCol > 0 && !isWordSeparatorRune(runes[startCol-1]) {
		startCol--
	}

	// Expand forward to word end
	for endCol < len(runes)-1 && !isWordSeparatorRune(runes[endCol+1]) {
		endCol++
	}

	// Include trailing whitespace if present
	for endCol < len(runes)-1 && (runes[endCol+1] == ' ' || runes[endCol+1] == '\t') {
		endCol++
	}

	// If no trailing whitespace, include leading whitespace instead
	if endCol == col {
		for startCol > 0 && (runes[startCol-1] == ' ' || runes[startCol-1] == '\t') {
			startCol--
		}
	}

	return Cursor{Row: cursor.Row, Col: startCol},
		Cursor{Row: cursor.Row, Col: endCol}
}

func (t AroundWord) IsLinewise() bool { return false }

// InnerLine selects the content of the current line, excluding leading/trailing whitespace.
type InnerLine struct{}

func (t InnerLine) GetRange(cursor Cursor, buf Buffer) (start, end Cursor) {
	line := buf.Line(cursor.Row)
	runes := []rune(line)
	if len(runes) == 0 {
		return cursor, cursor
	}

	// Find first non-whitespace
	startCol := 0
	for startCol < len(runes) && (runes[startCol] == ' ' || runes[startCol] == '\t') {
		startCol++
	}

	// Find last non-whitespace
	endCol := len(runes) - 1
	for endCol > startCol && (runes[endCol] == ' ' || runes[endCol] == '\t') {
		endCol--
	}

	if startCol > endCol {
		return cursor, cursor
	}

	return Cursor{Row: cursor.Row, Col: startCol},
		Cursor{Row: cursor.Row, Col: endCol}
}

func (t InnerLine) IsLinewise() bool { return false }

// WholeLine selects the entire current line (used by dd, yy, cc).
type WholeLine struct{}

func (t WholeLine) GetRange(cursor Cursor, buf Buffer) (start, end Cursor) {
	lineLen := runeLen(buf.Line(cursor.Row))
	endCol := 0
	if lineLen > 0 {
		endCol = lineLen - 1
	}
	return Cursor{Row: cursor.Row, Col: 0},
		Cursor{Row: cursor.Row, Col: endCol}
}

func (t WholeLine) IsLinewise() bool { return true }

// ToEndOfLine selects from cursor to end of line (used by D, C).
type ToEndOfLine struct{}

func (t ToEndOfLine) GetRange(cursor Cursor, buf Buffer) (start, end Cursor) {
	lineLen := runeLen(buf.Line(cursor.Row))
	endCol := cursor.Col
	if lineLen > 0 {
		endCol = lineLen - 1
	}
	return cursor, Cursor{Row: cursor.Row, Col: endCol}
}

func (t ToEndOfLine) IsLinewise() bool { return false }

// InnerQuote selects content inside quotes.
type InnerQuote struct {
	Quote rune // '"' or '\''
}

func (t InnerQuote) GetRange(cursor Cursor, buf Buffer) (start, end Cursor) {
	line := buf.Line(cursor.Row)
	runes := []rune(line)
	if len(runes) == 0 {
		return cursor, cursor
	}

	col := cursor.Col
	if col >= len(runes) {
		col = len(runes) - 1
	}

	// Find opening quote (search backward then forward if needed)
	openIdx := -1
	for i := col; i >= 0; i-- {
		if runes[i] == t.Quote {
			openIdx = i
			break
		}
	}

	// If no opening quote found before cursor, search forward
	if openIdx == -1 {
		for i := col; i < len(runes); i++ {
			if runes[i] == t.Quote {
				openIdx = i
				break
			}
		}
	}

	if openIdx == -1 {
		return cursor, cursor
	}

	// Find closing quote
	closeIdx := -1
	for i := openIdx + 1; i < len(runes); i++ {
		if runes[i] == t.Quote {
			closeIdx = i
			break
		}
	}

	if closeIdx == -1 {
		return cursor, cursor
	}

	// Inner excludes the quotes themselves
	return Cursor{Row: cursor.Row, Col: openIdx + 1},
		Cursor{Row: cursor.Row, Col: closeIdx - 1}
}

func (t InnerQuote) IsLinewise() bool { return false }

// AroundQuote selects content including quotes.
type AroundQuote struct {
	Quote rune
}

func (t AroundQuote) GetRange(cursor Cursor, buf Buffer) (start, end Cursor) {
	line := buf.Line(cursor.Row)
	runes := []rune(line)
	if len(runes) == 0 {
		return cursor, cursor
	}

	col := cursor.Col
	if col >= len(runes) {
		col = len(runes) - 1
	}

	// Find opening quote
	openIdx := -1
	for i := col; i >= 0; i-- {
		if runes[i] == t.Quote {
			openIdx = i
			break
		}
	}

	if openIdx == -1 {
		for i := col; i < len(runes); i++ {
			if runes[i] == t.Quote {
				openIdx = i
				break
			}
		}
	}

	if openIdx == -1 {
		return cursor, cursor
	}

	// Find closing quote
	closeIdx := -1
	for i := openIdx + 1; i < len(runes); i++ {
		if runes[i] == t.Quote {
			closeIdx = i
			break
		}
	}

	if closeIdx == -1 {
		return cursor, cursor
	}

	// Around includes the quotes
	return Cursor{Row: cursor.Row, Col: openIdx},
		Cursor{Row: cursor.Row, Col: closeIdx}
}

func (t AroundQuote) IsLinewise() bool { return false }

// InnerParen selects content inside parentheses/brackets.
type InnerParen struct {
	Open  rune // '(' or '[' or '{'
	Close rune // ')' or ']' or '}'
}

func (t InnerParen) GetRange(cursor Cursor, buf Buffer) (start, end Cursor) {
	line := buf.Line(cursor.Row)
	runes := []rune(line)
	if len(runes) == 0 {
		return cursor, cursor
	}

	col := cursor.Col
	if col >= len(runes) {
		col = len(runes) - 1
	}

	// Find opening paren (accounting for nesting)
	openIdx := -1
	depth := 0
	for i := col; i >= 0; i-- {
		if runes[i] == t.Close {
			depth++
		} else if runes[i] == t.Open {
			if depth == 0 {
				openIdx = i
				break
			}
			depth--
		}
	}

	if openIdx == -1 {
		return cursor, cursor
	}

	// Find closing paren (accounting for nesting)
	closeIdx := -1
	depth = 0
	for i := openIdx + 1; i < len(runes); i++ {
		if runes[i] == t.Open {
			depth++
		} else if runes[i] == t.Close {
			if depth == 0 {
				closeIdx = i
				break
			}
			depth--
		}
	}

	if closeIdx == -1 {
		return cursor, cursor
	}

	// Inner excludes the parens
	if openIdx+1 > closeIdx-1 {
		// Empty content
		return Cursor{Row: cursor.Row, Col: openIdx + 1},
			Cursor{Row: cursor.Row, Col: openIdx}
	}

	return Cursor{Row: cursor.Row, Col: openIdx + 1},
		Cursor{Row: cursor.Row, Col: closeIdx - 1}
}

func (t InnerParen) IsLinewise() bool { return false }

// AroundParen selects content including parentheses/brackets.
type AroundParen struct {
	Open  rune
	Close rune
}

func (t AroundParen) GetRange(cursor Cursor, buf Buffer) (start, end Cursor) {
	// Reuse InnerParen logic but include the parens
	inner := InnerParen{Open: t.Open, Close: t.Close}
	s, e := inner.GetRange(cursor, buf)

	if s.Col > 0 {
		s.Col-- // Include opening paren
	}
	lineLen := runeLen(buf.Line(e.Row))
	if e.Col < lineLen-1 {
		e.Col++ // Include closing paren
	}

	return s, e
}

func (t AroundParen) IsLinewise() bool { return false }
