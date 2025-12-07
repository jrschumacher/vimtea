package vimtea

import (
	"fmt"
	"sort"

	tea "github.com/charmbracelet/bubbletea"
)

// VimRegistry holds all registered operators, motions, and text objects.
// It provides methods for composing them and generating help text.
type VimRegistry struct {
	operators   map[string]OperatorDef
	motions     map[string]MotionDef
	textObjects map[string]TextObjectDef

	// Computed bindings from operator+motion/textobject combinations
	composedBindings []ComposedBinding
}

// ComposedBinding represents a generated binding from operator + motion/textobject.
type ComposedBinding struct {
	Key          string // e.g., "dw", "yiw", "c$"
	OperatorKey  string // e.g., "d", "y", "c"
	TargetKey    string // e.g., "w", "iw", "$"
	Description  string
	IsTextObject bool // true if target is a text object, false if motion
}

// NewVimRegistry creates a new empty registry.
func NewVimRegistry() *VimRegistry {
	return &VimRegistry{
		operators:   make(map[string]OperatorDef),
		motions:     make(map[string]MotionDef),
		textObjects: make(map[string]TextObjectDef),
	}
}

// RegisterOperator adds an operator to the registry.
func (r *VimRegistry) RegisterOperator(key string, op Operator, description string) {
	r.operators[key] = OperatorDef{
		Key:         key,
		Operator:    op,
		Description: description,
	}
	r.rebuildComposedBindings()
}

// RegisterMotion adds a motion to the registry.
func (r *VimRegistry) RegisterMotion(key string, motion Motion, description string) {
	r.motions[key] = MotionDef{
		Key:         key,
		Motion:      motion,
		Description: description,
	}
	r.rebuildComposedBindings()
}

// RegisterTextObject adds a text object to the registry.
func (r *VimRegistry) RegisterTextObject(key string, obj TextObject, description string) {
	r.textObjects[key] = TextObjectDef{
		Key:         key,
		TextObject:  obj,
		Description: description,
	}
	r.rebuildComposedBindings()
}

// GetOperator returns an operator by key.
func (r *VimRegistry) GetOperator(key string) (Operator, bool) {
	def, ok := r.operators[key]
	return def.Operator, ok
}

// GetMotion returns a motion by key.
func (r *VimRegistry) GetMotion(key string) (Motion, bool) {
	def, ok := r.motions[key]
	return def.Motion, ok
}

// GetTextObject returns a text object by key.
func (r *VimRegistry) GetTextObject(key string) (TextObject, bool) {
	def, ok := r.textObjects[key]
	return def.TextObject, ok
}

// rebuildComposedBindings regenerates all operator+target combinations.
func (r *VimRegistry) rebuildComposedBindings() {
	r.composedBindings = nil

	for opKey, opDef := range r.operators {
		// Compose with motions
		for motKey, motDef := range r.motions {
			binding := ComposedBinding{
				Key:          opKey + motKey,
				OperatorKey:  opKey,
				TargetKey:    motKey,
				Description:  fmt.Sprintf("%s %s", opDef.Description, motDef.Description),
				IsTextObject: false,
			}
			r.composedBindings = append(r.composedBindings, binding)
		}

		// Compose with text objects
		for objKey, objDef := range r.textObjects {
			binding := ComposedBinding{
				Key:          opKey + objKey,
				OperatorKey:  opKey,
				TargetKey:    objKey,
				Description:  fmt.Sprintf("%s %s", opDef.Description, objDef.Description),
				IsTextObject: true,
			}
			r.composedBindings = append(r.composedBindings, binding)
		}
	}

	// Sort by key for consistent ordering
	sort.Slice(r.composedBindings, func(i, j int) bool {
		return r.composedBindings[i].Key < r.composedBindings[j].Key
	})
}

// ComposedBindings returns all operator+target combinations.
func (r *VimRegistry) ComposedBindings() []ComposedBinding {
	return r.composedBindings
}

// Operators returns all registered operators.
func (r *VimRegistry) Operators() []OperatorDef {
	ops := make([]OperatorDef, 0, len(r.operators))
	for _, op := range r.operators {
		ops = append(ops, op)
	}
	sort.Slice(ops, func(i, j int) bool {
		return ops[i].Key < ops[j].Key
	})
	return ops
}

// Motions returns all registered motions.
func (r *VimRegistry) Motions() []MotionDef {
	mots := make([]MotionDef, 0, len(r.motions))
	for _, m := range r.motions {
		mots = append(mots, m)
	}
	sort.Slice(mots, func(i, j int) bool {
		return mots[i].Key < mots[j].Key
	})
	return mots
}

// TextObjects returns all registered text objects.
func (r *VimRegistry) TextObjects() []TextObjectDef {
	objs := make([]TextObjectDef, 0, len(r.textObjects))
	for _, o := range r.textObjects {
		objs = append(objs, o)
	}
	sort.Slice(objs, func(i, j int) bool {
		return objs[i].Key < objs[j].Key
	})
	return objs
}

// GenerateHelp produces help text for all composed bindings.
func (r *VimRegistry) GenerateHelp() string {
	var help string

	help += "=== Operators ===\n"
	for _, op := range r.Operators() {
		help += fmt.Sprintf("  %s - %s\n", op.Key, op.Description)
	}

	help += "\n=== Motions ===\n"
	for _, m := range r.Motions() {
		help += fmt.Sprintf("  %s - %s\n", m.Key, m.Description)
	}

	help += "\n=== Text Objects ===\n"
	for _, o := range r.TextObjects() {
		help += fmt.Sprintf("  %s - %s\n", o.Key, o.Description)
	}

	help += "\n=== Composed Commands ===\n"
	for _, b := range r.composedBindings {
		help += fmt.Sprintf("  %s - %s\n", b.Key, b.Description)
	}

	return help
}

// --- Execution ---

// ExecuteWithMotion executes an operator with a motion.
func (r *VimRegistry) ExecuteWithMotion(model *editorModel, opKey, motionKey string) tea.Cmd {
	opDef, ok := r.operators[opKey]
	if !ok {
		return nil
	}

	motDef, ok := r.motions[motionKey]
	if !ok {
		return nil
	}

	// Calculate destination
	dest := motDef.Motion.Apply(model.cursor, &wrappedBuffer{model})

	ctx := &OperatorContext{
		Editor:     model,
		Start:      model.cursor,
		End:        dest,
		IsLinewise: motDef.Motion.IsLinewise(),
	}

	// Adjust for inclusive motions
	if motDef.Motion.IsInclusive() && ctx.End.Col < runeLen(model.buffer.Line(ctx.End.Row)) {
		// Inclusive means we include the character at dest
		// No adjustment needed, getRange is already inclusive
	}

	return opDef.Operator.Execute(ctx)
}

// ExecuteWithTextObject executes an operator with a text object.
func (r *VimRegistry) ExecuteWithTextObject(model *editorModel, opKey, objKey string) tea.Cmd {
	opDef, ok := r.operators[opKey]
	if !ok {
		return nil
	}

	objDef, ok := r.textObjects[objKey]
	if !ok {
		return nil
	}

	// Get the range from text object
	start, end := objDef.TextObject.GetRange(model.cursor, &wrappedBuffer{model})

	ctx := &OperatorContext{
		Editor:     model,
		Start:      start,
		End:        end,
		IsLinewise: objDef.TextObject.IsLinewise(),
	}

	return opDef.Operator.Execute(ctx)
}

// --- Default Registration ---

// RegisterDefaults adds all standard vim operators, motions, and text objects.
func (r *VimRegistry) RegisterDefaults() {
	// Operators
	r.RegisterOperator("d", DeleteOperator{}, "delete")
	r.RegisterOperator("y", YankOperator{}, "yank")
	r.RegisterOperator("c", ChangeOperator{}, "change")
	r.RegisterOperator(">", IndentOperator{Outdent: false}, "indent")
	r.RegisterOperator("<", IndentOperator{Outdent: true}, "outdent")

	// Motions
	r.RegisterMotion("w", WordMotion{Forward: true}, "to next word")
	r.RegisterMotion("b", WordMotion{Forward: false}, "to previous word")
	r.RegisterMotion("0", LineStartMotion{}, "to line start")
	r.RegisterMotion("$", LineEndMotion{}, "to line end")
	r.RegisterMotion("^", FirstNonWhitespaceMotion{}, "to first non-whitespace")
	r.RegisterMotion("gg", DocumentStartMotion{}, "to document start")
	r.RegisterMotion("G", DocumentEndMotion{}, "to document end")
	r.RegisterMotion("h", CharMotion{Forward: false}, "left")
	r.RegisterMotion("l", CharMotion{Forward: true}, "right")

	// Text Objects
	r.RegisterTextObject("iw", InnerWord{}, "inner word")
	r.RegisterTextObject("aw", AroundWord{}, "a word")
	r.RegisterTextObject("i\"", InnerQuote{Quote: '"'}, "inner double quotes")
	r.RegisterTextObject("a\"", AroundQuote{Quote: '"'}, "around double quotes")
	r.RegisterTextObject("i'", InnerQuote{Quote: '\''}, "inner single quotes")
	r.RegisterTextObject("a'", AroundQuote{Quote: '\''}, "around single quotes")
	r.RegisterTextObject("i(", InnerParen{Open: '(', Close: ')'}, "inner parentheses")
	r.RegisterTextObject("a(", AroundParen{Open: '(', Close: ')'}, "around parentheses")
	r.RegisterTextObject("i)", InnerParen{Open: '(', Close: ')'}, "inner parentheses")
	r.RegisterTextObject("a)", AroundParen{Open: '(', Close: ')'}, "around parentheses")
	r.RegisterTextObject("ib", InnerParen{Open: '(', Close: ')'}, "inner block ()")
	r.RegisterTextObject("ab", AroundParen{Open: '(', Close: ')'}, "around block ()")
	r.RegisterTextObject("i[", InnerParen{Open: '[', Close: ']'}, "inner brackets")
	r.RegisterTextObject("a[", AroundParen{Open: '[', Close: ']'}, "around brackets")
	r.RegisterTextObject("i]", InnerParen{Open: '[', Close: ']'}, "inner brackets")
	r.RegisterTextObject("a]", AroundParen{Open: '[', Close: ']'}, "around brackets")
	r.RegisterTextObject("i{", InnerParen{Open: '{', Close: '}'}, "inner braces")
	r.RegisterTextObject("a{", AroundParen{Open: '{', Close: '}'}, "around braces")
	r.RegisterTextObject("i}", InnerParen{Open: '{', Close: '}'}, "inner braces")
	r.RegisterTextObject("a}", AroundParen{Open: '{', Close: '}'}, "around braces")
	r.RegisterTextObject("iB", InnerParen{Open: '{', Close: '}'}, "inner Block {}")
	r.RegisterTextObject("aB", AroundParen{Open: '{', Close: '}'}, "around Block {}")
}

// LookupComposed checks if a key sequence is a valid composed binding.
// Returns the operator key, target key, whether it's a text object, and whether it's valid.
func (r *VimRegistry) LookupComposed(key string) (opKey, targetKey string, isTextObject, found bool) {
	for _, b := range r.composedBindings {
		if b.Key == key {
			return b.OperatorKey, b.TargetKey, b.IsTextObject, true
		}
	}
	return "", "", false, false
}

// IsPendingOperator returns true if the key is a registered operator.
// Used to detect when we're in "pending operator" state (e.g., pressed 'd', waiting for motion).
func (r *VimRegistry) IsPendingOperator(key string) bool {
	_, ok := r.operators[key]
	return ok
}

// GetPendingOperatorTargets returns all valid targets for a pending operator.
// Useful for showing available completions in status bar.
func (r *VimRegistry) GetPendingOperatorTargets(opKey string) []string {
	var targets []string

	for motKey := range r.motions {
		targets = append(targets, opKey+motKey)
	}
	for objKey := range r.textObjects {
		targets = append(targets, opKey+objKey)
	}

	sort.Strings(targets)
	return targets
}
