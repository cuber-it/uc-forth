"""uc-forth CLI entry point — usable via `python -m uc_forth` or `uc-forth` after pip install."""

import argparse
import logging
import os
import signal
import sys

from . import VM, register_all
from .catalog import enable_auto_save
from .session import SessionManager


def load_core(vm: VM) -> None:
    """Load core.fth bootstrap file."""
    # Look for core.fth in multiple locations
    search = [
        os.path.join(os.path.dirname(__file__), "..", "..", "core", "core.fth"),
        os.path.join(os.path.dirname(__file__), "core.fth"),
        os.path.join("core", "core.fth"),
        "core.fth",
    ]

    core_path = None
    for path in search:
        if os.path.isfile(path):
            core_path = path
            break

    if core_path is None:
        print("Warning: core.fth not found", file=sys.stderr)
        return

    loaded = 0
    with open(core_path) as fh:
        for line in fh:
            line = line.strip()
            if not line or line.startswith("\\"):
                continue
            result = vm.eval(line)
            if result.startswith("Error:"):
                print(f"core.fth: {result} (line: {line})", file=sys.stderr)
            else:
                loaded += 1

    print(f"uc-forth v0.1 -- loaded {loaded} core definitions")


def run_repl(vm: VM) -> None:
    """Interactive REPL."""
    try:
        while True:
            try:
                line = input("> ")
            except EOFError:
                break

            cmd = line.strip().lower()
            if cmd in ("/quit", "/bye", "/exit"):
                print("Bye.")
                break
            elif cmd == "/stack":
                stack = vm.stack_contents()
                print(f"<{len(stack)}> " + " ".join(str(v) for v in stack))
                continue
            elif cmd == "/clear":
                vm.stack.clear()
                print("Stack cleared.")
                continue
            elif cmd == "/save":
                from .catalog import catalog_save
                catalog_save(vm, "catalog.json")
                print("Catalog saved to catalog.json")
                continue

            if not line:
                continue

            result = vm.eval(line)
            print(result)
    except KeyboardInterrupt:
        print("\nBye.")


def main() -> None:
    parser = argparse.ArgumentParser(description="uc-forth — Forth-based knowledge kernel")
    parser.add_argument("--port", type=int, default=4000, help="HTTP server port")
    parser.add_argument("--repl", action="store_true", help="start interactive REPL")
    parser.add_argument("--no-server", action="store_true", help="disable HTTP server")
    parser.add_argument("--load", default="", help="load a catalog file on startup")
    parser.add_argument("--catalog", default="", help="catalog file path for auto-persistence")
    parser.add_argument("-v", action="store_true", help="verbose logging to stdout")
    args = parser.parse_args()

    # Create VM
    vm = VM()
    vm.verbose = args.v
    if args.v:
        logging.basicConfig(level=logging.INFO, format="%(asctime)s %(message)s")

    # Register all
    register_all(vm)

    # Load core.fth
    load_core(vm)

    # Load catalog if specified
    if args.load:
        from .catalog import catalog_load_file
        try:
            catalog_load_file(vm, args.load)
            print(f"Loaded catalog: {args.load}")
        except Exception as exc:
            print(f"Warning: could not load catalog {args.load}: {exc}", file=sys.stderr)

    # Auto-save
    catalog_path = args.catalog
    if not catalog_path:
        home = os.path.expanduser("~")
        catalog_path = os.path.join(home, ".uc-forth", "catalog.json")
    enable_auto_save(vm, catalog_path)

    # Signal handler
    def shutdown(signum, frame):
        from .catalog import catalog_save
        if vm.catalog_file:
            catalog_save(vm, vm.catalog_file)
        sys.exit(0)

    signal.signal(signal.SIGINT, shutdown)
    signal.signal(signal.SIGTERM, shutdown)

    # Server
    if not args.no_server:
        from .server_adapter import start_server_thread
        start_server_thread(vm, args.port)

    # REPL
    if args.repl:
        run_repl(vm)
    elif not args.no_server:
        # Block forever
        import threading
        threading.Event().wait()


if __name__ == "__main__":
    main()
