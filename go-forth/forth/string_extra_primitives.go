package forth

import (
	"fmt"
	"strings"
)

// RegisterStringExtraPrimitives adds extended string words (loaded on demand)
func RegisterStringExtraPrimitives(vm *VM) {
	// SPLIT ( str delim-str -- result-str )
	prim(vm, "SPLIT", func(vm *VM) {
		delimIdx := vm.MustPop()
		strIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		str, ok1 := vm.getString(strIdx)
		delim, ok2 := vm.getString(delimIdx)
		if !ok1 || !ok2 {
			vm.Abort("invalid string reference")
			return
		}
		parts := strings.Split(str, delim)
		vm.Push(vm.storeString(strings.Join(parts, "\n")))
	})

	// JOIN ( str delim-str -- result-str )
	prim(vm, "JOIN", func(vm *VM) {
		delimIdx := vm.MustPop()
		strIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		str, ok1 := vm.getString(strIdx)
		delim, ok2 := vm.getString(delimIdx)
		if !ok1 || !ok2 {
			vm.Abort("invalid string reference")
			return
		}
		parts := strings.Split(str, "\n")
		vm.Push(vm.storeString(strings.Join(parts, delim)))
	})

	// CONTAINS? ( haystack-str needle-str -- flag )
	prim(vm, "CONTAINS?", func(vm *VM) {
		needleIdx := vm.MustPop()
		haystackIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		haystack, ok1 := vm.getString(haystackIdx)
		needle, ok2 := vm.getString(needleIdx)
		if !ok1 || !ok2 {
			vm.Abort("invalid string reference")
			return
		}
		vm.Push(boolToForth(strings.Contains(haystack, needle)))
	})

	// TRIM ( str -- str )
	prim(vm, "TRIM", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		str, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		vm.Push(vm.storeString(strings.TrimSpace(str)))
	})

	// REPLACE ( str old-str new-str -- str )
	prim(vm, "REPLACE", func(vm *VM) {
		newIdx := vm.MustPop()
		oldIdx := vm.MustPop()
		strIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		str, ok1 := vm.getString(strIdx)
		oldStr, ok2 := vm.getString(oldIdx)
		newStr, ok3 := vm.getString(newIdx)
		if !ok1 || !ok2 || !ok3 {
			vm.Abort("invalid string reference")
			return
		}
		vm.Push(vm.storeString(strings.ReplaceAll(str, oldStr, newStr)))
	})

	// UPCASE ( str -- str )
	prim(vm, "UPCASE", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		str, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		vm.Push(vm.storeString(strings.ToUpper(str)))
	})

	// DOWNCASE ( str -- str )
	prim(vm, "DOWNCASE", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		str, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		vm.Push(vm.storeString(strings.ToLower(str)))
	})

	// SSUB ( str start len -- str )
	prim(vm, "SSUB", func(vm *VM) {
		length := vm.MustPop()
		start := vm.MustPop()
		strIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		str, ok := vm.getString(strIdx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		if start < 0 || start > len(str) {
			vm.Abort(fmt.Sprintf("SSUB: start %d out of range (len=%d)", start, len(str)))
			return
		}
		end := start + length
		if end > len(str) {
			end = len(str)
		}
		vm.Push(vm.storeString(str[start:end]))
	})

	// Catalog entries for string-extra
	stringExtraEntries := map[string][2]string{
		"SPLIT":     {"( str delim -- str )", "Split string by delimiter (newline-separated result)"},
		"JOIN":      {"( str delim -- str )", "Join newline-separated string with delimiter"},
		"CONTAINS?": {"( haystack needle -- flag )", "Check if string contains substring"},
		"TRIM":      {"( str -- str )", "Remove leading/trailing whitespace"},
		"REPLACE":   {"( str old new -- str )", "Replace all occurrences in string"},
		"UPCASE":    {"( str -- str )", "Convert string to uppercase"},
		"DOWNCASE":  {"( str -- str )", "Convert string to lowercase"},
		"SSUB":      {"( str start len -- str )", "Extract substring"},
	}
	for name, info := range stringExtraEntries {
		vm.SetCatalogEntry(&CatalogEntry{
			Name:        name,
			Stack:       info[0],
			Description: info[1],
			Tags:        []string{"builtin", "string"},
		})
	}
}
