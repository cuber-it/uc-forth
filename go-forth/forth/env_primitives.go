package forth

import "os"

// RegisterEnvPrimitives adds environment variable words (loaded on demand)
func RegisterEnvPrimitives(vm *VM) {
	// ENV ( name-idx -- string-idx )
	prim(vm, "ENV", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		name, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		vm.Push(vm.storeString(os.Getenv(name)))
	})

	// ENV! ( value-idx name-idx -- )
	prim(vm, "ENV!", func(vm *VM) {
		nameIdx := vm.MustPop()
		valueIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		name, ok1 := vm.getString(nameIdx)
		value, ok2 := vm.getString(valueIdx)
		if !ok1 || !ok2 {
			vm.Abort("invalid string reference")
			return
		}
		os.Setenv(name, value)
	})

	// Catalog entries for env
	envEntries := map[string][2]string{
		"ENV":  {"( name -- value )", "Get environment variable"},
		"ENV!": {"( value name -- )", "Set environment variable"},
	}
	for name, info := range envEntries {
		vm.SetCatalogEntry(&CatalogEntry{
			Name:        name,
			Stack:       info[0],
			Description: info[1],
			Tags:        []string{"builtin", "env"},
		})
	}
}
