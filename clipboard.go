package vimtea

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"golang.design/x/clipboard"
)

func setupYankHighlight(model *editorModel, start, end Cursor, text string, isLinewise bool) {
	model.yankBuffer = text
	clipboard.Write(clipboard.FmtText, []byte(model.yankBuffer))
	model.statusMessage = fmt.Sprintf("yanked %d characters", len(text))
	model.yankHighlight.Start = start
	model.yankHighlight.End = end
	model.yankHighlight.StartTime = time.Now()
	model.yankHighlight.IsLinewise = isLinewise
	model.yankHighlight.Active = true
}

func yankLine(model *editorModel) tea.Cmd {
	line := model.buffer.Line(model.cursor.Row)

	setupYankHighlight(
		model,
		Cursor{model.cursor.Row, 0},
		Cursor{model.cursor.Row, max(0, len(line)-1)},
		"\n"+line,
		true,
	)

	model.keySequence = []string{}
	return nil
}

func pasteAfter(model *editorModel) tea.Cmd {
	// Use yankBuffer if set, otherwise fall back to system clipboard
	if model.yankBuffer == "" {
		data := clipboard.Read(clipboard.FmtText)
		model.yankBuffer = string(data)
	}
	if model.yankBuffer == "" {
		return nil
	}

	model.buffer.saveUndoState(model.cursor)

	// Line-wise paste
	if strings.HasPrefix(model.yankBuffer, "\n") {
		return pasteLineAfter(model)
	}

	// Character-wise paste
	currLine := model.buffer.Line(model.cursor.Row)
	insertPos := model.cursor.Col    // Rune index
	lineRuneLen := runeLen(currLine) // Length in runes

	// Check if the yanked text contains newlines (multi-line character-wise yank)
	if strings.Contains(model.yankBuffer, "\n") {
		// Split the yanked text by newlines
		lines := strings.Split(model.yankBuffer, "\n")

		// Handle the first line - insert at cursor position in current line
		firstLine := lines[0]
		remainderOfLine := ""
		// Convert insertPos+1 to byte index for getting remainder
		if insertPos < lineRuneLen {
			byteAfterCursor := runeToByteIndex(currLine, insertPos+1)
			remainderOfLine = currLine[byteAfterCursor:]
		}

		// Set the first line with the content before cursor + first part of yanked text
		if insertPos >= lineRuneLen {
			model.buffer.setLine(model.cursor.Row, currLine+firstLine)
		} else {
			byteAfterCursor := runeToByteIndex(currLine, insertPos+1)
			model.buffer.setLine(model.cursor.Row,
				currLine[:byteAfterCursor]+firstLine)
		}

		// Insert middle lines as new lines
		row := model.cursor.Row
		for i := 1; i < len(lines)-1; i++ {
			model.buffer.insertLine(row+i, lines[i])
		}

		// Handle the last line separately
		if len(lines) > 1 {
			lastLine := lines[len(lines)-1]
			model.buffer.insertLine(row+len(lines)-1, lastLine+remainderOfLine)
		} else {
			// If only one line, append the remainder to the current line
			currLineContent := model.buffer.Line(model.cursor.Row)
			model.buffer.setLine(model.cursor.Row, currLineContent+remainderOfLine)
		}

		// Position cursor at the end of the last inserted line
		model.cursor.Row = row + len(lines) - 1
		if len(lines) > 1 {
			// For multi-line pastes, position at the end of the last line's content (rune count)
			model.cursor.Col = runeLen(lines[len(lines)-1])
		} else {
			// For single line pastes, position at the end of what was pasted (rune count)
			model.cursor.Col = insertPos + runeLen(firstLine) + 1
		}

		if model.mode != ModeInsert && model.cursor.Col > 0 {
			model.cursor.Col--
		}
	} else {
		// Single-line paste - original behavior
		if insertPos >= lineRuneLen {
			model.buffer.setLine(model.cursor.Row, currLine+model.yankBuffer)
		} else {
			byteAfterCursor := runeToByteIndex(currLine, insertPos+1)
			model.buffer.setLine(model.cursor.Row,
				currLine[:byteAfterCursor]+model.yankBuffer+currLine[byteAfterCursor:])
		}

		// Cursor position uses rune lengths, not byte lengths
		model.cursor.Col = insertPos + runeLen(model.yankBuffer) + 1
		if model.mode != ModeInsert && model.cursor.Col > 0 {
			model.cursor.Col--
		}
	}

	// Rebuild wrap map if word wrap is enabled
	if model.wordWrap {
		model.rebuildWrapMap()
	}

	model.ensureCursorVisible()
	return nil
}

func pasteBefore(model *editorModel) tea.Cmd {
	// Use yankBuffer if set, otherwise fall back to system clipboard
	if model.yankBuffer == "" {
		data := clipboard.Read(clipboard.FmtText)
		model.yankBuffer = string(data)
	}
	if model.yankBuffer == "" {
		return nil
	}

	model.buffer.saveUndoState(model.cursor)

	// Line-wise paste
	if strings.HasPrefix(model.yankBuffer, "\n") {
		return pasteLineBefore(model)
	}

	// Character-wise paste
	currLine := model.buffer.Line(model.cursor.Row)
	insertPos := model.cursor.Col                         // Rune index
	byteInsertPos := runeToByteIndex(currLine, insertPos) // Byte index for slicing

	// Check if the yanked text contains newlines (multi-line character-wise yank)
	if strings.Contains(model.yankBuffer, "\n") {
		// Split the yanked text by newlines
		lines := strings.Split(model.yankBuffer, "\n")

		// Handle the first line - insert at cursor position in current line
		firstLine := lines[0]
		newFirstLine := currLine[:byteInsertPos] + firstLine
		model.buffer.setLine(model.cursor.Row, newFirstLine)

		// If this is the last line, append the remainder of the original line
		if len(lines) == 1 {
			model.buffer.setLine(model.cursor.Row, newFirstLine+currLine[byteInsertPos:])
		} else {
			// Handle the last line - combine with remainder of current line
			lastLineIndex := len(lines) - 1
			lastLine := lines[lastLineIndex] + currLine[byteInsertPos:]

			// Insert middle and last lines as new lines
			row := model.cursor.Row
			for i := 1; i < lastLineIndex; i++ {
				model.buffer.insertLine(row+i, lines[i])
			}
			model.buffer.insertLine(row+lastLineIndex, lastLine)
		}

		// Position cursor appropriately depending on where the paste ended (use rune lengths)
		if len(lines) > 1 {
			// For multi-line pastes in pasteBefore, cursor stays at the insertion point
			model.cursor.Col = insertPos + runeLen(firstLine)
		} else {
			// For single line pastes, position at the end of what was pasted
			model.cursor.Col = insertPos + runeLen(firstLine)
		}

		if model.mode != ModeInsert && model.cursor.Col > 0 {
			model.cursor.Col--
		}
	} else {
		// Single-line paste - original behavior
		model.buffer.setLine(model.cursor.Row,
			currLine[:byteInsertPos]+model.yankBuffer+currLine[byteInsertPos:])

		// Cursor position uses rune lengths, not byte lengths
		model.cursor.Col = max(insertPos+runeLen(model.yankBuffer)-1, 0)
	}

	// Rebuild wrap map if word wrap is enabled
	if model.wordWrap {
		model.rebuildWrapMap()
	}

	model.ensureCursorVisible()
	return nil
}

func pasteLineAfter(model *editorModel) tea.Cmd {
	// Use yankBuffer if set, otherwise fall back to system clipboard
	if model.yankBuffer == "" {
		data := clipboard.Read(clipboard.FmtText)
		model.yankBuffer = string(data)
	}
	lines := strings.Split(model.yankBuffer[1:], "\n")
	row := model.cursor.Row

	for i := range lines {
		model.buffer.insertLine(row+1+i, lines[i])
	}

	model.cursor.Row = row + 1
	model.cursor.Col = 0

	// Rebuild wrap map if word wrap is enabled
	if model.wordWrap {
		model.rebuildWrapMap()
	}

	model.ensureCursorVisible()
	return nil
}

func pasteLineBefore(model *editorModel) tea.Cmd {
	// Use yankBuffer if set, otherwise fall back to system clipboard
	if model.yankBuffer == "" {
		data := clipboard.Read(clipboard.FmtText)
		model.yankBuffer = string(data)
	}
	lines := strings.Split(model.yankBuffer[1:], "\n")
	row := model.cursor.Row

	for i := range lines {
		model.buffer.insertLine(row+i, lines[i])
	}

	model.cursor.Col = 0

	// Rebuild wrap map if word wrap is enabled
	if model.wordWrap {
		model.rebuildWrapMap()
	}

	model.ensureCursorVisible()
	return nil
}

func yankVisualSelection(model *editorModel) tea.Cmd {
	start, end := model.GetSelectionBoundary()
	selectedText := model.buffer.getRange(start, end)

	if model.isVisualLine {
		selectedText = "\n" + selectedText
	}

	setupYankHighlight(model, start, end, selectedText, model.isVisualLine)
	return switchMode(model, ModeNormal)
}

func deleteVisualSelection(model *editorModel) tea.Cmd {
	model.buffer.saveUndoState(model.cursor)
	start, end := model.GetSelectionBoundary()

	selectedText := model.buffer.getRange(start, end)
	if model.isVisualLine {
		selectedText = "\n" + selectedText
	}
	model.yankBuffer = selectedText
	clipboard.Write(clipboard.FmtText, []byte(model.yankBuffer))

	model.buffer.deleteRange(start, end)

	model.cursor = start

	// Rebuild wrap map if word wrap is enabled
	if model.wordWrap {
		model.rebuildWrapMap()
	}

	model.ensureCursorVisible()

	return switchMode(model, ModeNormal)
}

func replaceVisualSelectionWithYank(model *editorModel) tea.Cmd {
	model.buffer.saveUndoState(model.cursor)
	start, end := model.GetSelectionBoundary()
	oldSelection := model.buffer.deleteRange(start, end)
	model.yankBuffer = oldSelection
	clipboard.Write(clipboard.FmtText, []byte(model.yankBuffer))

	model.cursor = start

	if strings.Contains(model.yankBuffer, "\n") {
		pasteLineBefore(model)
	} else {
		currLine := model.buffer.Line(model.cursor.Row)
		insertPos := model.cursor.Col
		model.buffer.setLine(model.cursor.Row,
			currLine[:insertPos]+model.yankBuffer+currLine[insertPos:])
		model.cursor.Col = max(insertPos+len(model.yankBuffer)-1, 0)
	}

	// Rebuild wrap map if word wrap is enabled
	if model.wordWrap {
		model.rebuildWrapMap()
	}

	model.ensureCursorVisible()
	return switchMode(model, ModeNormal)
}

func performWordOperation(model *editorModel, operation string) tea.Cmd {
	start, end := getWordBoundary(model)
	if start == end {
		return nil
	}

	// Use runeSubstring for proper Unicode handling
	line := model.buffer.Line(model.cursor.Row)
	word := runeSubstring(line, start, end)

	if operation == "delete" || operation == "change" {
		model.buffer.saveUndoState(model.cursor)
	}

	model.yankBuffer = word
	clipboard.Write(clipboard.FmtText, []byte(model.yankBuffer))

	switch operation {
	case "yank":
		model.statusMessage = fmt.Sprintf("yanked word: %s", model.yankBuffer)
		model.yankHighlight.Start = Cursor{model.cursor.Row, start}
		model.yankHighlight.End = Cursor{model.cursor.Row, end - 1}
		model.yankHighlight.StartTime = time.Now()
		model.yankHighlight.IsLinewise = false
		model.yankHighlight.Active = true
	case "delete", "change":
		// Use runeSubstring for proper Unicode handling
		lineRuneLen := runeLen(line)
		newLine := runeSubstring(line, 0, start) + runeSubstring(line, end, lineRuneLen)
		model.buffer.setLine(model.cursor.Row, newLine)
		model.cursor.Col = start

		// Rebuild wrap map if word wrap is enabled
		if model.wordWrap {
			model.rebuildWrapMap()
		}

		if operation == "change" {
			return switchMode(model, ModeInsert)
		}
	}

	model.keySequence = []string{}
	return nil
}

func deleteInnerWord(model *editorModel) tea.Cmd {
	return performWordOperation(model, "delete")
}

func yankInnerWord(model *editorModel) tea.Cmd {
	return performWordOperation(model, "yank")
}

func changeInnerWord(model *editorModel) tea.Cmd {
	return performWordOperation(model, "change")
}

func getWordBoundary(model *editorModel) (int, int) {
	line := model.buffer.Line(model.cursor.Row)
	runes := []rune(line)
	if len(runes) == 0 {
		return 0, 0
	}

	col := model.cursor.Col
	if col >= len(runes) {
		col = len(runes) - 1
	}

	start := col

	// Use rune-based word boundary detection for proper Unicode handling
	if isWordSeparatorRune(runes[col]) {
		for start > 0 && isWordSeparatorRune(runes[start-1]) {
			start--
		}
	} else {
		for start > 0 && !isWordSeparatorRune(runes[start-1]) {
			start--
		}
	}

	end := col

	if isWordSeparatorRune(runes[col]) {
		for end < len(runes)-1 && isWordSeparatorRune(runes[end+1]) {
			end++
		}
	} else {
		for end < len(runes)-1 && !isWordSeparatorRune(runes[end+1]) {
			end++
		}
	}

	return start, end + 1
}
