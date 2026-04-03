# Contributing to Callsmith

This document covers how to build and test Callsmith locally, the branching
model, versioning policy, and the exact checklist to follow when cutting a
release.

---

## Local Development

### Prerequisites

| Requirement | Notes |
|---|---|
| Go 1.22+ | `go version` to check |
| Xcode Command Line Tools (macOS) | `xcode-select --install` |
| `libgl1-mesa-dev` + `xorg-dev` (Linux) | `sudo apt-get install libgl1-mesa-dev xorg-dev` |
| `fyne` CLI | `go install fyne.io/fyne/v2/cmd/fyne@v2.7.3` |

### Build commands

```bash
# Run directly (no binary produced)
go run .

# Build with version injected from FyneApp.toml (recommended)
make build

# Build without version injection (version shows as "dev")
go build -o Callsmith .

# Run all tests
make test

# Run static analysis
make vet

# Generate placeholder icon (required once before packaging)
make icon

# Package as macOS .app (macOS host only)
make package-darwin

# Package Linux tarball
make package-linux

# Validate readiness before tagging a release
make release-check
```

Full Makefile target reference: see the Makefile in the repo root.

---

## Branching Model

- **`main`** is always in a releasable state. Every commit on `main` must pass CI.
- Feature work happens on short-lived branches off `main` (e.g. `feature/aws-keys-auth`).
- Bug fixes follow the same pattern (e.g. `fix/about-dialog-label`).
- A Pull Request is required before merging into `main`. CI must be green.
- Do not commit directly to `main` except for trivial documentation fixes.

---

## Versioning Policy

Callsmith uses [Semantic Versioning](https://semver.org): `MAJOR.MINOR.PATCH`.

| Component | When to bump |
|---|---|
| `MAJOR` | Breaking change to behavior or major architectural replacement |
| `MINOR` | New user-visible feature added in a backward-compatible way |
| `PATCH` | Bug fix or internal improvement; no new features |

### Pre-release stages

Every significant milestone goes through these stages in order:

| Tag | Meaning |
|---|---|
| `vX.Y.Z-beta.N` | Feature-complete pre-release; publicly testable; may have known rough edges |
| `vX.Y.Z-rc.N` | Release candidate; no new features; bug fixes only; ready for final validation |
| `vX.Y.Z` | Stable release; all acceptance criteria met |

Increment `N` (1, 2, 3…) within a stage if additional builds are needed before
advancing. Reset `N` to 1 when advancing to the next stage.

---

## Release Checklist

Follow these steps **in order** every time you cut a release.

### 1. Update `FyneApp.toml`

Set `Version` to the bare semver string (no leading `v`):

```toml
Version = "1.0.0-beta.2"
Build   = 2          # increment Build by 1 each release
```

### 2. Update `CHANGELOG.md`

Prepend a new block above the previous entry:

```markdown
## [1.0.0-beta.2] - YYYY-MM-DD

### Fixed
- Description of what was fixed.

### Added
- Any new additions.
```

Leave the `<!-- New releases: prepend above this line -->` comment in place.

### 3. Commit both files

```bash
git add FyneApp.toml CHANGELOG.md
git commit -m "chore: release v1.0.0-beta.2"
git push origin main
```

Wait for the CI workflow (Gatekeeper) to pass before proceeding.

### 4. Run the local release check

```bash
make release-check
```

This validates that:
- `FyneApp.toml` `Version` matches the intended tag
- `CHANGELOG.md` has an entry for that version
- `go vet ./...` passes
- `go test ./...` passes

Fix any failures before continuing.

### 5. Tag and push

```bash
git tag v1.0.0-beta.2
git push origin v1.0.0-beta.2
```

The Release workflow fires automatically. Monitor it at:
`https://github.com/ashprao/callsmith/actions`

### 6. Verify the GitHub Release

Once the workflow completes (~5 minutes):
- Confirm all four artifacts are attached to the release.
- Confirm the release body contains the correct CHANGELOG entry.
- Confirm pre-release is checked for `-beta` and `-rc` tags.

---

## CI/CD Reference

See [docs/CICD.md](docs/CICD.md) for a full technical walkthrough of both
workflows, how to add a new platform target, and troubleshooting guidance.
