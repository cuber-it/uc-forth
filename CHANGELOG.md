# Changelog — uc-forth

## 0.1.0 — 2026-04-05

Initial public release.

### Both implementations
- 49 kernel primitives, core.fth bootstrap with control flow, arithmetic, stack ops
- 8 vocabulary modules: string-extra, time, env, fs-extra, http, json, catalog, inference
- JSON builder (JSON{ J, JN, JB, JA, }JSON)
- Catalog with versioning, persistence, fuzzy search
- REST API with session isolation and SSE
- REPL with /stack, /clear, /save commands
- Shared E2E test suite in Hayes T{ -> }T format
- REQUIRE system for on-demand module loading

### Go-specific
- Single static binary, zero dependencies
- Embedded web GUI
- Cross-compilable (Linux, macOS, Windows, ARM)

### Python-specific
- PyPI package (`pip install uc-forth`)
- Embeddable as library with Engine facade
- Vocabularies bundled in wheel
- Zero external dependencies (stdlib only)
