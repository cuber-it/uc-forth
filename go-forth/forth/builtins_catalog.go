package forth

// RegisterBuiltinCatalog adds stack-effect documentation for all primitives
func RegisterBuiltinCatalog(vm *VM) {
	entries := map[string][2]string{
		// Stack
		"DUP":   {"( a -- a a )", "Duplicate top of stack"},
		"DROP":  {"( a -- )", "Remove top of stack"},
		"SWAP":  {"( a b -- b a )", "Swap top two values"},
		"DEPTH": {"( -- n )", "Number of items on stack"},

		// Arithmetic
		"+":    {"( a b -- a+b )", "Addition"},
		"-":    {"( a b -- a-b )", "Subtraction"},
		"*":    {"( a b -- a*b )", "Multiplication"},
		"/MOD": {"( a b -- rem quot )", "Division with remainder"},

		// Comparison
		"=":  {"( a b -- flag )", "Equal"},
		"<":  {"( a b -- flag )", "Less than"},
		"0=": {"( a -- flag )", "Equal to zero"},

		// Logic
		"AND": {"( a b -- a&b )", "Bitwise AND"},
		"OR":  {"( a b -- a|b )", "Bitwise OR"},
		"XOR": {"( a b -- a^b )", "Bitwise XOR"},

		// Memory
		"@":        {"( addr -- val )", "Fetch value from address"},
		"!":        {"( val addr -- )", "Store value at address"},
		"VARIABLE": {"( -- )", "Create a variable: VARIABLE name"},
		"CONSTANT": {"( val -- )", "Create a constant: val CONSTANT name"},
		"ALLOT":    {"( n -- )", "Reserve n cells of memory"},
		"HERE":     {"( -- addr )", "Current memory pointer"},

		// Return stack
		">R": {"( val -- ) R:( -- val )", "Move to return stack"},
		"R>": {"( -- val ) R:( val -- )", "Move from return stack"},

		// I/O
		".":    {"( n -- )", "Print number"},
		".S":   {"( -- )", "Show stack contents"},
		"EMIT": {"( char -- )", "Print character"},

		// Compiler primitives
		"POSTPONE":  {"( -- )", "Compile semantics of next word (IMMEDIATE)"},
		"BODY-HERE": {"( -- n )", "Current body length during compilation"},
		"BODY,":     {"( n -- )", "Append constant/placeholder to current definition body"},
		"BODY!":     {"( value pos -- )", "Patch body at position"},
		"(DO)":      {"( limit index -- )", "Runtime: move limit and index to return stack"},
		"(LOOP)":    {"( -- flag )", "Runtime: increment index, test, push continue flag"},
		"(+LOOP)":   {"( step -- flag )", "Runtime: add step to index, test, push continue flag"},
		"J":         {"( -- index )", "Outer loop counter"},
		"RECURSE":   {"( -- )", "Call the word being defined"},

		// Compiler
		":": {"( -- )", "Begin word definition: : name ... ;"},

		// System
		"WORDS":  {"( -- )", "List all defined words"},
		"SEE":    {"( -- )", "Show word definition: SEE name"},
		".STACK": {"( -- )", "Display stack contents"},

		// Core strings
		"S\"":   {"( -- str )", "Parse string literal: S\" hello\""},
		"S.":    {"( str -- )", "Print string"},
		"S+":    {"( str1 str2 -- str3 )", "Concatenate strings"},
		"S=":    {"( str1 str2 -- flag )", "Compare strings"},
		"SLEN":  {"( str -- n )", "String length"},
		">STR":  {"( n -- str )", "Number to string"},
		"STR>":  {"( str -- n )", "String to number"},

		// Core files
		"FILE-READ":  {"( filename -- content )", "Read entire file as string"},
		"FILE-WRITE": {"( content filename -- )", "Write string to file"},

		// Shell
		"SHELL": {"( command -- output )", "Execute shell command, return output"},

		// Require
		"REQUIRE":  {"( -- )", "Load a module or Forth source file by name (parsed token). Skips if already loaded."},
		"REQUIRED": {"( filename-str -- )", "Load a Forth source file from string on stack. Skips if already loaded."},

		// Syscall
		"SYSCALL":  {"( name-str -- )", "Dispatch a syscall by name"},
		"SYSCALLS": {"( -- )", "List all registered syscall names"},
	}

	for name, info := range entries {
		vm.SetCatalogEntry(&CatalogEntry{
			Name:        name,
			Stack:       info[0],
			Description: info[1],
			Tags:        []string{"builtin"},
		})
	}
}
