# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Test Commands

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run a specific test
go test -v -run TestName ./...

# Format code
go fmt ./...

# Organize imports
goimports -w .

# Run the example application
cd example && go run main.go
```

## Architecture Overview

VimTea is a Vim-like text editor component for Bubble Tea TUI applications. It implements modal editing (Normal, Insert, Visual, Command modes) with a key binding registry system.

### Core Components

**Editor Interface (`model.go`)**: The main `Editor` interface and `editorModel` struct. The editor uses the functional options pattern (`EditorOption`) for configuration. Key methods:
- `NewEditor(opts ...EditorOption)` - Creates editor with options like `WithContent()`, `WithFullScreen()`
- `AddBinding(KeyBinding)` - Registers custom key bindings
- `AddCommand(name, CommandFn)` - Registers `:commands` for command mode

**Buffer (`buffer.go`)**: Text storage with undo/redo via `bufferState` snapshots. The `Buffer` interface is the public API; internal `buffer` struct handles line operations. Undo stack is capped at 100 states.

**Binding Registry (`bindings.go`)**: Two-tier lookup system:
- `exactBindings`: Direct key sequence to command mapping per mode
- `prefixBindings`: Tracks partial sequences (e.g., "d" is prefix of "dd", "dw")
- Enables Vim-style multi-key commands and numeric prefixes (e.g., "5j")

**Commands (`commands.go`)**: All editor operations as `Command` functions. Uses `withCountPrefix()` helper for repeat commands. Key patterns:
- Mode switching via `switchMode(model, newMode)`
- Cursor movement functions update `desiredCol` for vertical navigation
- Clipboard operations use both internal `yankBuffer` and system clipboard

**View (`view.go`)**: Rendering pipeline that handles line numbers (absolute/relative), syntax highlighting, cursor positioning, and visual selection highlighting.

**Vim Composability System** (`vim_*.go`): Composable operator/motion/text object system:
- `vim_operator.go` - Operator interface (d, y, c, etc.)
- `vim_motion.go` - Motion interface (w, b, $, etc.)
- `vim_textobject.go` - TextObject interface (iw, aw, i", etc.)
- `vim_registry.go` - VimRegistry that auto-generates all combinations

### Key Binding Flow

1. `handleKeypress()` routes to mode-specific handler
2. `handlePrefixKeypress()` manages key sequences with 750ms timeout
3. Registry lookup: exact match → prefix check → fallback to single key
4. Numeric prefixes extracted and applied via `countPrefix` field

### Extending the Editor

Custom bindings receive a `Buffer` interface (wrappedBuffer) that exposes safe operations:
```go
editor.AddBinding(vimtea.KeyBinding{
    Key:     "ctrl+s",
    Mode:    vimtea.ModeNormal,
    Handler: func(buf vimtea.Buffer) tea.Cmd { ... },
})
```

Custom commands receive buffer and parsed arguments:
```go
editor.AddCommand("mycommand", func(buf vimtea.Buffer, args []string) tea.Cmd { ... })
```

## Vim Composability System

The vim composability system enables Vim-style operator+motion/textobject combinations. See `docs/extending-vim-commands.md` for user documentation.

### Architecture

```
Operator + Motion     → "dw" (delete to next word)
Operator + TextObject → "diw" (delete inner word)

VimRegistry automatically generates all combinations at startup.
```

### Key Interfaces

**Motion** (`vim_motion.go`):
```go
type Motion interface {
    Apply(cursor Cursor, buf Buffer) Cursor  // Calculate destination
    IsLinewise() bool                         // Operates on whole lines?
    IsInclusive() bool                        // Include destination char?
}
```

**TextObject** (`vim_textobject.go`):
```go
type TextObject interface {
    GetRange(cursor Cursor, buf Buffer) (start, end Cursor)  // Select range
    IsLinewise() bool
}
```

**Operator** (`vim_operator.go`):
```go
type Operator interface {
    Execute(ctx *OperatorContext) tea.Cmd  // Perform operation on range
}

type OperatorContext struct {
    Editor     *editorModel
    Start, End Cursor
    IsLinewise bool
}
```

### Adding New Vim Commands

**To add a new operator** (e.g., swap case):
1. Create struct implementing `Operator` interface
2. Implement `Execute(ctx *OperatorContext) tea.Cmd`
3. Register in `RegisterDefaults()` or via `editor.AddOperator()`

**To add a new motion** (e.g., move to next uppercase):
1. Create struct implementing `Motion` interface
2. Implement `Apply()`, `IsLinewise()`, `IsInclusive()`
3. Register in `RegisterDefaults()` or via `editor.AddMotion()`

**To add a new text object** (e.g., inner sentence):
1. Create struct implementing `TextObject` interface
2. Implement `GetRange()`, `IsLinewise()`
3. Register in `RegisterDefaults()` or via `editor.AddTextObject()`

### How Bindings Are Generated

1. `RegisterDefaults()` registers all operators, motions, text objects
2. `rebuildComposedBindings()` generates all combinations (O×M + O×T)
3. `registerVimBindings()` adds each combination to `BindingRegistry`
4. When user presses "dw", `BindingRegistry` finds the composed binding
5. `ExecuteWithMotion()` applies motion, then executes operator on range

### File Organization

```
vim_motion.go      - Motion interface + WordMotion, LineEndMotion, etc.
vim_textobject.go  - TextObject interface + InnerWord, AroundWord, InnerQuote, etc.
vim_operator.go    - Operator interface + DeleteOperator, YankOperator, ChangeOperator
vim_registry.go    - VimRegistry, ComposedBinding, help generation
```

### Testing New Commands

```go
func TestCustomMotion(t *testing.T) {
    editor := NewEditor(WithContent("hello world"))
    // Add motion and verify cursor movement
    motion := WordMotion{Forward: true}
    cursor := Cursor{Row: 0, Col: 0}
    buf := editor.GetBuffer()

    dest := motion.Apply(cursor, buf)
    assert.Equal(t, 6, dest.Col) // "world" starts at col 6
}
```

## Unicode Handling (Critical)

This editor supports full Unicode including CJK characters and emoji. There are **three distinct index types** that must not be confused:

| Index Type | What it measures | Used for |
|------------|------------------|----------|
| **Byte index** | Position in `[]byte` | Go string slicing: `s[start:end]` |
| **Rune index** | Character position | Cursor position, buffer operations |
| **Visual width** | Terminal cells | Display/rendering calculations |

### Conversion Functions (`wrap.go`)

```go
runeToByteIndex(s, runeIdx)  // Cursor pos → byte offset for slicing
byteToRuneIndex(s, byteIdx)  // Byte offset → cursor pos
runeLen(s)                   // Character count (not len(s)!)
runeWidth(r)                 // Visual width: 1 for ASCII, 2 for CJK/emoji
stringWidth(s)               // Total visual width of string
```

### Common Bug Patterns to Avoid

**❌ WRONG: Using cursor position as byte index**
```go
line := buffer.Line(row)
newLine := line[:cursor.Col] + text + line[cursor.Col:]  // BUG!
```

**✅ CORRECT: Convert rune index to byte index first**
```go
line := buffer.Line(row)
bytePos := runeToByteIndex(line, cursor.Col)
newLine := line[:bytePos] + text + line[bytePos:]
```

**❌ WRONG: Using `len(s)` for character count**
```go
cursor.Col = len(line) - 1  // BUG: counts bytes, not characters
```

**✅ CORRECT: Use `runeLen()` for character count**
```go
cursor.Col = runeLen(line) - 1
```

**❌ WRONG: Incrementing visual position by 1 for all characters**
```go
for _, r := range line {
    visPos++  // BUG: CJK/emoji occupy 2 cells
}
```

**✅ CORRECT: Increment by character's visual width**
```go
for _, r := range line {
    visPos += runeWidth(r)
}
```

### Visual Mode Selection

Selection is **inclusive** from start to end cursor position:
- To select N characters starting at position P, end cursor must be at `P + N - 1`
- `getRange(start, end)` returns characters from `start.Col` to `end.Col` inclusive

Example: Select "世界" (2 chars) starting at position 5:
- Start: position 5
- End: position 6 (not 7!)

### Testing Unicode

Always test with mixed content:
```go
// Mix ASCII, CJK, and emoji in same line
testLine := "Hello世界Test😀End"
// Positions: H(0) e(1) l(2) l(3) o(4) 世(5) 界(6) T(7) e(8) s(9) t(10) 😀(11) E(12) n(13) d(14)
```
