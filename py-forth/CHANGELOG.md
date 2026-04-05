# Changelog — uc-forth (Python)

## 0.1.0 — 2026-04-05

Initial public release. See [root CHANGELOG](../CHANGELOG.md) for full details.

- 49 kernel primitives + core.fth bootstrap
- 8 vocabulary modules (string, time, env, fs, http, json, catalog, inference)
- JSON builder (JSON{...}JSON) — parity with Go implementation
- REST API with sessions, SSE (stdlib http.server)
- Engine facade for embedding
- PyPI package with bundled vocabularies
- Unit tests + shared E2E test suite
