package forth

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// RegisterRequirePrimitives adds REQUIRE and REQUIRED words to the VM
func RegisterRequirePrimitives(vm *VM) {
	// REQUIRE <filename> — parse next token as filename, load if not yet loaded
	prim(vm, "REQUIRE", func(vm *VM) {
		name, ok := vm.NextToken()
		if !ok {
			vm.Abort("REQUIRE expects a filename")
			return
		}
		vm.requireFile(name)
	})

	// REQUIRED ( filename-str -- ) — load file from string on stack
	prim(vm, "REQUIRED", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		filename, ok := vm.getString(idx)
		if !ok {
			vm.Abort("REQUIRED: invalid string reference")
			return
		}
		vm.requireFile(filename)
	})
}

// requireFile resolves and loads a Forth source file if not already loaded.
// If the name matches a registered module, load the Go primitives first.
func (vm *VM) requireFile(filename string) {
	// Check if this is a module name
	moduleName := strings.TrimSuffix(filename, ".fth")
	if registerFn, found := vm.Modules[moduleName]; found {
		moduleKey := "module:" + moduleName
		if !vm.LoadedFiles[moduleKey] {
			registerFn(vm)
			vm.LoadedFiles[moduleKey] = true
		}
	}

	// Then proceed with normal file search (module may also have a .fth companion)
	resolved := vm.resolveFile(filename)
	if resolved == "" {
		// Not an error if we already loaded a module — there just isn't a .fth file
		if vm.LoadedFiles["module:"+moduleName] {
			return
		}
		vm.Abort(fmt.Sprintf("REQUIRE: file not found: %s", filename))
		return
	}

	// Normalize to absolute path for dedup
	absPath, err := filepath.Abs(resolved)
	if err != nil {
		absPath = resolved
	}

	if vm.LoadedFiles[absPath] {
		return // already loaded, skip silently
	}

	data, err := os.ReadFile(resolved)
	if err != nil {
		vm.Abort(fmt.Sprintf("REQUIRE: cannot read %s: %v", resolved, err))
		return
	}

	// Mark as loaded before eval to prevent circular requires
	vm.LoadedFiles[absPath] = true

	// Save and restore input state so nested eval doesn't clobber the caller
	savedBuffer := vm.InputBuffer
	savedPos := vm.InputPos

	lines := strings.Split(string(data), "\n")
	for lineNum, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "\\") {
			continue
		}
		result := vm.Eval(line)
		if strings.HasPrefix(result, "Error:") {
			vm.Abort(fmt.Sprintf("REQUIRE: %s line %d: %s", filename, lineNum+1, result))
			vm.InputBuffer = savedBuffer
			vm.InputPos = savedPos
			return
		}
	}

	vm.InputBuffer = savedBuffer
	vm.InputPos = savedPos
}

// resolveFile searches for a file in SearchPaths, trying with and without .fth extension
func (vm *VM) resolveFile(filename string) string {
	candidates := []string{filename}
	if !strings.HasSuffix(filename, ".fth") {
		candidates = append(candidates, filename+".fth")
	}

	for _, searchPath := range vm.SearchPaths {
		for _, candidate := range candidates {
			full := filepath.Join(searchPath, candidate)
			if _, err := os.Stat(full); err == nil {
				return full
			}
		}
	}

	// Also try the filename as-is (absolute or relative to cwd)
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}

	return ""
}

