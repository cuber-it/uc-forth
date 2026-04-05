"""uc-forth time module -- TIMESTAMP, TIMESTAMP-MS, SLEEP-MS, DATE, TIME, DATETIME."""

import time

from uc_forth.vm import VM, Word, WordType, CatalogEntry


def prim(vm: VM, name: str, fn) -> None:
    vm.define_word(Word(name=name, type=WordType.PRIMITIVE, fn=fn))


def register_time_primitives(vm: VM) -> None:
    """Register time module words and their catalog entries."""

    # TIMESTAMP ( -- n )
    def _timestamp(vm: VM):
        vm.push(int(time.time()))

    prim(vm, "TIMESTAMP", _timestamp)

    # TIMESTAMP-MS ( -- n )
    def _timestamp_ms(vm: VM):
        vm.push(int(time.time() * 1000))

    prim(vm, "TIMESTAMP-MS", _timestamp_ms)

    # SLEEP-MS ( ms -- )
    def _sleep_ms(vm: VM):
        ms = vm.must_pop()
        if vm.aborted:
            return
        time.sleep(ms / 1000.0)

    prim(vm, "SLEEP-MS", _sleep_ms)

    # DATE ( -- string-idx )
    def _date(vm: VM):
        vm.push(vm.store_string(time.strftime("%Y-%m-%d")))

    prim(vm, "DATE", _date)

    # TIME ( -- string-idx )
    def _time(vm: VM):
        vm.push(vm.store_string(time.strftime("%H:%M:%S")))

    prim(vm, "TIME", _time)

    # DATETIME ( -- string-idx )
    def _datetime(vm: VM):
        vm.push(vm.store_string(time.strftime("%Y-%m-%d %H:%M:%S")))

    prim(vm, "DATETIME", _datetime)

    # Catalog entries
    entries = {
        "TIMESTAMP":    ("( -- n )", "Current Unix timestamp (seconds)"),
        "TIMESTAMP-MS": ("( -- n )", "Current Unix timestamp (milliseconds)"),
        "SLEEP-MS":     ("( ms -- )", "Sleep for n milliseconds"),
        "DATE":         ("( -- str )", "Current date as YYYY-MM-DD"),
        "TIME":         ("( -- str )", "Current time as HH:MM:SS"),
        "DATETIME":     ("( -- str )", "Current date and time"),
    }

    for name, info in entries.items():
        vm.set_catalog_entry(CatalogEntry(
            name=name,
            stack=info[0],
            description=info[1],
            tags=["builtin", "time"],
        ))
