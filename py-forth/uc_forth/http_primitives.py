"""uc-forth HTTP primitives -- 1:1 port from Go http_primitives.go."""

import urllib.request
import urllib.error

from uc_forth.vm import VM, Word, WordType, CatalogEntry


def prim(vm: VM, name: str, fn) -> None:
    vm.define_word(Word(name=name, type=WordType.PRIMITIVE, fn=fn))


def bool_to_forth(flag: bool) -> int:
    return -1 if flag else 0


def _http_do(vm: VM, req: urllib.request.Request) -> tuple[str, int]:
    """Apply headers, execute request, clear headers, return body and status."""
    for name, value in vm.http_headers.items():
        req.add_header(name, value)

    try:
        with urllib.request.urlopen(req, timeout=30) as resp:
            body = resp.read().decode("utf-8", errors="replace")
            status = resp.status
    except urllib.error.HTTPError as exc:
        body = exc.read().decode("utf-8", errors="replace")
        status = exc.code
    except urllib.error.URLError as exc:
        vm.abort(f"{req.get_method()}: {exc}")
        return "", 0
    except OSError as exc:
        vm.abort(f"{req.get_method()}: {exc}")
        return "", 0

    vm.http_headers = {}
    return body, status


def register_http_primitives(vm: VM) -> None:
    """Register all HTTP words and their catalog entries on the VM."""

    # HTTP-GET ( url-str -- body-str status )
    def _http_get(vm: VM):
        url_idx = vm.must_pop()
        if vm.aborted:
            return
        url, ok = vm.get_string(url_idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        req = urllib.request.Request(url, method="GET")
        body, status = _http_do(vm, req)
        if vm.aborted:
            return
        vm.push(vm.store_string(body))
        vm.push(status)

    prim(vm, "HTTP-GET", _http_get)

    # HTTP-POST ( body-str url-str -- response-str status )
    def _http_post(vm: VM):
        url_idx = vm.must_pop()
        body_idx = vm.must_pop()
        if vm.aborted:
            return
        url, ok1 = vm.get_string(url_idx)
        req_body, ok2 = vm.get_string(body_idx)
        if not ok1 or not ok2:
            vm.abort("invalid string reference")
            return
        req = urllib.request.Request(
            url, data=req_body.encode("utf-8"), method="POST",
        )
        body, status = _http_do(vm, req)
        if vm.aborted:
            return
        vm.push(vm.store_string(body))
        vm.push(status)

    prim(vm, "HTTP-POST", _http_post)

    # HTTP-PUT ( body-str url-str -- response-str status )
    def _http_put(vm: VM):
        url_idx = vm.must_pop()
        body_idx = vm.must_pop()
        if vm.aborted:
            return
        url, ok1 = vm.get_string(url_idx)
        req_body, ok2 = vm.get_string(body_idx)
        if not ok1 or not ok2:
            vm.abort("invalid string reference")
            return
        req = urllib.request.Request(
            url, data=req_body.encode("utf-8"), method="PUT",
        )
        body, status = _http_do(vm, req)
        if vm.aborted:
            return
        vm.push(vm.store_string(body))
        vm.push(status)

    prim(vm, "HTTP-PUT", _http_put)

    # HTTP-DELETE ( url-str -- response-str status )
    def _http_delete(vm: VM):
        url_idx = vm.must_pop()
        if vm.aborted:
            return
        url, ok = vm.get_string(url_idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        req = urllib.request.Request(url, method="DELETE")
        body, status = _http_do(vm, req)
        if vm.aborted:
            return
        vm.push(vm.store_string(body))
        vm.push(status)

    prim(vm, "HTTP-DELETE", _http_delete)

    # HTTP-HEADER! ( value-str name-str -- )
    def _http_header_store(vm: VM):
        name_idx = vm.must_pop()
        value_idx = vm.must_pop()
        if vm.aborted:
            return
        name, ok1 = vm.get_string(name_idx)
        value, ok2 = vm.get_string(value_idx)
        if not ok1 or not ok2:
            vm.abort("invalid string reference")
            return
        vm.http_headers[name] = value

    prim(vm, "HTTP-HEADER!", _http_header_store)

    # HTTP-HEADERS-CLEAR ( -- )
    def _http_headers_clear(vm: VM):
        vm.http_headers = {}

    prim(vm, "HTTP-HEADERS-CLEAR", _http_headers_clear)

    # Catalog entries
    entries = {
        "HTTP-GET":           ("( url -- body status )", "HTTP GET request, returns body and status code"),
        "HTTP-POST":          ("( body url -- response status )", "HTTP POST request with body"),
        "HTTP-PUT":           ("( body url -- response status )", "HTTP PUT request with body"),
        "HTTP-DELETE":        ("( url -- response status )", "HTTP DELETE request"),
        "HTTP-HEADER!":       ("( value name -- )", "Set a header for the next HTTP request"),
        "HTTP-HEADERS-CLEAR": ("( -- )", "Clear all HTTP headers"),
    }

    for name, info in entries.items():
        vm.set_catalog_entry(CatalogEntry(
            name=name,
            stack=info[0],
            description=info[1],
            tags=["builtin", "http"],
        ))
