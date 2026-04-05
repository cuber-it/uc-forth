"""uc-forth primitives — 1:1 port from Go primitives.go."""

from uc_forth.vm import VM, Word, WordType, Token


def prim(vm: VM, name: str, fn) -> None:
    vm.define_word(Word(name=name, type=WordType.PRIMITIVE, fn=fn))


def imm(vm: VM, name: str, fn) -> None:
    vm.define_word(Word(name=name, type=WordType.PRIMITIVE, fn=fn, immediate=True))


def bool_to_forth(b: bool) -> int:
    return -1 if b else 0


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


def register_primitives(vm: VM) -> None:
    """Register ALL built-in Forth words on the VM."""

    # ================================================================
    # Stack operations
    # ================================================================

    def _dup(vm: VM):
        val, err = vm.peek()
        if err is not None:
            vm.abort(err)
            return
        vm.push(val)

    prim(vm, "DUP", _dup)

    def _drop(vm: VM):
        vm.must_pop()

    prim(vm, "DROP", _drop)

    def _swap(vm: VM):
        b = vm.must_pop()
        a = vm.must_pop()
        if vm.aborted:
            return
        vm.push(b)
        vm.push(a)

    prim(vm, "SWAP", _swap)

    def _depth(vm: VM):
        vm.push(len(vm.stack))

    prim(vm, "DEPTH", _depth)

    # ================================================================
    # Arithmetic
    # ================================================================

    def _add(vm: VM):
        b = vm.must_pop()
        a = vm.must_pop()
        if vm.aborted:
            return
        vm.push(a + b)

    prim(vm, "+", _add)

    def _sub(vm: VM):
        b = vm.must_pop()
        a = vm.must_pop()
        if vm.aborted:
            return
        vm.push(a - b)

    prim(vm, "-", _sub)

    def _mul(vm: VM):
        b = vm.must_pop()
        a = vm.must_pop()
        if vm.aborted:
            return
        vm.push(a * b)

    prim(vm, "*", _mul)

    # / removed — defined in core.fth as : / /MOD NIP ;

    def _divmod(vm: VM):
        b = vm.must_pop()
        a = vm.must_pop()
        if vm.aborted:
            return
        if b == 0:
            vm.abort("division by zero")
            return
        # Match Go's truncated division (toward zero), not Python's floored division
        remainder = a - (int(a / b)) * b
        quotient = int(a / b)
        vm.push(remainder)
        vm.push(quotient)

    prim(vm, "/MOD", _divmod)

    # ================================================================
    # Comparison
    # ================================================================

    def _eq(vm: VM):
        b = vm.must_pop()
        a = vm.must_pop()
        if vm.aborted:
            return
        vm.push(bool_to_forth(a == b))

    prim(vm, "=", _eq)

    def _lt(vm: VM):
        b = vm.must_pop()
        a = vm.must_pop()
        if vm.aborted:
            return
        vm.push(bool_to_forth(a < b))

    prim(vm, "<", _lt)

    def _zero_eq(vm: VM):
        a = vm.must_pop()
        if vm.aborted:
            return
        vm.push(bool_to_forth(a == 0))

    prim(vm, "0=", _zero_eq)

    # ================================================================
    # Logic
    # ================================================================

    def _and(vm: VM):
        b = vm.must_pop()
        a = vm.must_pop()
        if vm.aborted:
            return
        vm.push(a & b)

    prim(vm, "AND", _and)

    def _or(vm: VM):
        b = vm.must_pop()
        a = vm.must_pop()
        if vm.aborted:
            return
        vm.push(a | b)

    prim(vm, "OR", _or)

    def _xor(vm: VM):
        b = vm.must_pop()
        a = vm.must_pop()
        if vm.aborted:
            return
        vm.push(a ^ b)

    prim(vm, "XOR", _xor)

    # ================================================================
    # Memory
    # ================================================================

    def _fetch(vm: VM):
        addr = vm.must_pop()
        if vm.aborted:
            return
        if addr < 0 or addr >= len(vm.memory):
            vm.abort("invalid memory address")
            return
        vm.push(vm.memory[addr])

    prim(vm, "@", _fetch)

    def _store(vm: VM):
        addr = vm.must_pop()
        val = vm.must_pop()
        if vm.aborted:
            return
        if addr < 0 or addr >= len(vm.memory):
            vm.abort("invalid memory address")
            return
        vm.memory[addr] = val

    prim(vm, "!", _store)

    def _variable(vm: VM):
        name, ok = vm.next_token()
        if not ok:
            vm.abort("VARIABLE expects a name")
            return
        name = name.upper()
        addr = vm.memory_ptr
        vm.memory_ptr += 1
        vm.define_word(Word(
            name=name,
            type=WordType.VARIABLE,
            data=addr,
        ))

    prim(vm, "VARIABLE", _variable)

    def _constant(vm: VM):
        name, ok = vm.next_token()
        if not ok:
            vm.abort("CONSTANT expects a name")
            return
        name = name.upper()
        val = vm.must_pop()
        if vm.aborted:
            return
        vm.define_word(Word(
            name=name,
            type=WordType.CONSTANT,
            data=val,
        ))

    prim(vm, "CONSTANT", _constant)

    def _allot(vm: VM):
        count = vm.must_pop()
        if vm.aborted:
            return
        vm.memory_ptr += count

    prim(vm, "ALLOT", _allot)

    def _here(vm: VM):
        vm.push(vm.memory_ptr)

    prim(vm, "HERE", _here)

    # ================================================================
    # Return stack
    # ================================================================

    def _to_r(vm: VM):
        val = vm.must_pop()
        if vm.aborted:
            return
        vm.rpush(val)

    prim(vm, ">R", _to_r)

    def _r_from(vm: VM):
        val = vm.must_rpop()
        if vm.aborted:
            return
        vm.push(val)

    prim(vm, "R>", _r_from)

    # ================================================================
    # I/O
    # ================================================================

    def _dot(vm: VM):
        val = vm.must_pop()
        if vm.aborted:
            return
        vm.write_string(f"{val} ")

    prim(vm, ".", _dot)

    def _dot_s(vm: VM):
        vm.write_string(f"<{len(vm.stack)}> ")
        for val in vm.stack:
            vm.write_string(f"{val} ")

    prim(vm, ".S", _dot_s)

    def _emit(vm: VM):
        val = vm.must_pop()
        if vm.aborted:
            return
        vm.emit(val)

    prim(vm, "EMIT", _emit)

    # ." — compile-time string printing (IMMEDIATE)
    def _dot_quote(vm: VM):
        text = parse_quoted_string(vm)
        if vm.compiling:
            captured = text

            def print_fn(vm: VM, captured=captured):
                vm.write_string(captured)

            print_word = Word(
                name=f'("{captured}")',
                type=WordType.PRIMITIVE,
                fn=print_fn,
            )
            vm.current_def.body.append(print_word)
        else:
            vm.write_string(text)

    imm(vm, '.\"', _dot_quote)

    # .( — immediate string printing
    def _dot_paren(vm: VM):
        text = vm.parse_until(")")
        vm.write_string(text)

    prim(vm, ".(", _dot_paren)

    # ================================================================
    # Compiler
    # ================================================================

    # IMMEDIATE — mark the most recently defined word as immediate
    def _immediate(vm: VM):
        if not vm.word_order:
            vm.abort("IMMEDIATE: no word defined")
            return
        last_name = vm.word_order[-1]
        word = vm.dictionary.get(last_name)
        if word is not None:
            word.immediate = True

    prim(vm, "IMMEDIATE", _immediate)

    # EXIT — return from the current word (handled in _execute_compiled)
    def _exit(vm: VM):
        pass

    prim(vm, "EXIT", _exit)

    def _colon(vm: VM):
        name, ok = vm.next_token()
        if not ok:
            vm.abort(": expects a name")
            return
        name = name.upper()
        vm.current_name = name
        vm.compile_start_pos = vm.input_pos - 2  # include ":" and name
        if vm.compile_start_pos < 0:
            vm.compile_start_pos = 0
        vm.current_def = Word(
            name=name,
            type=WordType.COMPILED,
            body=[],
            hidden=True,
        )
        vm.compiling = True

    prim(vm, ":", _colon)

    # LIT — pushes the next cell as a literal (handled in _execute_compiled)
    def _lit(vm: VM):
        pass

    prim(vm, "LIT", _lit)

    # 0BRANCH — conditional branch (handled in _execute_compiled)
    def _0branch(vm: VM):
        pass

    prim(vm, "0BRANCH", _0branch)

    # BRANCH — unconditional branch (handled in _execute_compiled)
    def _branch(vm: VM):
        pass

    prim(vm, "BRANCH", _branch)

    # ================================================================
    # POSTPONE-based compiler primitives
    # ================================================================

    def _postpone(vm: VM):
        if not vm.compiling:
            vm.abort("POSTPONE only in compile mode")
            return
        name, ok = vm.next_token()
        if not ok:
            vm.abort("POSTPONE expects a word name")
            return
        word = vm.find_word(name.upper())
        if word is None:
            vm.abort(f"POSTPONE: {name} not found")
            return
        if word.immediate:
            # Immediate word: compile it directly (executes at outer compile time)
            vm.current_def.body.append(word)
        else:
            # Non-immediate: compile code that will compile it at runtime
            captured = word
            compile_word = Word(
                name=f"(POSTPONE:{word.name})",
                type=WordType.PRIMITIVE,
                fn=lambda vm, w=captured: vm.current_def.body.append(w) if vm.current_def else None,
            )
            vm.current_def.body.append(compile_word)

    imm(vm, "POSTPONE", _postpone)

    def _body_here(vm: VM):
        if vm.current_def is None:
            vm.abort("BODY-HERE: not compiling")
            return
        vm.push(len(vm.current_def.body))

    prim(vm, "BODY-HERE", _body_here)

    def _body_comma(vm: VM):
        val = vm.must_pop()
        if vm.aborted:
            return
        if vm.current_def is None:
            vm.abort("BODY,: not compiling")
            return
        vm.current_def.body.append(Word(type=WordType.CONSTANT, data=val))

    prim(vm, "BODY,", _body_comma)

    def _body_store(vm: VM):
        pos = vm.must_pop()
        val = vm.must_pop()
        if vm.aborted:
            return
        if vm.current_def is None:
            vm.abort("BODY!: not compiling")
            return
        if pos < 0 or pos >= len(vm.current_def.body):
            vm.abort("BODY!: position out of range")
            return
        vm.current_def.body[pos].data = val

    prim(vm, "BODY!", _body_store)

    # ================================================================
    # Runtime words for DO/LOOP
    # ================================================================

    def _do_runtime(vm: VM):
        index = vm.must_pop()
        limit = vm.must_pop()
        if vm.aborted:
            return
        vm.rpush(limit)
        vm.rpush(index)

    prim(vm, "(DO)", _do_runtime)

    def _loop_runtime(vm: VM):
        index = vm.must_rpop()
        limit = vm.must_rpop()
        if vm.aborted:
            return
        index += 1
        if index < limit:
            vm.rpush(limit)
            vm.rpush(index)
            vm.push(1)  # continue
        else:
            vm.push(0)  # done

    prim(vm, "(LOOP)", _loop_runtime)

    def _plus_loop_runtime(vm: VM):
        step = vm.must_pop()
        index = vm.must_rpop()
        limit = vm.must_rpop()
        if vm.aborted:
            return
        index += step
        if (step > 0 and index < limit) or (step < 0 and index > limit):
            vm.rpush(limit)
            vm.rpush(index)
            vm.push(1)
        else:
            vm.push(0)

    prim(vm, "(+LOOP)", _plus_loop_runtime)

    # J — outer loop counter
    def _j(vm: VM):
        if len(vm.return_stack) < 3:
            vm.abort("J: return stack too shallow")
            return
        vm.push(vm.return_stack[-3])

    prim(vm, "J", _j)

    # ================================================================
    # Comments (IMMEDIATE)
    # ================================================================

    def _backslash(vm: VM):
        # Skip rest of line
        vm.input_pos = len(vm.input_buffer)

    imm(vm, "\\", _backslash)

    def _paren(vm: VM):
        vm.parse_until(")")

    imm(vm, "(", _paren)

    # ================================================================
    # System
    # ================================================================

    def _words(vm: VM):
        words = vm.word_list()
        for index, name in enumerate(words):
            if index > 0:
                vm.write_string(" ")
            vm.write_string(name)
        vm.write_string("\n")

    prim(vm, "WORDS", _words)

    def _see(vm: VM):
        name, ok = vm.next_token()
        if not ok:
            vm.abort("SEE expects a word name")
            return
        word = vm.find_word(name.upper())
        if word is None:
            vm.abort(f"{name} not found")
            return
        if word.type == WordType.PRIMITIVE:
            vm.write_string(f"{word.name} is a primitive\n")
        elif word.type == WordType.COMPILED:
            vm.write_string(f": {word.name} ")
            for token in word.body_raw:
                vm.write_string(token.text + " ")
            vm.write_string(";\n")
        elif word.type == WordType.VARIABLE:
            vm.write_string(f"VARIABLE {word.name} (addr={word.data})\n")
        elif word.type == WordType.CONSTANT:
            vm.write_string(f"{word.data} CONSTANT {word.name}\n")

    prim(vm, "SEE", _see)

    def _dot_stack(vm: VM):
        vm.write_string(f"<{len(vm.stack)}> ")
        for val in vm.stack:
            vm.write_string(f"{val} ")
        vm.write_string("\n")

    prim(vm, ".STACK", _dot_stack)

    # RECURSE — compile a reference to the word being defined (IMMEDIATE)
    def _recurse(vm: VM):
        if not vm.compiling or vm.current_def is None:
            vm.abort("RECURSE only in compile mode")
            return
        vm.current_def.body.append(vm.current_def)

    imm(vm, "RECURSE", _recurse)
