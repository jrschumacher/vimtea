package vimtea

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"golang.design/x/clipboard"
)

// Operator represents an action that operates on a range of text.
// Operators are combined with motions or text objects to define the range.
// Examples: d (delete), y (yank), c (change).
type Operator interface {
	// Execute performs the operation on the range from start to end (inclusive).
	// Returns the new cursor position and any tea.Cmd to execute.
	Execute(ctx *OperatorContext) tea.Cmd
}

// OperatorContext provides all the context an operator needs to execute.
type OperatorContext struct {
	Editor     *editorModel
	Start      Cursor
	End        Cursor
	IsLinewise bool
	Register   string // Future: named registers
}

// OperatorDef defines a registered operator with metadata.
type OperatorDef struct {
	Key         string
	Operator    Operator
	Description string
}

// --- Helper Functions ---

// normalizeRange ensures start comes before end.
func normalizeRange(start, end Cursor) (Cursor, Cursor) {
	if start.Row > end.Row || (start.Row == end.Row && start.Col > end.Col) {
		return end, start
	}
	return start, end
}

// --- Operator Implementations ---

// DeleteOperator deletes text and stores in yank buffer.
type DeleteOperator struct{}

func (o DeleteOperator) Execute(ctx *OperatorContext) tea.Cmd {
	start, end := normalizeRange(ctx.Start, ctx.End)

	ctx.Editor.buffer.saveUndoState(ctx.Editor.cursor)

	if ctx.IsLinewise {
		return o.deleteLines(ctx, start, end)
	}

	return o.deleteRange(ctx, start, end)
}

func (o DeleteOperator) deleteLines(ctx *OperatorContext, start, end Cursor) tea.Cmd {
	// Collect all lines to delete
	var lines []string
	for row := start.Row; row <= end.Row; row++ {
		lines = append(lines, ctx.Editor.buffer.Line(row))
	}

	// Build yanked text (linewise format with leading newline)
	yankText := "\n"
	for i, line := range lines {
		yankText += line
		if i < len(lines)-1 {
			yankText += "\n"
		}
	}

	// Delete lines in reverse order to maintain indices
	for row := end.Row; row >= start.Row; row-- {
		ctx.Editor.buffer.deleteLine(row)
	}

	// Store in yank buffer
	ctx.Editor.yankBuffer = yankText
	clipboard.Write(clipboard.FmtText, []byte(yankText))

	// Position cursor
	ctx.Editor.cursor.Row = start.Row
	if ctx.Editor.cursor.Row >= ctx.Editor.buffer.lineCount() {
		ctx.Editor.cursor.Row = max(0, ctx.Editor.buffer.lineCount()-1)
	}
	ctx.Editor.cursor.Col = 0

	if ctx.Editor.wordWrap {
		ctx.Editor.rebuildWrapMap()
	}
	ctx.Editor.ensureCursorVisible()

	return nil
}

func (o DeleteOperator) deleteRange(ctx *OperatorContext, start, end Cursor) tea.Cmd {
	// Get the text being deleted
	deletedText := ctx.Editor.buffer.getRange(start, end)

	// Store in yank buffer
	ctx.Editor.yankBuffer = deletedText
	clipboard.Write(clipboard.FmtText, []byte(deletedText))

	// Delete the range
	ctx.Editor.buffer.deleteRange(start, end)

	// Position cursor at start of deleted range
	ctx.Editor.cursor = start

	// Clamp cursor to valid position
	lineLen := ctx.Editor.buffer.lineLength(ctx.Editor.cursor.Row)
	if lineLen == 0 {
		ctx.Editor.cursor.Col = 0
	} else if ctx.Editor.cursor.Col >= lineLen {
		ctx.Editor.cursor.Col = lineLen - 1
	}

	if ctx.Editor.wordWrap {
		ctx.Editor.rebuildWrapMap()
	}
	ctx.Editor.ensureCursorVisible()

	return nil
}

// YankOperator copies text to yank buffer without deleting.
type YankOperator struct{}

func (o YankOperator) Execute(ctx *OperatorContext) tea.Cmd {
	start, end := normalizeRange(ctx.Start, ctx.End)

	var yankText string

	if ctx.IsLinewise {
		// Collect all lines
		var lines []string
		for row := start.Row; row <= end.Row; row++ {
			lines = append(lines, ctx.Editor.buffer.Line(row))
		}

		// Build yanked text (linewise format with leading newline)
		yankText = "\n"
		for i, line := range lines {
			yankText += line
			if i < len(lines)-1 {
				yankText += "\n"
			}
		}
	} else {
		yankText = ctx.Editor.buffer.getRange(start, end)
	}

	// Store in yank buffer
	ctx.Editor.yankBuffer = yankText
	clipboard.Write(clipboard.FmtText, []byte(yankText))

	// Set up yank highlight
	ctx.Editor.yankHighlight.Start = start
	ctx.Editor.yankHighlight.End = end
	ctx.Editor.yankHighlight.StartTime = time.Now()
	ctx.Editor.yankHighlight.IsLinewise = ctx.IsLinewise
	ctx.Editor.yankHighlight.Active = true

	// Cursor stays at start for yank operations
	ctx.Editor.cursor = start

	return nil
}

// ChangeOperator deletes text and enters insert mode.
type ChangeOperator struct{}

func (o ChangeOperator) Execute(ctx *OperatorContext) tea.Cmd {
	start, end := normalizeRange(ctx.Start, ctx.End)

	ctx.Editor.buffer.saveUndoState(ctx.Editor.cursor)

	if ctx.IsLinewise {
		return o.changeLines(ctx, start, end)
	}

	return o.changeRange(ctx, start, end)
}

func (o ChangeOperator) changeLines(ctx *OperatorContext, start, end Cursor) tea.Cmd {
	// Collect all lines to delete
	var lines []string
	for row := start.Row; row <= end.Row; row++ {
		lines = append(lines, ctx.Editor.buffer.Line(row))
	}

	// Build yanked text
	yankText := "\n"
	for i, line := range lines {
		yankText += line
		if i < len(lines)-1 {
			yankText += "\n"
		}
	}

	// Delete lines except the first one (which we'll clear)
	for row := end.Row; row > start.Row; row-- {
		ctx.Editor.buffer.deleteLine(row)
	}

	// Clear the remaining line
	ctx.Editor.buffer.setLine(start.Row, "")

	// Store in yank buffer
	ctx.Editor.yankBuffer = yankText
	clipboard.Write(clipboard.FmtText, []byte(yankText))

	// Position cursor at start of line
	ctx.Editor.cursor.Row = start.Row
	ctx.Editor.cursor.Col = 0

	if ctx.Editor.wordWrap {
		ctx.Editor.rebuildWrapMap()
	}

	// Enter insert mode
	return switchMode(ctx.Editor, ModeInsert)
}

func (o ChangeOperator) changeRange(ctx *OperatorContext, start, end Cursor) tea.Cmd {
	// Get the text being deleted
	deletedText := ctx.Editor.buffer.getRange(start, end)

	// Store in yank buffer
	ctx.Editor.yankBuffer = deletedText
	clipboard.Write(clipboard.FmtText, []byte(deletedText))

	// Delete the range
	ctx.Editor.buffer.deleteRange(start, end)

	// Position cursor at start of deleted range
	ctx.Editor.cursor = start

	if ctx.Editor.wordWrap {
		ctx.Editor.rebuildWrapMap()
	}

	// Enter insert mode
	return switchMode(ctx.Editor, ModeInsert)
}

// IndentOperator indents lines (>).
type IndentOperator struct {
	Outdent bool // true for <, false for >
}

func (o IndentOperator) Execute(ctx *OperatorContext) tea.Cmd {
	start, end := normalizeRange(ctx.Start, ctx.End)

	ctx.Editor.buffer.saveUndoState(ctx.Editor.cursor)

	for row := start.Row; row <= end.Row; row++ {
		line := ctx.Editor.buffer.Line(row)
		if o.Outdent {
			// Remove leading tab or spaces
			if len(line) > 0 && line[0] == '\t' {
				ctx.Editor.buffer.setLine(row, line[1:])
			} else if len(line) >= 4 && line[:4] == "    " {
				ctx.Editor.buffer.setLine(row, line[4:])
			}
		} else {
			// Add tab
			ctx.Editor.buffer.setLine(row, "\t"+line)
		}
	}

	ctx.Editor.cursor = start
	ctx.Editor.cursor.Col = 0

	if ctx.Editor.wordWrap {
		ctx.Editor.rebuildWrapMap()
	}

	return nil
}

// UppercaseOperator converts text to uppercase (gU).
type UppercaseOperator struct{}

func (o UppercaseOperator) Execute(ctx *OperatorContext) tea.Cmd {
	// TODO: Implement when needed
	return nil
}

// LowercaseOperator converts text to lowercase (gu).
type LowercaseOperator struct{}

func (o LowercaseOperator) Execute(ctx *OperatorContext) tea.Cmd {
	// TODO: Implement when needed
	return nil
}
