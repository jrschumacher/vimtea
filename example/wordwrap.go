// +build ignore

// Test application for word wrap feature
// Run with: go run example/wordwrap.go
package main

import (
	"log"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/kujtimiihoxha/vimtea"
)

func getTestContent() string {
	return `# Word Wrap Test

This is a test file for the word wrap implementation. The following lines contain various test cases.

## Short Lines

Short lines should display normally without any wrapping behavior.

## Long Lines

This is a very long line that should wrap when the viewport is narrower than this line. It contains many words and should demonstrate that the wrapping algorithm correctly handles long content. The cursor should navigate through this line naturally, moving up and down through the visual wrapped rows.

Another long line here to test wrapping behavior. The quick brown fox jumps over the lazy dog. Pack my box with five dozen liquor jugs. How vexingly quick daft zebras jump! The five boxing wizards jump quickly.

## Code Block

func example() {
    // This is a code block with indentation
    // Tabs and spaces should be handled correctly
    return "hello world"
}

## Tabs Test

	Tab at start
		Double tab
			Triple tab
Normal text	with	embedded	tabs	in	the	middle of the line

## Edge Cases

A
B
C

` + strings.Repeat("x", 200) + `

End of test file.
`
}

func main() {
	// Create a log file for debugging
	logFile, err := os.OpenFile("wordwrap_debug.log", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o666)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer logFile.Close()
	log.SetOutput(logFile)

	// Create a new editor with word wrap enabled
	editor := vimtea.NewEditor(
		vimtea.WithContent(getTestContent()),
		vimtea.WithFileName("test.md"),
		vimtea.WithFullScreen(),
		vimtea.WithWordWrap(true), // Enable word wrap!
		// vimtea.WithWrapWidth(60), // Optional: fixed width
	)

	// Add a custom key binding for quitting with Ctrl+C
	editor.AddBinding(vimtea.KeyBinding{
		Key:         "ctrl+c",
		Mode:        vimtea.ModeNormal,
		Description: "Close the editor",
		Handler: func(b vimtea.Buffer) tea.Cmd {
			return tea.Quit
		},
	})

	// Add :q command
	editor.AddCommand("q", func(b vimtea.Buffer, _ []string) tea.Cmd {
		return tea.Quit
	})

	// Add :wrap command to toggle word wrap (for testing)
	// Note: This won't work without modifying the editor, but shows intent
	editor.AddCommand("wrap", func(b vimtea.Buffer, args []string) tea.Cmd {
		log.Println("Word wrap toggle requested")
		return nil
	})

	p := tea.NewProgram(editor, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		log.Printf("Error running program: %v", err)
	}
}
