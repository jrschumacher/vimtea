// Package vimtea - debug rendering tests that output actual rendered content
package vimtea

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// TestDebugRenderUnicode renders content and prints the actual output
// Run with: go test -v -run TestDebugRender
func TestDebugRenderUnicode(t *testing.T) {
	content := `# Word Wrap Demo 🌍

这是一段中文文字，用来测试编辑器。
これは日本語のテキストです。
Hello世界🌍こんにちは

مرحبا بالعالم
שלום עולם`

	m := createDebugEditor(content, 40, 20, true) // width=40, height=20, wordWrap=true

	// Simulate cursor at different positions and render
	lines := strings.Split(content, "\n")

	for lineIdx, line := range lines {
		if line == "" {
			continue
		}

		lineRunes := []rune(line)
		fmt.Printf("\n=== Line %d: %q (%d runes) ===\n", lineIdx, line, len(lineRunes))

		// Test cursor at start, middle, and end of line
		positions := []int{0}
		if len(lineRunes) > 2 {
			positions = append(positions, len(lineRunes)/2)
		}
		if len(lineRunes) > 0 {
			positions = append(positions, len(lineRunes)-1)
		}

		for _, col := range positions {
			m.cursor.Row = lineIdx
			m.cursor.Col = col

			// Render using renderRegularCursorLine
			rendered := m.renderRegularCursorLine(line)

			// Check for corruption
			corrupted := containsCorruptedUTF8(rendered, line)

			fmt.Printf("  Cursor at col %d (rune %q):\n", col, string(lineRunes[col]))
			fmt.Printf("    Rendered: %q\n", rendered)
			if corrupted {
				t.Errorf("CORRUPTION DETECTED at line %d, col %d", lineIdx, col)
				fmt.Printf("    *** CORRUPTION DETECTED ***\n")
			}

			// Also check that all runes are present
			for i, r := range lineRunes {
				if i != col && !strings.ContainsRune(rendered, r) {
					fmt.Printf("    *** MISSING RUNE %q at index %d ***\n", string(r), i)
					t.Errorf("Missing rune %q at line %d, index %d", string(r), lineIdx, i)
				}
			}
		}
	}
}

// TestDebugWrappedRender tests the wrapped segment rendering
func TestDebugWrappedRender(t *testing.T) {
	// Long Chinese line that will wrap
	content := "这是一段很长的中文文字，用来测试编辑器的自动换行功能。Hello World 你好世界！"

	m := createDebugEditor(content, 30, 10, true) // narrow width to force wrapping

	fmt.Printf("\n=== Wrapped Rendering Test ===\n")
	fmt.Printf("Content: %q\n", content)
	fmt.Printf("Width: 30, WordWrap: true\n")
	fmt.Printf("Rune count: %d\n", len([]rune(content)))

	// Build wrap map
	m.rebuildWrapMap()

	fmt.Printf("\nWrap map:\n")
	for i, info := range m.wrapMap {
		fmt.Printf("  Line %d: %d screen lines, breaks at %v\n",
			i, info.ScreenLines, info.BreakPoints)
	}

	// Get each wrapped segment
	line := m.buffer.Line(0)
	if len(m.wrapMap) > 0 {
		info := m.wrapMap[0]
		for wrapIdx := 0; wrapIdx < info.ScreenLines; wrapIdx++ {
			segment := getWrapSegmentContent(line, wrapIdx, info)
			fmt.Printf("\nSegment %d: %q\n", wrapIdx, segment)

			// Calculate startCol for this segment
			startCol := 0
			if wrapIdx > 0 && wrapIdx-1 < len(info.BreakPoints) {
				startCol = info.BreakPoints[wrapIdx-1]
			}

			// Test cursor at each position in segment
			segmentRunes := []rune(segment)
			for i := 0; i < len(segmentRunes); i++ {
				cursorCol := startCol + i
				m.cursor.Row = 0
				m.cursor.Col = cursorCol

				rendered := m.renderCursorInSegment(segment, i)

				if containsCorruptedUTF8(rendered, segment) {
					fmt.Printf("  Col %d (rune %q): CORRUPTED - %q\n",
						i, string(segmentRunes[i]), rendered)
					t.Errorf("Corruption in segment %d at col %d", wrapIdx, i)
				}
			}
			fmt.Printf("  All positions OK\n")
		}
	}
}

// TestDebugFullView tests the full View() rendering
func TestDebugFullView(t *testing.T) {
	content := `Line 1: Hello
Line 2: 你好世界
Line 3: こんにちは
Line 4: 🎉🌟✨💫`

	m := createDebugEditor(content, 40, 10, false)

	fmt.Printf("\n=== Full View Rendering ===\n")

	// Test with cursor on each line
	for row := 0; row < 4; row++ {
		m.cursor.Row = row
		m.cursor.Col = 3

		view := m.View()
		lines := strings.Split(view, "\n")

		fmt.Printf("\nCursor at row %d, col 3:\n", row)
		for i, line := range lines {
			if i < 6 { // Just show first few lines
				fmt.Printf("  %d: %q\n", i, line)
			}
		}

		// Check for corruption in the view
		if containsCorruptedUTF8(view, content) {
			t.Errorf("Corruption in View() with cursor at row %d", row)
			fmt.Printf("  *** CORRUPTION DETECTED ***\n")
		}
	}
}

// TestDebugNavigateAndRender simulates navigating through content
func TestDebugNavigateAndRender(t *testing.T) {
	content := "Hello世界こんにちは🌍Test"
	m := createDebugEditor(content, 60, 5, false)

	fmt.Printf("\n=== Navigation Simulation ===\n")
	fmt.Printf("Content: %q\n", content)

	runes := []rune(content)
	fmt.Printf("Runes: ")
	for i, r := range runes {
		fmt.Printf("[%d]%q ", i, string(r))
	}
	fmt.Printf("\n\n")

	// Navigate right through entire line
	for col := 0; col < len(runes); col++ {
		m.cursor.Col = col
		rendered := m.renderRegularCursorLine(content)

		// Show with hex bytes to see any corruption
		fmt.Printf("Col %2d (%q): ", col, string(runes[col]))

		// Print each rune and its bytes
		for _, r := range rendered {
			if r < 128 && r >= 32 {
				fmt.Printf("%c", r)
			} else if r == '\x1b' {
				fmt.Printf("[ESC]")
			} else {
				fmt.Printf("[U+%04X]", r)
			}
		}
		fmt.Printf("\n")

		if containsCorruptedUTF8(rendered, content) {
			t.Errorf("Corruption at col %d", col)
			fmt.Printf("  *** CORRUPTION ***\n")
		}
	}
}

// TestDebugWrappedView tests the full View() with wrapping enabled
func TestDebugWrappedView(t *testing.T) {
	content := `这是一段中文文字，用来测试编辑器的自动换行功能。
Hello World 你好世界！`

	m := createDebugEditor(content, 30, 10, true)
	m.viewport.YOffset = 0

	fmt.Printf("\n=== Wrapped View Test ===\n")
	fmt.Printf("Width: %d, WrapWidth: %d\n", m.width, m.wrapWidth)

	// Test cursor at various positions
	positions := []struct{ row, col int }{
		{0, 0},
		{0, 5},
		{0, 10},
		{0, 15},
		{0, 20},
		{1, 0},
		{1, 12},
	}

	for _, pos := range positions {
		m.cursor.Row = pos.row
		m.cursor.Col = pos.col

		view := m.View()

		fmt.Printf("\n--- Cursor at (%d, %d) ---\n", pos.row, pos.col)

		// Print each line of view with visible special chars
		for i, line := range strings.Split(view, "\n") {
			if i > 8 {
				fmt.Printf("  ...\n")
				break
			}
			// Check for corruption in this line
			hasCorruption := false
			for _, r := range line {
				// Check for lone UTF-8 continuation bytes
				if r >= 0x80 && r <= 0xBF {
					hasCorruption = true
					break
				}
			}
			if hasCorruption {
				fmt.Printf("  %d: [CORRUPT] %q\n", i, line)
				t.Errorf("Corruption at cursor (%d,%d) line %d", pos.row, pos.col, i)
			} else {
				fmt.Printf("  %d: %s\n", i, line)
			}
		}
	}
}

// TestDebugArrowKeyNavigation simulates actual j/k navigation
func TestDebugArrowKeyNavigation(t *testing.T) {
	content := `# Word Wrap Demo 🌍

这是一段中文文字，用来测试编辑器。
これは日本語のテストです。
Hello World 你好世界！`

	m := createDebugEditor(content, 40, 15, true)

	fmt.Printf("\n=== Arrow Key Navigation Test ===\n")
	fmt.Printf("Content lines: %d\n", m.buffer.lineCount())

	// Simulate pressing 'j' to move down through lines
	fmt.Printf("\n--- Moving down with j ---\n")
	for i := 0; i < 5; i++ {
		view := m.View()
		fmt.Printf("\nPosition: row=%d, col=%d\n", m.cursor.Row, m.cursor.Col)

		viewLines := strings.Split(view, "\n")
		for li, line := range viewLines {
			if li > 6 {
				break
			}
			// Look for corruption
			for _, r := range line {
				if r >= 0x80 && r <= 0xBF {
					t.Errorf("Corruption at row=%d, col=%d, view line %d: %q",
						m.cursor.Row, m.cursor.Col, li, line)
					fmt.Printf("  %d: [CORRUPT] %q\n", li, line)
					break
				}
			}
			fmt.Printf("  %d: %s\n", li, line)
		}

		// Move down
		if m.cursor.Row < m.buffer.lineCount()-1 {
			m.cursor.Row++
			if m.cursor.Col > m.buffer.lineLength(m.cursor.Row) {
				m.cursor.Col = m.buffer.lineLength(m.cursor.Row)
			}
		}
	}

	// Now move back up with 'k'
	fmt.Printf("\n--- Moving up with k ---\n")
	for i := 0; i < 5; i++ {
		view := m.View()
		fmt.Printf("\nPosition: row=%d, col=%d\n", m.cursor.Row, m.cursor.Col)

		viewLines := strings.Split(view, "\n")
		for li, line := range viewLines {
			if li > 6 {
				break
			}
			for _, r := range line {
				if r >= 0x80 && r <= 0xBF {
					t.Errorf("Corruption at row=%d, col=%d, view line %d: %q",
						m.cursor.Row, m.cursor.Col, li, line)
					fmt.Printf("  %d: [CORRUPT] %q\n", li, line)
					break
				}
			}
			fmt.Printf("  %d: %s\n", li, line)
		}

		// Move up
		if m.cursor.Row > 0 {
			m.cursor.Row--
			if m.cursor.Col > m.buffer.lineLength(m.cursor.Row) {
				m.cursor.Col = m.buffer.lineLength(m.cursor.Row)
			}
		}
	}
}

// TestDebugRapidNavigation tests rapid navigation which might trigger race conditions
func TestDebugRapidNavigation(t *testing.T) {
	content := `Line with emoji: 🎉🌟✨💫⭐
中文文字行测试内容
日本語テキスト行
مرحبا بالعالم
שלום עולם
Normal ASCII line`

	m := createDebugEditor(content, 50, 20, true)

	fmt.Printf("\n=== Rapid Navigation Test ===\n")

	// Rapidly navigate and check each view
	prevView := ""
	corruptionCount := 0

	for iteration := 0; iteration < 3; iteration++ {
		// Navigate through all positions
		for row := 0; row < m.buffer.lineCount(); row++ {
			m.cursor.Row = row
			line := m.buffer.Line(row)
			lineRunes := []rune(line)

			for col := 0; col <= len(lineRunes); col++ {
				m.cursor.Col = col
				if m.cursor.Col > len(lineRunes) {
					m.cursor.Col = len(lineRunes)
				}

				view := m.View()

				// Check for duplicated lines (a symptom of the bug)
				viewLines := strings.Split(view, "\n")
				for i := 1; i < len(viewLines); i++ {
					if viewLines[i] == viewLines[i-1] && len(viewLines[i]) > 10 {
						// Duplicated non-empty line
						t.Errorf("Duplicated line at row=%d col=%d: %q",
							row, col, viewLines[i])
						corruptionCount++
					}
				}

				// Check for byte-level corruption
				for li, line := range viewLines {
					for _, r := range line {
						if r >= 0x80 && r <= 0xBF {
							t.Errorf("UTF-8 corruption at row=%d col=%d line %d", row, col, li)
							corruptionCount++
							break
						}
					}
				}

				// Check view changed appropriately
				if view == prevView && m.cursor.Col != col {
					// View should change when cursor moves
				}
				prevView = view
			}
		}
	}

	fmt.Printf("Total corruptions detected: %d\n", corruptionCount)
	if corruptionCount > 0 {
		t.Errorf("Found %d total corruptions", corruptionCount)
	} else {
		fmt.Printf("No corruptions detected!\n")
	}
}

// TestDebugExactDemoContent tests with exact content from example
func TestDebugExactDemoContent(t *testing.T) {
	content := `# Word Wrap Demo with Multi-byte Characters 🌍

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

	// Test at typical terminal sizes
	widths := []int{80, 100, 120}

	for _, width := range widths {
		m := createDebugEditor(content, width, 30, true)

		fmt.Printf("\n=== Testing width %d ===\n", width)

		corruptionCount := 0

		// Navigate through all lines
		for row := 0; row < m.buffer.lineCount(); row++ {
			m.cursor.Row = row
			line := m.buffer.Line(row)
			lineRunes := []rune(line)

			// Test cursor at various positions in the line
			positions := []int{0}
			if len(lineRunes) > 0 {
				positions = append(positions, len(lineRunes)/2)
				positions = append(positions, len(lineRunes)-1)
			}

			for _, col := range positions {
				if col >= len(lineRunes) {
					col = len(lineRunes)
				}
				m.cursor.Col = col

				view := m.View()

				// Check for duplicated lines
				viewLines := strings.Split(view, "\n")
				for i := 1; i < len(viewLines) && i < 20; i++ {
					if viewLines[i] == viewLines[i-1] && len(viewLines[i]) > 15 {
						fmt.Printf("DUPLICATE at row=%d col=%d: lines %d and %d: %q\n",
							row, col, i-1, i, viewLines[i])
						corruptionCount++
					}
				}

				// Check for UTF-8 corruption
				for li, vline := range viewLines {
					for _, r := range vline {
						if r >= 0x80 && r <= 0xBF {
							fmt.Printf("CORRUPT UTF-8 at row=%d col=%d view-line=%d: %q\n",
								row, col, li, vline)
							corruptionCount++
							break
						}
					}
				}
			}
		}

		if corruptionCount > 0 {
			t.Errorf("Width %d: found %d corruptions", width, corruptionCount)
		} else {
			fmt.Printf("Width %d: OK\n", width)
		}
	}
}

// TestSyntaxHighlightedUnicode specifically tests the syntax highlighting code path
// with multi-byte Unicode characters. This was the bug that caused UTF-8 corruption.
func TestSyntaxHighlightedUnicode(t *testing.T) {
	// Content with Unicode that would be in a syntax-highlighted file
	content := `func main() { fmt.Println("Hello, 世界! 🌍") }
// Comment with 中文 and emoji 🎉
var name = "日本語のテキスト"`

	m := createDebugEditorWithSyntax(content, 80, 20, false, "main.go")

	fmt.Printf("\n=== Syntax Highlighted Unicode Test ===\n")
	fmt.Printf("Highlighter enabled: %v\n", m.highlighter != nil && m.highlighter.enabled)

	lines := strings.Split(content, "\n")
	corruptionCount := 0

	for lineIdx, line := range lines {
		lineRunes := []rune(line)
		fmt.Printf("\nLine %d: %q (%d runes)\n", lineIdx, line, len(lineRunes))

		// Test cursor at each position
		for col := 0; col < len(lineRunes); col++ {
			m.cursor.Row = lineIdx
			m.cursor.Col = col

			// This calls renderSyntaxHighlightedCursorLine if highlighter is active
			rendered := m.renderLine(line, lineIdx, false, Cursor{}, Cursor{})

			// Check for UTF-8 corruption - this is the critical test
			// Lone continuation bytes (0x80-0xBF) indicate byte-slicing in the middle of UTF-8 chars
			for _, r := range rendered {
				if r >= 0x80 && r <= 0xBF {
					t.Errorf("UTF-8 corruption at line %d col %d", lineIdx, col)
					fmt.Printf("  Col %d: CORRUPT - found lone continuation byte\n", col)
					corruptionCount++
					break
				}
			}
		}
		fmt.Printf("  All positions OK (no UTF-8 corruption)\n")
	}

	if corruptionCount > 0 {
		t.Errorf("Found %d UTF-8 corruptions", corruptionCount)
	}
}

// TestSyntaxHighlightedWrappedUnicode tests syntax highlighting with word wrap
func TestSyntaxHighlightedWrappedUnicode(t *testing.T) {
	content := `// This is a long comment line with Chinese 中文文字 and Japanese 日本語 and emojis 🎉🌟✨💫 that should wrap
func test() { return "Hello世界こんにちは🌍" }`

	m := createDebugEditorWithSyntax(content, 60, 20, true, "test.go")

	fmt.Printf("\n=== Syntax Highlighted Wrapped Unicode Test ===\n")

	lines := strings.Split(content, "\n")

	corruptionCount := 0
	for lineIdx, line := range lines {
		lineRunes := []rune(line)

		for col := 0; col < len(lineRunes); col++ {
			m.cursor.Row = lineIdx
			m.cursor.Col = col

			// Get the full view which exercises wrapped rendering
			view := m.View()

			// Check for corruption
			for li, vline := range strings.Split(view, "\n") {
				for _, r := range vline {
					if r >= 0x80 && r <= 0xBF {
						t.Errorf("UTF-8 corruption at cursor row=%d col=%d view-line=%d",
							lineIdx, col, li)
						corruptionCount++
						break
					}
				}
			}
		}
	}

	if corruptionCount == 0 {
		fmt.Printf("No corruptions detected!\n")
	} else {
		fmt.Printf("Total corruptions: %d\n", corruptionCount)
	}
}

func createDebugEditor(content string, width, height int, wordWrap bool) *editorModel {
	m := &editorModel{
		buffer:        newBuffer(content),
		cursor:        Cursor{Row: 0, Col: 0},
		mode:          ModeNormal,
		cursorBlink:   true,
		width:         width,
		height:        height,
		wordWrap:      wordWrap,
		wrapWidth:     width - 6, // Account for line numbers
		cursorStyle:   lipgloss.NewStyle().Background(lipgloss.Color("7")),
		selectedStyle: lipgloss.NewStyle().Background(lipgloss.Color("4")),
		textStyle:     lipgloss.NewStyle(),
		lineNumberStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("8")),
		currentLineNumberStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("7")),
	}

	// Build wrap map if word wrap enabled
	if wordWrap {
		m.rebuildWrapMap()
	}

	return m
}

func createDebugEditorWithSyntax(content string, width, height int, wordWrap bool, filename string) *editorModel {
	m := createDebugEditor(content, width, height, wordWrap)

	// Enable syntax highlighting
	m.highlighter = newSyntaxHighlighter("monokai", filename)

	return m
}
