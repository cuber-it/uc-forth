"""uc-forth HTTP server — 1:1 port from Go server/server.go + sse.go.

Uses only Python standard library (http.server). No Flask, no external deps.
"""

import json
import os
import queue
import re
import threading
from http.server import HTTPServer, BaseHTTPRequestHandler

from uc_forth.vm import VM, CatalogEntry, WordType
from uc_forth.session import SessionManager, eval_in_session

# Must import catalog to ensure methods are patched onto VM
import uc_forth.catalog  # noqa: F401


# ---------------------------------------------------------------------------
# SSE Hub — replaces Go channels with threading.Queue
# ---------------------------------------------------------------------------

class Hub:
    """Manages connected SSE clients and broadcasts events."""

    def __init__(self):
        self.clients: dict[queue.Queue, bool] = {}
        self._mu = threading.Lock()

    def register(self, client_queue: queue.Queue) -> None:
        with self._mu:
            self.clients[client_queue] = True

    def unregister(self, client_queue: queue.Queue) -> None:
        with self._mu:
            self.clients.pop(client_queue, None)

    def broadcast(self, event_type: str, data) -> None:
        try:
            payload = json.dumps(data)
        except (TypeError, ValueError):
            return

        msg = f"event: {event_type}\ndata: {payload}\n\n"

        with self._mu:
            for client_queue in list(self.clients):
                try:
                    client_queue.put_nowait(msg)
                except queue.Full:
                    # Client buffer full, skip this event
                    pass


# ---------------------------------------------------------------------------
# HTTP Request Handler
# ---------------------------------------------------------------------------

class ForthHandler(BaseHTTPRequestHandler):
    """Routes HTTP requests to the appropriate handler method."""

    # Silence default logging
    def log_message(self, format, *args):
        pass

    def _set_json_headers(self, status=200):
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Access-Control-Allow-Origin", "*")
        self.end_headers()

    def _respond_json(self, data, status=200):
        self._set_json_headers(status)
        body = json.dumps(data).encode("utf-8")
        self.wfile.write(body)

    def _http_error(self, msg: str, status: int):
        self._respond_json({"ok": False, "error": msg}, status)

    def _read_json_body(self):
        content_length = int(self.headers.get("Content-Length", 0))
        if content_length == 0:
            return None
        raw = self.rfile.read(content_length)
        return json.loads(raw)

    def _read_raw_body(self) -> bytes:
        content_length = int(self.headers.get("Content-Length", 0))
        if content_length == 0:
            return b""
        return self.rfile.read(content_length)

    # -- Routing --

    def do_GET(self):
        path = self.path.split("?")[0]

        if path == "/api/words":
            self._handle_words()
        elif path == "/api/catalog":
            self._handle_catalog_dump()
        elif path == "/api/stack":
            self._handle_stack()
        elif path == "/api/sessions":
            self._handle_session_list()
        elif path == "/api/events":
            self._handle_sse()
        elif path == "/api/verbose":
            self._handle_verbose_get()
        elif path == "/":
            self._handle_web_gui()
        else:
            # Pattern matching for parameterized routes
            match = re.match(r"^/api/word/([^/]+)/history$", path)
            if match:
                self._handle_word_history(match.group(1))
                return

            match = re.match(r"^/api/word/([^/]+)$", path)
            if match:
                self._handle_word_info(match.group(1))
                return

            match = re.match(r"^/api/session/([^/]+)/stack$", path)
            if match:
                self._handle_session_stack(match.group(1))
                return

            self._http_error("not found", 404)

    def do_POST(self):
        path = self.path.split("?")[0]

        if path == "/api/eval":
            self._handle_eval()
        elif path == "/api/define":
            self._handle_define()
        elif path == "/api/catalog/load":
            self._handle_catalog_load()
        elif path == "/api/reset":
            self._handle_reset()
        elif path == "/api/session":
            self._handle_session_create()
        elif path == "/api/verbose":
            self._handle_verbose_set()
        else:
            self._http_error("not found", 404)

    def do_PUT(self):
        path = self.path.split("?")[0]

        match = re.match(r"^/api/word/([^/]+)/meta$", path)
        if match:
            self._handle_word_meta(match.group(1))
            return

        self._http_error("not found", 404)

    def do_DELETE(self):
        path = self.path.split("?")[0]

        match = re.match(r"^/api/session/([^/]+)$", path)
        if match:
            self._handle_session_delete(match.group(1))
            return

        self._http_error("not found", 404)

    def do_OPTIONS(self):
        self.send_response(204)
        self.send_header("Access-Control-Allow-Origin", "*")
        self.send_header("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
        self.send_header("Access-Control-Allow-Headers", "Content-Type")
        self.end_headers()

    # -- Handlers --

    def _handle_eval(self):
        body = self._read_json_body()
        if body is None:
            self._http_error("invalid JSON", 400)
            return

        code = body.get("code", "")
        session_id = body.get("session_id", "")
        server = self.server.forth_server

        if session_id:
            session = server.session_manager.get_session(session_id)
            if session is None:
                self._http_error(f"session not found: {session_id}", 404)
                return
            output = eval_in_session(server.vm, session, code)
            stack = list(session.stack)
        else:
            output = server.vm.eval(code)
            stack = server.vm.stack_contents()

        ok = not output.startswith("Error:")
        self._respond_json({"output": output, "stack": stack, "ok": ok})

        server.hub.broadcast("stack", {"stack": stack, "depth": len(stack)})

    def _handle_words(self):
        server = self.server.forth_server

        # Check for ?tag= query parameter
        query_string = self.path.split("?", 1)[1] if "?" in self.path else ""
        params = {}
        for param in query_string.split("&"):
            if "=" in param:
                key, value = param.split("=", 1)
                params[key] = value

        tag = params.get("tag", "")
        if tag:
            entries = server.vm.search_by_tag(tag)
            result = []
            for entry in entries:
                result.append({
                    "name": entry.name,
                    "stack": entry.stack,
                    "description": entry.description,
                    "tags": entry.tags,
                })
            self._respond_json(result)
            return

        words = server.vm.word_list()
        self._respond_json({"words": words, "count": len(words)})

    def _handle_word_info(self, name: str):
        server = self.server.forth_server

        entry = server.vm.get_catalog_entry(name)
        word = server.vm.find_word(name.upper())

        if word is None and entry is None:
            self._http_error(f"word '{name}' not found", 404)
            return

        result = {
            "name": name.upper(),
            "exists": word is not None,
        }

        if word is not None:
            type_names = {
                WordType.PRIMITIVE: "primitive",
                WordType.COMPILED: "compiled",
                WordType.VARIABLE: "variable",
                WordType.CONSTANT: "constant",
            }
            result["type"] = type_names.get(word.type, "unknown")

        if entry is not None:
            result["catalog"] = {
                "name": entry.name,
                "stack": entry.stack,
                "description": entry.description,
                "tags": entry.tags,
            }
            if entry.code:
                result["catalog"]["code"] = entry.code
            if entry.author:
                result["catalog"]["author"] = entry.author

        self._respond_json(result)

    def _handle_define(self):
        body = self._read_json_body()
        if body is None:
            self._http_error("invalid JSON", 400)
            return

        code = body.get("code", "")
        server = self.server.forth_server

        # If code is provided, eval it to define the word
        output = ""
        if code:
            output = server.vm.eval(code)
            if output.startswith("Error:"):
                self._http_error(output, 400)
                return

        name = body.get("name", "")
        if name:
            entry = CatalogEntry(
                name=name.upper(),
                code=code,
                stack=body.get("stack", ""),
                description=body.get("description", ""),
                tags=body.get("tags", []),
                author=body.get("author", ""),
            )
            server.vm.set_catalog_entry(entry)

        self._respond_json({"ok": True, "output": output})

        server.hub.broadcast("words", {"defined": name})

    def _handle_catalog_dump(self):
        server = self.server.forth_server
        try:
            data = server.vm.catalog_dump()
        except Exception as exc:
            self._http_error(str(exc), 500)
            return

        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Access-Control-Allow-Origin", "*")
        self.end_headers()
        self.wfile.write(data)

    def _handle_catalog_load(self):
        server = self.server.forth_server
        data = self._read_raw_body()
        if not data:
            self._http_error("could not read body", 400)
            return

        try:
            server.vm.catalog_load(data)
        except Exception as exc:
            self._http_error(str(exc), 400)
            return

        self._respond_json({"ok": True, "message": "catalog loaded"})

    def _handle_stack(self):
        server = self.server.forth_server
        stack = server.vm.stack_contents()
        self._respond_json({"stack": stack, "depth": len(stack)})

    def _handle_reset(self):
        server = self.server.forth_server
        server.vm.stack.clear()
        self._respond_json({"ok": True, "message": "stack cleared"})

    def _handle_session_create(self):
        server = self.server.forth_server
        session = server.session_manager.create_session()
        self._respond_json({
            "id": session.session_id,
            "created_at": session.created_at,
        })

    def _handle_session_list(self):
        server = self.server.forth_server
        sessions = server.session_manager.list_session_details()
        result = []
        for session in sessions:
            result.append({
                "id": session.session_id,
                "stack_depth": len(session.stack),
                "created_at": session.created_at,
                "last_used": session.last_used,
            })
        self._respond_json({"sessions": result, "count": len(result)})

    def _handle_session_delete(self, session_id: str):
        server = self.server.forth_server
        if not server.session_manager.delete_session(session_id):
            self._http_error(f"session not found: {session_id}", 404)
            return
        self._respond_json({"ok": True, "message": f"session {session_id} deleted"})

    def _handle_session_stack(self, session_id: str):
        server = self.server.forth_server
        session = server.session_manager.get_session(session_id)
        if session is None:
            self._http_error(f"session not found: {session_id}", 404)
            return
        self._respond_json({
            "session_id": session.session_id,
            "stack": session.stack,
            "depth": len(session.stack),
        })

    def _handle_word_history(self, name: str):
        server = self.server.forth_server
        entry = server.vm.get_catalog_entry(name)
        if entry is None:
            self._http_error(f"word '{name}' not found in catalog", 404)
            return

        history = []
        for hist in entry.history:
            history.append({
                "version": hist.version,
                "code": hist.code,
                "author": hist.author,
                "timestamp": hist.timestamp,
            })

        self._respond_json({
            "name": entry.name,
            "current_version": entry.version,
            "created": entry.created,
            "updated_at": entry.updated_at,
            "history": history,
        })

    def _handle_sse(self):
        server = self.server.forth_server

        self.send_response(200)
        self.send_header("Content-Type", "text/event-stream")
        self.send_header("Cache-Control", "no-cache")
        self.send_header("Connection", "keep-alive")
        self.send_header("Access-Control-Allow-Origin", "*")
        self.end_headers()

        client_queue = queue.Queue(maxsize=64)
        server.hub.register(client_queue)

        try:
            # Send initial connection event
            self.wfile.write(b"event: connected\ndata: {}\n\n")
            self.wfile.flush()

            while True:
                try:
                    msg = client_queue.get(timeout=30)
                    self.wfile.write(msg.encode("utf-8"))
                    self.wfile.flush()
                except queue.Empty:
                    # Send keepalive comment
                    self.wfile.write(b": keepalive\n\n")
                    self.wfile.flush()
        except (BrokenPipeError, ConnectionResetError, OSError):
            pass
        finally:
            server.hub.unregister(client_queue)

    def _handle_word_meta(self, name):
        body = self._read_json_body()
        if body is None:
            self._http_error("invalid JSON", 400)
            return

        server = self.server.forth_server
        upper_name = name.upper()

        entry = server.vm.get_catalog_entry(upper_name)
        if entry is None:
            entry = CatalogEntry(name=upper_name)

        if body.get("stack"):
            entry.stack = body["stack"]
        if body.get("description"):
            entry.description = body["description"]
        if body.get("tags") is not None:
            entry.tags = body["tags"]
        if body.get("author"):
            entry.author = body["author"]

        server.vm.set_catalog_entry(entry)

        self._respond_json({
            "ok": True,
            "word": upper_name,
            "meta": {
                "name": entry.name,
                "stack": entry.stack,
                "description": entry.description,
                "tags": entry.tags,
                "author": entry.author,
            },
        })

    def _handle_verbose_get(self):
        server = self.server.forth_server
        self._respond_json({"verbose": server.vm.verbose})

    def _handle_verbose_set(self):
        body = self._read_json_body()
        if body is None:
            self._http_error("invalid JSON", 400)
            return
        import logging as _logging
        server = self.server.forth_server
        server.vm.verbose = bool(body.get("enabled", False))
        if server.vm.verbose:
            _logging.basicConfig(level=_logging.INFO, format="%(asctime)s %(message)s")
        self._respond_json({"ok": True, "verbose": server.vm.verbose})

    def _handle_web_gui(self):
        server = self.server.forth_server
        web_path = server.web_root
        if web_path is None:
            self._http_error("web GUI not available", 404)
            return

        index_path = os.path.join(web_path, "index.html")
        if not os.path.isfile(index_path):
            self._http_error("index.html not found", 404)
            return

        with open(index_path, "rb") as fh:
            content = fh.read()

        self.send_response(200)
        self.send_header("Content-Type", "text/html; charset=utf-8")
        self.send_header("Access-Control-Allow-Origin", "*")
        self.end_headers()
        self.wfile.write(content)


# ---------------------------------------------------------------------------
# ForthServer — wraps VM, SessionManager, Hub, and HTTPServer
# ---------------------------------------------------------------------------

class ForthServer:
    """HTTP server for uc-forth. 1:1 port of Go's server.Server."""

    def __init__(self, vm: VM, session_manager: SessionManager, web_root: str = None):
        self.vm = vm
        self.session_manager = session_manager
        self.hub = Hub()
        self.web_root = web_root
        self._httpd = None

    def start(self, port: int) -> None:
        """Start the HTTP server (blocking)."""
        self._httpd = HTTPServer(("", port), ForthHandler)
        self._httpd.forth_server = self
        print(f"uc-forth server listening on http://localhost:{port}")
        self._httpd.serve_forever()

    def stop(self) -> None:
        """Shut down the HTTP server."""
        if self._httpd is not None:
            self._httpd.shutdown()
