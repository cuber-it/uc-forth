"""uc-forth fs-extra module -- FILE-APPEND, FILE-EXISTS?, FILE-SIZE, FILE-DELETE, DIR-LIST, MKDIR, CWD, GLOB."""

import glob as glob_mod
import os

from uc_forth.vm import VM, Word, WordType, CatalogEntry


def prim(vm: VM, name: str, fn) -> None:
    vm.define_word(Word(name=name, type=WordType.PRIMITIVE, fn=fn))


def bool_to_forth(flag: bool) -> int:
    return -1 if flag else 0


def register_fs_extra_primitives(vm: VM) -> None:
    """Register fs-extra module words and their catalog entries."""

    # FILE-APPEND ( content-idx filename-idx -- )
    def _file_append(vm: VM):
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
            with open(filename, "a") as fh:
                fh.write(content)
        except OSError as exc:
            vm.abort(f"FILE-APPEND: {exc}")

    prim(vm, "FILE-APPEND", _file_append)

    # FILE-EXISTS? ( filename-idx -- flag )
    def _file_exists(vm: VM):
        idx = vm.must_pop()
        if vm.aborted:
            return
        filename, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        vm.push(bool_to_forth(os.path.exists(filename)))

    prim(vm, "FILE-EXISTS?", _file_exists)

    # FILE-SIZE ( filename-idx -- size )
    def _file_size(vm: VM):
        idx = vm.must_pop()
        if vm.aborted:
            return
        filename, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        try:
            info = os.stat(filename)
        except OSError as exc:
            vm.abort(f"FILE-SIZE: {exc}")
            return
        vm.push(info.st_size)

    prim(vm, "FILE-SIZE", _file_size)

    # FILE-DELETE ( filename-idx -- )
    def _file_delete(vm: VM):
        idx = vm.must_pop()
        if vm.aborted:
            return
        filename, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        try:
            os.remove(filename)
        except OSError as exc:
            vm.abort(f"FILE-DELETE: {exc}")

    prim(vm, "FILE-DELETE", _file_delete)

    # DIR-LIST ( path-idx -- string-idx )
    def _dir_list(vm: VM):
        idx = vm.must_pop()
        if vm.aborted:
            return
        dir_path, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        try:
            entries = sorted(os.listdir(dir_path))
        except OSError as exc:
            vm.abort(f"DIR-LIST: {exc}")
            return
        vm.push(vm.store_string("\n".join(entries)))

    prim(vm, "DIR-LIST", _dir_list)

    # MKDIR ( path-idx -- )
    def _mkdir(vm: VM):
        idx = vm.must_pop()
        if vm.aborted:
            return
        dir_path, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        try:
            os.makedirs(dir_path, exist_ok=True)
        except OSError as exc:
            vm.abort(f"MKDIR: {exc}")

    prim(vm, "MKDIR", _mkdir)

    # CWD ( -- string-idx )
    def _cwd(vm: VM):
        try:
            cwd = os.getcwd()
        except OSError as exc:
            vm.abort(f"CWD: {exc}")
            return
        vm.push(vm.store_string(cwd))

    prim(vm, "CWD", _cwd)

    # GLOB ( pattern-idx -- string-idx )
    def _glob(vm: VM):
        idx = vm.must_pop()
        if vm.aborted:
            return
        pattern, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        matches = glob_mod.glob(pattern)
        vm.push(vm.store_string("\n".join(matches)))

    prim(vm, "GLOB", _glob)

    # Catalog entries
    entries = {
        "FILE-APPEND":  ("( content filename -- )", "Append string to file"),
        "FILE-EXISTS?": ("( filename -- flag )", "Check if file exists"),
        "FILE-SIZE":    ("( filename -- n )", "File size in bytes"),
        "FILE-DELETE":  ("( filename -- )", "Delete a file"),
        "DIR-LIST":     ("( path -- listing )", "List directory entries (newline separated)"),
        "MKDIR":        ("( path -- )", "Create directory (recursive)"),
        "CWD":          ("( -- path )", "Current working directory"),
        "GLOB":         ("( pattern -- matches )", "Glob file pattern (newline separated)"),
    }

    for name, info in entries.items():
        vm.set_catalog_entry(CatalogEntry(
            name=name,
            stack=info[0],
            description=info[1],
            tags=["builtin", "fs"],
        ))
