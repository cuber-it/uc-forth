"""JSON manipulation primitives -- ported from Go json_primitives.go."""

import json

from uc_forth.vm import VM, CatalogEntry
from uc_forth.primitives import prim

# Must import catalog to ensure methods are patched onto VM
import uc_forth.catalog  # noqa: F401


def json_value_to_string(val) -> str:
    """Convert a JSON value to its string representation."""
    if isinstance(val, str):
        return val
    if isinstance(val, bool):
        return "true" if val else "false"
    if isinstance(val, (int, float)):
        if isinstance(val, float) and val == int(val):
            return str(int(val))
        return str(val)
    if val is None:
        return "null"
    return json.dumps(val)


def detect_json_type(string: str) -> str:
    """Return the JSON type of a trimmed JSON string."""
    string = string.strip()
    if not string:
        return "null"
    first = string[0]
    if first == "{":
        return "object"
    if first == "[":
        return "array"
    if first == '"':
        return "string"
    if first in ("t", "f"):
        return "bool"
    if first == "n":
        return "null"
    return "number"


def register_json_primitives(vm: VM) -> None:
    """Add JSON manipulation words and their catalog entries to the VM."""

    # JSON-GET ( json-str key-str -- value-str )
    def _json_get(vm: VM) -> None:
        key_idx = vm.must_pop()
        json_idx = vm.must_pop()
        if vm.aborted:
            return
        json_str, ok1 = vm.get_string(json_idx)
        key, ok2 = vm.get_string(key_idx)
        if not ok1 or not ok2:
            vm.abort("invalid string reference")
            return
        try:
            obj = json.loads(json_str)
        except json.JSONDecodeError as exc:
            vm.abort(f"JSON-GET: {exc}")
            return
        if not isinstance(obj, dict):
            vm.abort("JSON-GET: not an object")
            return
        if key not in obj:
            vm.abort(f'JSON-GET: key "{key}" not found')
            return
        vm.push(vm.store_string(json_value_to_string(obj[key])))

    prim(vm, "JSON-GET", _json_get)

    # JSON-ARRAY-GET ( json-str index -- value-str )
    def _json_array_get(vm: VM) -> None:
        index = vm.must_pop()
        json_idx = vm.must_pop()
        if vm.aborted:
            return
        json_str, ok = vm.get_string(json_idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        try:
            arr = json.loads(json_str)
        except json.JSONDecodeError as exc:
            vm.abort(f"JSON-ARRAY-GET: {exc}")
            return
        if not isinstance(arr, list):
            vm.abort("JSON-ARRAY-GET: not an array")
            return
        if index < 0 or index >= len(arr):
            vm.abort(f"JSON-ARRAY-GET: index {index} out of range (len={len(arr)})")
            return
        vm.push(vm.store_string(json_value_to_string(arr[index])))

    prim(vm, "JSON-ARRAY-GET", _json_array_get)

    # JSON-KEYS ( json-str -- keys-str )
    def _json_keys(vm: VM) -> None:
        json_idx = vm.must_pop()
        if vm.aborted:
            return
        json_str, ok = vm.get_string(json_idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        try:
            obj = json.loads(json_str)
        except json.JSONDecodeError as exc:
            vm.abort(f"JSON-KEYS: {exc}")
            return
        if not isinstance(obj, dict):
            vm.abort("JSON-KEYS: not an object")
            return
        keys = sorted(obj.keys())
        vm.push(vm.store_string("\n".join(keys)))

    prim(vm, "JSON-KEYS", _json_keys)

    # JSON-TYPE ( json-str -- type-str )
    def _json_type(vm: VM) -> None:
        json_idx = vm.must_pop()
        if vm.aborted:
            return
        json_str, ok = vm.get_string(json_idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        json_str = json_str.strip()
        try:
            json.loads(json_str)
        except json.JSONDecodeError as exc:
            vm.abort(f"JSON-TYPE: {exc}")
            return
        type_name = detect_json_type(json_str)
        vm.push(vm.store_string(type_name))

    prim(vm, "JSON-TYPE", _json_type)

    # JSON-ARRAY-LEN ( json-str -- n )
    def _json_array_len(vm: VM) -> None:
        json_idx = vm.must_pop()
        if vm.aborted:
            return
        json_str, ok = vm.get_string(json_idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        try:
            arr = json.loads(json_str)
        except json.JSONDecodeError as exc:
            vm.abort(f"JSON-ARRAY-LEN: {exc}")
            return
        if not isinstance(arr, list):
            vm.abort("JSON-ARRAY-LEN: not an array")
            return
        vm.push(len(arr))

    prim(vm, "JSON-ARRAY-LEN", _json_array_len)

    # >JSON ( str -- str )
    def _to_json(vm: VM) -> None:
        idx = vm.must_pop()
        if vm.aborted:
            return
        string, ok = vm.get_string(idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        try:
            json.loads(string)
        except json.JSONDecodeError as exc:
            vm.abort(f">JSON: invalid JSON: {exc}")
            return
        vm.push(vm.store_string(string))

    prim(vm, ">JSON", _to_json)

    # --- JSON Builder ---

    # JSON{ ( -- ) start building a JSON object
    def _json_open(vm: VM) -> None:
        vm.json_builder.append({})

    prim(vm, "JSON{", _json_open)

    # J, ( key-str value-str -- ) add string key-value pair
    def _json_add_str(vm: VM) -> None:
        val_idx = vm.must_pop()
        key_idx = vm.must_pop()
        if vm.aborted:
            return
        key, ok1 = vm.get_string(key_idx)
        val, ok2 = vm.get_string(val_idx)
        if not ok1 or not ok2:
            vm.abort("invalid string reference")
            return
        if not vm.json_builder:
            vm.abort("J, without JSON{")
            return
        vm.json_builder[-1][key] = val

    prim(vm, "J,", _json_add_str)

    # JN, ( key-str n -- ) add string-number pair
    def _json_add_num(vm: VM) -> None:
        val = vm.must_pop()
        key_idx = vm.must_pop()
        if vm.aborted:
            return
        key, ok = vm.get_string(key_idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        if not vm.json_builder:
            vm.abort("JN, without JSON{")
            return
        vm.json_builder[-1][key] = val

    prim(vm, "JN,", _json_add_num)

    # JB, ( key-str flag -- ) add string-bool pair
    def _json_add_bool(vm: VM) -> None:
        val = vm.must_pop()
        key_idx = vm.must_pop()
        if vm.aborted:
            return
        key, ok = vm.get_string(key_idx)
        if not ok:
            vm.abort("invalid string reference")
            return
        if not vm.json_builder:
            vm.abort("JB, without JSON{")
            return
        vm.json_builder[-1][key] = (val != 0)

    prim(vm, "JB,", _json_add_bool)

    # JA, ( key-str values-str -- ) add string-array pair (newline-separated)
    def _json_add_arr(vm: VM) -> None:
        val_idx = vm.must_pop()
        key_idx = vm.must_pop()
        if vm.aborted:
            return
        key, ok1 = vm.get_string(key_idx)
        val, ok2 = vm.get_string(val_idx)
        if not ok1 or not ok2:
            vm.abort("invalid string reference")
            return
        if not vm.json_builder:
            vm.abort("JA, without JSON{")
            return
        vm.json_builder[-1][key] = val.split("\n")

    prim(vm, "JA,", _json_add_arr)

    # }JSON ( -- json-str ) finish building, push JSON string
    def _json_close(vm: VM) -> None:
        if not vm.json_builder:
            vm.abort("}JSON without JSON{")
            return
        obj = vm.json_builder.pop()
        vm.push(vm.store_string(json.dumps(obj, separators=(",", ":"))))

    prim(vm, "}JSON", _json_close)

    # Catalog entries
    entries = {
        "JSON-GET":       ("( json-str key-str -- value-str )", "Extract value from JSON object by key"),
        "JSON-ARRAY-GET": ("( json-str index -- value-str )", "Extract element from JSON array by index"),
        "JSON-KEYS":      ("( json-str -- keys-str )", "All keys from JSON object (newline-separated)"),
        "JSON-TYPE":      ("( json-str -- type-str )", "Returns type: string, number, array, object, bool, null"),
        "JSON-ARRAY-LEN": ("( json-str -- n )", "Length of JSON array"),
        ">JSON":          ("( str -- str )", "Validate string as JSON and return it"),
        "JSON{":          ("( -- )", "Start building a JSON object"),
        "J,":             ("( key-str value-str -- )", "Add string key-value pair to JSON object"),
        "JN,":            ("( key-str n -- )", "Add string-number pair to JSON object"),
        "JB,":            ("( key-str flag -- )", "Add string-boolean pair to JSON object"),
        "JA,":            ("( key-str values-str -- )", "Add string-array pair (newline-separated values)"),
        "}JSON":          ("( -- json-str )", "Finish JSON object, push as string"),
    }

    for name, (stack, description) in entries.items():
        vm.set_catalog_entry(CatalogEntry(
            name=name,
            stack=stack,
            description=description,
            tags=["builtin", "json"],
        ))
