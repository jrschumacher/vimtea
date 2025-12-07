package vimtea

import (
	tea "github.com/charmbracelet/bubbletea"
	"golang.design/x/clipboard"
)

// deleteToEndOfLine deletes from cursor to end of line (D command)
func deleteToEndOfLine(model *editorModel) tea.Cmd {
	row := model.cursor.Row
	col := model.cursor.Col
	line := model.buffer.Line(row)

	if len(line) > 0 {
		model.buffer.saveUndoState(model.cursor)

		start := Cursor{Row: row, Col: col}
		end := Cursor{Row: row, Col: len(line) - 1}

		model.yankBuffer = model.buffer.deleteRange(start, end)
		clipboard.Write(clipboard.FmtText, []byte(model.yankBuffer))
	}

	return nil
}

// appendAfterCursor moves cursor right and enters insert mode (a command)
func appendAfterCursor(model *editorModel) tea.Cmd {
	if model.cursor.Col < model.buffer.lineLength(model.cursor.Row) {
		model.cursor.Col++
	}
	return switchMode(model, ModeInsert)
}

// appendAtEndOfLine moves cursor to end of line and enters insert mode (A command)
func appendAtEndOfLine(model *editorModel) tea.Cmd {
	model.cursor.Col = model.buffer.lineLength(model.cursor.Row)
	return switchMode(model, ModeInsert)
}

// insertAtStartOfLine moves cursor to start and enters insert mode (I command)
func insertAtStartOfLine(model *editorModel) tea.Cmd {
	model.cursor.Col = 0
	return switchMode(model, ModeInsert)
}

// openLineBelow inserts a new line below and enters insert mode (o command)
func openLineBelow(model *editorModel) tea.Cmd {
	model.buffer.saveUndoState(model.cursor)

	model.buffer.insertLine(model.cursor.Row+1, "")
	model.cursor.Row++
	model.cursor.Col = 0
	model.ensureCursorVisible()
	return switchMode(model, ModeInsert)
}

// openLineAbove inserts a new line above and enters insert mode (O command)
func openLineAbove(model *editorModel) tea.Cmd {
	model.buffer.saveUndoState(model.cursor)

	model.buffer.insertLine(model.cursor.Row, "")
	model.cursor.Col = 0
	model.ensureCursorVisible()
	return switchMode(model, ModeInsert)
}

// insertCharacter inserts a character at cursor position in insert mode
func insertCharacter(model *editorModel, char string) (tea.Model, tea.Cmd) {
	model.buffer.saveUndoState(model.cursor)

	if model.cursor.Col > model.buffer.lineLength(model.cursor.Row) {
		model.cursor.Col = model.buffer.lineLength(model.cursor.Row)
	}

	line := model.buffer.Line(model.cursor.Row)
	// Use runeToByteIndex for proper Unicode handling
	byteCol := runeToByteIndex(line, model.cursor.Col)
	newLine := line[:byteCol] + char + line[byteCol:]
	model.buffer.setLine(model.cursor.Row, newLine)
	model.cursor.Col++

	// Rebuild wrap map if word wrap is enabled
	if model.wordWrap {
		model.rebuildWrapMap()
	}

	return model, nil
}

// handleInsertBackspace handles backspace in insert mode
func handleInsertBackspace(model *editorModel) tea.Cmd {
	model.buffer.saveUndoState(model.cursor)

	if model.cursor.Col > 0 {
		model.buffer.deleteAt(model.cursor.Row, model.cursor.Col-1, model.cursor.Row, model.cursor.Col-1)
		model.cursor.Col--
	} else if model.cursor.Row > 0 {
		prevLineLen := model.buffer.lineLength(model.cursor.Row - 1)
		model.buffer.deleteAt(model.cursor.Row-1, prevLineLen, model.cursor.Row, 0)
		model.cursor.Row--
		model.cursor.Col = prevLineLen
	}

	// Rebuild wrap map if word wrap is enabled
	if model.wordWrap {
		model.rebuildWrapMap()
	}

	return nil
}

// handleInsertTab inserts a tab character in insert mode
func handleInsertTab(model *editorModel) tea.Cmd {
	model.buffer.saveUndoState(model.cursor)

	line := model.buffer.Line(model.cursor.Row)
	// Use runeToByteIndex for proper Unicode handling
	byteCol := runeToByteIndex(line, model.cursor.Col)
	newLine := line[:byteCol] + "\t" + line[byteCol:]
	model.buffer.setLine(model.cursor.Row, newLine)
	model.cursor.Col += 1

	// Rebuild wrap map if word wrap is enabled
	if model.wordWrap {
		model.rebuildWrapMap()
	}

	return nil
}

// handleInsertEnterKey handles enter key in insert mode
func handleInsertEnterKey(m *editorModel) tea.Cmd {
	m.buffer.saveUndoState(m.cursor)

	currentLine := m.buffer.Line(m.cursor.Row)
	currentLineRuneLen := runeLen(currentLine)
	newLine := ""

	if m.cursor.Col < currentLineRuneLen {
		// Use runeSubstring for proper Unicode handling
		newLine = runeSubstring(currentLine, m.cursor.Col, currentLineRuneLen)
		m.buffer.setLine(m.cursor.Row, runeSubstring(currentLine, 0, m.cursor.Col))
	}

	m.buffer.insertLine(m.cursor.Row+1, newLine)
	m.cursor.Row++
	m.cursor.Col = 0

	// Rebuild wrap map if word wrap is enabled
	if m.wordWrap {
		m.rebuildWrapMap()
	}

	m.ensureCursorVisible()
	return nil
}

// undo reverts the last change
func undo(model *editorModel) tea.Cmd {
	return model.buffer.undo(model.cursor)
}

// redo reapplies the last undone change
func redo(model *editorModel) tea.Cmd {
	return model.buffer.redo(model.cursor)
}

// deleteCharAtCursor deletes the character at cursor (x command)
func deleteCharAtCursor(model *editorModel) tea.Cmd {
	model.buffer.saveUndoState(model.cursor)

	lineLen := model.buffer.lineLength(model.cursor.Row)
	if lineLen > 0 && model.cursor.Col < lineLen {
		model.buffer.deleteAt(model.cursor.Row, model.cursor.Col, model.cursor.Row, model.cursor.Col)

		newLineLen := model.buffer.lineLength(model.cursor.Row)
		if model.cursor.Col >= newLineLen && newLineLen > 0 {
			model.cursor.Col = newLineLen - 1
		}

		// Rebuild wrap map if word wrap is enabled
		if model.wordWrap {
			model.rebuildWrapMap()
		}
	}
	return nil
}

// deleteLine deletes the current line (dd command)
func deleteLine(model *editorModel) tea.Cmd {
	model.buffer.saveUndoState(model.cursor)

	row := model.cursor.Row
	lineContent := model.buffer.Line(row)
	model.yankBuffer = "\n" + lineContent
	clipboard.Write(clipboard.FmtText, []byte(model.yankBuffer))

	model.buffer.deleteLine(row)

	if model.buffer.lineCount() == 0 {
		model.buffer.insertLine(0, "")
	}

	if model.cursor.Row >= model.buffer.lineCount() {
		model.cursor.Row = model.buffer.lineCount() - 1
	}
	if model.cursor.Col >= model.buffer.lineLength(model.cursor.Row) {
		model.cursor.Col = max(0, model.buffer.lineLength(model.cursor.Row)-1)
	}

	// Rebuild wrap map if word wrap is enabled
	if model.wordWrap {
		model.rebuildWrapMap()
	}

	model.ensureCursorVisible()
	return nil
}
