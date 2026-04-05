# uc-forth

A Forth interpreter implemented in Go and Python. Embeddable scripting engine with module system, catalog, REST API, and interactive REPL. Zero external dependencies.

## Implementations

| | Go | Python |
|---|---|---|
| Directory | [`go-forth/`](go-forth/) | [`py-forth/`](py-forth/) |
| Install | `go build -o uc-forth .` | `pip install uc-forth` |
| Run | `./uc-forth --repl` | `python3 -m uc_forth --repl` |
| Embed | `import "github.com/cuber-it/uc-forth/go-forth/forth"` | `from uc_forth import create_vm` |
| Binary | Single static binary | Pure Python, no C extensions |

Both implementations share the same Forth vocabularies (`core/`) and pass the same test suite (`tests/`).

## Quick Start

```forth
: SQUARE DUP * ;
5 SQUARE .          \ 25
: FACTORIAL DUP 1 > IF DUP 1 - RECURSE * ELSE DROP 1 THEN ;
6 FACTORIAL .       \ 720
```

## Architecture

```
uc-forth/
  core/                  shared Forth vocabularies
    core.fth             bootstrap: stack, arithmetic, control flow
    init.fth             loads standard modules (http, json, ...)
  tests/                 shared E2E test suite (Hayes T{ -> }T format)
    harness.fth          test harness
    core.fth             stack, arithmetic, comparison tests
    control.fth          IF/THEN, DO/LOOP, BEGIN/UNTIL tests
    definitions.fth      word definitions, constants, variables
    strings.fth          string operations
    variables.fth        memory operations
  go-forth/              Go implementation
  py-forth/              Python implementation (PyPI: uc-forth)
```

## Kernel

49 primitives in the host language. Everything else bootstraps from `core.fth`:

- **Stack**: DUP, DROP, SWAP, OVER, ROT, NIP, TUCK, 2DUP, 2DROP, DEPTH
- **Arithmetic**: +, -, \*, /MOD, /, MOD, NEGATE, ABS, MIN, MAX
- **Comparison**: =, <, >, 0=, 0<, 0>, <>, <=, >=
- **Logic**: AND, OR, XOR, NOT
- **Memory**: @, !, +!, VARIABLE, CONSTANT, ALLOT, HERE
- **Control**: IF/THEN/ELSE, BEGIN/UNTIL/WHILE/REPEAT, DO/LOOP/+LOOP
- **Strings**: S", S., S+, S=, SLEN, >STR, STR>
- **I/O**: . .S EMIT CR SPACE, FILE-READ, FILE-WRITE, SHELL
- **Compiler**: : ; IMMEDIATE RECURSE POSTPONE SEE WORDS

## Modules

Loaded on demand via `REQUIRE <name>`:

| Module | Words |
|--------|-------|
| `string-extra` | SPLIT, JOIN, TRIM, UPCASE, DOWNCASE, REPLACE, CONTAINS?, SSUB |
| `time` | TIMESTAMP, TIMESTAMP-MS, SLEEP-MS, DATE, TIME, DATETIME |
| `env` | ENV, ENV! |
| `fs-extra` | FILE-APPEND, FILE-EXISTS?, FILE-SIZE, FILE-DELETE, DIR-LIST, MKDIR, CWD, GLOB |
| `http` | HTTP-GET, HTTP-POST, HTTP-PUT, HTTP-DELETE, HTTP-HEADER!, HTTP-HEADERS-CLEAR |
| `json` | JSON-GET, JSON-ARRAY-GET, JSON-KEYS, JSON-TYPE, JSON-ARRAY-LEN, >JSON, JSON{ J, JN, JB, JA, }JSON |
| `catalog` | CAN?, CAN-TAG?, ABOUT, ABOUT>STR, WORD-COUNT, WORD-VERSION |
| `inference` | ASSERT, RETRACT, QUERY?, QUERY-SUBJECT?, FACTS, FACT-COUNT, CLEAR-FACTS |

## REST API

Both implementations serve the same HTTP API:

```
POST /api/eval          { "code": "1 2 +", "session_id": "..." }
GET  /api/words         ?tag=builtin
GET  /api/word/{name}
POST /api/define        { "name": "...", "code": "...", "tags": [...] }
GET  /api/catalog
GET  /api/stack
POST /api/reset
POST /api/session       create isolated session
GET  /api/events        SSE stream
```

## Tests

```bash
# Go
cd go-forth && go test ./forth/ -v

# Python
cd py-forth && python3 -m pytest tests/ -v
```

## License

Apache 2.0 -- Ulrich Cuber / cuber IT service
