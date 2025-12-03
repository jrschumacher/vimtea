// Example application demonstrating the use of vimtea
// This opens itself and provides a Vim-like interface to edit the file
// Run with: go run example/main.go
// Run word wrap demo: go run example/main.go -wrap
package main

import (
	"flag"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/kujtimiihoxha/vimtea"
)

// Sample content with multi-byte UTF-8 characters to test word wrapping
const wordWrapDemoContent = `# Word Wrap Demo with Multi-byte Characters 🌍

This example demonstrates word wrapping with various Unicode characters including emojis, Chinese, Japanese, and other scripts.

## Emoji Line 🎉
Here is a line with many emojis: 🌟✨💫⭐🌙☀️🌈🔥💧🌊🌸🌺🌻🌼🌷 and some text after them to make this line wrap around properly in the editor.

## Chinese Text 中文
这是一段中文文字，用来测试编辑器的自动换行功能。中文字符和英文字符混合在一起时，换行应该正确处理。Hello World 你好世界！

## Japanese Text 日本語
これは日本語のテキストです。ひらがな、カタカナ、漢字が混在しています。The quick brown fox 🦊 jumps over the lazy dog 🐕.

## Mixed Script Line
English text mixed with 中文 and 日本語 and emojis 🚀🌍✨ should all wrap correctly. Привет мир! مرحبا بالعالم שלום עולם

## Long Line Without Breaks
aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa

## Technical Content with Unicode
func main() { fmt.Println("Hello, 世界! 🌍") } // This is a comment with emojis ✨

## Tabs and Spaces
	Tab at start	Another tab	More tabs	End
    Four spaces at start, then text that should wrap nicely to the next line when word wrap is enabled.

Press Ctrl+C or :q to quit.
`

func main() {
	// Parse flags
	wrapDemo := flag.Bool("wrap", false, "Run word wrap demo with multi-byte characters")
	flag.Parse()

	// Create a log file
	logFile, err := os.OpenFile("debug.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o666)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer logFile.Close()

	// Set log output to the file
	log.SetOutput(logFile)

	var editor vimtea.Editor

	if *wrapDemo {
		// Word wrap demo mode with multi-byte characters
		editor = vimtea.NewEditor(
			vimtea.WithContent(wordWrapDemoContent),
			vimtea.WithFileName("demo.md"),
			vimtea.WithFullScreen(),
			vimtea.WithWordWrap(true),
		)
	} else {
		// Normal mode: open example/main.go
		file, err := os.Open("example/main.go")
		if err != nil {
			log.Fatalf("Failed to open example/main.go: %v", err)
		}
		defer file.Close()

		stat, err := file.Stat()
		if err != nil {
			log.Fatalf("Failed to get file stat: %v", err)
		}
		// Read the file
		buf := make([]byte, stat.Size())
		_, err = file.Read(buf)
		if err != nil {
			log.Fatalf("Failed to read file: %v", err)
		}

		// Create a new editor with the file contents
		// WithFileName is used for syntax highlighting
		editor = vimtea.NewEditor(
			vimtea.WithContent(string(buf)),
			vimtea.WithFileName("example/main.go"),
			vimtea.WithFullScreen(),
		)
	}

	// Add a custom key binding for quitting with Ctrl+C
	editor.AddBinding(vimtea.KeyBinding{
		Key:         "ctrl+c",
		Mode:        vimtea.ModeNormal,
		Description: "Close the editor",
		Handler: func(b vimtea.Buffer) tea.Cmd {
			return tea.Quit
		},
	})

	// Add a custom command that can be invoked with :q
	editor.AddCommand("q", func(b vimtea.Buffer, _ []string) tea.Cmd {
		return tea.Quit
	})

	p := tea.NewProgram(editor, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		log.Printf("Error running program: %v", err)
	}
}
