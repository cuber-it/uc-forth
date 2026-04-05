"""uc-forth VM - Python port of the Go Forth virtual machine."""

from enum import IntEnum
from dataclasses import dataclass, field
from typing import Callable, Optional
import logging
import threading

logger = logging.getLogger("forth")


class WordType(IntEnum):
    PRIMITIVE = 0
    COMPILED = 1
    VARIABLE = 2
    CONSTANT = 3


@dataclass
class Word:
    name: str = ""
    type: WordType = WordType.PRIMITIVE
    fn: Optional[Callable] = None       # for primitives: fn(vm)
    body: list = field(default_factory=list)  # for compiled words: list of Word
    immediate: bool = False
    data: int = 0                        # for variables/constants
    hidden: bool = False
    body_raw: list = field(default_factory=list)  # list of Token, for SEE


@dataclass
class Token:
    text: str = ""
    is_word: bool = False
    word_ref: Optional[Word] = None
    literal: int = 0


@dataclass
class CatalogVersion:
    version: int = 0
    code: str = ""
    author: str = ""
    timestamp: str = ""


@dataclass
class CatalogEntry:
    name: str = ""
    code: str = ""
    stack: str = ""
    description: str = ""
    tags: list = field(default_factory=list)
    depends: list = field(default_factory=list)
    author: str = ""
    created: str = ""
    test_in: str = ""
    test_out: str = ""
    version: int = 0
    updated_at: str = ""
    history: list = field(default_factory=list)  # list of CatalogVersion


@dataclass
class Fact:
    subject: str = ""
    predicate: str = ""
    object: str = ""


class VM:
    """Forth virtual machine."""

    def __init__(self):
        self.stack: list[int] = []
        self.return_stack: list[int] = []
        self.dictionary: dict[str, Word] = {}
        self.word_order: list[str] = []
        self.catalog: dict[str, CatalogEntry] = {}
        self.compiling: bool = False
        self.current_def: Optional[Word] = None
        self.current_name: str = ""
        self.input_buffer: list[str] = []
        self.input_pos: int = 0
        self.output: str = ""
        self.base: int = 10
        self.memory: list[int] = [0] * 65536
        self.memory_ptr: int = 0
        self.strings: list[str] = []
        self.http_headers: dict[str, str] = {}
        self.search_paths: list[str] = [".", "./core/", "../core/"]
        self.loaded_files: dict[str, bool] = {}
        self.catalog_file: str = ""
        self.auto_save_enabled: bool = False
        self.facts: list[Fact] = []
        self.syscalls: dict[str, Callable] = {}
        self.modules: dict[str, Callable] = {}
        self.json_builder: list[dict] = []
        self.compile_start_pos: int = 0
        self.verbose: bool = False
        self._mu = threading.RLock()
        self.aborted: bool = False

    def log(self, msg: str, *args) -> None:
        """Print verbose log message if verbose mode is enabled."""
        if self.verbose:
            if args:
                msg = msg % args
            logger.info("[FORTH] %s", msg)

    # -- Stack operations --

    def push(self, val: int) -> None:
        self.stack.append(val)

    def pop(self) -> tuple[int, Optional[str]]:
        if not self.stack:
            return 0, "stack underflow"
        return self.stack.pop(), None

    def must_pop(self) -> int:
        val, err = self.pop()
        if err is not None:
            self.abort(err)
            return 0
        return val

    def peek(self) -> tuple[int, Optional[str]]:
        if not self.stack:
            return 0, "stack underflow"
        return self.stack[-1], None

    def rpush(self, val: int) -> None:
        self.return_stack.append(val)

    def rpop(self) -> tuple[int, Optional[str]]:
        if not self.return_stack:
            return 0, "return stack underflow"
        return self.return_stack.pop(), None

    def must_rpop(self) -> int:
        val, err = self.rpop()
        if err is not None:
            self.abort(err)
            return 0
        return val

    # -- Abort --

    def abort(self, msg: str) -> None:
        self.aborted = True
        self.output += f"Error: {msg}\n"
        self.compiling = False
        self.current_def = None

    # -- Dictionary --

    def define_word(self, word: Word) -> None:
        self.log("DEFINE: %s (type=%d)", word.name, word.type)
        with self._mu:
            if word.name not in self.dictionary:
                self.word_order.append(word.name)
            self.dictionary[word.name] = word

    def find_word(self, name: str) -> Optional[Word]:
        with self._mu:
            return self.dictionary.get(name.upper())

    # -- Output --

    def emit(self, ch: int) -> None:
        self.output += chr(ch)

    def write_string(self, string: str) -> None:
        self.output += string

    # -- Input parsing --

    def next_token(self) -> tuple[str, bool]:
        if self.input_pos >= len(self.input_buffer):
            return "", False
        token = self.input_buffer[self.input_pos]
        self.input_pos += 1
        return token, True

    def parse_until(self, delim: str) -> str:
        parts: list[str] = []
        while self.input_pos < len(self.input_buffer):
            token = self.input_buffer[self.input_pos]
            self.input_pos += 1
            if token == delim:
                break
            parts.append(token)
        return " ".join(parts)

    # -- String table (negative indices) --

    def store_string(self, string: str) -> int:
        with self._mu:
            idx = len(self.strings)
            self.strings.append(string)
            return -(idx + 1)

    def get_string(self, idx: int) -> tuple[str, bool]:
        with self._mu:
            if idx >= 0:
                return "", False
            real_idx = -(idx + 1)
            if real_idx < 0 or real_idx >= len(self.strings):
                return "", False
            return self.strings[real_idx], True

    # -- Tokenizer --

    @staticmethod
    def tokenize(input_str: str) -> list[str]:
        return input_str.split()

    # -- Eval (outer interpreter) --

    def eval(self, input_str: str) -> str:
        self.log("EVAL: %r", input_str)
        self.output = ""
        self.aborted = False
        self.input_buffer = self.tokenize(input_str)
        self.input_pos = 0

        while self.input_pos < len(self.input_buffer) and not self.aborted:
            token, ok = self.next_token()
            if not ok:
                break

            if self.compiling:
                self._compile_token(token)
            else:
                self._interpret_token(token)

        if not self.aborted and not self.compiling:
            self.output += " ok"

        result = self.output.strip()
        self.log("RESULT: %r  stack: %s", result, self.stack)
        return result

    # -- Interpret mode --

    def _interpret_token(self, token: str) -> None:
        upper = token.upper()

        word = self.find_word(upper)
        if word is not None:
            self.log("EXEC: %s  stack-before: %s", word.name, self.stack)
            self._execute_word(word)
            self.log("      %s  stack-after:  %s", word.name, self.stack)
            return

        num = self._parse_number(token)
        if num is not None:
            self.log("PUSH: %d  stack: %s", num, self.stack + [num])
            self.push(num)
            return

        self.abort(f"{token} ?")

    # -- Compile mode --

    def _compile_token(self, token: str) -> None:
        upper = token.upper()

        if upper == ";":
            self.compiling = False
            self.current_def.hidden = False
            self.define_word(self.current_def)

            # Auto-catalog: reconstruct source and save
            # Save/restore stack as safety net (auto-catalog side effects)
            saved_stack = self.stack[:]
            end_pos = self.input_pos
            if self.compile_start_pos >= 0 and end_pos <= len(self.input_buffer):
                source = " ".join(self.input_buffer[self.compile_start_pos:end_pos])
                name = self.current_def.name
                existing = self.catalog.get(name.upper())
                if existing is None:
                    entry = CatalogEntry(name=name, code=source, author="forth")
                    self.set_catalog_entry(entry)
                elif not existing.code:
                    existing.code = source
                    self.set_catalog_entry(existing)
            self.stack = saved_stack

            self.current_def = None
            return

        word = self.find_word(upper)
        if word is not None:
            if word.immediate:
                self._execute_word(word)
            else:
                self.current_def.body.append(word)
                self.current_def.body_raw.append(
                    Token(text=upper, is_word=True, word_ref=word)
                )
            return

        num = self._parse_number(token)
        if num is not None:
            lit_word = self.find_word("LIT")
            if lit_word is not None:
                self.current_def.body.append(lit_word)
                num_word = Word(
                    name=str(num), type=WordType.CONSTANT, data=num
                )
                self.current_def.body.append(num_word)
                self.current_def.body_raw.append(
                    Token(text=token, literal=num)
                )
            return

        self.abort(f"{token} ?")

    # -- Word execution --

    def _execute_word(self, word: Word) -> None:
        if word.type == WordType.PRIMITIVE:
            word.fn(self)
        elif word.type == WordType.COMPILED:
            self._execute_compiled(word)
        elif word.type == WordType.VARIABLE:
            self.push(word.data)
        elif word.type == WordType.CONSTANT:
            self.push(word.data)

    def _execute_compiled(self, word: Word) -> None:
        index = 0
        while index < len(word.body) and not self.aborted:
            current = word.body[index]

            if current.name == "EXIT":
                return

            if current.type == WordType.CONSTANT and index > 0:
                self.push(current.data)
                index += 1
                continue

            if current.name == "LIT":
                index += 1
                if index < len(word.body):
                    self.push(word.body[index].data)
                index += 1
                continue

            if current.name == "0BRANCH":
                index += 1
                if index < len(word.body):
                    offset = word.body[index].data
                    val = self.must_pop()
                    if self.aborted:
                        return
                    if val == 0:
                        index = offset
                    else:
                        index += 1
                continue

            if current.name == "BRANCH":
                index += 1
                if index < len(word.body):
                    index = word.body[index].data
                continue

            self._execute_word(current)
            index += 1

    # -- Number parsing --

    def _parse_number(self, token: str) -> Optional[int]:
        try:
            if self.base == 16:
                return int(token, 16)
            return int(token, 10)
        except ValueError:
            return None

    # -- Introspection --

    def stack_contents(self) -> list[int]:
        with self._mu:
            return list(self.stack)

    def set_catalog_entry(self, entry: CatalogEntry) -> None:
        key = entry.name.upper()
        self.catalog[key] = entry

    def word_list(self) -> list[str]:
        with self._mu:
            result = []
            for name in self.word_order:
                word = self.dictionary.get(name)
                if word is not None and not word.hidden:
                    result.append(name)
            return result
