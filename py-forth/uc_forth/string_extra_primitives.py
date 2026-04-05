"""uc-forth string-extra module -- SPLIT, JOIN, CONTAINS?, TRIM, REPLACE, UPCASE, DOWNCASE, SSUB."""

from uc_forth.vm import VM, Word, WordType, CatalogEntry


def prim(vm: VM, name: str, fn) -> None:
    vm.define_word(Word(name=name, type=WordType.PRIMITIVE, fn=fn))


def bool_to_forth(flag: bool) -> int:
    return -1 if flag else 0


def register_string_extra_primitives(vm: VM) -> None:
    """Register string-extra module words and their catalog entries."""

    # SPLIT ( str delim-str -- result-str )
    def _split(vm: VM):
        delim_idx = vm.must_pop()
        str_idx = vm.must_pop()
        if vm.aborted:
            return
        string, ok1 = vm.get_string(str_idx)
        delim, ok2 = vm.get_string(delim_idx)
        if not ok1 or not ok2:
            vm.abort("invalid string reference")
            return
        parts = string.split(delim)
        vm.push(vm.store_string("\n".join(parts)))

    prim(vm, "SPLIT", _split)

    # JOIN ( str delim-str -- result-str )
    def _join(vm: VM):
        delim_idx = vm.must_pop()
        str_idx = vm.must_pop()
        if vm.aborted:
            return
        string, ok1 = vm.get_string(str_idx)
        delim, ok2 = vm.get_string(delim_idx)
        if not ok1 or not ok2:
            vm.abort("invalid string reference")
            return
        parts = string.split("\n")
        vm.push(vm.store_string(delim.join(parts)))

    prim(vm, "JOIN", _join)

    # CONTAINS? ( haystack-str needle-str -- flag )
    def _contains(vm: VM):
        needle_idx = vm.must_pop()
        haystack_idx = vm.must_pop()
        if vm.aborted:
            return
        haystack, ok1 = vm.get_string(haystack_idx)
        needle, ok2 = vm.get_string(needle_idx)
        if not ok1 or not ok2:
            vm.abort("invalid string reference")
            return
        vm.push(bool_to_forth(needle in haystack))

    prim(vm, "CONTAINS?", _contains)

    # TRIM ( str -- str )
    def _trim(vm: VM):
        idx = vm.must_pop()
        if vm.aborted:
            return
        string, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        vm.push(vm.store_string(string.strip()))

    prim(vm, "TRIM", _trim)

    # REPLACE ( str old-str new-str -- str )
    def _replace(vm: VM):
        new_idx = vm.must_pop()
        old_idx = vm.must_pop()
        str_idx = vm.must_pop()
        if vm.aborted:
            return
        string, ok1 = vm.get_string(str_idx)
        old_str, ok2 = vm.get_string(old_idx)
        new_str, ok3 = vm.get_string(new_idx)
        if not ok1 or not ok2 or not ok3:
            vm.abort("invalid string reference")
            return
        vm.push(vm.store_string(string.replace(old_str, new_str)))

    prim(vm, "REPLACE", _replace)

    # UPCASE ( str -- str )
    def _upcase(vm: VM):
        idx = vm.must_pop()
        if vm.aborted:
            return
        string, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        vm.push(vm.store_string(string.upper()))

    prim(vm, "UPCASE", _upcase)

    # DOWNCASE ( str -- str )
    def _downcase(vm: VM):
        idx = vm.must_pop()
        if vm.aborted:
            return
        string, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        vm.push(vm.store_string(string.lower()))

    prim(vm, "DOWNCASE", _downcase)

    # SSUB ( str start len -- str )
    def _ssub(vm: VM):
        length = vm.must_pop()
        start = vm.must_pop()
        str_idx = vm.must_pop()
        if vm.aborted:
            return
        string, ok = vm.get_string(str_idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        if start < 0 or start > len(string):
            vm.abort(f"SSUB: start {start} out of range (len={len(string)})")
            return
        end = start + length
        if end > len(string):
            end = len(string)
        vm.push(vm.store_string(string[start:end]))

    prim(vm, "SSUB", _ssub)

    # Catalog entries
    entries = {
        "SPLIT":     ("( str delim -- str )", "Split string by delimiter (newline-separated result)"),
        "JOIN":      ("( str delim -- str )", "Join newline-separated string with delimiter"),
        "CONTAINS?": ("( haystack needle -- flag )", "Check if string contains substring"),
        "TRIM":      ("( str -- str )", "Remove leading/trailing whitespace"),
        "REPLACE":   ("( str old new -- str )", "Replace all occurrences in string"),
        "UPCASE":    ("( str -- str )", "Convert string to uppercase"),
        "DOWNCASE":  ("( str -- str )", "Convert string to lowercase"),
        "SSUB":      ("( str start len -- str )", "Extract substring"),
    }

    for name, info in entries.items():
        vm.set_catalog_entry(CatalogEntry(
            name=name,
            stack=info[0],
            description=info[1],
            tags=["builtin", "string"],
        ))
