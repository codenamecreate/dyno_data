# Release & distribution guide

This document defines versioning, branching, changelog expectations, GitHub Releases, Docker image publishing, and native distribution via **Homebrew** (macOS and Linux) and **winget** (Windows).

## Versioning

- **Semantic Versioning 2.0.0** ([SemVer](https://semver.org/)):
  - **MAJOR:** incompatible API or configuration changes.
  - **MINOR:** backwards-compatible features.
  - **PATCH:** backwards-compatible fixes.
- Pre-1.0.0 releases may ship as `0.y.z` while the Docker MVP stabilizes.
- **Git tags:** `v1.2.3` (always prefixed with `v`).
- **Container tags:** `1.2.3`, `1.2`, `1`, and `latest` (see below).

## Branching and tagging

| Branch | Purpose |
|--------|---------|
| `main` | Always releasable; protected; merges via PR. |
| `release/vX.Y` (optional) | Stabilization branch for large releases only. |
| `cursor/*` | Automated / agent feature branches. |

**Release flow**

1. Merge features to `main` with updated [CHANGELOG.md](../CHANGELOG.md) (Keep a Changelog format).
2. Create GitHub Release from tag `vX.Y.Z` on `main`.
3. CI workflows triggered by `push: tags: ['v*']` build artifacts and publish.

```bash
# Maintainer-local (CI is source of truth for artifacts)
git checkout main && git pull
# Update CHANGELOG.md for X.Y.Z
git commit -m "chore: prepare release vX.Y.Z"
git tag -a vX.Y.Z -m "Release vX.Y.Z"
git push origin main vX.Y.Z
```

## Changelog

Maintain **CHANGELOG.md** at the repository root using [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) sections: `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`, `Security`.

Unreleased work stays under `## [Unreleased]` until tag day.

## GitHub Releases

Each release should include:

- **Title:** `vX.Y.Z` or human-friendly name + version.
- **Body:** Changelog section for that version + highlights.
- **Assets:**
  - `checksums.txt` (SHA-256 for all binaries)
  - Per-platform archives: `dyno_data_X.Y.Z_darwin_arm64.tar.gz`, `..._windows_amd64.zip`, etc.
  - Optional: `sbom.spdx.json` (generated in CI)
  - **Attestation / provenance** (see Docker section)

Use GitHub’s auto-generated release notes as a supplement, not a replacement for CHANGELOG.md.

## Docker image release pipeline

### Registry targets

- **Primary:** GitHub Container Registry — `ghcr.io/codenamecreate/dyno_data`
- **Optional mirror:** Docker Hub — `codenamecreate/dyno_data`

### Multi-architecture builds

Build **`linux/amd64`** and **`linux/arm64`** with `docker buildx` in GitHub Actions on tag push.

**Tagging strategy**

| Tag | When |
|-----|------|
| `X.Y.Z` | Exact release |
| `X.Y` | Latest patch in minor line |
| `X` | Latest minor in major line (after 1.0) |
| `latest` | Latest stable on `main` release |
| `sha-<short>` | Every `main` build (optional, for pinning) |

### Example workflow sketch

```yaml
# .github/workflows/docker-release.yml (to be added with Dockerfile)
on:
  push:
    tags: ['v*']
permissions:
  contents: read
  packages: write
  id-token: write   # provenance
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: docker/setup-qemu-action@v3
      - uses: docker/setup-buildx-action@v3
      - uses: docker/login-action@v3
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}
      - uses: docker/build-push-action@v6
        with:
          platforms: linux/amd64,linux/arm64
          push: true
          tags: |
            ghcr.io/codenamecreate/dyno_data:${{ github.ref_name }}
            ghcr.io/codenamecreate/dyno_data:latest
          provenance: true
          sbom: true
```

### SBOM and provenance

- Enable **build provenance** and **SBOM** via BuildKit / `docker/build-push-action` (as above).
- Store SPDX JSON as a release artifact for compliance-minded users.
- Document how to verify: `cosign verify` / GitHub attestation API (when policy is finalized).

## Native cross-platform releases

### Build matrix (Go)

| OS | Arch | Artifact |
|----|------|----------|
| darwin | arm64, amd64 | `.tar.gz` with `dyno_data` binary + LICENSE |
| linux | arm64, amd64 | `.tar.gz` |
| windows | amd64 | `.zip` |

**CI job (outline):** `go test ./...` → cross-compile with `GOOS`/`GOARCH` → archive → upload to GitHub Release → generate `checksums.txt`.

### Code signing and notarization

| Platform | Requirement |
|----------|-------------|
| **macOS** | Sign with Developer ID Application certificate; **notarize** with `notarytool`; staple ticket. CI secrets: `APPLE_CERTIFICATE`, `APPLE_CERTIFICATE_PASSWORD`, `APPLE_ID`, `APPLE_APP_SPECIFIC_PASSWORD`, `APPLE_TEAM_ID`. |
| **Windows** | **Authenticode** sign `.exe` with OV/EV cert; timestamp server. Secret: `WINDOWS_SIGNING_CERT` (or Azure Trusted Signing). |
| **Linux** | GPG-sign release manifests and checksums; optional `.deb`/`.rpm` with distro keys later. |

Unsigned nightly builds may be published as pre-releases until certificates are configured.

### Checksums

```bash
sha256sum dist/* > checksums.txt
```

Publish `checksums.txt` on every release. Package manager automation should verify checksums before uploading.

## Homebrew (macOS & Linux)

### Tap repository

Host formulae in **`codenamecreate/homebrew-tap`** (separate repo).

**Layout**

```text
homebrew-tap/
├── Formula/
│   └── dyno_data.rb          # macOS + Linux CLI binary
└── README.md
```

**Formula pattern (binary release)**

- `url` → GitHub release tarball for the current version.
- `sha256` → from release checksums.
- `license` → `MIT`
- `depends_on` → none (static Go binary) or `openssl@3` only if linking changes.
- On Apple Silicon and Intel, use `on_macos` / `on_linux` blocks or separate bottle URLs when using `brew fetch --force`.

**Linux Homebrew:** Same formula with Linux bottles or source-less binary install from GitHub releases (`brew install dyno_data` on Linuxbrew).

### Automated bump on release

GitHub Action in **dyno_data** (on tag):

1. Download release tarball and compute SHA256 (or read from `checksums.txt`).
2. Open PR to `codenamecreate/homebrew-tap` updating `dyno_data.rb` `url`, `version`, `sha256`.
3. Use a PAT or GitHub App token with `contents: write` on the tap repo.

Alternative: [homebrew-release-action](https://github.com/marketplace/actions/homebrew-update) or custom `brew bump-formula-pr` in a macOS runner.

**Install instructions (user-facing)**

```bash
brew tap codenamecreate/tap
brew install dyno_data
dyno_data serve
```

## winget (Windows)

### Manifest location

Submit to **[microsoft/winget-pkgs](https://github.com/microsoft/winget-pkgs)** under:

`manifests/c/Coalesce/dyno_data/` (publisher folder naming per winget conventions — align with legal entity name).

### Tooling

- **[wingetcreate](https://github.com/microsoft/winget-create)** CLI to bootstrap manifests.
- Validate locally: `winget validate --manifest <path>`.

**Manifest trio**

- `<version>/Coalesce.DynoData.installer.yaml`
- `<version>/Coalesce.DynoData.locale.en-US.yaml`
- `Coalesce.DynoData.yaml` (versioned manifest index)

**Installer type:** `zip` portable or `exe` if an installer is shipped (preferred: portable zip with single `dyno_data.exe`).

### Automated submission

On release tag, GitHub Action:

1. Run `wingetcreate update Coalesce.DynoData -v X.Y.Z -u <release-url> -s <sha256>`.
2. Fork `winget-pkgs`, branch, open PR via `gh pr create` (bot account or maintainer PAT).

Winget PRs are human-reviewed by the community; expect latency of days, not minutes.

**User install**

```powershell
winget install Coalesce.DynoData
```

(Exact package ID finalized at first submission.)

## Release checklist

### Pre-release

- [ ] All blocking issues for milestone closed
- [ ] `CHANGELOG.md` updated; version bumped in code (`cmd/dyno_data/version.go` or ldflags)
- [ ] Integration tests green on `main`
- [ ] Security scan (Dependabot, `govulncheck`, `npm audit`) reviewed

### Tag and build

- [ ] Tag `vX.Y.Z` pushed
- [ ] GitHub Release created with notes
- [ ] Multi-arch Docker image pushed to GHCR (+ Docker Hub if applicable)
- [ ] Native binaries attached with `checksums.txt`
- [ ] SBOM / provenance published

### Distribution

- [ ] Homebrew tap PR merged
- [ ] winget-pkgs PR opened (and tracked)
- [ ] README install section updated if commands changed

### Post-release

- [ ] Verify `docker pull ghcr.io/codenamecreate/dyno_data:X.Y.Z`
- [ ] Smoke test: `brew install` / `winget install` on clean VMs
- [ ] Announcement (discussions / social) if applicable

## CI overview (planned workflows)

| Workflow | Trigger | Output |
|----------|---------|--------|
| `ci.yml` | PR, push to `main` | test, lint, build web, build go |
| `docker-release.yml` | Tag `v*` | Multi-arch image + attestations |
| `release.yml` | Tag `v*` | GitHub Release binaries + checksums + SBOM |
| `homebrew-bump.yml` | Tag `v*` | PR to tap repo |
| `winget-submit.yml` | Tag `v*` | PR to winget-pkgs |

Secrets required (org-level): Apple signing, Windows signing, `HOMEBREW_TAP_TOKEN`, `WINGET_SUBMIT_TOKEN`.

## Related documents

- [PLAN.md](./PLAN.md) — product phases and architecture
- [LOCAL_DEVELOPMENT.md](./LOCAL_DEVELOPMENT.md) — run and test locally