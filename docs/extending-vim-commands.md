# Extending VimTea with Custom Operators, Motions, and Text Objects

VimTea uses a composable system where operators (like `d`, `y`, `c`) combine with motions (like `w`, `$`) and text objects (like `iw`, `a"`) to create commands. When you register a new operator, motion, or text object, all valid combinations are automatically generated.

## Quick Start

```go
editor := vimtea.NewEditor(vimtea.WithContent("Hello world"))

// Add a custom operator - automatically works with all motions/text objects
editor.AddOperator("g~", SwapCaseOperator{}, "swap case")

// Add a custom motion - automatically works with all operators
editor.AddMotion("e", WordEndMotion{}, "to end of word")

// Add a custom text object - automatically works with all operators
editor.AddTextObject("it", InnerTagObject{}, "inner tag")
```

## Creating a Custom Operator

Operators act on a range of text. They receive an `OperatorContext` with start/end cursors.

```go
type MyOperator struct{}

func (o MyOperator) Execute(ctx *vimtea.OperatorContext) tea.Cmd {
    // ctx.Editor   - the editor model (for buffer access, cursor updates)
    // ctx.Start    - start cursor position
    // ctx.End      - end cursor position
    // ctx.IsLinewise - true if operating on whole lines

    // Example: uppercase the text in range
    start, end := normalizeRange(ctx.Start, ctx.End)
    text := ctx.Editor.GetBuffer().GetRange(start, end)
    upper := strings.ToUpper(text)

    // Modify buffer...

    return nil // or return a tea.Cmd
}

// Register it
editor.AddOperator("gU", MyOperator{}, "uppercase")
// Now "gUw", "gUiw", "gU$" etc. all work automatically
```

### Built-in Operators

| Key | Operator | Description |
|-----|----------|-------------|
| `d` | DeleteOperator | Delete text, store in yank buffer |
| `y` | YankOperator | Copy text to yank buffer |
| `c` | ChangeOperator | Delete text and enter insert mode |
| `>` | IndentOperator | Indent lines |
| `<` | IndentOperator{Outdent: true} | Outdent lines |

## Creating a Custom Motion

Motions calculate a destination cursor position from a starting position.

```go
type MyMotion struct{}

func (m MyMotion) Apply(cursor vimtea.Cursor, buf vimtea.Buffer) vimtea.Cursor {
    // cursor - current position
    // buf    - buffer for context (line lengths, content)

    // Example: move to next uppercase letter
    line := buf.Line(cursor.Row)
    runes := []rune(line)
    for i := cursor.Col + 1; i < len(runes); i++ {
        if unicode.IsUpper(runes[i]) {
            return vimtea.Cursor{Row: cursor.Row, Col: i}
        }
    }
    return cursor // no movement if not found
}

func (m MyMotion) IsLinewise() bool  { return false }
func (m MyMotion) IsInclusive() bool { return false }

// Register it
editor.AddMotion("gn", MyMotion{}, "to next uppercase")
// Now "dgn", "ygn", "cgn" all work automatically
```

### Motion Interface

```go
type Motion interface {
    // Apply returns the destination cursor
    Apply(cursor Cursor, buf Buffer) Cursor

    // IsLinewise returns true if motion operates on whole lines
    // (affects how operators treat the range)
    IsLinewise() bool

    // IsInclusive returns true if destination char is included
    // (e.g., 'e' is inclusive, 'w' is exclusive)
    IsInclusive() bool
}
```

### Built-in Motions

| Key | Motion | Description |
|-----|--------|-------------|
| `w` | WordMotion{Forward: true} | Next word start |
| `b` | WordMotion{Forward: false} | Previous word start |
| `h` | CharMotion{Forward: false} | Left one character |
| `l` | CharMotion{Forward: true} | Right one character |
| `0` | LineStartMotion | Start of line |
| `$` | LineEndMotion | End of line |
| `^` | FirstNonWhitespaceMotion | First non-whitespace |
| `gg` | DocumentStartMotion | Start of document |
| `G` | DocumentEndMotion | End of document |

## Creating a Custom Text Object

Text objects select a range of text around the cursor.

```go
type MyTextObject struct{}

func (t MyTextObject) GetRange(cursor vimtea.Cursor, buf vimtea.Buffer) (start, end vimtea.Cursor) {
    // Find the range for this text object
    // Example: select current sentence

    line := buf.Line(cursor.Row)

    // Find sentence start (after previous . or start of line)
    startCol := 0
    for i := cursor.Col - 1; i >= 0; i-- {
        if line[i] == '.' {
            startCol = i + 2 // skip ". "
            break
        }
    }

    // Find sentence end (next . or end of line)
    endCol := len(line) - 1
    for i := cursor.Col; i < len(line); i++ {
        if line[i] == '.' {
            endCol = i
            break
        }
    }

    return vimtea.Cursor{Row: cursor.Row, Col: startCol},
           vimtea.Cursor{Row: cursor.Row, Col: endCol}
}

func (t MyTextObject) IsLinewise() bool { return false }

// Register it
editor.AddTextObject("is", MyTextObject{}, "inner sentence")
// Now "dis", "yis", "cis" all work automatically
```

### TextObject Interface

```go
type TextObject interface {
    // GetRange returns start and end cursors (inclusive)
    GetRange(cursor Cursor, buf Buffer) (start, end Cursor)

    // IsLinewise returns true if this selects whole lines
    IsLinewise() bool
}
```

### Built-in Text Objects

| Key | TextObject | Description |
|-----|------------|-------------|
| `iw` | InnerWord | Word under cursor |
| `aw` | AroundWord | Word + surrounding whitespace |
| `i"` | InnerQuote{'"'} | Inside double quotes |
| `a"` | AroundQuote{'"'} | Including double quotes |
| `i'` | InnerQuote{'\''} | Inside single quotes |
| `a'` | AroundQuote{'\''} | Including single quotes |
| `i(`, `ib` | InnerParen{'(', ')'} | Inside parentheses |
| `a(`, `ab` | AroundParen{'(', ')'} | Including parentheses |
| `i[` | InnerParen{'[', ']'} | Inside brackets |
| `a[` | AroundParen{'[', ']'} | Including brackets |
| `i{`, `iB` | InnerParen{'{', '}'} | Inside braces |
| `a{`, `aB` | AroundParen{'{', '}'} | Including braces |

## Generating Help Text

Get documentation for all vim bindings:

```go
help := editor.GetVimBindings()
fmt.Println(help)
```

Output:
```
=== Operators ===
  c - change
  d - delete
  y - yank
  > - indent
  < - outdent

=== Motions ===
  w - to next word
  b - to previous word
  $ - to line end
  ...

=== Text Objects ===
  iw - inner word
  aw - a word
  i" - inner double quotes
  ...

=== Composed Commands ===
  caw - change a word
  ciw - change inner word
  dw - delete to next word
  diw - delete inner word
  ...
```

## Complete Example: Comment Operator

```go
package main

import (
    "strings"
    tea "github.com/charmbracelet/bubbletea"
    "github.com/kujtimiihoxha/vimtea"
)

// CommentOperator toggles line comments
type CommentOperator struct {
    Prefix string // e.g., "// " or "# "
}

func (o CommentOperator) Execute(ctx *vimtea.OperatorContext) tea.Cmd {
    // Always operate linewise for comments
    startRow := ctx.Start.Row
    endRow := ctx.End.Row
    if startRow > endRow {
        startRow, endRow = endRow, startRow
    }

    buf := ctx.Editor.GetBuffer()

    // Check if all lines are already commented
    allCommented := true
    for row := startRow; row <= endRow; row++ {
        line := buf.Line(row)
        trimmed := strings.TrimLeft(line, " \t")
        if !strings.HasPrefix(trimmed, o.Prefix) {
            allCommented = false
            break
        }
    }

    // Toggle comments
    for row := startRow; row <= endRow; row++ {
        line := buf.Line(row)
        if allCommented {
            // Remove comment
            idx := strings.Index(line, o.Prefix)
            if idx >= 0 {
                newLine := line[:idx] + line[idx+len(o.Prefix):]
                // Update line in buffer...
            }
        } else {
            // Add comment at first non-whitespace
            indent := len(line) - len(strings.TrimLeft(line, " \t"))
            newLine := line[:indent] + o.Prefix + line[indent:]
            // Update line in buffer...
        }
    }

    return nil
}

func main() {
    editor := vimtea.NewEditor(
        vimtea.WithContent("function hello() {\n  return 'world'\n}"),
    )

    // Register comment operator
    editor.AddOperator("gc", CommentOperator{Prefix: "// "}, "toggle comment")

    // Now these all work:
    // gcc - comment current line (gc + c for current line, need WholeLine motion)
    // gcw - comment to next word
    // gciw - comment inner word
    // gcG - comment to end of file

    p := tea.NewProgram(editor, tea.WithAltScreen())
    p.Run()
}
```

## Tips

1. **Normalize ranges**: Use helper to ensure start < end
   ```go
   if start.Row > end.Row || (start.Row == end.Row && start.Col > end.Col) {
       start, end = end, start
   }
   ```

2. **Handle linewise operations**: Check `ctx.IsLinewise` or `TextObject.IsLinewise()`

3. **Unicode awareness**: Use `[]rune(line)` for character indexing, not byte indexing

4. **Buffer access**: Use `buf.Line(row)` for content, `buf.LineCount()` for bounds

5. **Cursor clamping**: After operations, ensure cursor is within valid bounds
