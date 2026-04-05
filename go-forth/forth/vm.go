package forth

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
)

// Log prints a verbose log message if vm.Verbose is true
func (vm *VM) Log(format string, args ...interface{}) {
	if vm.Verbose {
		log.Printf("[FORTH] "+format, args...)
	}
}

// WordType describes how a word is executed
type WordType int

const (
	Primitive WordType = iota
	Compiled
	Variable
	Constant
)

// Word is a single entry in the Forth dictionary
type Word struct {
	Name      string
	Type      WordType
	Fn        func(vm *VM)   // for primitives
	Body      []*Word        // for compiled words
	Immediate bool           // execute even in compile mode
	Data      int            // for variables/constants: storage or value
	Hidden    bool           // hide during compilation of itself
	BodyRaw   []Token        // raw tokens for SEE
}

// Token represents a parsed element
type Token struct {
	Text    string
	IsWord  bool
	WordRef *Word
	Literal int
}

// CatalogVersion holds a historical version of a catalog entry
type CatalogVersion struct {
	Version   int    `json:"version"`
	Code      string `json:"code,omitempty"`
	Author    string `json:"author,omitempty"`
	Timestamp string `json:"timestamp"`
}

// CatalogEntry holds metadata about a word
type CatalogEntry struct {
	Name        string           `json:"name"`
	Code        string           `json:"code,omitempty"`
	Stack       string           `json:"stack,omitempty"`
	Description string           `json:"description,omitempty"`
	Tags        []string         `json:"tags,omitempty"`
	Depends     []string         `json:"depends,omitempty"`
	Author      string           `json:"author,omitempty"`
	Created     string           `json:"created,omitempty"`
	TestIn      string           `json:"test_in,omitempty"`
	TestOut     string           `json:"test_out,omitempty"`
	Version     int              `json:"version"`
	UpdatedAt   string           `json:"updated_at,omitempty"`
	History     []CatalogVersion `json:"history,omitempty"`
}

// VM is the Forth virtual machine
type VM struct {
	Stack       []int
	ReturnStack []int
	Dictionary  map[string]*Word
	WordOrder   []string // preserves definition order
	Catalog     map[string]*CatalogEntry
	Compiling      bool
	CurrentDef     *Word
	CurrentName    string
	CompileStartPos int // where the : definition started in InputBuffer
	Verbose        bool
	InputBuffer []string
	InputPos    int
	Output      strings.Builder
	Base        int
	Memory      []int // linear memory for ALLOT/@ /!
	MemoryPtr   int
	Strings     []string // string table: index → string
	HTTPHeaders map[string]string // headers for next HTTP request
	JSONBuilder []map[string]interface{} // stack of JSON objects being built
	SearchPaths []string          // directories to search for REQUIRE
	LoadedFiles map[string]bool   // tracks already-loaded files
	CatalogFile     string // path for auto-persistence
	autoSaveEnabled bool   // whether auto-save is active
	Facts       []Fact            // fact store for inference engine
	Syscalls    map[string]func(vm *VM) // registered syscall handlers
	Modules     map[string]func(vm *VM) // module registry for on-demand loading
	mu          sync.RWMutex
	aborted     bool
}

// New creates a new Forth VM with all primitives registered
func New() *VM {
	vm := &VM{
		Stack:       make([]int, 0, 256),
		ReturnStack: make([]int, 0, 128),
		Dictionary:  make(map[string]*Word),
		WordOrder:   make([]string, 0),
		Catalog:     make(map[string]*CatalogEntry),
		Base:        10,
		Memory:      make([]int, 65536),
		MemoryPtr:   0,
		Strings:     make([]string, 0, 256),
		HTTPHeaders: make(map[string]string),
		JSONBuilder: make([]map[string]interface{}, 0),
		SearchPaths: []string{".", "./core/"},
		LoadedFiles: make(map[string]bool),
		Facts:       make([]Fact, 0),
		Syscalls:    make(map[string]func(vm *VM)),
		Modules:     make(map[string]func(vm *VM)),
	}
	RegisterPrimitives(vm)
	RegisterCoreOSPrimitives(vm)
	RegisterSyscallPrimitives(vm)
	RegisterRequirePrimitives(vm)
	RegisterModules(vm)
	return vm
}

// Push pushes a value onto the data stack
func (vm *VM) Push(val int) {
	vm.Stack = append(vm.Stack, val)
}

// Pop pops a value from the data stack
func (vm *VM) Pop() (int, error) {
	if len(vm.Stack) == 0 {
		return 0, fmt.Errorf("stack underflow")
	}
	val := vm.Stack[len(vm.Stack)-1]
	vm.Stack = vm.Stack[:len(vm.Stack)-1]
	return val, nil
}

// MustPop pops or sets abort flag
func (vm *VM) MustPop() int {
	val, err := vm.Pop()
	if err != nil {
		vm.Abort(err.Error())
		return 0
	}
	return val
}

// Peek returns the top of stack without removing it
func (vm *VM) Peek() (int, error) {
	if len(vm.Stack) == 0 {
		return 0, fmt.Errorf("stack underflow")
	}
	return vm.Stack[len(vm.Stack)-1], nil
}

// RPush pushes onto the return stack
func (vm *VM) RPush(val int) {
	vm.ReturnStack = append(vm.ReturnStack, val)
}

// RPop pops from the return stack
func (vm *VM) RPop() (int, error) {
	if len(vm.ReturnStack) == 0 {
		return 0, fmt.Errorf("return stack underflow")
	}
	val := vm.ReturnStack[len(vm.ReturnStack)-1]
	vm.ReturnStack = vm.ReturnStack[:len(vm.ReturnStack)-1]
	return val, nil
}

// MustRPop pops from return stack or aborts
func (vm *VM) MustRPop() int {
	val, err := vm.RPop()
	if err != nil {
		vm.Abort(err.Error())
		return 0
	}
	return val
}

// Abort signals an error and stops execution
func (vm *VM) Abort(msg string) {
	vm.aborted = true
	vm.Output.WriteString(fmt.Sprintf("Error: %s\n", msg))
	vm.Compiling = false
	vm.CurrentDef = nil
}

// DefineWord adds a word to the dictionary
func (vm *VM) DefineWord(word *Word) {
	vm.Log("DEFINE: %s (type=%d)", word.Name, word.Type)
	vm.mu.Lock()
	defer vm.mu.Unlock()
	if _, exists := vm.Dictionary[word.Name]; !exists {
		vm.WordOrder = append(vm.WordOrder, word.Name)
	}
	vm.Dictionary[word.Name] = word
}

// FindWord looks up a word in the dictionary
func (vm *VM) FindWord(name string) *Word {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	return vm.Dictionary[strings.ToUpper(name)]
}

// Emit writes a character to output
func (vm *VM) Emit(ch byte) {
	vm.Output.WriteByte(ch)
}

// WriteString writes a string to output
func (vm *VM) WriteString(str string) {
	vm.Output.WriteString(str)
}

// NextToken gets the next token from the input buffer
func (vm *VM) NextToken() (string, bool) {
	if vm.InputPos >= len(vm.InputBuffer) {
		return "", false
	}
	token := vm.InputBuffer[vm.InputPos]
	vm.InputPos++
	return token, true
}

// storeString adds a string to the string table, returns a negative index
func (vm *VM) storeString(str string) int {
	vm.mu.Lock()
	defer vm.mu.Unlock()
	idx := len(vm.Strings)
	vm.Strings = append(vm.Strings, str)
	return -(idx + 1) // negative to distinguish from integers
}

// getString retrieves a string by its negative index
func (vm *VM) getString(idx int) (string, bool) {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	if idx >= 0 {
		return "", false
	}
	realIdx := -(idx + 1)
	if realIdx < 0 || realIdx >= len(vm.Strings) {
		return "", false
	}
	return vm.Strings[realIdx], true
}

// ParseUntil reads input until delimiter is found
func (vm *VM) ParseUntil(delim string) string {
	var parts []string
	for vm.InputPos < len(vm.InputBuffer) {
		token := vm.InputBuffer[vm.InputPos]
		vm.InputPos++
		if token == delim {
			break
		}
		parts = append(parts, token)
	}
	return strings.Join(parts, " ")
}

// Tokenize splits input into tokens
func Tokenize(input string) []string {
	return strings.Fields(input)
}

// Eval evaluates a string of Forth code
func (vm *VM) Eval(input string) string {
	vm.Log("EVAL: %q", input)
	vm.Output.Reset()
	vm.aborted = false
	vm.InputBuffer = Tokenize(input)
	vm.InputPos = 0

	for vm.InputPos < len(vm.InputBuffer) && !vm.aborted {
		token, ok := vm.NextToken()
		if !ok {
			break
		}

		if vm.Compiling {
			vm.compileToken(token)
		} else {
			vm.interpretToken(token)
		}
	}

	if !vm.aborted && !vm.Compiling {
		vm.Output.WriteString(" ok")
	}

	result := strings.TrimSpace(vm.Output.String())
	vm.Log("RESULT: %q  stack: %v", result, vm.Stack)
	return result
}

func (vm *VM) interpretToken(token string) {
	upper := strings.ToUpper(token)

	// Look up word
	word := vm.FindWord(upper)
	if word != nil {
		vm.Log("EXEC: %s  stack-before: %v", word.Name, vm.Stack)
		vm.executeWord(word)
		vm.Log("      %s  stack-after:  %v", word.Name, vm.Stack)
		return
	}

	// Try to parse as number
	num, err := vm.parseNumber(token)
	if err == nil {
		vm.Log("PUSH: %d  stack: %v", num, append(vm.Stack, num))
		vm.Push(num)
		return
	}

	vm.Abort(fmt.Sprintf("%s ?", token))
}

func (vm *VM) compileToken(token string) {
	upper := strings.ToUpper(token)

	// Check for ;
	if upper == ";" {
		vm.Compiling = false
		vm.CurrentDef.Hidden = false
		vm.DefineWord(vm.CurrentDef)

		// Auto-catalog: reconstruct source and save
		savedStack := make([]int, len(vm.Stack))
		copy(savedStack, vm.Stack)
		endPos := vm.InputPos
		if vm.CompileStartPos >= 0 && endPos <= len(vm.InputBuffer) {
			sourceTokens := vm.InputBuffer[vm.CompileStartPos:endPos]
			source := strings.Join(sourceTokens, " ")
			name := vm.CurrentDef.Name
			// Only create/update if no catalog entry exists or existing has no code
			existing := vm.Catalog[name]
			if existing == nil {
				vm.SetCatalogEntry(&CatalogEntry{
					Name:   name,
					Code:   source,
					Author: "forth",
				})
			} else if existing.Code == "" {
				existing.Code = source
				vm.SetCatalogEntry(existing)
			}
		}

		vm.Stack = savedStack
		vm.CurrentDef = nil
		return
	}

	// Look up word
	word := vm.FindWord(upper)
	if word != nil {
		if word.Immediate {
			vm.executeWord(word)
		} else {
			vm.CurrentDef.Body = append(vm.CurrentDef.Body, word)
			vm.CurrentDef.BodyRaw = append(vm.CurrentDef.BodyRaw, Token{Text: upper, IsWord: true, WordRef: word})
		}
		return
	}

	// Try number — compile as LIT + value
	num, err := vm.parseNumber(token)
	if err == nil {
		litWord := vm.FindWord("LIT")
		if litWord != nil {
			vm.CurrentDef.Body = append(vm.CurrentDef.Body, litWord)
			numWord := &Word{Name: fmt.Sprintf("%d", num), Type: Constant, Data: num}
			vm.CurrentDef.Body = append(vm.CurrentDef.Body, numWord)
			vm.CurrentDef.BodyRaw = append(vm.CurrentDef.BodyRaw, Token{Text: token, Literal: num})
		}
		return
	}

	vm.Abort(fmt.Sprintf("%s ?", token))
}

func (vm *VM) executeWord(word *Word) {
	switch word.Type {
	case Primitive:
		word.Fn(vm)
	case Compiled:
		vm.executeCompiled(word)
	case Variable:
		vm.Push(word.Data) // push address
	case Constant:
		vm.Push(word.Data) // push value
	}
}

func (vm *VM) executeCompiled(word *Word) {
	index := 0
	for index < len(word.Body) && !vm.aborted {
		current := word.Body[index]
		if current.Type == Constant && index > 0 {
			// This is a literal pushed by LIT
			vm.Push(current.Data)
			index++
			continue
		}
		if current.Name == "LIT" {
			index++ // skip LIT, next iteration pushes the value
			if index < len(word.Body) {
				vm.Push(word.Body[index].Data)
			}
			index++
			continue
		}
		if current.Name == "0BRANCH" {
			index++
			if index < len(word.Body) {
				offset := word.Body[index].Data
				val := vm.MustPop()
				if vm.aborted {
					return
				}
				if val == 0 {
					index = offset
				} else {
					index++
				}
			}
			continue
		}
		if current.Name == "BRANCH" {
			index++
			if index < len(word.Body) {
				index = word.Body[index].Data
			}
			continue
		}
		if current.Name == "EXIT" {
			return
		}
		vm.executeWord(current)
		index++
	}
}

func (vm *VM) parseNumber(token string) (int, error) {
	if vm.Base == 16 {
		val, err := strconv.ParseInt(token, 16, 64)
		return int(val), err
	}
	val, err := strconv.Atoi(token)
	return val, err
}

// StackContents returns a copy of the current stack
func (vm *VM) StackContents() []int {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	result := make([]int, len(vm.Stack))
	copy(result, vm.Stack)
	return result
}

// WordList returns all visible word names
func (vm *VM) WordList() []string {
	vm.mu.RLock()
	defer vm.mu.RUnlock()
	words := make([]string, 0, len(vm.WordOrder))
	for _, name := range vm.WordOrder {
		word := vm.Dictionary[name]
		if word != nil && !word.Hidden {
			words = append(words, name)
		}
	}
	return words
}
