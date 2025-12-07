package vimtea

import (
	"time"

	"github.com/charmbracelet/lipgloss"
)

// editorOptions holds configuration options for creating a new editor
type editorOptions struct {
	Content                string         // Initial content for the editor
	EnableCommandMode      bool           // Whether to enable command mode
	EnableStatusBar        bool           // Whether to show the status bar
	DefaultSyntaxTheme     string         // Syntax highlighting theme
	BlinkInterval          time.Duration  // Cursor blink interval
	TextStyle              lipgloss.Style // Style for regular text
	LineNumberStyle        lipgloss.Style // Style for line numbers
	CurrentLineNumberStyle lipgloss.Style // Style for current line number
	StatusStyle            lipgloss.Style // Style for status bar
	CursorStyle            lipgloss.Style // Style for cursor
	CommandStyle           lipgloss.Style // Style for command line
	SelectedStyle          lipgloss.Style // Style for selected text
	FileName               string         // Filename for syntax highlighting
	RelativeNumbers        bool           // Whether to show relative line numbers
	FullScreen             bool           // Whether to use the full terminal screen
	WordWrap               bool           // Whether to enable word wrap
	WrapWidth              int            // Wrap width (0 = viewport width)
}

// EditorOption is a function that modifies the editor options
type EditorOption func(*editorOptions)

// WithContent sets the initial content for the editor
func WithContent(content string) EditorOption {
	return func(o *editorOptions) {
		o.Content = content
	}
}

// WithEnableModeCommand enables or disables command mode (:commands)
func WithEnableModeCommand(enable bool) EditorOption {
	return func(o *editorOptions) {
		o.EnableCommandMode = enable
	}
}

// WithEnableStatusBar enables or disables the status bar at the bottom
func WithEnableStatusBar(enable bool) EditorOption {
	return func(o *editorOptions) {
		o.EnableStatusBar = enable
	}
}

// WithDefaultSyntaxTheme sets the syntax highlighting theme
// Available themes include "catppuccin-macchiato" and others
func WithDefaultSyntaxTheme(theme string) EditorOption {
	return func(o *editorOptions) {
		o.DefaultSyntaxTheme = theme
	}
}

// WithBlinkInterval sets the cursor blink interval duration
func WithBlinkInterval(interval time.Duration) EditorOption {
	return func(o *editorOptions) {
		o.BlinkInterval = interval
	}
}

// WithTextStyle sets the style for regular text
func WithTextStyle(style lipgloss.Style) EditorOption {
	return func(o *editorOptions) {
		o.TextStyle = style
	}
}

// WithLineNumberStyle sets the style for line numbers
func WithLineNumberStyle(style lipgloss.Style) EditorOption {
	return func(o *editorOptions) {
		o.LineNumberStyle = style
	}
}

// WithCurrentLineNumberStyle sets the style for the current line number
func WithCurrentLineNumberStyle(style lipgloss.Style) EditorOption {
	return func(o *editorOptions) {
		o.CurrentLineNumberStyle = style
	}
}

// WithStatusStyle sets the style for the status bar
func WithStatusStyle(style lipgloss.Style) EditorOption {
	return func(o *editorOptions) {
		o.StatusStyle = style
	}
}

// WithCursorStyle sets the style for the cursor
func WithCursorStyle(style lipgloss.Style) EditorOption {
	return func(o *editorOptions) {
		o.CursorStyle = style
	}
}

// WithCommandStyle sets the style for the command line
func WithCommandStyle(style lipgloss.Style) EditorOption {
	return func(o *editorOptions) {
		o.CommandStyle = style
	}
}

// WithSelectedStyle sets the style for selected text
func WithSelectedStyle(style lipgloss.Style) EditorOption {
	return func(o *editorOptions) {
		o.SelectedStyle = style
	}
}

// WithFileName sets the filename for syntax highlighting
func WithFileName(fileName string) EditorOption {
	return func(o *editorOptions) {
		o.FileName = fileName
	}
}

// WithRelativeNumbers enables or disables relative line numbering.
// When enabled, line numbers show the distance from the current line.
func WithRelativeNumbers(enable bool) EditorOption {
	return func(o *editorOptions) {
		o.RelativeNumbers = enable
	}
}

// WithFullScreen enables full screen mode
func WithFullScreen() EditorOption {
	return func(o *editorOptions) {
		o.FullScreen = true
	}
}

// WithWordWrap enables or disables soft word wrapping.
// When enabled, long lines are visually wrapped within the viewport
// while maintaining the underlying buffer as single logical lines.
func WithWordWrap(enable bool) EditorOption {
	return func(o *editorOptions) {
		o.WordWrap = enable
	}
}

// WithWrapWidth sets the wrap width for word wrapping.
// A value of 0 (default) means use the viewport width.
// A positive value sets a fixed wrap width.
func WithWrapWidth(width int) EditorOption {
	return func(o *editorOptions) {
		o.WrapWidth = width
	}
}
