"""uc-forth env module -- ENV, ENV!."""

import os

from uc_forth.vm import VM, Word, WordType, CatalogEntry


def prim(vm: VM, name: str, fn) -> None:
    vm.define_word(Word(name=name, type=WordType.PRIMITIVE, fn=fn))


def register_env_primitives(vm: VM) -> None:
    """Register env module words and their catalog entries."""

    # ENV ( name-idx -- string-idx )
    def _env(vm: VM):
        idx = vm.must_pop()
        if vm.aborted:
            return
        name, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        vm.push(vm.store_string(os.environ.get(name, "")))

    prim(vm, "ENV", _env)

    # ENV! ( value-idx name-idx -- )
    def _env_store(vm: VM):
        name_idx = vm.must_pop()
        value_idx = vm.must_pop()
        if vm.aborted:
            return
        name, ok1 = vm.get_string(name_idx)
        value, ok2 = vm.get_string(value_idx)
        if not ok1 or not ok2:
            vm.abort("invalid string reference")
            return
        os.environ[name] = value

    prim(vm, "ENV!", _env_store)

    # Catalog entries
    entries = {
        "ENV":  ("( name -- value )", "Get environment variable"),
        "ENV!": ("( value name -- )", "Set environment variable"),
    }

    for name, info in entries.items():
        vm.set_catalog_entry(CatalogEntry(
            name=name,
            stack=info[0],
            description=info[1],
            tags=["builtin", "env"],
        ))
