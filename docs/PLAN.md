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
│  Multi-tab workspace · Grid · PartiQL · Query/scan builder  │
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
| **Backend** | **Go 1.24+**, `net/http` + **chi** (or echo), **aws-sdk-go-v2** | One statically linked binary per OS/arch; official AWS SDK v2 with SSO and custom endpoints; `embed` for shipping the built UI inside the binary. |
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
│   ├── dynamodb/           # tables, query, scan, crud, partiql
│   ├── export/             # csv/json export, batch import
│   ├── types/              # DynamoDB attribute JSON (N as string, etc.)
│   ├── api/                # HTTP handlers, OpenAPI
│   └── safety/             # read-only lock, confirmations, dry-run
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
| **Expired session** | API returns `401` with actionable error; Phase 2 adds in-app **OIDC device-code** re-auth (user opens verification URL in the host browser). Until then: `aws sso login --profile <name>` on the host or use in-app device flow when available. |
| **Refreshable `sso-session`** | AWS SDK v2 may **write refreshed SSO tokens** back to `~/.aws/sso/cache` during use. A read-only cache mount breaks silent refresh and can cause confusing mid-session failures. See [Docker vs host: `~/.aws`](#docker-vs-host-aws). |
| **`doctor` command** | Phase 2: detects expired SSO, wrong mount modes, and prints exact remediation. |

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

The UI exposes **Connection** settings: profile name, **region** (overridable via header switcher), endpoint URL (with “local mode” preset), **environment label** (local / staging / prod for banners), **read-only lock**, and a read-only indicator of which credential source resolved.

### Docker vs host: `~/.aws`

Use **split mounts** so config stays read-only while the SSO cache can be updated by the SDK:

```text
Host                              Container
~/.aws/config          ──ro──►     /home/dyno/.aws/config
~/.aws/credentials     ──ro──►     /home/dyno/.aws/credentials
~/.aws/sso/cache       ──rw──►     /home/dyno/.aws/sso/cache
```

| Mount | Mode | Why |
|-------|------|-----|
| `config`, `credentials` | **Read-only (`:ro`)** | Prevents the container from altering profiles or long-lived keys on the host. |
| `sso/cache` | **Read-write** | IAM Identity Center **refreshable** `sso-session` tokens are persisted here; SDK v2 updates cache files after refresh. Read-only cache → refresh fails → spurious `401` / forced re-login. |

**Trade-off (read-write SSO cache):** A compromised container process could overwrite or add cache entries on the host (not raw long-lived access keys, but still session-bearing). Mitigations: run the image as non-root, pin image digest, bind API to localhost, and prefer Phase 2 **device-code login inside the UI** so routine re-auth does not depend on host CLI. For maximal isolation, use static/session credentials in env for CI bots instead of SSO inside Docker.

Do **not** mount all of `~/.aws` with a single `:ro` flag if SSO profiles are used—either use split mounts as above or mount only `sso/cache` without `:ro`.

Set `AWS_CONFIG_FILE`, `AWS_SHARED_CREDENTIALS_FILE`, and ensure `HOME` or paths point at `/home/dyno/.aws` inside the container.

**Never** bake credentials into the image or commit them to the repo.

### Phase 2: In-UI SSO (OIDC device code)

For Docker and native users alike when the cache is empty or expired:

1. User chooses **Sign in with AWS SSO** for a configured `sso-session`.
2. API starts OIDC **device authorization**; UI shows user code + verification URL.
3. User completes login in the **host** default browser (container has no desktop browser).
4. API exchanges the device code and writes tokens to the mounted **`sso/cache`** (requires read-write cache mount in Docker).

This mirrors `aws sso login` but keeps the user inside dyno_data’s workflow—no terminal required after initial profile setup in `~/.aws/config`.

### Security principles

- Bind to `127.0.0.1` by default in native mode; in Docker, document that exposing the port on `0.0.0.0` on untrusted networks is unsafe (no built-in multi-user auth in Phase 1).
- Optional Phase 2: HTTP basic auth or OIDC in front of the API for shared team deployments.
- Log credential **source** and **account ID** (from STS `GetCallerIdentity`), never secret values.

## UX & daily workflow (TablePro / console parity)

dyno_data should feel like a **database client** (TablePlus / TablePro mental model) layered on DynamoDB semantics—not a minimal admin panel.

### Workspace chrome

| Feature | Behavior |
|---------|----------|
| **Multi-tab workspace** | Open multiple tables, saved queries, and PartiQL sessions in tabs; restore on reload from SQLite (tab set only, not credentials). |
| **Environment banners** | Colour-coded strip per **connection**: e.g. green = local/emulator, amber = staging, red = production. Heuristics: custom endpoint → local; tag/account alias in connection name; user override. |
| **Read-only lock** | Per-connection toggle: disables Put/Update/Delete, bulk delete, import, and PartiQL writes; queries/scans/exports still allowed. Persists per profile in local DB. |
| **Region switcher** | Header control to change **active region** for the current connection (DynamoDB is regional); refreshes table list and invalidates stale tabs with a gentle prompt. |

### Schemaless grid (item results)

DynamoDB items are sparse maps; the grid must tolerate **heterogeneous rows**:

- **Pin `PK` / `SK`** (or hash/range attribute names from table description) frozen on the left.
- **Show/hide and reorder** columns; auto-discover attribute keys from the current result page with “show all sparse columns” opt-in for wide tables.
- **Inline cell editing** with **staged changes**: edits accumulate locally; **review diff** (per row / per item) before **commit** or **discard** (Phase 1: single-item commit; Phase 2: multi-row batch commit).
- **Duplicate / clone item**: copy item JSON, user edits key(s), PutItem as new row.
- **Bulk delete**: multi-select rows → confirm count + keys → `BatchWriteItem` deletes (respects read-only lock).

### Query surfaces

- **Visual query/scan builder** (expressions, index picker, filters) — primary path for keyed access.
- **PartiQL editor** (`ExecuteStatement`, `BatchExecuteStatement`) with syntax highlight, parameter placeholders, and **query history** (per connection, SQLite). Phase 2: run alongside builder in a split tab or second tab type.

## Core features

### 1. Table explorer

- List tables (paginated `ListTables`) in the active region.
- **Table detail:** key schema, attributes, billing mode, **TTL attribute name**, streams (read-only), item count / size (when available).
- **Indexes:** GSIs and LSIs with key schemas, projection, status.

### 2. Query & scan builder

- **Query:** partition key required; sort key conditions; optional filter expressions; index selector (base / GSI / LSI).
- **Scan:** full table with filter; strong warnings on cost and throttling.
- **Pagination:** exclusive start key, page size limits, “load more”.
- **Expression helpers:** visual builder generating ConditionExpression / FilterExpression with attribute name/value placeholders (not raw string concatenation).
- **Metrics panel (per request):** `ReturnConsumedCapacity` (RCUs/WCUs or on-demand units), **ScannedCount** vs **Count** (returned), and client-measured **latency**. Request `ReturnConsumedCapacity` when the connection allows.

### 3. Data representation & precision

| Topic | Design |
|-------|--------|
| **Number (`N`) precision** | Serialize all `N` values as **strings** in the Go API and React UI (`json.Number` / branded string type). Never parse attribute values into JS `Number` for persistence. Supports Snowflake IDs, large integers, and high-precision decimals. Unit tests: values &gt; `2^53 - 1`. |
| **DynamoDB JSON vs plain JSON** | Global and per-panel toggle: **DynamoDB JSON** (`{"S":"x"}`, `{"N":"123"}`) for copy/paste with CLI/SDK; **plain JSON** for human editing. Same toggle for import buffer and export. |
| **TTL & timestamps** | If table has TTL, render TTL field as **human-readable datetime** with UTC; epoch values elsewhere show formatted date on hover/detail. |
| **Binary (`B`)** | Base64 in JSON view; hex preview in grid optional. |

### 4. Item viewer & editor

- Grid + document inspector; type-aware attribute editing.
- **Create / update / delete** with confirmation for destructive actions (disabled when read-only lock on).
- **Put vs UpdateItem:** full replace vs update expression for partial updates.
- **Optimistic locking (optional):** on edit, attach `ConditionExpression` `attribute_exists(pk) AND #v = :expectedVersion` (or compare-and-set on a user-chosen attribute / digest of item). Surface `ConditionalCheckFailedException` with merge UI (Phase 2).
- **Staged edits:** diff view before commit; discard restores row state from last fetch.

### 5. Export & import (local testing & data movement)

- **Export:** current page or all loaded pages to **JSON** (respecting DynamoDB JSON toggle) and **CSV** (flatten top-level scalars; nested `M`/`L` as JSON strings in cells).
- **Import:** bulk **JSON** array → `BatchWriteItem` with exponential backoff on `UnprocessedItems` and progress UI.
- **Read-only connections:** export allowed; import blocked.

### 6. Local-only table tooling

When the connection uses a **local/custom endpoint** (DynamoDB Local, LocalStack):

- **Create table** from UI (key schema, billing mode, TTL attribute).
- **Seed sample items** or **clone schema** from a described table (copy key/GSI definitions, not data—or optional small sample).
- **Delete table** with typed confirmation.

On **real AWS endpoints**, table create/delete remains **disabled** (control-plane non-goal) to avoid accidental production damage.

### 7. Safety guardrails

| Guardrail | Detail |
|-----------|--------|
| **Read-only lock** | Connection-level hard stop on writes (see above). |
| **Destructive actions** | Typed confirmation (table name + key); bulk delete shows count. |
| **Scan limits** | Default page size cap; prominent cost warning before large scans; show scanned vs returned in metrics. |
| **Production banner** | Red banner on prod-tagged connections; pairs with read-only default suggestion (opt-in). |
| **Dry-run** | Preview UpdateItem / DeleteItem / batch payload before submit (Phase 2). |
| **Audit log** | Append-only local log of mutations (who/when/profile — no item body unless opted in). |

## Phased roadmap

### Phase 1 — Docker-first MVP (local testing)

**Milestone 1.1 — Skeleton & connectivity**

- Go API: health, `ListTables`, `DescribeTable`, connection test (`GetCallerIdentity`).
- Credential resolution (env, profile file, SSO cache with clear errors); document split `~/.aws` mounts.
- React: connection screen, table list, **region switcher** (single region per session).
- **DynamoDB JSON vs plain JSON** toggle on item JSON viewer.
- API contract: **`N` types as strings** end-to-end.
- Dockerfile + compose example (split AWS volume mounts); CI: lint, test, build image (no publish yet).

**Milestone 1.2 — Read path & grid**

- Query and scan with pagination; GSI/LSI selection.
- **Schemaless grid**: pin PK/SK, column hide/show (basic).
- **Query metrics:** consumed capacity, scanned vs returned, latency.
- TTL attribute surfaced from `DescribeTable`; basic epoch hover formatting.
- **Export** current results as JSON (page scope).

**Milestone 1.3 — Write path & local tooling**

- PutItem, UpdateItem, DeleteItem with confirmations; single-item **staged diff** then commit.
- **Read-only lock** (connection setting, enforced server-side).
- **Local endpoints only:** create table + seed via UI or compose seed job; document schema clone as Phase 2.
- DynamoDB Local + LocalStack documented and tested in compose.
- JSON **import** via `BatchWriteItem` (single-table, backoff) for local testing.

**Exit criteria:** A developer can clone the repo, run Docker Compose with split SSO cache mount, point at LocalStack or a mounted AWS profile, browse/edit items with safe number handling, and seed a local table.

### Phase 2 — TablePro-style UX, PartiQL & SSO polish

**Milestone 2.1 — Workspace & grid ergonomics**

- **Multi-tab workspace** (tables, queries, PartiQL).
- **Environment banners** (local / staging / prod).
- Grid: column reorder, sparse column discovery, **multi-row staged edits**, duplicate item, **bulk delete**.
- Saved queries per table; cancel in-flight scan/query.

**Milestone 2.2 — PartiQL, metrics & edits**

- **PartiQL editor** with history (`ExecuteStatement` / `BatchExecuteStatement`).
- Visual expression builder polish; dry-run for mutations.
- **Optimistic locking / conditional writes** on edit with conflict UI.
- TTL human-readable rendering; CSV export.
- Full **import** UX (progress, unprocessed retry).

**Milestone 2.3 — AWS SSO in Docker**

- **`dyno_data doctor`** for mount modes and token expiry.
- **In-UI OIDC device-code SSO login** (verification URL in host browser); read-write `sso/cache` documented.
- Optional HTTP basic auth for shared team Docker deploys.

**Exit criteria:** Daily-driver quality for engineers: multi-tab workflow, PartiQL, SSO re-auth without host CLI, and production guardrails (banner + read-only).

### Phase 3 — Native cross-platform packaging

- `go build` release matrix: `darwin/arm64`, `darwin/amd64`, `linux/amd64`, `linux/arm64`, `windows/amd64`.
- Embedded SPA in binary; installers and package manager automation (see [RELEASING.md](./RELEASING.md)).
- Optional code signing / notarization (macOS), Authenticode (Windows).
- Optional system tray / “Open dyno_data” OS menu.

**Exit criteria:** `brew install codenamecreate/tap/dyno_data`, Linux brew equivalent, and `winget install` documented and automated on tag.

## Non-goals (for now)

- **DynamoDB control plane on real AWS:** no create/delete table, update throughput, or IAM management against production endpoints.
- **Exception (local only):** table create/delete/seed and schema clone on **DynamoDB Local / LocalStack** only (see §6 above).
- Multi-tenant hosted SaaS.
- Real-time replication or stream consumption UI (possible future phase).

## Success metrics

- Time from `git clone` to viewing a LocalStack table **&lt; 10 minutes** (with Docker preinstalled).
- SSO works in Docker with **split mounts** (`config`/`credentials` ro, `sso/cache` rw) and Phase 2 **device-code** re-auth without terminal.
- Large `N` values round-trip without precision loss in automated tests.
- Single tagged release produces: multi-arch Docker image, checksumed binaries, and automated package manager PRs.

## Related documents

- [LOCAL_DEVELOPMENT.md](./LOCAL_DEVELOPMENT.md) — setup, Docker, testing.
- [RELEASING.md](./RELEASING.md) — versioning, CI/CD, distribution.