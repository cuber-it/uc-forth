# uc-forth — Go

Single binary, zero dependencies. Part of [uc-forth](https://github.com/cuber-it/uc-forth).

## Build

```bash
go build -o uc-forth .
```

## Run

```bash
./uc-forth --repl               # interactive REPL
./uc-forth --port 4000          # server + web GUI
./uc-forth --repl --port 4000   # both
./uc-forth -v --port 4000       # verbose logging
```

## Cross-compile

```bash
GOOS=linux   GOARCH=arm64 go build -o uc-forth   # Raspberry Pi
GOOS=darwin  GOARCH=arm64 go build -o uc-forth   # Mac
GOOS=windows GOARCH=amd64 go build -o uc-forth   # Windows
```

## Embed in Go projects

```go
import "github.com/cuber-it/uc-forth/go-forth/forth"

vm := forth.New()
vm.Eval(": DOUBLE DUP + ;")
vm.Eval("5 DOUBLE .")          // "10 ok"
stack := vm.StackContents()    // [10]
```

### Engine facade

```go
engine := forth.NewEngine()
engine.Eval("3 4 + .")
engine.Load(": FAC DUP 1 > IF DUP 1 - RECURSE * ELSE DROP 1 THEN ;")
fmt.Println(engine.Listing())
```

## Flags

| Flag | Default | Description |
|---|---|---|
| `--port` | 4000 | HTTP server port |
| `--repl` | false | Start interactive REPL |
| `--no-server` | false | Disable HTTP server |
| `--catalog` | `~/.uc-forth/catalog.json` | Catalog persistence path |
| `--load` | | Load a catalog file on startup |
| `-v` | false | Verbose logging |

## Tests

```bash
go test ./forth/ -v
```

## Structure

```
go-forth/
  main.go                entry point, CLI, REPL
  go.mod
  forth/
    vm.go                stack machine, inner interpreter
    primitives.go        49 kernel primitives
    modules.go           vocabulary module registry
    os_primitives.go     S", FILE-READ, SHELL
    string_extra_primitives.go
    time_primitives.go
    env_primitives.go
    fs_extra_primitives.go
    http_primitives.go
    json_primitives.go   JSON-GET, JSON{...}JSON builder
    inference.go         ASSERT, QUERY?
    catalog.go           persistence, fuzzy search
    catalog_primitives.go
    syscall.go           extensible SYSCALL dispatcher
    require.go           REQUIRE / REQUIRED
    session.go           session isolation
    builtins_catalog.go  kernel documentation
    engine.go            unified Engine facade
    vm_test.go           unit tests
    e2e_test.go          shared E2E test runner
  server/
    server.go            REST API + session endpoints
    sse.go               server-sent events
  web/                   embedded web GUI
```
