"""Engine — unified facade for uc-forth.

Consistent API across all uc-* packages:

    from uc_forth import Engine
    engine = Engine()
    engine.eval("1 2 + .")

The Engine wraps the VM and provides the same interface pattern
as uc-prolog.Engine and go-md-vault.Engine.
"""

from pathlib import Path
from typing import Optional

from .vm import VM


class Engine:
    """Unified facade for the uc-forth interpreter.

    Wraps the VM with a consistent API matching uc-prolog and go-md-vault.
    The full VM API remains accessible via engine.vm for power users.
    """

    def __init__(self, *, verbose: bool = False, bootstrap: bool = True):
        """Create a new uc-forth engine.

        Args:
            verbose: Enable verbose logging.
            bootstrap: Load primitives and core.fth (default True).
        """
        self.vm = VM()
        self.vm.verbose = verbose
        self.catalog_file: Optional[str] = None

        if bootstrap:
            from . import register_all, load_core
            register_all(self.vm)
            load_core(self.vm)

    def eval(self, code: str) -> str:
        """Evaluate Forth code and return the output string."""
        return self.vm.eval(code)

    def load(self, content: str) -> str:
        """Load multi-line Forth code. Returns combined output."""
        results = []
        for line in content.split("\n"):
            line = line.strip()
            if not line or line.startswith("\\"):
                continue
            result = self.vm.eval(line)
            if result and not result.endswith(" ok"):
                results.append(result)
        return "\n".join(results)

    def load_file(self, path: str) -> str:
        """Load a Forth source file."""
        content = Path(path).read_text()
        return self.load(content)

    def listing(self) -> str:
        """List all user-defined compiled words (matching Go behavior)."""
        from .vm import WordType
        words = []
        for name in self.vm.word_order:
            word = self.vm.dictionary.get(name)
            if word and not word.hidden and word.type == WordType.COMPILED:
                words.append(name)
        return " ".join(words)

    def stack_contents(self) -> list[int]:
        """Return current stack contents."""
        return self.vm.stack_contents()

    def save_db(self, path: str) -> None:
        """Save the catalog to a file."""
        from .catalog import catalog_save
        catalog_save(self.vm, path)

    def load_db(self, path: str) -> None:
        """Load a catalog from a file."""
        from .catalog import catalog_load_file
        catalog_load_file(self.vm, path)

    def define(self, name: str, code: str, **meta) -> str:
        """Define a new word with optional catalog metadata."""
        result = self.vm.eval(code)
        if meta:
            from .vm import CatalogEntry
            entry = CatalogEntry(
                name=name,
                code=code,
                stack=meta.get("stack", ""),
                description=meta.get("description", ""),
                tags=meta.get("tags", []),
                author=meta.get("author", ""),
            )
            self.vm.set_catalog_entry(entry)
        return result
