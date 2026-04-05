"""uc-forth main entry point -- 1:1 port from Go main.go."""

import argparse
import logging
import os
import signal
import sys
import threading

from uc_forth import VM, register_all
from uc_forth.session import SessionManager
from server.server import ForthServer


def load_core(vm: VM) -> None:
    """Load core.fth and init.fth line by line, skipping comments."""
    base_dir = os.path.dirname(__file__)

    # Load core.fth first
    core_path = os.path.join(base_dir, "core", "core.fth")
    if not os.path.isfile(core_path):
        print(f"Warning: core.fth not found at {core_path}", file=sys.stderr)
        return

    with open(core_path, "r") as fh:
        lines = fh.readlines()

    loaded = 0
    for line in lines:
        line = line.strip()
        if not line or line.startswith("\\"):
            continue
        result = vm.eval(line)
        if result.startswith("Error:"):
            print(f"core.fth: {result} (line: {line})", file=sys.stderr)
        else:
            loaded += 1

    # Load init.fth to activate all modules
    init_path = os.path.join(base_dir, "core", "init.fth")
    if os.path.isfile(init_path):
        with open(init_path, "r") as fh:
            init_lines = fh.readlines()

        for line in init_lines:
            line = line.strip()
            if not line or line.startswith("\\"):
                continue
            result = vm.eval(line)
            if result.startswith("Error:"):
                print(f"init.fth: {result} (line: {line})", file=sys.stderr)

    print(f"uc-forth v0.1 -- loaded {loaded} core definitions")


def run_repl(vm: VM) -> None:
    """Interactive REPL with slash commands."""
    try:
        line = ""
        sys.stdout.write("> ")
        sys.stdout.flush()

        for line in sys.stdin:
            line = line.rstrip("\n")
            cmd = line.strip().lower()

            if cmd in ("/quit", "/bye", "/exit"):
                print("Bye.")
                return

            if cmd == "/stack":
                stack = vm.stack_contents()
                sys.stdout.write(f"<{len(stack)}> ")
                for val in stack:
                    sys.stdout.write(f"{val} ")
                print()
                sys.stdout.write("> ")
                sys.stdout.flush()
                continue

            if cmd == "/clear":
                vm.stack.clear()
                print("Stack cleared.")
                sys.stdout.write("> ")
                sys.stdout.flush()
                continue

            if cmd == "/save":
                try:
                    vm.catalog_save("catalog.json")
                    print("Catalog saved to catalog.json")
                except Exception as exc:
                    print(f"Error saving: {exc}", file=sys.stderr)
                sys.stdout.write("> ")
                sys.stdout.flush()
                continue

            if not line:
                sys.stdout.write("> ")
                sys.stdout.flush()
                continue

            result = vm.eval(line)
            print(result)
            sys.stdout.write("> ")
            sys.stdout.flush()

    except EOFError:
        pass


def main() -> None:
    parser = argparse.ArgumentParser(description="uc-forth -- a Forth VM with HTTP API")
    parser.add_argument("--port", type=int, default=4000, help="HTTP server port")
    parser.add_argument("--repl", action="store_true", help="start interactive REPL")
    parser.add_argument("--no-server", action="store_true", help="disable HTTP server")
    parser.add_argument("--load", default="", help="load a catalog file on startup")
    parser.add_argument("--catalog", default="", help="catalog file path for auto-persistence")
    parser.add_argument("-v", action="store_true", help="verbose logging to stdout")
    args = parser.parse_args()

    # Create the Forth VM
    vm = VM()
    vm.verbose = args.v
    if args.v:
        logging.basicConfig(level=logging.INFO, format="%(asctime)s %(message)s")

    # Register kernel + populate modules
    register_all(vm)

    # Bootstrap core.fth + init.fth
    load_core(vm)

    # Enable catalog auto-persistence
    catalog_path = args.catalog
    if not catalog_path:
        home_dir = os.path.expanduser("~")
        catalog_path = os.path.join(home_dir, ".uc-forth", "catalog.json")

    if catalog_path:
        vm.enable_auto_save(catalog_path)

    # Signal handler for graceful shutdown
    def signal_handler(signum, frame):
        if vm.catalog_file:
            try:
                vm.catalog_save(vm.catalog_file)
            except Exception:
                pass
        sys.exit(0)

    signal.signal(signal.SIGINT, signal_handler)
    signal.signal(signal.SIGTERM, signal_handler)

    # Load catalog if specified
    if args.load:
        try:
            vm.catalog_load_file(args.load)
            print(f"Loaded catalog: {args.load}")
        except Exception as exc:
            print(f"Warning: could not load catalog {args.load}: {exc}", file=sys.stderr)

    # Start HTTP server in background thread
    if not args.no_server:
        session_manager = SessionManager(vm)
        web_root = None
        for candidate in [
            os.path.join(os.path.dirname(__file__), "..", "web"),
            os.path.join(os.path.dirname(__file__), "web"),
            "web", "../web",
        ]:
            if os.path.isdir(candidate):
                web_root = candidate
                break
        server = ForthServer(vm, session_manager, web_root=web_root)
        server_thread = threading.Thread(target=server.start, args=(args.port,), daemon=True)
        server_thread.start()

    # REPL mode
    if args.repl:
        run_repl(vm)
    elif not args.no_server:
        # Server mode without REPL -- block forever
        try:
            threading.Event().wait()
        except KeyboardInterrupt:
            pass


if __name__ == "__main__":
    main()
