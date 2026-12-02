# dyno_data — Product & Architecture Plan

**dyno_data** is a free, open-source browser for Amazon DynamoDB: inspect tables and indexes, run queries and scans, and create, update, or delete items with type-aware attribute handling. This document defines the recommended architecture, authentication model, feature scope, and phased roadmap.

## Goals and constraints

| Goal | Implication |
|------|-------------|
| **Phase 1: Docker-first MVP** | One command to run locally; easy CI; no host-specific installs required for contributors. |
| **Later: native macOS / Windows / Linux** | Ship installable artifacts via Homebrew (macOS & Linux) and winget (Windows) without maintaining two unrelated codebases. |
| **Open source (MIT)** | No proprietary lock-in; credentials stay on the user’s machine. |
| **Real AWS + local emulation** | Same UI against production accounts (with guardrails) and against DynamoDB Local / LocalStack. |

## Recommended architecture

### High-level shape

```text
┌─────────────────────────────────────────────────────────────┐
│  Browser (SPA)                                               │
│  Tables · Schema/Indexes · Query/Scan builder · Item editor │
└────────────────────────────┬────────────────────────────────┘
                             │ HTTPS / JSON (localhost)
┌────────────────────────────▼────────────────────────────────┐
│  API server (single process)                                 │
│  Auth resolution · DynamoDB SDK · validation · audit log      │
└────────────────────────────┬────────────────────────────────┘
                             │ AWS SigV4
┌────────────────────────────▼────────────────────────────────┐
│  DynamoDB (AWS) · DynamoDB Local · LocalStack                 │
└─────────────────────────────────────────────────────────────┘
```

The UI is a **single-page application**. All AWS access goes through a **backend API** so secrets are not exposed to the browser and the same server binary can power Docker today and native installs later.

### Recommended tech stack

| Layer | Choice | Rationale |
|-------|--------|-----------|
| **Frontend** | TypeScript, **React**, **Vite** | Fast dev UX, large ecosystem, easy to test; maps cleanly to a desktop shell later if desired. |
| **Backend** | **Go 1.22+**, `net/http` + **chi** (or echo), **aws-sdk-go-v2** | One statically linked binary per OS/arch; official AWS SDK v2 with SSO and custom endpoints; `embed` for shipping the built UI inside the binary. |
| **Local data (optional)** | SQLite (via `modernc.org/sqlite`) | Persist UI preferences, recent connections, and non-secret profile *names* only — never store long-lived access keys in the DB. |
| **Phase 1 packaging** | **Docker** multi-stage build (BuildKit) | Reproducible builds; publish `linux/amd64` and `linux/arm64` images. |
| **Phase 3 packaging** | Same Go binary + platform installers | Homebrew formulae, winget manifests, `.deb`/`.rpm` optional; optional **Tauri** or **Wails** shell only if we need OS-native menus/tray without bundling a browser window manually. |

### Stack trade-offs (brief)

**Go backend + embedded SPA (recommended default)**

- **Pros:** Single artifact for Docker entrypoint and native releases; small images; straightforward cross-compilation in GitHub Actions; AWS SDK v2 SSO support is mature.
- **Cons:** Go is not the fastest choice for every JSON-heavy UI concern — keep business logic in the API and let the SPA own presentation.

**Alternatives considered**

| Option | Why not first choice |
|--------|----------------------|
| **Electron-only app** | Fast path to desktop, but heavy downloads, separate Docker story, and weaker alignment with “one server binary” releases. |
| **Rust (Axum) + aws-sdk-rust** | Excellent for native binaries; steeper contributor curve and longer MVP iteration for a small team. |
| **Node (Express) + AWS SDK v3** | Great DX in Docker; native packaging relies on bundlers or Electron unless paired with another runtime embed strategy. |
| **Pure static site + IAM in browser** | **Rejected:** exposes credential handling to the browser and complicates SSO. |

**Path to native apps without a rewrite**

1. **Phase 1:** Container runs `dyno_data serve` (Go) listening on `0.0.0.0:8080`; compose maps host port and mounts `~/.aws`.
2. **Phase 3:** Release the **same** `dyno_data` binary; default bind `127.0.0.1:8080`; OS packages run it as a user service or launch script that opens the default browser (or a thin shell window). No second DynamoDB integration layer.

If product requirements later demand deep OS integration (menu bar, auto-updater UI), add an optional **Tauri 2** wrapper that spawns the embedded Go server as a sidecar — the DynamoDB code stays in Go.

### Repository layout (target)

```text
dyno_data/
├── cmd/dyno_data/          # main: serve, version, doctor
├── internal/
│   ├── aws/                # session factory, endpoints, SSO
│   ├── dynamodb/           # tables, query, scan, crud
│   ├── api/                # HTTP handlers, OpenAPI
│   └── safety/             # confirmations, dry-run, limits
├── web/                    # React SPA
├── embed/                  # go:embed dist output
├── deploy/
│   ├── docker/             # Dockerfile, entrypoint
│   └── compose/            # reference compose files
├── docs/
├── scripts/                # release, codegen
└── .github/workflows/      # CI, image, native release
```

Implementation may start empty; this layout is the north star for contributions.

## Authentication design

dyno_data must support the same credential sources developers already use with the AWS CLI and SDKs, including **IAM Identity Center (AWS SSO)** and **local endpoints**.

### Credential resolution order

When the user selects a **connection profile** (or “environment”), the API server builds an AWS config in this order (first match wins unless the user pins a source in settings):

1. **Explicit request / env override** (development only): `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN`, `AWS_REGION`, `AWS_PROFILE`, `AWS_ENDPOINT_URL` / service-specific endpoint vars.
2. **Named profile** from the shared config file (`~/.aws/config` + `~/.aws/credentials`).
3. **Default profile** if none specified.
4. **SSO profile**: `sso_start_url`, `sso_region`, `sso_account_id`, `sso_role_name` → load cached SSO tokens from `~/.aws/sso/cache`, refresh via device flow or `aws sso login` on the host when cache is stale.

The server uses **aws-sdk-go-v2** `config.LoadDefaultConfig` with `WithSharedConfigProfile` and custom endpoint resolvers for DynamoDB.

### AWS SSO (IAM Identity Center)

| Concern | Behavior |
|---------|----------|
| **Profile format** | Standard `[profile my-sso]` blocks in `~/.aws/config` (CLI v2). |
| **Token cache** | JSON files under `~/.aws/sso/cache/` keyed by SSO session; SDK reads them when the profile uses `sso_session` or legacy SSO fields. |
| **Expired session** | API returns `401` with actionable error: run `aws sso login --profile <name>` on the machine that owns the cache (host when using Docker volume mount). |
| **No browser in container** | Docker does not run interactive SSO login by default; users log in on the host, then start the container with the cache mounted read-only. Optional Phase 2: `dyno_data doctor` detects expiry and prints the exact login command. |

### Client credentials and session tokens

- **Long-lived keys:** Supported via credentials file or env vars (discouraged for daily use; document IAM best practices in the UI).
- **STS session credentials:** Support optional `AWS_SESSION_TOKEN` for assumed-role workflows.
- **Assumed roles:** `role_arn` + `source_profile` chains in config — handled by the shared config loader.

### Local and custom endpoints

| Target | Configuration |
|--------|----------------|
| **DynamoDB Local** | `AWS_ENDPOINT_URL_DYNAMODB=http://host.docker.internal:8000` (or legacy `DYNAMODB_ENDPOINT`) and dummy credentials per [AWS docs](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DynamoDBLocal.html). |
| **LocalStack** | `AWS_ENDPOINT_URL=http://localstack:4566` with region `us-east-1` and test credentials. |
| **TLS / custom CA** | Phase 2: optional `AWS_CA_BUNDLE` mount for corporate proxies. |

The UI exposes **Connection** settings: profile name, region override, endpoint URL (with “local mode” preset), and a read-only indicator of which credential source resolved.

### Docker vs host: `~/.aws`

```text
Host                          Container
~/.aws/config      ──ro──►     /home/dyno/.aws/config
~/.aws/credentials ──ro──►     /home/dyno/.aws/credentials
~/.aws/sso/cache   ──ro──►     /home/dyno/.aws/sso/cache
```

- Mount **read-only** to reduce accidental tampering.
- Set `HOME` or `AWS_CONFIG_FILE` / `AWS_SHARED_CREDENTIALS_FILE` inside the container to the mount path.
- **Never** bake credentials into the image or commit them to the repo.

### Security principles

- Bind to `127.0.0.1` by default in native mode; in Docker, document that exposing the port on `0.0.0.0` on untrusted networks is unsafe (no built-in multi-user auth in Phase 1).
- Optional Phase 2: HTTP basic auth or OIDC in front of the API for shared team deployments.
- Log credential **source** and **account ID** (from STS `GetCallerIdentity`), never secret values.

## Core features

### 1. Table explorer

- List tables (paginated `ListTables`).
- **Table detail:** key schema, attributes, billing mode, TTL, streams (read-only), item count / size (when available).
- **Indexes:** GSIs and LSIs with key schemas, projection, status.

### 2. Query & scan builder

- **Query:** partition key required; sort key conditions; optional filter expressions; index selector (base / GSI / LSI).
- **Scan:** full table with filter; strong warnings on cost and throttling.
- **Pagination:** exclusive start key, page size limits, “load more” and export current page.
- **Expression helpers:** visual builder generating ConditionExpression / FilterExpression with attribute name/value placeholders (not raw string concatenation).

### 3. Item viewer & editor

- JSON and **type-aware** DynamoDB attribute view (S, N, B, BOOL, NULL, L, M, SS, NS, BS).
- **Create / update / delete** with confirmation for destructive actions.
- **Put vs UpdateItem:** choose full replace vs update expression for partial updates.
- Import/export single item or page as JSON (with type metadata).

### 4. Safety guardrails

| Guardrail | Detail |
|-----------|--------|
| **Destructive actions** | Typed confirmation (table name + key); optional “type DELETE” for table-level operations if ever added. |
| **Scan limits** | Default page size cap; prominent cost warning before large scans. |
| **Production hint** | If table name or account tags suggest prod, show banner (heuristic, configurable). |
| **Dry-run** | Preview UpdateItem / DeleteItem payload before submit (Phase 2). |
| **Audit log** | Append-only local log of mutations (who/when/profile — no item body unless opted in). |

## Phased roadmap

### Phase 1 — Docker-first MVP (local testing)

**Milestone 1.1 — Skeleton & connectivity**

- Go API: health, `ListTables`, `DescribeTable`, connection test (`GetCallerIdentity`).
- Credential resolution (env, profile file, SSO cache with clear errors).
- React: connection screen, table list.
- Dockerfile + compose example; CI: lint, test, build image (no publish yet).

**Milestone 1.2 — Read path**

- Query and scan with pagination; GSI/LSI selection.
- Item detail view (read-only).

**Milestone 1.3 — Write path (minimal)**

- PutItem, UpdateItem, DeleteItem with confirmations.
- DynamoDB Local + LocalStack documented and tested in compose.

**Exit criteria:** A developer can clone the repo, run Docker Compose, point at LocalStack or a mounted AWS profile, and browse/edit items on a test table.

### Phase 2 — Query/edit UX & AWS SSO polish

- Visual expression builder; saved queries per table.
- SSO expiry detection, `doctor` command, improved error copy.
- Dry-run for updates/deletes; optional basic auth for shared Docker deploys.
- Performance: parallel describe for index panel; cancel in-flight scan/query.

**Exit criteria:** Daily-driver quality for engineers using SSO and multiple profiles.

### Phase 3 — Native cross-platform packaging

- `go build` release matrix: `darwin/arm64`, `darwin/amd64`, `linux/amd64`, `linux/arm64`, `windows/amd64`.
- Embedded SPA in binary; installers and package manager automation (see [RELEASING.md](./RELEASING.md)).
- Optional code signing / notarization (macOS), Authenticode (Windows).
- Optional system tray / “Open dyno_data” OS menu.

**Exit criteria:** `brew install codenamecreate/tap/dyno_data`, Linux brew equivalent, and `winget install` documented and automated on tag.

## Non-goals (for now)

- DynamoDB control plane (create/delete tables, IAM management).
- Multi-tenant hosted SaaS.
- Real-time replication or stream consumption UI (possible future phase).

## Success metrics

- Time from `git clone` to viewing a LocalStack table **&lt; 10 minutes** (with Docker preinstalled).
- SSO profile works with **only** host `aws sso login` + volume mount — no custom token import.
- Single tagged release produces: multi-arch Docker image, checksumed binaries, and automated package manager PRs.

## Related documents

- [LOCAL_DEVELOPMENT.md](./LOCAL_DEVELOPMENT.md) — setup, Docker, testing.
- [RELEASING.md](./RELEASING.md) — versioning, CI/CD, distribution.