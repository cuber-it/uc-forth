package forth

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// RegisterCoreOSPrimitives adds kernel-level OS words (always loaded)
func RegisterCoreOSPrimitives(vm *VM) {
	// --- Core String support ---

	// S" ... " — push a string (compile or interpret)
	imm(vm, "S\"", func(vm *VM) {
		text := vm.parseQuotedString()
		idx := vm.storeString(text)
		if vm.Compiling {
			litWord := vm.FindWord("LIT")
			vm.CurrentDef.Body = append(vm.CurrentDef.Body, litWord)
			vm.CurrentDef.Body = append(vm.CurrentDef.Body, &Word{Type: Constant, Data: idx})
		} else {
			vm.Push(idx)
		}
	})

	// S. — print a string from string table
	prim(vm, "S.", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		str, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		vm.WriteString(str)
	})

	// S+ — concatenate two strings
	prim(vm, "S+", func(vm *VM) {
		idxB := vm.MustPop()
		idxA := vm.MustPop()
		if vm.aborted {
			return
		}
		strA, okA := vm.getString(idxA)
		strB, okB := vm.getString(idxB)
		if !okA || !okB {
			vm.Abort("invalid string reference")
			return
		}
		vm.Push(vm.storeString(strA + strB))
	})

	// S= — compare two strings
	prim(vm, "S=", func(vm *VM) {
		idxB := vm.MustPop()
		idxA := vm.MustPop()
		if vm.aborted {
			return
		}
		strA, okA := vm.getString(idxA)
		strB, okB := vm.getString(idxB)
		if !okA || !okB {
			vm.Abort("invalid string reference")
			return
		}
		vm.Push(boolToForth(strA == strB))
	})

	// SLEN — string length
	prim(vm, "SLEN", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		str, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		vm.Push(len(str))
	})

	// >STR — convert number to string
	prim(vm, ">STR", func(vm *VM) {
		val := vm.MustPop()
		if vm.aborted {
			return
		}
		vm.Push(vm.storeString(strconv.Itoa(val)))
	})

	// STR> — parse string as number
	prim(vm, "STR>", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		str, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		val, err := strconv.Atoi(strings.TrimSpace(str))
		if err != nil {
			vm.Abort(fmt.Sprintf("not a number: %s", str))
			return
		}
		vm.Push(val)
	})

	// --- Core File system ---

	// FILE-READ ( string-idx -- string-idx )
	prim(vm, "FILE-READ", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		filename, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		data, err := os.ReadFile(filename)
		if err != nil {
			vm.Abort(fmt.Sprintf("FILE-READ: %v", err))
			return
		}
		vm.Push(vm.storeString(string(data)))
	})

	// FILE-WRITE ( content-idx filename-idx -- )
	prim(vm, "FILE-WRITE", func(vm *VM) {
		filenameIdx := vm.MustPop()
		contentIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		filename, ok1 := vm.getString(filenameIdx)
		content, ok2 := vm.getString(contentIdx)
		if !ok1 || !ok2 {
			vm.Abort("invalid string reference")
			return
		}
		if err := os.WriteFile(filename, []byte(content), 0644); err != nil {
			vm.Abort(fmt.Sprintf("FILE-WRITE: %v", err))
			return
		}
	})

	// --- Shell / Process ---

	// SHELL ( command-idx -- string-idx )
	prim(vm, "SHELL", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		cmdStr, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		out, err := exec.Command("bash", "-c", cmdStr).CombinedOutput()
		if err != nil {
			vm.Push(vm.storeString(string(out) + "\n" + err.Error()))
			return
		}
		vm.Push(vm.storeString(string(out)))
	})
}
