"""Builtin catalog -- stack-effect docs for kernel primitives only."""

from uc_forth.vm import VM, CatalogEntry

# Must import catalog to ensure methods are patched onto VM
import uc_forth.catalog  # noqa: F401


def register_builtin_catalog(vm: VM) -> None:
    """Add stack-effect documentation for kernel primitives."""
    entries = {
        # Stack
        "DUP":   ("( a -- a a )", "Duplicate top of stack"),
        "DROP":  ("( a -- )", "Remove top of stack"),
        "SWAP":  ("( a b -- b a )", "Swap top two values"),
        "DEPTH": ("( -- n )", "Number of items on stack"),

        # Arithmetic
        "+":      ("( a b -- a+b )", "Addition"),
        "-":      ("( a b -- a-b )", "Subtraction"),
        "*":      ("( a b -- a*b )", "Multiplication"),
        "/":      ("( a b -- a/b )", "Integer division"),
        "/MOD":   ("( a b -- rem quot )", "Division with remainder"),

        # Comparison
        "=":  ("( a b -- flag )", "Equal"),
        "<":  ("( a b -- flag )", "Less than"),
        "0=": ("( a -- flag )", "Equal to zero"),

        # Logic
        "AND": ("( a b -- a&b )", "Bitwise AND"),
        "OR":  ("( a b -- a|b )", "Bitwise OR"),
        "XOR": ("( a b -- a^b )", "Bitwise XOR"),

        # Memory
        "@":        ("( addr -- val )", "Fetch value from address"),
        "!":        ("( val addr -- )", "Store value at address"),
        "VARIABLE": ("( -- )", "Create a variable: VARIABLE name"),
        "CONSTANT": ("( val -- )", "Create a constant: val CONSTANT name"),
        "ALLOT":    ("( n -- )", "Reserve n cells of memory"),
        "HERE":     ("( -- addr )", "Current memory pointer"),

        # Return stack
        ">R": ("( val -- ) R:( -- val )", "Move to return stack"),
        "R>": ("( -- val ) R:( val -- )", "Move from return stack"),

        # I/O
        ".":      ("( n -- )", "Print number"),
        ".S":     ("( -- )", "Show stack contents"),
        "EMIT":   ("( char -- )", "Print character"),

        # Compiler primitives for POSTPONE-based control structures
        "POSTPONE":  ("( -- )", "Compile semantics of next word (IMMEDIATE)"),
        "BODY-HERE": ("( -- addr )", "Current compilation body position"),
        "BODY,":     ("( val -- )", "Append value to compilation body"),
        "BODY!":     ("( val addr -- )", "Store value at body position"),
        "IMMEDIATE": ("( -- )", "Mark last defined word as immediate"),
        "EXIT":      ("( -- )", "Return from current word"),
        "(DO)":      ("( limit index -- )", "Runtime: push loop params to return stack"),
        "(LOOP)":    ("( -- flag )", "Runtime: increment index, push continue flag"),
        "(+LOOP)":   ("( step -- flag )", "Runtime: add step to index, push continue flag"),
        "J":         ("( -- index )", "Outer loop counter"),
        "RECURSE":   ("( -- )", "Call the word being defined"),

        # Compiler
        ":": ("( -- )", "Begin word definition: : name ... ;"),

        # System
        "WORDS":  ("( -- )", "List all defined words"),
        "SEE":    ("( -- )", "Show word definition: SEE name"),
        ".STACK": ("( -- )", "Display stack contents"),
    }

    for name, (stack, description) in entries.items():
        vm.set_catalog_entry(CatalogEntry(
            name=name,
            stack=stack,
            description=description,
            tags=["builtin"],
        ))
