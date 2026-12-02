# dyno_data

**dyno_data** is a free, open-source browser for [Amazon DynamoDB](https://aws.amazon.com/dynamodb/). Connect with AWS credentials or SSO, explore tables and indexes, run queries and scans, and edit items with type-aware attribute handling.

> **Status:** Phase 3 adds native installs (Homebrew, winget, GitHub Releases) alongside Docker ([roadmap](docs/PLAN.md)).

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

## Quick start (Docker)

Prerequisites: [Docker](https://docs.docker.com/get-docker/) and Docker Compose v2.

```bash
git clone https://github.com/codenamecreate/dyno_data.git
cd dyno_data
docker compose up --build
```

Open `http://localhost:8080`. This starts **dyno_data** and **DynamoDB Local** (port `8000`). Optional LocalStack: `docker compose --profile localstack up --build`. For real AWS, mount split `~/.aws` volumes — see [LOCAL_DEVELOPMENT.md](docs/LOCAL_DEVELOPMENT.md).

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

Published images: `ghcr.io/codenamecreate/dyno_data:latest` (see [RELEASING.md](docs/RELEASING.md)).

## Native install

Run **dyno_data** without Docker using the same embedded API + UI binary.

### macOS & Linux (Homebrew)

```bash
brew tap codenamecreate/tap
brew install dyno_data
dyno_data serve --open
```

### Windows (winget)

```powershell
winget install CodenameCreate.DynoData
dyno_data serve
```

(`--open` opens your default browser on macOS, Linux, and Windows once the listener is ready.)

### GitHub Releases (all platforms)

1. Open [Releases](https://github.com/codenamecreate/dyno_data/releases) and download the archive for your OS/arch (`dyno_data_X.Y.Z_<os>_<arch>.tar.gz` or `.zip` on Windows).
2. Verify the SHA-256 in `checksums.txt` from the same release.
3. Extract and run:

   ```bash
   ./dyno_data serve --open
   ```

Native builds listen on **`127.0.0.1:8080`** by default (override with `--addr` or `DYNO_DATA_ADDR`). Docker continues to use `0.0.0.0:8080` via `DYNO_DATA_ADDR` in the image.

## Architecture (summary)

- **SPA** (React + TypeScript) for the UI.
- **Go API server** using AWS SDK for Go v2 — one binary embedded with the UI for Docker and future native installs on macOS, Windows, and Linux.
- **Docker** for repeatable local and CI environments.
- **Native:** Homebrew (macOS & Linux), **winget** (Windows), and GitHub Release binaries—automated on version tags.

Full detail, trade-offs, and milestones: **[docs/PLAN.md](docs/PLAN.md)**.

## Contributing

Contributions are welcome under the [MIT License](LICENSE). Open an issue or pull request on GitHub. Follow the branching and release practices in [RELEASING.md](docs/RELEASING.md).

## License

Copyright (c) 2026 Adam Ferrol. See [LICENSE](LICENSE).