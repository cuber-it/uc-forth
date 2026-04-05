"""uc-forth require primitives -- 1:1 port from Go require.go."""

import os

from uc_forth.vm import VM, CatalogEntry
from uc_forth.primitives import prim


def register_require_primitives(vm: VM) -> None:
    """Add REQUIRE and REQUIRED words to the VM."""

    # REQUIRE <filename> -- parse next token as filename, load if not yet loaded
    def _require(vm: VM) -> None:
        name, ok = vm.next_token()
        if not ok:
            vm.abort("REQUIRE expects a filename")
            return
        _require_name(vm, name)

    prim(vm, "REQUIRE", _require)

    # REQUIRED ( filename-str -- ) -- load file from string on stack
    def _required(vm: VM) -> None:
        idx = vm.must_pop()
        if vm.aborted:
            return
        filename, ok = vm.get_string(idx)
        if not ok:
            vm.abort("REQUIRED: invalid string reference")
            return
        _require_name(vm, filename)

    prim(vm, "REQUIRED", _required)

    # Catalog entries
    vm.set_catalog_entry(CatalogEntry(
        name="REQUIRE",
        stack="( -- )",
        description="Load a Forth source file or module by name (parsed token). Skips if already loaded.",
        tags=["builtin", "file", "vocabulary"],
    ))
    vm.set_catalog_entry(CatalogEntry(
        name="REQUIRED",
        stack="( filename-str -- )",
        description="Load a Forth source file or module from string on stack. Skips if already loaded.",
        tags=["builtin", "file", "vocabulary"],
    ))


def _require_name(vm: VM, name: str) -> None:
    """Try to load as module first, then also look for .fth companion file."""
    module_name = name.replace(".fth", "")
    if module_name in vm.modules:
        module_key = f"module:{module_name}"
        if module_key not in vm.loaded_files:
            vm.modules[module_name](vm)
            vm.loaded_files[module_key] = True
        # Also try to load a .fth companion file (matching Go behavior)
        _require_file_optional(vm, name)
        return

    _require_file(vm, name)


def _require_file_optional(vm: VM, filename: str) -> None:
    """Try to load a .fth file if it exists, but don't abort if not found."""
    resolved = _resolve_file(vm, filename)
    if resolved:
        _require_file(vm, filename)


def _require_file(vm: VM, filename: str) -> None:
    """Resolve and load a Forth source file if not already loaded."""
    resolved = _resolve_file(vm, filename)
    if resolved == "":
        vm.abort(f"REQUIRE: file not found: {filename}")
        return

    # Normalize to absolute path for dedup
    abs_path = os.path.abspath(resolved)

    if vm.loaded_files.get(abs_path, False):
        return  # already loaded, skip silently

    try:
        with open(resolved, "r") as fh:
            data = fh.read()
    except OSError as exc:
        vm.abort(f"REQUIRE: cannot read {resolved}: {exc}")
        return

    # Mark as loaded before eval to prevent circular requires
    vm.loaded_files[abs_path] = True

    # Save and restore input state so nested eval doesn't clobber the caller
    saved_buffer = vm.input_buffer
    saved_pos = vm.input_pos

    lines = data.split("\n")
    for line_num, line in enumerate(lines):
        line = line.strip()
        if line == "" or line.startswith("\\"):
            continue
        result = vm.eval(line)
        if result.startswith("Error:"):
            vm.abort(f"REQUIRE: {filename} line {line_num + 1}: {result}")
            vm.input_buffer = saved_buffer
            vm.input_pos = saved_pos
            return

    vm.input_buffer = saved_buffer
    vm.input_pos = saved_pos


def _resolve_file(vm: VM, filename: str) -> str:
    """Search for a file in search_paths, trying with and without .fth extension."""
    candidates = [filename]
    if not filename.endswith(".fth"):
        candidates.append(filename + ".fth")

    for search_path in vm.search_paths:
        for candidate in candidates:
            full = os.path.join(search_path, candidate)
            if os.path.isfile(full):
                return full

    # Also try the filename as-is (absolute or relative to cwd)
    for candidate in candidates:
        if os.path.isfile(candidate):
            return candidate

    return ""
