package forth

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// RegisterJSONPrimitives adds JSON manipulation words to the VM
func RegisterJSONPrimitives(vm *VM) {
	// JSON-GET ( json-str key-str -- value-str )
	prim(vm, "JSON-GET", func(vm *VM) {
		keyIdx := vm.MustPop()
		jsonIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		jsonStr, ok1 := vm.getString(jsonIdx)
		key, ok2 := vm.getString(keyIdx)
		if !ok1 || !ok2 {
			vm.Abort("invalid string reference")
			return
		}
		var obj map[string]interface{}
		if err := json.Unmarshal([]byte(jsonStr), &obj); err != nil {
			vm.Abort(fmt.Sprintf("JSON-GET: %v", err))
			return
		}
		val, exists := obj[key]
		if !exists {
			vm.Abort(fmt.Sprintf("JSON-GET: key %q not found", key))
			return
		}
		vm.Push(vm.storeString(jsonValueToString(val)))
	})

	// JSON-ARRAY-GET ( json-str index -- value-str )
	prim(vm, "JSON-ARRAY-GET", func(vm *VM) {
		index := vm.MustPop()
		jsonIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		jsonStr, ok := vm.getString(jsonIdx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		var arr []interface{}
		if err := json.Unmarshal([]byte(jsonStr), &arr); err != nil {
			vm.Abort(fmt.Sprintf("JSON-ARRAY-GET: %v", err))
			return
		}
		if index < 0 || index >= len(arr) {
			vm.Abort(fmt.Sprintf("JSON-ARRAY-GET: index %d out of range (len=%d)", index, len(arr)))
			return
		}
		vm.Push(vm.storeString(jsonValueToString(arr[index])))
	})

	// JSON-KEYS ( json-str -- keys-str )
	prim(vm, "JSON-KEYS", func(vm *VM) {
		jsonIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		jsonStr, ok := vm.getString(jsonIdx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		var obj map[string]interface{}
		if err := json.Unmarshal([]byte(jsonStr), &obj); err != nil {
			vm.Abort(fmt.Sprintf("JSON-KEYS: %v", err))
			return
		}
		keys := make([]string, 0, len(obj))
		for key := range obj {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		vm.Push(vm.storeString(strings.Join(keys, "\n")))
	})

	// JSON-TYPE ( json-str -- type-str )
	prim(vm, "JSON-TYPE", func(vm *VM) {
		jsonIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		jsonStr, ok := vm.getString(jsonIdx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		jsonStr = strings.TrimSpace(jsonStr)
		var raw json.RawMessage
		if err := json.Unmarshal([]byte(jsonStr), &raw); err != nil {
			vm.Abort(fmt.Sprintf("JSON-TYPE: %v", err))
			return
		}
		typeName := detectJSONType(jsonStr)
		vm.Push(vm.storeString(typeName))
	})

	// JSON-ARRAY-LEN ( json-str -- n )
	prim(vm, "JSON-ARRAY-LEN", func(vm *VM) {
		jsonIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		jsonStr, ok := vm.getString(jsonIdx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		var arr []interface{}
		if err := json.Unmarshal([]byte(jsonStr), &arr); err != nil {
			vm.Abort(fmt.Sprintf("JSON-ARRAY-LEN: %v", err))
			return
		}
		vm.Push(len(arr))
	})

	// >JSON ( str -- str )
	prim(vm, ">JSON", func(vm *VM) {
		idx := vm.MustPop()
		if vm.aborted {
			return
		}
		str, ok := vm.getString(idx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		var raw json.RawMessage
		if err := json.Unmarshal([]byte(str), &raw); err != nil {
			vm.Abort(fmt.Sprintf(">JSON: invalid JSON: %v", err))
			return
		}
		vm.Push(vm.storeString(str))
	})

	// --- JSON Builder ---

	// JSON{ ( -- ) start building a JSON object
	prim(vm, "JSON{", func(vm *VM) {
		vm.JSONBuilder = append(vm.JSONBuilder, make(map[string]interface{}))
	})

	// J, ( key-str value-str -- ) add string key-value pair to current JSON object
	prim(vm, "J,", func(vm *VM) {
		valIdx := vm.MustPop()
		keyIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		key, ok1 := vm.getString(keyIdx)
		val, ok2 := vm.getString(valIdx)
		if !ok1 || !ok2 {
			vm.Abort("invalid string reference")
			return
		}
		if len(vm.JSONBuilder) == 0 {
			vm.Abort("J, without JSON{")
			return
		}
		vm.JSONBuilder[len(vm.JSONBuilder)-1][key] = val
	})

	// JN, ( key-str n -- ) add string-number pair to current JSON object
	prim(vm, "JN,", func(vm *VM) {
		val := vm.MustPop()
		keyIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		key, ok := vm.getString(keyIdx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		if len(vm.JSONBuilder) == 0 {
			vm.Abort("JN, without JSON{")
			return
		}
		vm.JSONBuilder[len(vm.JSONBuilder)-1][key] = val
	})

	// JB, ( key-str flag -- ) add string-bool pair to current JSON object
	prim(vm, "JB,", func(vm *VM) {
		val := vm.MustPop()
		keyIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		key, ok := vm.getString(keyIdx)
		if !ok {
			vm.Abort("invalid string reference")
			return
		}
		if len(vm.JSONBuilder) == 0 {
			vm.Abort("JB, without JSON{")
			return
		}
		vm.JSONBuilder[len(vm.JSONBuilder)-1][key] = (val != 0)
	})

	// JA, ( key-str values-str -- ) add string-array pair (newline-separated string becomes JSON array)
	prim(vm, "JA,", func(vm *VM) {
		valIdx := vm.MustPop()
		keyIdx := vm.MustPop()
		if vm.aborted {
			return
		}
		key, ok1 := vm.getString(keyIdx)
		val, ok2 := vm.getString(valIdx)
		if !ok1 || !ok2 {
			vm.Abort("invalid string reference")
			return
		}
		if len(vm.JSONBuilder) == 0 {
			vm.Abort("JA, without JSON{")
			return
		}
		parts := strings.Split(val, "\n")
		arr := make([]interface{}, len(parts))
		for i, part := range parts {
			arr[i] = part
		}
		vm.JSONBuilder[len(vm.JSONBuilder)-1][key] = arr
	})

	// }JSON ( -- json-str ) finish building, push JSON string onto stack
	prim(vm, "}JSON", func(vm *VM) {
		if len(vm.JSONBuilder) == 0 {
			vm.Abort("}JSON without JSON{")
			return
		}
		obj := vm.JSONBuilder[len(vm.JSONBuilder)-1]
		vm.JSONBuilder = vm.JSONBuilder[:len(vm.JSONBuilder)-1]
		data, err := json.Marshal(obj)
		if err != nil {
			vm.Abort(fmt.Sprintf("}JSON: %v", err))
			return
		}
		vm.Push(vm.storeString(string(data)))
	})

	// Catalog entries for json
	jsonEntries := map[string][2]string{
		"JSON-GET":       {"( json-str key-str -- value-str )", "Extract value from JSON object by key"},
		"JSON-ARRAY-GET": {"( json-str index -- value-str )", "Extract element from JSON array by index"},
		"JSON-KEYS":      {"( json-str -- keys-str )", "All keys from JSON object (newline-separated)"},
		"JSON-TYPE":      {"( json-str -- type-str )", "Returns type: string, number, array, object, bool, null"},
		"JSON-ARRAY-LEN": {"( json-str -- n )", "Length of JSON array"},
		">JSON":          {"( str -- str )", "Validate string as JSON and return it"},
		"JSON{":          {"( -- )", "Start building a JSON object"},
		"J,":             {"( key-str value-str -- )", "Add string key-value pair to JSON object"},
		"JN,":            {"( key-str n -- )", "Add string-number pair to JSON object"},
		"JB,":            {"( key-str flag -- )", "Add string-boolean pair to JSON object"},
		"JA,":            {"( key-str values-str -- )", "Add string-array pair (newline-separated values)"},
		"}JSON":          {"( -- json-str )", "Finish JSON object, push as string"},
	}
	for name, info := range jsonEntries {
		vm.SetCatalogEntry(&CatalogEntry{
			Name:        name,
			Stack:       info[0],
			Description: info[1],
			Tags:        []string{"builtin", "json"},
		})
	}
}

// jsonValueToString converts a JSON value to its string representation
func jsonValueToString(val interface{}) string {
	switch typed := val.(type) {
	case string:
		return typed
	case float64:
		if typed == float64(int(typed)) {
			return fmt.Sprintf("%d", int(typed))
		}
		return fmt.Sprintf("%g", typed)
	case bool:
		if typed {
			return "true"
		}
		return "false"
	case nil:
		return "null"
	default:
		encoded, err := json.Marshal(val)
		if err != nil {
			return fmt.Sprintf("%v", val)
		}
		return string(encoded)
	}
}

// detectJSONType returns the JSON type of a trimmed JSON string
func detectJSONType(str string) string {
	str = strings.TrimSpace(str)
	if len(str) == 0 {
		return "null"
	}
	switch str[0] {
	case '{':
		return "object"
	case '[':
		return "array"
	case '"':
		return "string"
	case 't', 'f':
		return "bool"
	case 'n':
		return "null"
	default:
		return "number"
	}
}
