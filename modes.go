package vimtea

import tea "github.com/charmbracelet/bubbletea"

// switchMode changes the editor mode and handles mode-specific adjustments
func switchMode(model *editorModel, newMode EditorMode) tea.Cmd {
	model.mode = newMode

	switch newMode {
	case ModeNormal:
		// In normal mode, cursor can't be at end of line
		if model.buffer.lineLength(model.cursor.Row) > 0 &&
			model.cursor.Col >= model.buffer.lineLength(model.cursor.Row) {
			model.cursor.Col = max(0, model.buffer.lineLength(model.cursor.Row)-1)
		}
		model.isVisualLine = false
		model.statusMessage = ""
	case ModeCommand:
		// Reset command buffer when entering command mode
		model.commandBuffer = ""
	}

	return func() tea.Msg {
		return EditorModeMsg{newMode}
	}
}

// exitModeCommand returns to normal mode from command mode
func exitModeCommand(model *editorModel) tea.Cmd {
	return switchMode(model, ModeNormal)
}

// exitModeVisual returns to normal mode from visual mode
func exitModeVisual(model *editorModel) tea.Cmd {
	return switchMode(model, ModeNormal)
}

// exitModeInsert returns to normal mode from insert mode
func exitModeInsert(model *editorModel) tea.Cmd {
	return switchMode(model, ModeNormal)
}

// enterModeInsert switches to insert mode
func enterModeInsert(model *editorModel) tea.Cmd {
	return switchMode(model, ModeInsert)
}

// enterModeCommand switches to command mode
func enterModeCommand(model *editorModel) tea.Cmd {
	return switchMode(model, ModeCommand)
}

// beginVisualSelection starts character-wise visual selection
func beginVisualSelection(model *editorModel) tea.Cmd {
	model.visualStart = model.cursor.Clone()
	model.isVisualLine = false
	model.statusMessage = "-- VISUAL --"
	return switchMode(model, ModeVisual)
}

// beginVisualLineSelection starts line-wise visual selection
func beginVisualLineSelection(model *editorModel) tea.Cmd {
	model.visualStart = newCursor(model.cursor.Row, 0)
	model.isVisualLine = true
	model.statusMessage = "-- VISUAL LINE --"
	return switchMode(model, ModeVisual)
}
