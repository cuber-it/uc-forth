"""uc-forth core OS primitives -- kernel-level string, file, and shell words."""

import subprocess

from uc_forth.vm import VM, Word, WordType, CatalogEntry


def prim(vm: VM, name: str, fn) -> None:
    vm.define_word(Word(name=name, type=WordType.PRIMITIVE, fn=fn))


def imm(vm: VM, name: str, fn) -> None:
    vm.define_word(Word(name=name, type=WordType.PRIMITIVE, fn=fn, immediate=True))


def bool_to_forth(flag: bool) -> int:
    return -1 if flag else 0


def parse_quoted_string(vm: VM) -> str:
    """Read tokens until closing quote, matching Go parseQuotedString."""
    parts = []
    while vm.input_pos < len(vm.input_buffer):
        token = vm.input_buffer[vm.input_pos]
        vm.input_pos += 1
        if token.endswith('"'):
            if len(token) > 1:
                parts.append(token[:-1])
            break
        parts.append(token)
    return " ".join(parts)


def register_core_os_primitives(vm: VM) -> None:
    """Register kernel-level OS words: core strings, core file, shell."""

    # ================================================================
    # Core string support
    # ================================================================

    # S" ... " -- push a string (compile or interpret)
    def _s_quote(vm: VM):
        text = parse_quoted_string(vm)
        idx = vm.store_string(text)
        if vm.compiling:
            lit_word = vm.find_word("LIT")
            vm.current_def.body.append(lit_word)
            vm.current_def.body.append(Word(type=WordType.CONSTANT, data=idx))
        else:
            vm.push(idx)

    imm(vm, 'S"', _s_quote)

    # S. -- print a string from string table
    def _s_dot(vm: VM):
        idx = vm.must_pop()
        if vm.aborted:
            return
        string, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        vm.write_string(string)

    prim(vm, "S.", _s_dot)

    # S+ -- concatenate two strings
    def _s_plus(vm: VM):
        idx_b = vm.must_pop()
        idx_a = vm.must_pop()
        if vm.aborted:
            return
        str_a, ok_a = vm.get_string(idx_a)
        str_b, ok_b = vm.get_string(idx_b)
        if not ok_a or not ok_b:
            vm.abort("invalid string reference")
            return
        vm.push(vm.store_string(str_a + str_b))

    prim(vm, "S+", _s_plus)

    # S= -- compare two strings
    def _s_eq(vm: VM):
        idx_b = vm.must_pop()
        idx_a = vm.must_pop()
        if vm.aborted:
            return
        str_a, ok_a = vm.get_string(idx_a)
        str_b, ok_b = vm.get_string(idx_b)
        if not ok_a or not ok_b:
            vm.abort("invalid string reference")
            return
        vm.push(bool_to_forth(str_a == str_b))

    prim(vm, "S=", _s_eq)

    # SLEN -- string length
    def _slen(vm: VM):
        idx = vm.must_pop()
        if vm.aborted:
            return
        string, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        vm.push(len(string))

    prim(vm, "SLEN", _slen)

    # >STR -- convert number to string
    def _to_str(vm: VM):
        val = vm.must_pop()
        if vm.aborted:
            return
        vm.push(vm.store_string(str(val)))

    prim(vm, ">STR", _to_str)

    # STR> -- parse string as number
    def _str_from(vm: VM):
        idx = vm.must_pop()
        if vm.aborted:
            return
        string, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        try:
            val = int(string.strip())
        except ValueError:
            vm.abort(f"not a number: {string}")
            return
        vm.push(val)

    prim(vm, "STR>", _str_from)

    # ================================================================
    # Core file system
    # ================================================================

    # FILE-READ ( string-idx -- string-idx )
    def _file_read(vm: VM):
        idx = vm.must_pop()
        if vm.aborted:
            return
        filename, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        try:
            with open(filename, "r") as fh:
                data = fh.read()
        except OSError as exc:
            vm.abort(f"FILE-READ: {exc}")
            return
        vm.push(vm.store_string(data))

    prim(vm, "FILE-READ", _file_read)

    # FILE-WRITE ( content-idx filename-idx -- )
    def _file_write(vm: VM):
        filename_idx = vm.must_pop()
        content_idx = vm.must_pop()
        if vm.aborted:
            return
        filename, ok1 = vm.get_string(filename_idx)
        content, ok2 = vm.get_string(content_idx)
        if not ok1 or not ok2:
            vm.abort("invalid string reference")
            return
        try:
            with open(filename, "w") as fh:
                fh.write(content)
        except OSError as exc:
            vm.abort(f"FILE-WRITE: {exc}")

    prim(vm, "FILE-WRITE", _file_write)

    # ================================================================
    # Shell / Process
    # ================================================================

    # SHELL ( command-idx -- string-idx )
    def _shell(vm: VM):
        idx = vm.must_pop()
        if vm.aborted:
            return
        cmd_str, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        result = subprocess.run(
            cmd_str, shell=True, capture_output=True, text=True,
        )
        if result.returncode != 0:
            output = result.stdout + result.stderr
            if result.returncode != 0:
                output = output.rstrip()
                if output:
                    output += "\n"
                output += f"exit status {result.returncode}"
            vm.push(vm.store_string(output))
            return
        vm.push(vm.store_string(result.stdout))

    prim(vm, "SHELL", _shell)

    # ================================================================
    # Catalog entries for kernel OS words
    # ================================================================
    kernel_entries = {
        'S"':         ("( -- str )", 'Parse string literal: S" hello"'),
        "S.":         ("( str -- )", "Print string"),
        "S+":         ("( str1 str2 -- str3 )", "Concatenate strings"),
        "S=":         ("( str1 str2 -- flag )", "Compare strings"),
        "SLEN":       ("( str -- n )", "String length"),
        ">STR":       ("( n -- str )", "Number to string"),
        "STR>":       ("( str -- n )", "String to number"),
        "FILE-READ":  ("( filename -- content )", "Read entire file as string"),
        "FILE-WRITE": ("( content filename -- )", "Write string to file"),
        "SHELL":      ("( command -- output )", "Execute shell command, return output"),
    }

    for name, info in kernel_entries.items():
        vm.set_catalog_entry(CatalogEntry(
            name=name,
            stack=info[0],
            description=info[1],
            tags=["builtin", "os"],
        ))
