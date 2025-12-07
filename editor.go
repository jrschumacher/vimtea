package vimtea

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// EditorMode represents the current mode of the editor
type EditorMode int

// EditorModeMsg is sent when the editor mode changes
type EditorModeMsg struct {
	Mode EditorMode
}

const (
	// ModeNormal is the default mode for navigation and commands
	ModeNormal EditorMode = iota
	// ModeInsert is for inserting and editing text
	ModeInsert
	// ModeVisual is for selecting text
	ModeVisual
	// ModeCommand is for entering commands with a colon prompt
	ModeCommand
)

// String returns the string representation of the editor mode
func (m EditorMode) String() string {
	return [...]string{"NORMAL", "INSERT", "VISUAL", "COMMAND"}[m]
}

// Editor defines the interface for interacting with the editor component
type Editor interface {
	// Implements the bubbletea.Model interface
	tea.Model

	// AddBinding registers a new key binding
	AddBinding(binding KeyBinding)

	// AddCommand registers a new command that can be executed in command mode
	AddCommand(name string, cmd CommandFn)

	// AddOperator registers a custom operator (like d, y, c)
	// The operator will be automatically combined with all registered motions and text objects
	AddOperator(key string, op Operator, description string)

	// AddMotion registers a custom motion (like w, b, $)
	// The motion will be automatically combined with all registered operators
	AddMotion(key string, motion Motion, description string)

	// AddTextObject registers a custom text object (like iw, aw, i")
	// The text object will be automatically combined with all registered operators
	AddTextObject(key string, obj TextObject, description string)

	// GetVimBindings returns help text for all vim-style operator/motion/textobject bindings
	GetVimBindings() string

	// GetBuffer returns the current buffer
	GetBuffer() Buffer

	// GetMode returns the current editor mode
	GetMode() EditorMode

	// SetMode changes the current editor mode
	SetMode(mode EditorMode) tea.Cmd

	// SetStatusMessage sets the status message displayed in the status bar
	SetStatusMessage(msg string) tea.Cmd

	// SetSize updates the editor's dimensions when the terminal window is resized
	SetSize(width, height int) (tea.Model, tea.Cmd)

	// Tick sends a tick message to the editor
	Tick() tea.Cmd

	// Reset restores the editor to its initial state
	Reset() tea.Cmd
}

// cursorBlinkMsg is used for cursor blinking animation
type cursorBlinkMsg time.Time

// cursorBlinkCmd creates a command that triggers cursor blinking animation
func cursorBlinkCmd() tea.Cmd {
	return tea.Tick(time.Second*1, func(t time.Time) tea.Msg {
		return cursorBlinkMsg(t)
	})
}

// statusMessageMsg is a message type for updating the status message
type statusMessageMsg string

// SetStatusMsg creates a command that sets the status message.
// This can be used by external components to update the editor's status message.
func SetStatusMsg(msg string) tea.Cmd {
	return func() tea.Msg {
		return statusMessageMsg(msg)
	}
}

// NewEditor creates a new editor instance with the provided options
func NewEditor(opts ...EditorOption) Editor {
	options := &editorOptions{
		Content:                "",
		EnableCommandMode:      true,
		EnableStatusBar:        true,
		DefaultSyntaxTheme:     "catppuccin-macchiato",
		BlinkInterval:          1 * time.Second,
		TextStyle:              textStyle,
		LineNumberStyle:        lineNumberStyle,
		CurrentLineNumberStyle: currentLineNumberStyle,
		StatusStyle:            statusStyle,
		CursorStyle:            cursorStyle,
		CommandStyle:           commandStyle,
		SelectedStyle:          selectedStyle,
		FileName:               "",
		RelativeNumbers:        false,
		FullScreen:             false,
		WordWrap:               false, // Word wrap disabled by default
		WrapWidth:              0,     // 0 = use viewport width
	}

	// Apply all options
	for _, opt := range opts {
		opt(options)
	}

	return createEditor(options)
}
