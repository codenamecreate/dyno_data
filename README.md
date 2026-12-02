# dyno_data

**dyno_data** is a free, open-source browser for [Amazon DynamoDB](https://aws.amazon.com/dynamodb/). Connect with AWS credentials or SSO, explore tables and indexes, run queries and scans, and edit items with type-aware attribute handling.

> **Status:** This repository currently contains **product, architecture, and release documentation** for Phase 1 (Docker-first MVP). Application code will land incrementally per the [implementation roadmap](docs/PLAN.md).

## Features (planned)

- **Authentication:** AWS access keys, named profiles, environment variables, session tokens, **IAM Identity Center (SSO)**, and custom endpoints for **DynamoDB Local** and **LocalStack**.
- **Explore:** Table list, schema, GSIs/LSIs, capacity and metadata.
- **Query & scan:** Key conditions, filters, index selection, safe pagination.
- **Edit:** Create, update, and delete items with DynamoDB type support and safety confirmations.

## Documentation

| Document | Description |
|----------|-------------|
| [docs/PLAN.md](docs/PLAN.md) | Architecture, auth design, features, phased roadmap |
| [docs/LOCAL_DEVELOPMENT.md](docs/LOCAL_DEVELOPMENT.md) | Prerequisites, Docker, AWS SSO, local emulation, testing |
| [docs/RELEASING.md](docs/RELEASING.md) | SemVer, Docker multi-arch, Homebrew, winget, signing |
| [docs/examples/docker-compose.yml](docs/examples/docker-compose.yml) | LocalStack + DynamoDB Local reference stack |

## Quick start (local emulation)

Prerequisites: [Docker](https://docs.docker.com/get-docker/) and Docker Compose v2.

```bash
git clone https://github.com/codenamecreate/dyno_data.git
cd dyno_data
docker compose -f docs/examples/docker-compose.yml up
```

This starts **DynamoDB Local** (port `8000`) and **LocalStack** (port `4566`). When the `dyno_data` application image is available, enable the service in the same compose file and mount `~/.aws` for real AWS access — see [LOCAL_DEVELOPMENT.md](docs/LOCAL_DEVELOPMENT.md).

### Real AWS (Docker, with profiles or SSO)

```bash
aws sso login --profile your-profile   # if using SSO
export AWS_PROFILE=your-profile
docker run --rm -p 8080:8080 \
  -v "${HOME}/.aws/config:/home/dyno/.aws/config:ro" \
  -v "${HOME}/.aws/credentials:/home/dyno/.aws/credentials:ro" \
  -v "${HOME}/.aws/sso/cache:/home/dyno/.aws/sso/cache" \
  -e AWS_PROFILE="${AWS_PROFILE}" \
  ghcr.io/codenamecreate/dyno_data:latest
```

(Image publishing begins with the first application release; see [RELEASING.md](docs/RELEASING.md).)

## Architecture (summary)

- **SPA** (React + TypeScript) for the UI.
- **Go API server** using AWS SDK for Go v2 — one binary embedded with the UI for Docker and future native installs on macOS, Windows, and Linux.
- **Phase 1:** Docker image as the primary distribution for developers.
- **Later:** Homebrew (macOS & Linux) and **winget** (Windows) via automated release pipelines.

Full detail, trade-offs, and milestones: **[docs/PLAN.md](docs/PLAN.md)**.

## Contributing

Contributions are welcome under the [MIT License](LICENSE). Open an issue or pull request on GitHub. Follow the branching and release practices in [RELEASING.md](docs/RELEASING.md).

## License

Copyright (c) 2026 Adam Ferrol. See [LICENSE](LICENSE).