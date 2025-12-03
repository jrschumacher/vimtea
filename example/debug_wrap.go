// +build ignore

// Debug word wrap - prints state info
// Run with: go run example/debug_wrap.go
package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/kujtimiihoxha/vimtea"
)

func getTestContent() string {
	return `# Word Wrap Test

Short line.

This is a very long line that should wrap when the viewport is narrower than this line. It contains many words and should demonstrate that the wrapping algorithm correctly handles long content.

` + strings.Repeat("x", 200) + `

End.
`
}

type model struct {
	editor    vimtea.Editor
	debugInfo string
}

func (m model) Init() tea.Cmd {
	return m.editor.Init()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" || msg.String() == "q" {
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.debugInfo = fmt.Sprintf("WindowSize: %dx%d", msg.Width, msg.Height)
	}

	newEditor, cmd := m.editor.Update(msg)
	m.editor = newEditor.(vimtea.Editor)
	return m, cmd
}

func (m model) View() string {
	return fmt.Sprintf("Debug: %s\n%s", m.debugInfo, m.editor.View())
}

func main() {
	editor := vimtea.NewEditor(
		vimtea.WithContent(getTestContent()),
		vimtea.WithFileName("test.md"),
		vimtea.WithFullScreen(),
		vimtea.WithWordWrap(true),
	)

	// Add :q command
	editor.AddCommand("q", func(b vimtea.Buffer, _ []string) tea.Cmd {
		return tea.Quit
	})

	m := model{editor: editor}

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}
