package forth

import (
	"fmt"
	"strings"
)

// RegisterPrimitives adds all built-in words to the VM
func RegisterPrimitives(vm *VM) {
	// --- Stack operations ---
	prim(vm, "DUP", func(vm *VM) {
		val, err := vm.Peek()
		if err != nil {
			vm.Abort(err.Error())
			return
		}
		vm.Push(val)
	})

	prim(vm, "DROP", func(vm *VM) {
		vm.MustPop()
	})

	prim(vm, "SWAP", func(vm *VM) {
		b := vm.MustPop()
		a := vm.MustPop()
		if vm.aborted {
			return
		}
		vm.Push(b)
		vm.Push(a)
	})

	prim(vm, "DEPTH", func(vm *VM) {
		vm.Push(len(vm.Stack))
	})

	// --- Arithmetic ---
	prim(vm, "+", func(vm *VM) {
		b := vm.MustPop()
		a := vm.MustPop()
		if vm.aborted {
			return
		}
		vm.Push(a + b)
	})

	prim(vm, "-", func(vm *VM) {
		b := vm.MustPop()
		a := vm.MustPop()
		if vm.aborted {
			return
		}
		vm.Push(a - b)
	})

	prim(vm, "*", func(vm *VM) {
		b := vm.MustPop()
		a := vm.MustPop()
		if vm.aborted {
			return
		}
		vm.Push(a * b)
	})

	// / removed — defined in core.fth as : / /MOD NIP ;

	prim(vm, "/MOD", func(vm *VM) {
		b := vm.MustPop()
		a := vm.MustPop()
		if vm.aborted {
			return
		}
		if b == 0 {
			vm.Abort("division by zero")
			return
		}
		vm.Push(a % b)
		vm.Push(a / b)
	})

	// --- Comparison ---
	prim(vm, "=", func(vm *VM) {
		b := vm.MustPop()
		a := vm.MustPop()
		if vm.aborted {
			return
		}
		vm.Push(boolToForth(a == b))
	})

	prim(vm, "<", func(vm *VM) {
		b := vm.MustPop()
		a := vm.MustPop()
		if vm.aborted {
			return
		}
		vm.Push(boolToForth(a < b))
	})

	prim(vm, "0=", func(vm *VM) {
		a := vm.MustPop()
		if vm.aborted {
			return
		}
		vm.Push(boolToForth(a == 0))
	})

	// --- Logic ---
	prim(vm, "AND", func(vm *VM) {
		b := vm.MustPop()
		a := vm.MustPop()
		if vm.aborted {
			return
		}
		vm.Push(a & b)
	})

	prim(vm, "OR", func(vm *VM) {
		b := vm.MustPop()
		a := vm.MustPop()
		if vm.aborted {
			return
		}
		vm.Push(a | b)
	})

	prim(vm, "XOR", func(vm *VM) {
		b := vm.MustPop()
		a := vm.MustPop()
		if vm.aborted {
			return
		}
		vm.Push(a ^ b)
	})

	// --- Memory ---
	prim(vm, "@", func(vm *VM) {
		addr := vm.MustPop()
		if vm.aborted {
			return
		}
		if addr < 0 || addr >= len(vm.Memory) {
			vm.Abort("invalid memory address")
			return
		}
		vm.Push(vm.Memory[addr])
	})

	prim(vm, "!", func(vm *VM) {
		addr := vm.MustPop()
		val := vm.MustPop()
		if vm.aborted {
			return
		}
		if addr < 0 || addr >= len(vm.Memory) {
			vm.Abort("invalid memory address")
			return
		}
		vm.Memory[addr] = val
	})

	prim(vm, "VARIABLE", func(vm *VM) {
		name, ok := vm.NextToken()
		if !ok {
			vm.Abort("VARIABLE expects a name")
			return
		}
		name = strings.ToUpper(name)
		addr := vm.MemoryPtr
		vm.MemoryPtr++
		vm.DefineWord(&Word{
			Name: name,
			Type: Variable,
			Data: addr,
		})
	})

	prim(vm, "CONSTANT", func(vm *VM) {
		name, ok := vm.NextToken()
		if !ok {
			vm.Abort("CONSTANT expects a name")
			return
		}
		name = strings.ToUpper(name)
		val := vm.MustPop()
		if vm.aborted {
			return
		}
		vm.DefineWord(&Word{
			Name: name,
			Type: Constant,
			Data: val,
		})
	})

	prim(vm, "ALLOT", func(vm *VM) {
		n := vm.MustPop()
		if vm.aborted {
			return
		}
		vm.MemoryPtr += n
	})

	prim(vm, "HERE", func(vm *VM) {
		vm.Push(vm.MemoryPtr)
	})

	// --- Return stack ---
	prim(vm, ">R", func(vm *VM) {
		val := vm.MustPop()
		if vm.aborted {
			return
		}
		vm.RPush(val)
	})

	prim(vm, "R>", func(vm *VM) {
		val := vm.MustRPop()
		if vm.aborted {
			return
		}
		vm.Push(val)
	})

	// --- I/O ---
	prim(vm, ".", func(vm *VM) {
		val := vm.MustPop()
		if vm.aborted {
			return
		}
		vm.WriteString(fmt.Sprintf("%d ", val))
	})

	prim(vm, ".S", func(vm *VM) {
		vm.WriteString(fmt.Sprintf("<%d> ", len(vm.Stack)))
		for _, val := range vm.Stack {
			vm.WriteString(fmt.Sprintf("%d ", val))
		}
	})

	prim(vm, "EMIT", func(vm *VM) {
		val := vm.MustPop()
		if vm.aborted {
			return
		}
		vm.Emit(byte(val))
	})

	// ." — compile-time string printing
	imm(vm, ".\"", func(vm *VM) {
		text := vm.parseQuotedString()
		if vm.Compiling {
			// Compile as a print-string action
			captured := text
			printWord := &Word{
				Name: fmt.Sprintf("(\"%s\")", captured),
				Type: Primitive,
				Fn: func(vm *VM) {
					vm.WriteString(captured)
				},
			}
			vm.CurrentDef.Body = append(vm.CurrentDef.Body, printWord)
		} else {
			vm.WriteString(text)
		}
	})

	// .( — immediate string printing
	prim(vm, ".(", func(vm *VM) {
		text := vm.ParseUntil(")")
		vm.WriteString(text)
	})

	// --- Compiler ---
	// IMMEDIATE — mark the most recently defined word as immediate
	prim(vm, "IMMEDIATE", func(vm *VM) {
		// Find the most recently defined word and mark it immediate
		if len(vm.WordOrder) == 0 {
			vm.Abort("IMMEDIATE: no word defined")
			return
		}
		lastName := vm.WordOrder[len(vm.WordOrder)-1]
		word := vm.Dictionary[lastName]
		if word != nil {
			word.Immediate = true
		}
	})

	// EXIT — return from the current word (handled in executeCompiled)
	prim(vm, "EXIT", func(vm *VM) {
		// handled in executeCompiled
	})

	prim(vm, ":", func(vm *VM) {
		name, ok := vm.NextToken()
		if !ok {
			vm.Abort(": expects a name")
			return
		}
		name = strings.ToUpper(name)
		vm.CurrentName = name
		vm.CompileStartPos = vm.InputPos - 2 // -2 to include ":" and name
		if vm.CompileStartPos < 0 {
			vm.CompileStartPos = 0
		}
		vm.CurrentDef = &Word{
			Name:   name,
			Type:   Compiled,
			Body:   make([]*Word, 0),
			Hidden: true,
		}
		vm.Compiling = true
	})

	// LIT — pushes the next cell as a literal (internal use)
	prim(vm, "LIT", func(vm *VM) {
		// handled in executeCompiled
	})

	// 0BRANCH — conditional branch (internal use)
	prim(vm, "0BRANCH", func(vm *VM) {
		// handled in executeCompiled
	})

	// BRANCH — unconditional branch (internal use)
	prim(vm, "BRANCH", func(vm *VM) {
		// handled in executeCompiled
	})

	// --- Compiler primitives for POSTPONE-based control structures ---
	imm(vm, "POSTPONE", func(vm *VM) {
		if !vm.Compiling {
			vm.Abort("POSTPONE only in compile mode")
			return
		}
		name, ok := vm.NextToken()
		if !ok {
			vm.Abort("POSTPONE expects a word name")
			return
		}
		word := vm.FindWord(strings.ToUpper(name))
		if word == nil {
			vm.Abort(fmt.Sprintf("POSTPONE: %s not found", name))
			return
		}
		if word.Immediate {
			// Immediate word: compile it directly (executes at outer compile time)
			vm.CurrentDef.Body = append(vm.CurrentDef.Body, word)
		} else {
			// Non-immediate: compile code that will compile it at runtime
			captured := word
			compileWord := &Word{
				Name: "(POSTPONE:" + word.Name + ")",
				Type: Primitive,
				Fn: func(vm *VM) {
					if vm.CurrentDef != nil {
						vm.CurrentDef.Body = append(vm.CurrentDef.Body, captured)
					}
				},
			}
			vm.CurrentDef.Body = append(vm.CurrentDef.Body, compileWord)
		}
	})

	prim(vm, "BODY-HERE", func(vm *VM) {
		if vm.CurrentDef == nil {
			vm.Abort("BODY-HERE: not compiling")
			return
		}
		vm.Push(len(vm.CurrentDef.Body))
	})

	prim(vm, "BODY,", func(vm *VM) {
		val := vm.MustPop()
		if vm.aborted {
			return
		}
		if vm.CurrentDef == nil {
			vm.Abort("BODY,: not compiling")
			return
		}
		vm.CurrentDef.Body = append(vm.CurrentDef.Body, &Word{Type: Constant, Data: val})
	})

	prim(vm, "BODY!", func(vm *VM) {
		pos := vm.MustPop()
		val := vm.MustPop()
		if vm.aborted {
			return
		}
		if vm.CurrentDef == nil {
			vm.Abort("BODY!: not compiling")
			return
		}
		if pos < 0 || pos >= len(vm.CurrentDef.Body) {
			vm.Abort("BODY!: position out of range")
			return
		}
		vm.CurrentDef.Body[pos].Data = val
	})

	// --- Runtime words for DO/LOOP ---
	prim(vm, "(DO)", func(vm *VM) {
		index := vm.MustPop()
		limit := vm.MustPop()
		if vm.aborted {
			return
		}
		vm.RPush(limit)
		vm.RPush(index)
	})

	prim(vm, "(LOOP)", func(vm *VM) {
		index := vm.MustRPop()
		limit := vm.MustRPop()
		if vm.aborted {
			return
		}
		index++
		if index < limit {
			vm.RPush(limit)
			vm.RPush(index)
			vm.Push(1) // continue
		} else {
			vm.Push(0) // done
		}
	})

	prim(vm, "(+LOOP)", func(vm *VM) {
		step := vm.MustPop()
		index := vm.MustRPop()
		limit := vm.MustRPop()
		if vm.aborted {
			return
		}
		index += step
		if (step > 0 && index < limit) || (step < 0 && index > limit) {
			vm.RPush(limit)
			vm.RPush(index)
			vm.Push(1)
		} else {
			vm.Push(0)
		}
	})

	// J — outer loop counter
	prim(vm, "J", func(vm *VM) {
		if len(vm.ReturnStack) < 3 {
			vm.Abort("J: return stack too shallow")
			return
		}
		vm.Push(vm.ReturnStack[len(vm.ReturnStack)-3])
	})

	// --- Comments ---
	imm(vm, "\\", func(vm *VM) {
		// Skip rest of line — consume all remaining tokens
		vm.InputPos = len(vm.InputBuffer)
	})

	imm(vm, "(", func(vm *VM) {
		vm.ParseUntil(")")
	})

	// --- System ---
	prim(vm, "WORDS", func(vm *VM) {
		words := vm.WordList()
		for index, name := range words {
			if index > 0 {
				vm.WriteString(" ")
			}
			vm.WriteString(name)
		}
		vm.WriteString("\n")
	})

	prim(vm, "SEE", func(vm *VM) {
		name, ok := vm.NextToken()
		if !ok {
			vm.Abort("SEE expects a word name")
			return
		}
		word := vm.FindWord(strings.ToUpper(name))
		if word == nil {
			vm.Abort(fmt.Sprintf("%s not found", name))
			return
		}
		switch word.Type {
		case Primitive:
			vm.WriteString(fmt.Sprintf("%s is a primitive\n", word.Name))
		case Compiled:
			vm.WriteString(fmt.Sprintf(": %s ", word.Name))
			for _, token := range word.BodyRaw {
				vm.WriteString(token.Text + " ")
			}
			vm.WriteString(";\n")
		case Variable:
			vm.WriteString(fmt.Sprintf("VARIABLE %s (addr=%d)\n", word.Name, word.Data))
		case Constant:
			vm.WriteString(fmt.Sprintf("%d CONSTANT %s\n", word.Data, word.Name))
		}
	})

	prim(vm, ".STACK", func(vm *VM) {
		vm.WriteString(fmt.Sprintf("<%d> ", len(vm.Stack)))
		for _, val := range vm.Stack {
			vm.WriteString(fmt.Sprintf("%d ", val))
		}
		vm.WriteString("\n")
	})

	// RECURSE — compile a reference to the word being defined
	imm(vm, "RECURSE", func(vm *VM) {
		if !vm.Compiling || vm.CurrentDef == nil {
			vm.Abort("RECURSE only in compile mode")
			return
		}
		vm.CurrentDef.Body = append(vm.CurrentDef.Body, vm.CurrentDef)
	})
}

// parseQuotedString reads until closing quote
func (vm *VM) parseQuotedString() string {
	var parts []string
	for vm.InputPos < len(vm.InputBuffer) {
		token := vm.InputBuffer[vm.InputPos]
		vm.InputPos++
		if strings.HasSuffix(token, "\"") {
			if len(token) > 1 {
				parts = append(parts, token[:len(token)-1])
			}
			break
		}
		parts = append(parts, token)
	}
	return strings.Join(parts, " ")
}

func prim(vm *VM, name string, fn func(vm *VM)) {
	vm.DefineWord(&Word{
		Name: name,
		Type: Primitive,
		Fn:   fn,
	})
}

func imm(vm *VM, name string, fn func(vm *VM)) {
	vm.DefineWord(&Word{
		Name:      name,
		Type:      Primitive,
		Fn:        fn,
		Immediate: true,
	})
}

func boolToForth(b bool) int {
	if b {
		return -1 // Forth TRUE
	}
	return 0 // Forth FALSE
}
