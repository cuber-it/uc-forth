"""uc-forth — A Forth-based knowledge and execution kernel."""

__version__ = "0.1.0"

import os

from .vm import VM, Word, WordType, Token, CatalogEntry, CatalogVersion, Fact
from .engine import Engine
from .primitives import register_primitives
from .os_primitives import register_core_os_primitives
from .syscall import register_syscall_primitives
from .require import register_require_primitives
from .builtins_catalog import register_builtin_catalog
from .modules import register_modules

# Must import catalog to ensure methods are patched onto VM
import uc_forth.catalog  # noqa: F401


def register_kernel(vm: VM) -> None:
    """Register only the minimum kernel primitives and populate the module dict."""
    register_primitives(vm)
    register_core_os_primitives(vm)
    register_syscall_primitives(vm)
    register_require_primitives(vm)
    register_builtin_catalog(vm)
    register_modules(vm)


def register_all(vm: VM) -> None:
    """Register kernel primitives, populate modules, and load ALL modules."""
    register_kernel(vm)
    for module_name, loader in vm.modules.items():
        module_key = f"module:{module_name}"
        if module_key not in vm.loaded_files:
            loader(vm)
            vm.loaded_files[module_key] = True


def load_core(vm: VM) -> int:
    """Load core.fth and init.fth. Returns number of loaded definitions."""
    loaded = 0
    for filename in ("core.fth", "init.fth"):
        # Search in multiple locations
        candidates = [
            os.path.join(os.path.dirname(__file__), "..", "..", "core", filename),
            os.path.join(os.path.dirname(__file__), "core", filename),
            os.path.join("core", filename),
        ]
        for path in candidates:
            if os.path.isfile(path):
                with open(path) as fh:
                    for line in fh:
                        line = line.strip()
                        if not line or line.startswith("\\"):
                            continue
                        result = vm.eval(line)
                        if not result.startswith("Error:"):
                            loaded += 1
                break
    return loaded


def create_vm() -> VM:
    """Create a fully initialized VM with all primitives and core.fth loaded."""
    vm = VM()
    register_all(vm)
    loaded = load_core(vm)
    return vm


__all__ = [
    "VM", "Word", "WordType", "Token",
    "CatalogEntry", "CatalogVersion", "Fact",
    "Engine",
    "register_kernel", "register_all", "load_core", "create_vm",
    "__version__",
]
