# Release & distribution guide

This document defines versioning, branching, changelog expectations, GitHub Releases, Docker image publishing, and native distribution via **Homebrew** (macOS and Linux) and **winget** (Windows).

## Versioning

- **Semantic Versioning 2.0.0** ([SemVer](https://semver.org/)):
  - **MAJOR:** incompatible API or configuration changes.
  - **MINOR:** backwards-compatible features.
  - **PATCH:** backwards-compatible fixes.
- Pre-1.0.0 releases may ship as `0.y.z` while the Docker MVP stabilizes.
- **Git tags:** `v1.2.3` (always prefixed with `v`).
- **Container tags:** `1.2.3`, `1.2`, `1`, and `latest` (on tag builds).

## Branching and tagging

| Branch | Purpose |
|--------|---------|
| `main` | Always releasable; protected; merges via PR. |
| `release/vX.Y` (optional) | Stabilization branch for large releases only. |
| `cursor/*` | Automated / agent feature branches. |

**Release flow**

1. Merge features to `main` with updated [CHANGELOG.md](../CHANGELOG.md) (Keep a Changelog format).
2. Create and push Git tag `vX.Y.Z` on `main`.
3. CI workflows build artifacts and publish automatically.

```bash
git checkout main && git pull
# Move CHANGELOG [Unreleased] into ## [X.Y.Z]
git commit -m "chore: prepare release vX.Y.Z"
git tag -a vX.Y.Z -m "Release vX.Y.Z"
git push origin main vX.Y.Z
```

## Changelog

Maintain **CHANGELOG.md** at the repository root using [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) sections: `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`, `Security`.

Unreleased work stays under `## [Unreleased]` until tag day.

## GitHub Releases (native binaries)

Workflow: [`.github/workflows/release.yml`](../.github/workflows/release.yml)

**Triggers**

- `push` to tags matching `v*`
- `workflow_dispatch` with optional `dry_run` (runs GoReleaser `--snapshot --clean` without publishing)

**Steps (summary)**

1. Build `web/` and copy `web/dist` → `embed/dist`.
2. `go vet ./...` and `go test ./...`.
3. [GoReleaser v2](https://goreleaser.com/) (`.goreleaser.yaml`) cross-builds static binaries (`CGO_ENABLED=0`) for:

   | GOOS | GOARCH |
   |------|--------|
   | darwin | arm64, amd64 |
   | linux | arm64, amd64 |
   | windows | amd64 |

4. Publishes archives named `dyno_data_{{version}}_{{os}}_{{arch}}` (`.tar.gz` on macOS/Linux, `.zip` on Windows) including `LICENSE` and `README.md`.
5. Attaches `checksums.txt` (SHA-256) and SPDX SBOMs per archive.
6. On tag push, [attests build provenance](https://github.com/actions/attest-build-provenance) for release binaries under `dist/`.

**Link-time metadata**

GoReleaser injects:

- `internal/api.ServerVersion` → release version (also returned by `/api/health` and `dyno_data version`).
- `main.buildCommit` → short Git commit.
- `main.buildDate` → build timestamp.

## Docker image release pipeline

Workflow: [`.github/workflows/docker-release.yml`](../.github/workflows/docker-release.yml)

**Registry:** `ghcr.io/codenamecreate/dyno_data`

**Triggers:** tag `v*` and `workflow_dispatch`.

**Image tags (semver):** `X.Y.Z`, `X.Y`, `X`, and `latest` on tag builds.

Multi-arch `linux/amd64` and `linux/arm64` via Buildx, with **provenance** and **SBOM** enabled.

The runtime image sets `ENV DYNO_DATA_ADDR=0.0.0.0:8080` so the API binds on all interfaces inside the container (see [deploy/docker/Dockerfile](../deploy/docker/Dockerfile)).

## Homebrew (macOS & Linux)

Workflow: [`.github/workflows/homebrew-bump.yml`](../.github/workflows/homebrew-bump.yml)

**Triggers:** GitHub Release `published`, or `workflow_dispatch` with `tag` input.

**Tap repo:** `codenamecreate/homebrew-tap` → `Formula/dyno_data.rb`

When `HOMEBREW_TAP_TOKEN` is **not** set, the workflow logs a skip message and exits **success** (releases are not blocked).

When set:

1. Downloads `checksums.txt` from the GitHub Release.
2. Renders `Formula/dyno_data.rb` via [`scripts/render-homebrew-formula.sh`](../scripts/render-homebrew-formula.sh) and [`packaging/homebrew/dyno_data.rb.tmpl`](../packaging/homebrew/dyno_data.rb.tmpl) (`on_macos` / `on_linux` arm64 and Intel tarballs, MIT licence, `dyno_data version` test).
3. Opens a PR against `codenamecreate/homebrew-tap`.

**User install**

```bash
brew tap codenamecreate/tap
brew install dyno_data
dyno_data serve --open
```

## winget (Windows)

Workflow: [`.github/workflows/winget-submit.yml`](../.github/workflows/winget-submit.yml)

**Package ID:** `CodenameCreate.DynoData` (adjust in `packaging/winget/` on first community review if needed).

**Triggers:** GitHub Release `published`, or `workflow_dispatch` with `tag` input.

When `WINGET_SUBMIT_TOKEN` is **not** set, the workflow logs a skip message and exits **success**.

When set:

1. Downloads `checksums.txt` from the release.
2. Renders portable-zip manifests via [`scripts/render-winget-manifests.sh`](../scripts/render-winget-manifests.sh) from [`packaging/winget/`](../packaging/winget/).
3. Opens a PR against `microsoft/winget-pkgs` under `manifests/c/CodenameCreate/DynoData/<version>/`.

Manifests are compatible with [`wingetcreate`](https://github.com/microsoft/winget-create) validation (`winget validate --manifest <dir>`).

**User install**

```powershell
winget install CodenameCreate.DynoData
dyno_data.exe serve
```

## Required GitHub secrets

| Secret | Used by | Purpose |
|--------|---------|---------|
| `GITHUB_TOKEN` | All workflows | Packages, releases (built-in). |
| `HOMEBREW_TAP_TOKEN` | `homebrew-bump.yml` | PAT with `contents: write` on `codenamecreate/homebrew-tap`. |
| `WINGET_SUBMIT_TOKEN` | `winget-submit.yml` | PAT with fork/PR access for `microsoft/winget-pkgs`. |

Optional later (not wired in Phase 3): Apple notarization, Windows Authenticode signing.

## First release checklist (`v0.1.0`)

1. Ensure `main` is green (`CI` workflow: `test-and-build` and `docker`).
2. Finalize [CHANGELOG.md](../CHANGELOG.md): move `[Unreleased]` entries under `## [0.1.0] - YYYY-MM-DD`.
3. Merge the release-prep PR to `main`.
4. Create tap repo `codenamecreate/homebrew-tap` (if not exists) with `main` branch and empty `Formula/` layout.
5. Add org/repo secrets `HOMEBREW_TAP_TOKEN` and `WINGET_SUBMIT_TOKEN` when ready for automated package-manager PRs (optional for the first tag).
6. Tag and push:

   ```bash
   git tag -a v0.1.0 -m "Release v0.1.0"
   git push origin v0.1.0
   ```

7. Confirm workflows: `Release`, `Docker Release` complete; GitHub Release contains binaries + `checksums.txt`.
8. After release publishes, `Homebrew Bump` and `Winget Submit` run (or skip gracefully without tokens).
9. Smoke test: `docker pull ghcr.io/codenamecreate/dyno_data:0.1.0`, download a native archive, `dyno_data serve --open`.

## CI overview

| Workflow | Trigger | Output |
|----------|---------|--------|
| `ci.yml` | PR / push `main`, `cursor/**` | test, vet, web build, go build, Docker build |
| `release.yml` | Tag `v*`, manual dry-run | GitHub Release binaries, checksums, SBOM, attestation |
| `docker-release.yml` | Tag `v*`, manual | Multi-arch GHCR image + provenance/SBOM |
| `homebrew-bump.yml` | Release published, manual | PR to tap (if token set) |
| `winget-submit.yml` | Release published, manual | PR to winget-pkgs (if token set) |

## Related documents

- [PLAN.md](./PLAN.md) — product phases and architecture
- [LOCAL_DEVELOPMENT.md](./LOCAL_DEVELOPMENT.md) — run and test locally