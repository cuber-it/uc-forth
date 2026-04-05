package forth

import (
	"fmt"
	"sort"
	"strings"
)

// RegisterSyscall registers a named syscall handler on the VM
func RegisterSyscall(vm *VM, name string, handler func(vm *VM)) {
	vm.Syscalls[name] = handler
}

// RegisterSyscallPrimitives adds SYSCALL and SYSCALLS words
func RegisterSyscallPrimitives(vm *VM) {
	// SYSCALL ( name-str -- ) — dispatch a syscall by name
	prim(vm, "SYSCALL", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		name, ok := vm.getString(idx)
		if !ok {
			vm.Abort("SYSCALL: invalid string reference")
			return
		}
		handler, found := vm.Syscalls[name]
		if !found {
			vm.Abort(fmt.Sprintf("unknown syscall: %s", name))
			return
		}
		handler(vm)
	})

	// SYSCALLS ( -- ) — list all registered syscall names
	prim(vm, "SYSCALLS", func(vm *VM) {
		names := make([]string, 0, len(vm.Syscalls))
		for name := range vm.Syscalls {
			names = append(names, name)
		}
		sort.Strings(names)
		vm.WriteString(strings.Join(names, " "))
	})

	// Catalog entries for syscall
	vm.SetCatalogEntry(&CatalogEntry{
		Name:        "SYSCALL",
		Stack:       "( name-str -- )",
		Description: "Dispatch a syscall by name. Pops a string index, looks up the handler, and calls it.",
		Tags:        []string{"builtin", "syscall"},
	})
	vm.SetCatalogEntry(&CatalogEntry{
		Name:        "SYSCALLS",
		Stack:       "( -- )",
		Description: "List all registered syscall names to output.",
		Tags:        []string{"builtin", "syscall"},
	})
}
