package forth

import "strings"

// Engine wraps a VM with a consistent API matching uc-prolog and go-md-vault.
// The full VM API remains accessible via engine.VM.
type Engine struct {
	VM *VM
}

// NewEngine creates a fully initialized VM with primitives loaded.
func NewEngine() *Engine {
	vm := New()
	RegisterPrimitives(vm)
	RegisterBuiltinCatalog(vm)
	return &Engine{VM: vm}
}

// Eval executes Forth code and returns the output string.
func (engine *Engine) Eval(code string) string {
	return engine.VM.Eval(code)
}

// Load processes multi-line Forth code.
func (engine *Engine) Load(content string) string {
	var results []string
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "\\") {
			continue
		}
		result := engine.VM.Eval(line)
		if result != "" && !strings.HasSuffix(result, " ok") {
			results = append(results, result)
		}
	}
	return strings.Join(results, "\n")
}

// Listing returns all user-defined words as a string.
func (engine *Engine) Listing() string {
	var userWords []string
	for _, name := range engine.VM.WordList() {
		word := engine.VM.FindWord(name)
		if word != nil && word.Type == Compiled {
			userWords = append(userWords, name)
		}
	}
	return strings.Join(userWords, " ")
}

// StackContents returns current stack.
func (engine *Engine) StackContents() []int {
	return engine.VM.StackContents()
}
