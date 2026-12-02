# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-12-02

First public release covering Phase 1 (Docker MVP), Phase 2 (TablePro-style UX and SSO), and Phase 3 (native packaging).

### Added

- **Phase 1 — application core:** Go API with embedded React/Vite UI (`serve`, `version`), profile discovery, DynamoDB list/describe, query and scan, type-aware data grid with pagination, local table seeding, create/update/delete items, read-only mode guardrails, and JSON item import/export.
- **Phase 1 — packaging & CI:** multi-stage Dockerfile, root `docker-compose.yml` (DynamoDB Local and optional LocalStack), and GitHub Actions CI (`test-and-build`, Docker build).
- **Phase 2 — workspace & data tools:** multi-tab workspace, grid ergonomics, batch delete, PartiQL editor with query history, optimistic locking on edits, and streamed table export.
- **Phase 2 — auth & operations:** in-UI AWS SSO OIDC device-code login (`/api/sso/*`), optional HTTP basic auth, environment-credentials connection mode, cancelable query/scan/PartiQL requests, and `dyno_data doctor` for mount and SSO diagnostics.
- **Phase 3 — native distribution:** GoReleaser (`.goreleaser.yaml`), `release` / `docker-release` / `homebrew-bump` / `winget-submit` workflows, Homebrew and winget manifest render scripts, `serve --open` browser launch, and native install documentation in the README.
- **Documentation:** product and architecture plan ([docs/PLAN.md](docs/PLAN.md)), local development guide ([docs/LOCAL_DEVELOPMENT.md](docs/LOCAL_DEVELOPMENT.md)), release guide ([docs/RELEASING.md](docs/RELEASING.md)), reference Compose stack ([docs/examples/docker-compose.yml](docs/examples/docker-compose.yml)), TablePro-style UX roadmap, and AWS SSO Docker mount guidance (split `~/.aws` volumes, read-write `sso/cache`).

### Changed

- `dyno_data serve` binds `127.0.0.1:8080` by default on native installs; Docker images continue to listen on `0.0.0.0`.
- `dyno_data version` prints version, commit, and build date (injectable via ldflags; GoReleaser sets them on release builds).

### Fixed

- SSO and credential errors return `401` responses with actionable remediation text.
- Correct embedded frontend `dist` path when serving the UI from the Go binary.
- Align Docker image and CI with Go 1.24 (`go.mod`) and satisfy Vite 8 peer dependencies for `@vitejs/plugin-react`.

[Unreleased]: https://github.com/codenamecreate/dyno_data/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/codenamecreate/dyno_data/releases/tag/v0.1.0