"""Catalog introspection primitives -- ported from Go catalog_primitives.go."""

from uc_forth.vm import VM, CatalogEntry, Word, WordType
from uc_forth.primitives import prim

# Must import catalog to ensure methods are patched onto VM
import uc_forth.catalog  # noqa: F401


def format_catalog_entry(entry: CatalogEntry) -> str:
    """Format a catalog entry for display."""
    parts = [f"Name: {entry.name}"]

    word_type = "compiled" if entry.code else "primitive"
    parts.append(f"Type: {word_type}")

    if entry.stack:
        parts.append(f"Stack: {entry.stack}")
    if entry.description:
        parts.append(f"Description: {entry.description}")
    if entry.tags:
        parts.append(f"Tags: {', '.join(entry.tags)}")
    if entry.author:
        parts.append(f"Author: {entry.author}")

    return "\n".join(parts) + "\n"


def register_catalog_primitives(vm: VM) -> None:
    """Add catalog introspection words and their catalog entries to the VM."""

    # CAN? ( search-str -- result-str )
    def _can(vm: VM) -> None:
        idx = vm.must_pop()
        if vm.aborted:
            return
        search, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return

        results = vm.search_fuzzy(search)
        names = [entry.name for entry in results]
        vm.push(vm.store_string("\n".join(names)))

    prim(vm, "CAN?", _can)

    # CAN-TAG? ( tag-str -- result-str )
    def _can_tag(vm: VM) -> None:
        idx = vm.must_pop()
        if vm.aborted:
            return
        tag, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return

        results = vm.search_by_tag(tag)
        names = [entry.name for entry in results]
        vm.push(vm.store_string("\n".join(names)))

    prim(vm, "CAN-TAG?", _can_tag)

    # ABOUT ( name-str -- )
    def _about(vm: VM) -> None:
        idx = vm.must_pop()
        if vm.aborted:
            return
        name, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return

        entry = vm.get_catalog_entry(name)
        if entry is None:
            vm.abort(f"no catalog entry for {name}")
            return

        vm.write_string(format_catalog_entry(entry))

    prim(vm, "ABOUT", _about)

    # ABOUT>STR ( name-str -- info-str )
    def _about_str(vm: VM) -> None:
        idx = vm.must_pop()
        if vm.aborted:
            return
        name, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return

        entry = vm.get_catalog_entry(name)
        if entry is None:
            vm.abort(f"no catalog entry for {name}")
            return

        vm.push(vm.store_string(format_catalog_entry(entry)))

    prim(vm, "ABOUT>STR", _about_str)

    # WORD-COUNT ( -- n )
    def _word_count(vm: VM) -> None:
        entries = vm.all_catalog_entries()
        vm.push(len(entries))

    prim(vm, "WORD-COUNT", _word_count)

    # WORD-VERSION ( name-str -- n )
    def _word_version(vm: VM) -> None:
        idx = vm.must_pop()
        if vm.aborted:
            return
        name, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return

        entry = vm.get_catalog_entry(name)
        if entry is None:
            vm.abort(f"no catalog entry for {name}")
            return

        vm.push(entry.version)

    prim(vm, "WORD-VERSION", _word_version)

    # Catalog entries
    entries = {
        "CAN?":         ("( search-str -- result-str )", "Search catalog by tag or name substring, returns matching word names"),
        "CAN-TAG?":     ("( tag-str -- result-str )", "Search catalog by tag only"),
        "ABOUT":        ("( name-str -- )", "Print catalog info for a word"),
        "ABOUT>STR":    ("( name-str -- info-str )", "Return catalog info for a word as string"),
        "WORD-COUNT":   ("( -- n )", "Number of catalog entries"),
        "WORD-VERSION": ("( name-str -- n )", "Get version number of a catalog entry"),
    }

    for name, (stack, description) in entries.items():
        vm.set_catalog_entry(CatalogEntry(
            name=name,
            stack=stack,
            description=description,
            tags=["builtin", "catalog"],
        ))
