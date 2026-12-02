# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Product and architecture plan ([docs/PLAN.md](docs/PLAN.md)).
- Local development guide ([docs/LOCAL_DEVELOPMENT.md](docs/LOCAL_DEVELOPMENT.md)).
- Release and distribution guide ([docs/RELEASING.md](docs/RELEASING.md)).
- Reference Docker Compose stack for DynamoDB Local and LocalStack ([docs/examples/docker-compose.yml](docs/examples/docker-compose.yml)).
- TablePro-style UX plan (multi-tab workspace, grid ergonomics, PartiQL, metrics, `N` precision, export/import, local-only table tooling).
- AWS SSO Docker guidance (split `~/.aws` mounts, read-write `sso/cache`, Phase 2 device-code login).