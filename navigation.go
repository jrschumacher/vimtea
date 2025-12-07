package vimtea

import tea "github.com/charmbracelet/bubbletea"

// moveToFirstNonWhitespace moves cursor to first non-whitespace character on line
func moveToFirstNonWhitespace(model *editorModel) tea.Cmd {
	line := model.buffer.Line(model.cursor.Row)
	for i, char := range line {
		if char != ' ' && char != '\t' {
			model.cursor.Col = i
			model.desiredCol = model.cursor.Col
			break
		}
	}
	return nil
}

// moveCursorLeft moves the cursor left by countPrefix positions
func moveCursorLeft(model *editorModel) tea.Cmd {
	withCountPrefix(model, func() {
		if model.cursor.Col > 0 {
			model.cursor.Col--
		}
	})
	model.desiredCol = model.cursor.Col
	return nil
}

// moveCursorDown moves the cursor down, handling word wrap mode
func moveCursorDown(model *editorModel) tea.Cmd {
	if model.wordWrap && len(model.wrapMap) > 0 {
		// Word wrap mode: move by screen row
		withCountPrefix(model, func() {
			moveCursorDownWrapped(model)
		})
	} else {
		// Non-wrap mode: move by buffer row
		withCountPrefix(model, func() {
			if model.cursor.Row < model.buffer.lineCount()-1 {
				model.cursor.Row++
				model.cursor.Col = min(model.desiredCol, max(0, model.buffer.lineLength(model.cursor.Row)-1))
			}
		})
	}
	model.ensureCursorVisible()
	return nil
}

// moveCursorUp moves the cursor up, handling word wrap mode
func moveCursorUp(model *editorModel) tea.Cmd {
	if model.wordWrap && len(model.wrapMap) > 0 {
		// Word wrap mode: move by screen row
		withCountPrefix(model, func() {
			moveCursorUpWrapped(model)
		})
	} else {
		// Non-wrap mode: move by buffer row
		withCountPrefix(model, func() {
			if model.cursor.Row > 0 {
				model.cursor.Row--
				model.cursor.Col = min(model.desiredCol, max(0, model.buffer.lineLength(model.cursor.Row)-1))
			}
		})
	}
	model.ensureCursorVisible()
	return nil
}

// moveCursorDownWrapped moves the cursor down one screen row in word wrap mode
func moveCursorDownWrapped(model *editorModel) {
	// Get current screen position
	screenPos := bufferToScreen(
		BufferPos{Row: model.cursor.Row, Col: model.cursor.Col},
		model.wrapMap,
		model.buffer,
		tabWidth,
	)

	// Move down one screen row
	newScreenRow := screenPos.Row + 1
	totalLines := totalScreenLines(model.wrapMap)

	if newScreenRow >= totalLines {
		// Already at the last screen row
		return
	}

	// Convert back to buffer position, trying to maintain desired column
	newBufPos := screenToBuffer(
		ScreenPos{Row: newScreenRow, Col: model.desiredCol},
		model.wrapMap,
		model.buffer,
		tabWidth,
	)

	// Update cursor position
	model.cursor.Row = newBufPos.Row
	model.cursor.Col = newBufPos.Col

	// Clamp column to valid range
	lineLen := model.buffer.lineLength(model.cursor.Row)
	if model.mode == ModeInsert {
		if model.cursor.Col > lineLen {
			model.cursor.Col = lineLen
		}
	} else {
		if lineLen == 0 {
			model.cursor.Col = 0
		} else if model.cursor.Col >= lineLen {
			model.cursor.Col = lineLen - 1
		}
	}
}

// moveCursorUpWrapped moves the cursor up one screen row in word wrap mode
func moveCursorUpWrapped(model *editorModel) {
	// Get current screen position
	screenPos := bufferToScreen(
		BufferPos{Row: model.cursor.Row, Col: model.cursor.Col},
		model.wrapMap,
		model.buffer,
		tabWidth,
	)

	// Move up one screen row
	if screenPos.Row <= 0 {
		// Already at the first screen row
		return
	}

	newScreenRow := screenPos.Row - 1

	// Convert back to buffer position, trying to maintain desired column
	newBufPos := screenToBuffer(
		ScreenPos{Row: newScreenRow, Col: model.desiredCol},
		model.wrapMap,
		model.buffer,
		tabWidth,
	)

	// Update cursor position
	model.cursor.Row = newBufPos.Row
	model.cursor.Col = newBufPos.Col

	// Clamp column to valid range
	lineLen := model.buffer.lineLength(model.cursor.Row)
	if model.mode == ModeInsert {
		if model.cursor.Col > lineLen {
			model.cursor.Col = lineLen
		}
	} else {
		if lineLen == 0 {
			model.cursor.Col = 0
		} else if model.cursor.Col >= lineLen {
			model.cursor.Col = lineLen - 1
		}
	}
}

// moveCursorRight moves the cursor right by countPrefix positions
func moveCursorRight(model *editorModel) tea.Cmd {
	lineLen := model.buffer.lineLength(model.cursor.Row)

	withCountPrefix(model, func() {
		if lineLen > 0 && model.cursor.Col < lineLen-1 {
			model.cursor.Col++
		}
	})
	model.desiredCol = model.cursor.Col
	return nil
}

// moveCursorRightOrNextLine moves right, wrapping to next line if at end
func moveCursorRightOrNextLine(model *editorModel) tea.Cmd {
	lineLen := model.buffer.lineLength(model.cursor.Row)
	if lineLen > 0 && model.cursor.Col < lineLen-1 {
		model.cursor.Col++
	} else if model.cursor.Row < model.buffer.lineCount()-1 {
		model.cursor.Row++
		model.cursor.Col = 0
	}
	model.desiredCol = model.cursor.Col
	model.ensureCursorVisible()
	return nil
}

// moveToStartOfLine moves cursor to column 0
func moveToStartOfLine(model *editorModel) tea.Cmd {
	model.cursor.Col = 0
	return nil
}

// moveToEndOfLine moves cursor to last character of line
func moveToEndOfLine(model *editorModel) tea.Cmd {
	lineLen := model.buffer.lineLength(model.cursor.Row)
	if lineLen > 0 {
		model.cursor.Col = lineLen - 1
	} else {
		model.cursor.Col = 0
	}
	model.desiredCol = model.cursor.Col
	return nil
}

// moveToStartOfDocument moves cursor to first line
func moveToStartOfDocument(model *editorModel) tea.Cmd {
	model.cursor.Row = 0
	model.cursor.Col = min(model.desiredCol, model.buffer.lineLength(model.cursor.Row)-1)
	model.keySequence = []string{}
	model.ensureCursorVisible()
	return nil
}

// moveToEndOfDocument moves cursor to last line
func moveToEndOfDocument(model *editorModel) tea.Cmd {
	model.cursor.Row = model.buffer.lineCount() - 1
	model.cursor.Col = min(model.desiredCol, model.buffer.lineLength(model.cursor.Row)-1)
	model.keySequence = []string{}
	model.ensureCursorVisible()
	return nil
}

// handleArrowKeys returns a command function for arrow key navigation
func handleArrowKeys(key string) func(*editorModel) tea.Cmd {
	return func(m *editorModel) tea.Cmd {
		switch key {
		case "up":
			return moveCursorUp(m)
		case "down":
			return moveCursorDown(m)
		case "left":
			return moveCursorLeft(m)
		case "right":
			return moveCursorRight(m)
		}
		return nil
	}
}

// moveToNextWordStart moves cursor to start of next word
func moveToNextWordStart(model *editorModel) tea.Cmd {
	currRow := model.cursor.Row
	if currRow >= model.buffer.lineCount() {
		return nil
	}

	line := model.buffer.Line(currRow)
	runes := []rune(line)
	startPos := model.cursor.Col + 1

	if startPos >= len(runes) {
		if currRow < model.buffer.lineCount()-1 {
			model.cursor.Row++
			model.cursor.Col = 0
			model.ensureCursorVisible()
		}
		model.desiredCol = model.cursor.Col
		return nil
	}

	// Use rune iteration for proper Unicode handling
	for i := startPos; i < len(runes); i++ {
		prevIsWordSep := i == 0 || isWordSeparatorRune(runes[i-1])
		currIsWordSep := isWordSeparatorRune(runes[i])
		if prevIsWordSep && !currIsWordSep {
			model.cursor.Col = i
			model.desiredCol = model.cursor.Col
			return nil
		}
	}

	model.cursor.Col = max(0, len(runes)-1)
	model.desiredCol = model.cursor.Col
	return nil
}

// moveToPrevWordStart moves cursor to start of previous word
func moveToPrevWordStart(model *editorModel) tea.Cmd {
	currRow := model.cursor.Row
	if currRow >= model.buffer.lineCount() {
		return nil
	}

	line := model.buffer.Line(currRow)
	runes := []rune(line)
	if model.cursor.Col <= 0 {
		if currRow > 0 {
			model.cursor.Row--
			prevLineLen := model.buffer.lineLength(model.cursor.Row)
			model.cursor.Col = max(0, prevLineLen-1)
			model.desiredCol = model.cursor.Col
			model.ensureCursorVisible()
		}
		return nil
	}

	// Use rune iteration for proper Unicode handling
	for i := model.cursor.Col - 1; i >= 0; i-- {
		prevIsWordSep := i == 0 || isWordSeparatorRune(runes[i-1])
		currIsWordSep := isWordSeparatorRune(runes[i])
		if prevIsWordSep && !currIsWordSep {
			model.cursor.Col = i
			model.desiredCol = model.cursor.Col
			return nil
		}
	}

	model.cursor.Col = 0
	model.desiredCol = model.cursor.Col
	return nil
}
