# Local development, build & run

This guide covers prerequisites, running **dyno_data** in Docker (Phase 1 focus), testing against DynamoDB Local / LocalStack and real AWS, configuration, and the intended development workflow. Until application code lands in this repository, use the **reference compose** under `docs/examples/` to validate your environment and credential mounts.

## Prerequisites

| Tool | Purpose | Notes |
|------|---------|--------|
| **Docker** 24+ | Run the dyno_data container | Docker Desktop or Engine on Linux. |
| **Docker Compose** v2 | Multi-service local stacks | `docker compose` plugin. |
| **AWS CLI v2** | SSO login, profile management | Required for IAM Identity Center workflows on the host. |
| **Go 1.22+** | Build server (when code exists) | Optional for Docker-only contributors. |
| **Node.js 20 LTS** | Build web UI (when code exists) | Optional for Docker-only contributors. |
| **make** (optional) | Project shortcuts | To be added with the codebase. |

### AWS CLI setup (SSO and profiles)

1. Configure SSO (one-time), following [AWS CLI SSO documentation](https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-sso.html):

   ```bash
   aws configure sso
   ```

2. Log in before starting dyno_data when using an SSO profile (host CLI **or** Phase 2 in-app device code):

   ```bash
   aws sso login --profile <your-profile>
   ```

   **Docker + refreshable SSO:** mount `~/.aws/config` and `~/.aws/credentials` **read-only**, but mount `~/.aws/sso/cache` **read-write** so AWS SDK v2 can persist refreshed tokens. See [PLAN.md — Docker vs host](./PLAN.md#docker-vs-host-aws).

3. Verify:

   ```bash
   aws sts get-caller-identity --profile <your-profile>
   ```

## Quick start (Docker — recommended)

> **Status:** Application image build targets will be added with the first MVP commit (`ghcr.io/codenamecreate/dyno_data` or `codenamecreate/dyno_data` on Docker Hub). Until then, use compose to stand up **DynamoDB Local** or **LocalStack** and follow this repo for updates.

### 1. Clone the repository

```bash
git clone https://github.com/codenamecreate/dyno_data.git
cd dyno_data
```

### 2. Configure environment

Copy the example env file (when present) or set variables directly:

| Variable | Description | Default |
|----------|-------------|---------|
| `DYNO_DATA_PORT` | Host port mapped to the UI/API | `8080` |
| `AWS_PROFILE` | Profile name inside mounted `~/.aws` | `(default)` |
| `AWS_REGION` | Region override | From profile or `us-east-1` |
| `AWS_ENDPOINT_URL_DYNAMODB` | Custom DynamoDB endpoint (Local / LocalStack) | *(unset = AWS)* |
| `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY` / `AWS_SESSION_TOKEN` | Optional explicit creds | *(prefer profiles)* |

### 3. Run with AWS profile (real account)

Mount the host AWS directory read-only and pass the profile:

```bash
export AWS_PROFILE=your-profile
docker compose -f docs/examples/docker-compose.yml up dyno_data
```

Or with an explicit compose override once the `dyno_data` service is defined in the main project ( **split mounts** for SSO):

```bash
docker run --rm -it \
  -p 8080:8080 \
  -e AWS_PROFILE="${AWS_PROFILE}" \
  -e AWS_REGION="${AWS_REGION:-us-east-1}" \
  -v "${HOME}/.aws/config:/home/dyno/.aws/config:ro" \
  -v "${HOME}/.aws/credentials:/home/dyno/.aws/credentials:ro" \
  -v "${HOME}/.aws/sso/cache:/home/dyno/.aws/sso/cache" \
  ghcr.io/codenamecreate/dyno_data:latest
```

Open `http://localhost:8080`.

**SSO notes:**

- Before first start (Phase 1): run `aws sso login --profile your-profile` on the **host**, or complete **Sign in with AWS SSO** in the dyno_data UI (Phase 2 device-code flow).
- The SDK may **write** refreshed SSO tokens into `sso/cache`; a read-only cache mount causes refresh failures.
- Avoid a single `-v ~/.aws:/home/dyno/.aws:ro` mount when using IAM Identity Center profiles.

### 4. Run against local emulation

See [docs/examples/docker-compose.yml](./examples/docker-compose.yml) for a combined stack:

```bash
docker compose -f docs/examples/docker-compose.yml up
```

Point dyno_data at LocalStack or DynamoDB Local via endpoint env vars (examples in the compose file).

## Reference: DynamoDB Local & LocalStack

### DynamoDB Local

Typical settings:

```bash
export AWS_ACCESS_KEY_ID=local
export AWS_SECRET_ACCESS_KEY=local
export AWS_REGION=us-east-1
export AWS_ENDPOINT_URL_DYNAMODB=http://dynamodb-local:8000
```

Use dummy credentials as required by [DynamoDB Local](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DynamoDBLocal.html).

### LocalStack

```bash
export AWS_ACCESS_KEY_ID=test
export AWS_SECRET_ACCESS_KEY=test
export AWS_REGION=us-east-1
export AWS_ENDPOINT_URL=http://localstack:4566
```

Create a test table with the AWS CLI against the endpoint, use the **local-only create table** UI when available, or run the optional `dynamodb-seed` service in compose—then refresh the table list in dyno_data.

**Local vs real AWS:** Table **create/delete/seed** is supported only against local/custom endpoints. Real AWS accounts remain browse/query/edit only (no control plane).

## Building from source (when the codebase is present)

Expected workflow (aligned with [PLAN.md](./PLAN.md)):

```bash
# Backend + embedded frontend
cd web && npm ci && npm run build
cd .. && go build -o bin/dyno_data ./cmd/dyno_data

# Run locally (no Docker)
AWS_PROFILE=dev ./bin/dyno_data serve --listen 127.0.0.1:8080
```

### Docker image (local build)

```bash
docker build -f deploy/docker/Dockerfile -t dyno_data:local .
docker run --rm -p 8080:8080 \
  -v "${HOME}/.aws/config:/home/dyno/.aws/config:ro" \
  -v "${HOME}/.aws/credentials:/home/dyno/.aws/credentials:ro" \
  -v "${HOME}/.aws/sso/cache:/home/dyno/.aws/sso/cache" \
  -e AWS_PROFILE=dev dyno_data:local
```

Multi-stage Dockerfile (planned):

1. **Stage `web`:** `npm ci && npm run build`
2. **Stage `build`:** `go build` with embedded `web/dist`
3. **Stage `runtime`:** distroless or `alpine` + non-root user `dyno`

## Configuration reference

### Server flags (planned)

| Flag / env | Meaning |
|------------|---------|
| `--listen` / `DYNO_DATA_LISTEN` | Bind address (default `127.0.0.1:8080`; Docker may use `0.0.0.0:8080`) |
| `--data-dir` / `DYNO_DATA_DATA_DIR` | SQLite and audit logs |
| `--max-scan-page` | Safety cap on scan page size |

### Connection profiles in the UI

The UI will mirror `AWS_PROFILE` and allow per-session overrides (region, endpoint) stored only in local SQLite — not synced to the cloud.

## Development workflow

1. **Branch:** `feature/<short-description>` or `cursor/<task>-f9ec` for cloud agents.
2. **Changes:** API changes should update OpenAPI (`internal/api/openapi.yaml`) when introduced.
3. **Frontend:** `cd web && npm run dev` with Vite proxy to a local Go server.
4. **Pre-commit:** `go test ./...`, `golangci-lint run`, `npm run test` (when configured).
5. **Integration:** Run `docs/examples/docker-compose.yml` with LocalStack before opening a PR that touches AWS code.

## Testing strategy

| Layer | Approach |
|-------|----------|
| **Unit** | Go: credential resolution mocks, expression builder; TS: component tests (Vitest). |
| **Integration** | Testcontainers or compose-backed LocalStack in CI for `ListTables`, Query, Put/Delete. |
| **Manual** | Checklist: SSO profile, static credentials, LocalStack, large paginated scan, delete confirmation. |
| **Security** | Ensure no credential fields in API responses; scan audit log for leaks in tests. |

### Suggested manual test checklist

- [ ] List tables with SSO profile after host `aws sso login`
- [ ] SSO refresh with `sso/cache` mounted read-write in Docker (session stays alive past token TTL)
- [ ] List tables with named profile + `source_profile` role chain
- [ ] Region switcher changes table list for same profile
- [ ] Read-only lock blocks writes; allows query/export
- [ ] Query GSI with filter expression; metrics show RCU and scanned vs returned
- [ ] Large `N` value (e.g. `9007199254740993`) round-trips without change
- [ ] DynamoDB JSON ↔ plain JSON toggle on copy/paste
- [ ] Scan shows warning and respects page cap
- [ ] Staged grid edit → review diff → commit / discard
- [ ] UpdateItem partial update vs PutItem replace; conditional write conflict handled
- [ ] Delete / bulk delete requires confirmation
- [ ] Export JSON/CSV; import JSON with BatchWriteItem on LocalStack
- [ ] Create table on LocalStack only (blocked on real AWS)
- [ ] Expired SSO returns clear 401; Phase 2 device-code re-auth works in Docker
- [ ] PartiQL `ExecuteStatement` appears in history (Phase 2)

## Troubleshooting

| Symptom | Likely cause | Fix |
|---------|----------------|-----|
| `ExpiredToken` / SSO errors | Stale cache or `:ro` on `sso/cache` | Use rw cache mount; `aws sso login` or in-app device code (Phase 2) |
| SSO works then fails mid-session | Cache mount read-only | Remount `~/.aws/sso/cache` without `:ro` |
| Empty table list against Local | Wrong endpoint / region | Check `AWS_ENDPOINT_URL_*` and that compose network aliases resolve |
| `AccessDeniedException` | IAM policy | Grant `dynamodb:List*`, `Describe*`, `Get*`, `Query`, `Scan`, and mutation actions on target tables |
| Cannot reach DynamoDB from container | `localhost` vs service name | Use `host.docker.internal` (Docker Desktop) or compose service hostname |

## See also

- [PLAN.md](./PLAN.md) — architecture and roadmap
- [RELEASING.md](./RELEASING.md) — releases and Docker publishing