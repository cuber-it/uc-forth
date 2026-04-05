"""uc-forth syscall primitives -- SYSCALL and SYSCALLS words plus register_syscall helper."""

from uc_forth.vm import VM, Word, WordType, CatalogEntry
from uc_forth.primitives import prim


def register_syscall(vm: VM, name: str, handler) -> None:
    """Register a named syscall handler on the VM."""
    vm.syscalls[name] = handler


def register_syscall_primitives(vm: VM) -> None:
    """Add SYSCALL and SYSCALLS words and their catalog entries."""

    # SYSCALL ( name-str -- ... ) -- dispatch a syscall by name
    def _syscall(vm: VM) -> None:
        idx = vm.must_pop()
        if vm.aborted:
            return
        name, ok = vm.get_string(idx)
        if not ok:
            vm.abort("SYSCALL: invalid string reference")
            return
        handler = vm.syscalls.get(name)
        if handler is None:
            vm.abort(f"unknown syscall: {name}")
            return
        handler(vm)

    prim(vm, "SYSCALL", _syscall)

    # SYSCALLS ( -- ) -- list all registered syscall names
    def _syscalls(vm: VM) -> None:
        names = sorted(vm.syscalls.keys())
        vm.write_string(" ".join(names))

    prim(vm, "SYSCALLS", _syscalls)

    # Catalog entries
    vm.set_catalog_entry(CatalogEntry(
        name="SYSCALL",
        stack="( name-str -- )",
        description="Dispatch a syscall by name. Pops a string index, looks up the handler, and calls it.",
        tags=["builtin", "syscall"],
    ))
    vm.set_catalog_entry(CatalogEntry(
        name="SYSCALLS",
        stack="( -- )",
        description="List all registered syscall names to output.",
        tags=["builtin", "syscall"],
    ))
