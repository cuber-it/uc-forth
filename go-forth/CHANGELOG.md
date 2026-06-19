# Changelog — uc-forth (Go)

## [Unreleased]

### Changed

- **Stdlib (`core.fth`, `init.fth`) is now embedded** via `//go:embed` — the
  binary is self-contained and runs anywhere without an external `core/`
  directory (mirrors prolog's `base.plg`). The stdlib files are kept in
  `go-forth/core/` as the embed source.

## 1.0.0 — 2026-04-05

Initial public release. See [root CHANGELOG](../CHANGELOG.md) for full details.

- 49 kernel primitives + core.fth bootstrap
- 8 vocabulary modules (string, time, env, fs, http, json, catalog, inference)
- REST API with sessions, SSE, embedded web GUI
- Engine facade for embedding
- Unit tests + shared E2E test suite
