package vimtea

import (
	"testing"
)

// TestRenderLineWithTabs_WideCharacterBeforeTab tests that wide Unicode characters
// are properly accounted for when calculating tab alignment.
//
// Bug: renderLineWithTabs() increments visualCol by 1 for all non-tab characters,
// but wide characters (CJK, emojis) occupy 2 terminal cells.
// This causes tabs to align incorrectly when preceded by wide characters.
func TestRenderLineWithTabs_WideCharacterBeforeTab(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		desc     string
	}{
		{
			name:     "Chinese character before tab",
			input:    "中\t国",
			expected: "中  国",
			desc:     "Wide char '中' takes 2 cells, at position 2. Tab stop at 4, need 2 spaces.",
		},
		{
			name:     "Emoji before tab",
			input:    "😀\ttest",
			expected: "😀  test",
			desc:     "Emoji takes 2 cells, at position 2. Tab stop at 4, need 2 spaces.",
		},
		{
			name:     "Two Chinese characters before tab",
			input:    "中国\ttest",
			expected: "中国    test",
			desc:     "Two wide chars = 4 cells. Next tab stop at 8, need 4 spaces.",
		},
		{
			name:     "Mixed ASCII and wide before tab",
			input:    "a中\ttest",
			expected: "a中 test",
			desc:     "ASCII 'a' (1 cell) + '中' (2 cells) = 3 cells. Tab stop at 4, need 1 space.",
		},
		{
			name:     "Wide char exactly at tab stop",
			input:    "中中\ttest",
			expected: "中中    test",
			desc:     "Two wide chars = 4 cells, exactly at tab stop. Next tab stop at 8.",
		},
		{
			name:     "Multiple tabs with wide chars",
			input:    "中\t国\ttest",
			expected: "中  国  test",
			desc:     "First tab aligns to 4, second tab aligns to 8.",
		},
		{
			name:     "Japanese hiragana before tab",
			input:    "あ\ttest",
			expected: "あ  test",
			desc:     "Hiragana 'あ' takes 2 cells. Tab stop at 4, need 2 spaces.",
		},
		{
			name:     "Korean hangul before tab",
			input:    "한\ttest",
			expected: "한  test",
			desc:     "Hangul '한' takes 2 cells. Tab stop at 4, need 2 spaces.",
		},
		{
			// This test verifies the bug doesn't affect ASCII-only lines
			name:     "ASCII only (control case)",
			input:    "ab\ttest",
			expected: "ab  test",
			desc:     "Two ASCII chars = 2 cells. Tab stop at 4, need 2 spaces.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := renderLineWithTabs(tt.input)

			if result != tt.expected {
				t.Errorf("renderLineWithTabs(%q)\n"+
					"Description: %s\n"+
					"Got:  %q (visual width: %d)\n"+
					"Want: %q (visual width: %d)",
					tt.input, tt.desc,
					result, stringWidth(result),
					tt.expected, stringWidth(tt.expected))

				// Show character-by-character breakdown
				t.Logf("Input breakdown:")
				for i, r := range tt.input {
					if r == '\t' {
						t.Logf("  [%d] TAB", i)
					} else {
						t.Logf("  [%d] %c (width: %d)", i, r, runeWidth(r))
					}
				}

				t.Logf("Expected output breakdown:")
				for i, r := range tt.expected {
					t.Logf("  [%d] %c", i, r)
				}

				t.Logf("Actual output breakdown:")
				for i, r := range result {
					t.Logf("  [%d] %c", i, r)
				}
			}
		})
	}
}

// TestRenderLineWithTabs_TabsOnly verifies tab-only lines work correctly
func TestRenderLineWithTabs_TabsOnly(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Single tab",
			input:    "\t",
			expected: "    ", // 4 spaces
		},
		{
			name:     "Two tabs",
			input:    "\t\t",
			expected: "        ", // 8 spaces
		},
		{
			name:     "Three tabs",
			input:    "\t\t\t",
			expected: "            ", // 12 spaces
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := renderLineWithTabs(tt.input)
			if result != tt.expected {
				t.Errorf("renderLineWithTabs(%q) = %q, want %q",
					tt.input, result, tt.expected)
			}
		})
	}
}

// TestRenderLineWithTabs_ComplexMixedContent tests complex real-world scenarios
func TestRenderLineWithTabs_ComplexMixedContent(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Code with Chinese comments",
			input:    "func test()\t// 测试函数",
			expected: "func test() // 测试函数", // 11 chars → tab stop 12, 1 space
		},
		{
			name:     "Japanese with emoji",
			input:    "こんにちは😀\tworld",
			expected: "こんにちは😀    world", // 12 visual cells → tab stop 16, 4 spaces
		},
		{
			name:     "Mixed width after tab",
			input:    "\t中国",
			expected: "    中国",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := renderLineWithTabs(tt.input)
			if result != tt.expected {
				t.Errorf("renderLineWithTabs(%q)\nGot:  %q\nWant: %q",
					tt.input, result, tt.expected)
			}
		})
	}
}

// TestVisualLength_WithWideCharsAndTabs tests the visualLength helper function
func TestVisualLength_WithWideCharsAndTabs(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		startCol int
		expected int
	}{
		{
			name:     "Chinese character",
			input:    "中",
			startCol: 0,
			expected: 2,
		},
		{
			name:     "Chinese with tab",
			input:    "中\t",
			startCol: 0,
			expected: 4, // 2 for 中, 2 spaces to get to tab stop 4
		},
		{
			name:     "Two Chinese with tab",
			input:    "中国\t",
			startCol: 0,
			expected: 8, // 4 for characters, 4 spaces to get to tab stop 8
		},
		{
			name:     "Emoji",
			input:    "😀",
			startCol: 0,
			expected: 2,
		},
		{
			name:     "Mixed ASCII and wide",
			input:    "a中b",
			startCol: 0,
			expected: 4, // 1 + 2 + 1
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := visualLength(tt.input, tt.startCol)
			if result != tt.expected {
				t.Errorf("visualLength(%q, %d) = %d, want %d",
					tt.input, tt.startCol, result, tt.expected)
			}
		})
	}
}
