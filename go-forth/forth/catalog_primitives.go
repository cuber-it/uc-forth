package forth

import (
	"fmt"
	"strings"
)

// RegisterCatalogPrimitives adds catalog introspection words to the VM
func RegisterCatalogPrimitives(vm *VM) {
	// CAN? ( search-str -- result-str )
	// Search catalog by tag first, then fall back to name substring
	prim(vm, "CAN?", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		search, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}

		// Fuzzy search: name, tags, description, scored by relevance
		results := vm.SearchFuzzy(search)

		var names []string
		for _, entry := range results {
			names = append(names, entry.Name)
		}
		vm.Push(vm.storeString(strings.Join(names, "\n")))
	})

	// CAN-TAG? ( tag-str -- result-str )
	// Search catalog by tag only
	prim(vm, "CAN-TAG?", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		tag, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}

		results := vm.SearchByTag(tag)
		var names []string
		for _, entry := range results {
			names = append(names, entry.Name)
		}
		vm.Push(vm.storeString(strings.Join(names, "\n")))
	})

	// ABOUT ( name-str -- )
	// Print catalog info for a word
	prim(vm, "ABOUT", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		name, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}

		entry := vm.GetCatalogEntry(name)
		if entry == nil {
			vm.Abort(fmt.Sprintf("no catalog entry for %s", name))
			return
		}

		vm.WriteString(formatCatalogEntry(entry))
	})

	// ABOUT>STR ( name-str -- info-str )
	// Same as ABOUT but returns as string
	prim(vm, "ABOUT>STR", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		name, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}

		entry := vm.GetCatalogEntry(name)
		if entry == nil {
			vm.Abort(fmt.Sprintf("no catalog entry for %s", name))
			return
		}

		vm.Push(vm.storeString(formatCatalogEntry(entry)))
	})

	// WORD-COUNT ( -- n )
	// Number of catalog entries
	prim(vm, "WORD-COUNT", func(vm *VM) {
		entries := vm.AllCatalogEntries()
		vm.Push(len(entries))
	})

	// WORD-VERSION ( name-str -- n )
	// Get the version number of a catalog entry
	prim(vm, "WORD-VERSION", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		name, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}

		entry := vm.GetCatalogEntry(name)
		if entry == nil {
			vm.Abort(fmt.Sprintf("no catalog entry for %s", name))
			return
		}

		vm.Push(entry.Version)
	})

	// Catalog entries for catalog introspection
	catalogEntries := map[string][2]string{
		"CAN?":         {"( search-str -- result-str )", "Search catalog by tag or name substring, returns matching word names"},
		"CAN-TAG?":     {"( tag-str -- result-str )", "Search catalog by tag only"},
		"ABOUT":        {"( name-str -- )", "Print catalog info for a word"},
		"ABOUT>STR":    {"( name-str -- info-str )", "Return catalog info for a word as string"},
		"WORD-COUNT":   {"( -- n )", "Number of catalog entries"},
		"WORD-VERSION": {"( name-str -- n )", "Get version number of a catalog entry"},
	}
	for name, info := range catalogEntries {
		vm.SetCatalogEntry(&CatalogEntry{
			Name:        name,
			Stack:       info[0],
			Description: info[1],
			Tags:        []string{"builtin", "catalog"},
		})
	}
}

// formatCatalogEntry formats a catalog entry for display
func formatCatalogEntry(entry *CatalogEntry) string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("Name: %s\n", entry.Name))

	wordType := "unknown"
	if entry.Code != "" {
		wordType = "compiled"
	} else {
		wordType = "primitive"
	}
	builder.WriteString(fmt.Sprintf("Type: %s\n", wordType))

	if entry.Stack != "" {
		builder.WriteString(fmt.Sprintf("Stack: %s\n", entry.Stack))
	}
	if entry.Description != "" {
		builder.WriteString(fmt.Sprintf("Description: %s\n", entry.Description))
	}
	if len(entry.Tags) > 0 {
		builder.WriteString(fmt.Sprintf("Tags: %s\n", strings.Join(entry.Tags, ", ")))
	}
	if entry.Author != "" {
		builder.WriteString(fmt.Sprintf("Author: %s\n", entry.Author))
	}
	return builder.String()
}

