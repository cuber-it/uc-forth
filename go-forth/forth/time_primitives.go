package forth

import "time"

// RegisterTimePrimitives adds time-related words (loaded on demand)
func RegisterTimePrimitives(vm *VM) {
	// TIMESTAMP ( -- n )
	prim(vm, "TIMESTAMP", func(vm *VM) {
		vm.Push(int(time.Now().Unix()))
	})

	// TIMESTAMP-MS ( -- n )
	prim(vm, "TIMESTAMP-MS", func(vm *VM) {
		vm.Push(int(time.Now().UnixMilli()))
	})

	// SLEEP-MS ( ms -- )
	prim(vm, "SLEEP-MS", func(vm *VM) {
		ms := vm.MustPop()
		if vm.aborted {
			return
		}
		time.Sleep(time.Duration(ms) * time.Millisecond)
	})

	// DATE ( -- string-idx )
	prim(vm, "DATE", func(vm *VM) {
		vm.Push(vm.storeString(time.Now().Format("2006-01-02")))
	})

	// TIME ( -- string-idx )
	prim(vm, "TIME", func(vm *VM) {
		vm.Push(vm.storeString(time.Now().Format("15:04:05")))
	})

	// DATETIME ( -- string-idx )
	prim(vm, "DATETIME", func(vm *VM) {
		vm.Push(vm.storeString(time.Now().Format("2006-01-02 15:04:05")))
	})

	// Catalog entries for time
	timeEntries := map[string][2]string{
		"TIMESTAMP":    {"( -- n )", "Current Unix timestamp (seconds)"},
		"TIMESTAMP-MS": {"( -- n )", "Current Unix timestamp (milliseconds)"},
		"SLEEP-MS":     {"( ms -- )", "Sleep for n milliseconds"},
		"DATE":         {"( -- str )", "Current date as YYYY-MM-DD"},
		"TIME":         {"( -- str )", "Current time as HH:MM:SS"},
		"DATETIME":     {"( -- str )", "Current date and time"},
	}
	for name, info := range timeEntries {
		vm.SetCatalogEntry(&CatalogEntry{
			Name:        name,
			Stack:       info[0],
			Description: info[1],
			Tags:        []string{"builtin", "time"},
		})
	}
}
