package forth

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// RegisterFSExtraPrimitives adds extended filesystem words (loaded on demand)
func RegisterFSExtraPrimitives(vm *VM) {
	// FILE-APPEND ( content-idx filename-idx -- )
	prim(vm, "FILE-APPEND", func(vm *VM) {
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
		file, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			vm.Abort(fmt.Sprintf("FILE-APPEND: %v", err))
			return
		}
		defer file.Close()
		file.WriteString(content)
	})

	// FILE-EXISTS? ( filename-idx -- flag )
	prim(vm, "FILE-EXISTS?", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		filename, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		_, err := os.Stat(filename)
		vm.Push(boolToForth(err == nil))
	})

	// FILE-SIZE ( filename-idx -- size )
	prim(vm, "FILE-SIZE", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		filename, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		info, err := os.Stat(filename)
		if err != nil {
			vm.Abort(fmt.Sprintf("FILE-SIZE: %v", err))
			return
		}
		vm.Push(int(info.Size()))
	})

	// FILE-DELETE ( filename-idx -- )
	prim(vm, "FILE-DELETE", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		filename, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		if err := os.Remove(filename); err != nil {
			vm.Abort(fmt.Sprintf("FILE-DELETE: %v", err))
		}
	})

	// DIR-LIST ( path-idx -- string-idx )
	prim(vm, "DIR-LIST", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		dirPath, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		entries, err := os.ReadDir(dirPath)
		if err != nil {
			vm.Abort(fmt.Sprintf("DIR-LIST: %v", err))
			return
		}
		var names []string
		for _, entry := range entries {
			names = append(names, entry.Name())
		}
		vm.Push(vm.storeString(strings.Join(names, "\n")))
	})

	// MKDIR ( path-idx -- )
	prim(vm, "MKDIR", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		dirPath, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		if err := os.MkdirAll(dirPath, 0755); err != nil {
			vm.Abort(fmt.Sprintf("MKDIR: %v", err))
		}
	})

	// CWD ( -- string-idx )
	prim(vm, "CWD", func(vm *VM) {
		dir, err := os.Getwd()
		if err != nil {
			vm.Abort(fmt.Sprintf("CWD: %v", err))
			return
		}
		vm.Push(vm.storeString(dir))
	})

	// GLOB ( pattern-idx -- string-idx )
	prim(vm, "GLOB", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		pattern, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		matches, err := filepath.Glob(pattern)
		if err != nil {
			vm.Abort(fmt.Sprintf("GLOB: %v", err))
			return
		}
		vm.Push(vm.storeString(strings.Join(matches, "\n")))
	})

	// Catalog entries for fs-extra
	fsEntries := map[string][2]string{
		"FILE-APPEND":  {"( content filename -- )", "Append string to file"},
		"FILE-EXISTS?": {"( filename -- flag )", "Check if file exists"},
		"FILE-SIZE":    {"( filename -- n )", "File size in bytes"},
		"FILE-DELETE":  {"( filename -- )", "Delete a file"},
		"DIR-LIST":     {"( path -- listing )", "List directory entries (newline separated)"},
		"MKDIR":        {"( path -- )", "Create directory (recursive)"},
		"CWD":          {"( -- path )", "Current working directory"},
		"GLOB":         {"( pattern -- matches )", "Glob file pattern (newline separated)"},
	}
	for name, info := range fsEntries {
		vm.SetCatalogEntry(&CatalogEntry{
			Name:        name,
			Stack:       info[0],
			Description: info[1],
			Tags:        []string{"builtin", "fs"},
		})
	}
}
