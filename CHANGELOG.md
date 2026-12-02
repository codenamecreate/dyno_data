# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Phase 3 native packaging: `dyno_data serve` defaults to `127.0.0.1:8080` outside Docker, `--open` browser launch, multi-line `dyno_data version` (version/commit/date via ldflags), GoReleaser (`.goreleaser.yaml`), release/docker/homebrew/winget GitHub Actions, Homebrew/winget render scripts, and install docs.
- Milestone 2.3: In-UI AWS SSO OIDC device-code login (`/api/sso/*`), `dyno_data doctor`, optional HTTP basic auth, environment-credentials connection mode, and cancelable query/scan/PartiQL requests.
- Milestone 1.1 application skeleton: Go API (`serve`, `version`), profile discovery, SSO-aware `401` errors, DynamoDB list/describe, React/Vite UI, multi-stage Dockerfile, root `docker-compose.yml`, and GitHub Actions CI.
- Product and architecture plan ([docs/PLAN.md](docs/PLAN.md)).
- Local development guide ([docs/LOCAL_DEVELOPMENT.md](docs/LOCAL_DEVELOPMENT.md)).
- Release and distribution guide ([docs/RELEASING.md](docs/RELEASING.md)).
- Reference Docker Compose stack for DynamoDB Local and LocalStack ([docs/examples/docker-compose.yml](docs/examples/docker-compose.yml)).
- TablePro-style UX plan (multi-tab workspace, grid ergonomics, PartiQL, metrics, `N` precision, export/import, local-only table tooling).
- AWS SSO Docker guidance (split `~/.aws` mounts, read-write `sso/cache`, Phase 2 device-code login).