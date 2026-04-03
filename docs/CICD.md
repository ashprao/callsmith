# CI/CD — How it Works

This document explains the Callsmith build and release pipeline in plain English,
followed by a technical reference for contributors and coding agents.

The technical sections (workflow walkthroughs, secrets, troubleshooting) are
populated once the workflow files are introduced in Phase 3 of the build
infrastructure milestone. Do not remove the stub sections — they are placeholders
for that work.

---

## Plain-English Overview

### Is it free?

Yes. GitHub Actions is **completely free for public repositories** — unlimited
minutes on all three runner types (macOS, Linux, Windows). Callsmith is MIT-
licensed and public, so this pipeline costs nothing to run.

---

### The two automated robots

Think of GitHub Actions as a robot assistant living on GitHub's servers. When
something specific happens in the repository, the robot wakes up, spins up a
fresh computer, and follows a set of instructions you have written in a file.
Callsmith has two sets of instructions — two separate robots.

---

#### Robot 1: The Gatekeeper (`ci.yml`)

**When does it wake up?**
Every time anyone pushes a commit to the `main` branch, or opens a Pull Request
targeting `main`. No exceptions — it cannot be skipped.

**What does it do?**
It starts a fresh Linux computer on GitHub's servers (takes about 30 seconds),
downloads the code, installs the Linux graphics libraries Fyne needs, then runs
three checks in order:

1. `go vet ./...` — Go's built-in static analyser. Catches obvious bugs like
   passing the wrong type to a function or unreachable code.
2. `go test ./...` — runs all unit tests.
3. `go build .` — compiles the app to confirm nothing is broken at the package
   level.

If any of these fail, the robot marks the run as failed and GitHub shows a red ✗
on the commit or Pull Request. With branch protection enabled, a failing CI run
**blocks the PR from being merged** — it is a hard gate, not advisory.

**Output:** pass/fail status only. Nothing is uploaded or released.

**Duration:** ~1–2 minutes.

---

#### Robot 2: The Release Builder (`release.yml`)

**When does it wake up?**
Only when you push a git tag that starts with `v` — for example `v1.0.0-beta.1`,
`v1.0.0-rc.1`, or `v1.0.0`. A normal commit push does not trigger it. You are
in full control of when a release fires because you must manually run `git tag`
and `git push origin <tag>`.

**What does it do?**
It spins up **four computers simultaneously**, one per platform, and they all
work in parallel:

- **Apple Silicon Mac** (`macos-latest`): builds natively for arm64, runs
  `fyne package` to create a proper `.app` bundle with the icon and all macOS
  metadata, zips it.
- **Intel Mac** (`macos-13`): same process for amd64.
- **Linux machine** (`ubuntu-latest`): builds the binary and packages it into a
  `.tar.gz` alongside the LICENSE and README.
- **Windows machine** (`windows-latest`): builds the `.exe` with the Windows GUI
  flag and packages it into a `.zip`.

All four run at the same time. When all four finish, a **fifth step** runs: it
collects all four packages and creates a GitHub Release at the tag you pushed,
attaching all four files as downloads.

A developer who wants to use Callsmith goes to the GitHub Releases page, clicks
the release for their platform, and downloads one file.

**Output:** four downloadable artifacts + a GitHub Release entry.

**Duration:** ~4–6 minutes (parallel).

---

### The version number — how it flows end to end

1. Edit `FyneApp.toml` and set `Version = "1.0.0-beta.1"` (no leading `v`).
2. Update `CHANGELOG.md` with the release notes for that version.
3. Commit both and push to `main`. The Gatekeeper runs and gives a green ✓.
4. Run: `git tag v1.0.0-beta.1` then `git push origin v1.0.0-beta.1`.
5. The Release Builder wakes up, strips the `v` from the tag name, and passes
   `1.0.0-beta.1` into the Go compiler via `-ldflags`, so the binary itself knows
   its own version string.
6. The app's About dialog shows `1.0.0-beta.1` — read from the binary at runtime,
   not from a hardcoded string in source.

---

### What if something goes wrong?

- **CI fails on a PR:** fix the code, push a new commit — CI reruns automatically.
- **Release fails mid-run:** delete the tag on GitHub
  (`git push origin --delete v1.0.0-beta.1`), fix the problem, re-push the tag.
  The release entry is removed cleanly.
- **Wrong tag pushed:** same deletion process. No permanent damage — git tags are
  lightweight and deletable.

---

### Workflow trigger summary

| | Gatekeeper (`ci.yml`) | Release Builder (`release.yml`) |
|---|---|---|
| Trigger | Push to `main`; any PR to `main` | Push of a `v*` tag only |
| Platforms | Linux only | macOS arm64 + amd64, Linux, Windows |
| Output | Pass/fail status | 4 downloadable release artifacts |
| Duration | ~1–2 min | ~4–6 min (parallel) |
| Cost | Free | Free |
| You control it? | No — automatic | Yes — you choose when to tag |

---

## Technical Reference

---

### Workflow map

| File | Trigger | Jobs | Output |
|---|---|---|---|
| `.github/workflows/ci.yml` | Push to `main`; any PR targeting `main` | `build` (ubuntu-latest) | Pass/fail status; blocks PR merge if failed |
| `.github/workflows/release.yml` | Push of any `v*` tag | `build` × 4 (matrix), then `release` | Four platform artifacts + GitHub Release |

---

### `ci.yml` — step-by-step walkthrough

The CI workflow runs a single job on `ubuntu-latest` and exits as soon as any
step fails.

| Step | What and why |
|---|---|
| `actions/checkout@v4` | Checks out the repo at the commit that triggered the run |
| `actions/setup-go@v5` | Installs the Go version declared in `go.mod`; caches the module download cache to speed up subsequent runs |
| `apt-get install libgl1-mesa-dev xorg-dev` | Fyne requires OpenGL and X11 headers to compile on Linux; without these `go build` fails with CGO errors |
| `go vet ./...` | Go's built-in static analyser; catches type mismatches, unreachable code, incorrect format strings |
| `go test ./...` | Runs all unit tests |
| `go build .` | Confirms the entire dependency graph compiles cleanly; no ldflags here since this is a validation-only build |

**To add a new check** (e.g. `staticcheck` or `golangci-lint`): add a step after
`go vet` in `ci.yml`. Keep the job on `ubuntu-latest` — it is the fastest runner.

---

### `release.yml` — step-by-step walkthrough

#### Version derivation

The tag `v1.0.0-beta.1` is stripped of its leading `v` using shell parameter
expansion (`${GITHUB_REF_NAME#v}`), producing `1.0.0-beta.1`. This bare string
is used in two places: the `-ldflags` `-X` injection and `fyne package --appVersion`.

#### Matrix strategy

Four jobs run in parallel, one per platform. `fail-fast: false` means a failure
on one platform does not cancel the others — you get full information about all
failures in a single run.

#### macOS — the binary swap

`fyne package` internally rebuilds the binary without ldflags, so the app bundle
would show `"dev"` as the version. The fix:

1. Build the binary with full ldflags: `go build -ldflags "..." -o Callsmith .`
2. Run `fyne package` to create the `.app` bundle (icon, `Info.plist`, entitlements).
3. Overwrite the bundle's binary: `cp Callsmith Callsmith.app/Contents/MacOS/Callsmith`
4. Zip: `zip -r callsmith-darwin-arm64.zip Callsmith.app`

#### Linux

A plain binary is packaged into a `.tar.gz` alongside `LICENSE` and `README.md`.

#### Windows

`-H windowsgui` suppresses the console window. `fyne package -os windows` handles
icon embedding into the `.exe` PE manifest. The ldflags-built binary is then
substituted for the fyne-packaged one using the same swap technique as macOS.

#### Artifact retention

Artifacts are kept for 7 days (`retention-days: 7`). They are only needed until
the release job attaches them to the GitHub Release.

#### Release job

Depends on all four `build` jobs (`needs: build`). Downloads all artifacts into
`dist/`, extracts the relevant CHANGELOG section using `awk`, then calls
`gh release create` to publish. The `--prerelease` flag is set automatically
when the tag contains `-beta` or `-rc`.

---

### Adding a new platform target

To add, say, `linux/arm64`:

1. Add an entry to the `matrix.include` list in `release.yml`:
   ```yaml
   - os: ubuntu-latest
     goos: linux
     goarch: arm64
     label: linux-arm64
     artifact: callsmith-linux-arm64.tar.gz
   ```
2. The Linux packaging step reads `GOARCH` from the matrix. Verify cross-compilation
   locally first:
   ```bash
   GOOS=linux GOARCH=arm64 go build -o callsmith-arm64 .
   file callsmith-arm64   # should report: ELF 64-bit LSB executable, ARM aarch64
   ```
3. Update `CONTRIBUTING.md` and this document to list the new artifact.

---

### Secrets and permissions

The release workflow sets `permissions: contents: write`. This grants
`GITHUB_TOKEN` the ability to create releases and upload assets. No additional
secrets are required for unsigned builds.

If code signing is added in a future phase:
- macOS notarization: `APPLE_DEVELOPER_ID`, `APPLE_TEAM_ID`, `APPLE_NOTARIZATION_PASSWORD` as repository secrets.
- Windows signing: certificate secret.

---

### Local simulation before tagging

```bash
make release-check    # validates version, changelog, vet, test
make package-darwin   # produces callsmith-darwin-arm64.zip (macOS host only)
make package-linux    # produces callsmith-linux-amd64.tar.gz
```

---

### Troubleshooting

| Problem | Likely cause | Fix |
|---|---|---|
| CI fails: `libGL.so: cannot open shared object file` | Linux graphics deps not installed | Check the `apt-get install` step ran without error |
| CI fails: `fyne not found` | `fyne` CLI not on PATH | Confirm `go install` ran and `GOPATH/bin` is on PATH |
| Release fails: `gh: release already exists` | Tag deleted and re-pushed after release was created | Delete the release on GitHub before re-pushing the tag |
| macOS `.app` shows version `dev` | Binary swap step failed | Confirm `cp Callsmith Callsmith.app/Contents/MacOS/Callsmith` ran after `fyne package` |
| `make release-check` fails: CHANGELOG entry not found | CHANGELOG missing entry for current version | Add a `## [X.Y.Z]` block before tagging |
| `fyne package` fails: `Icon.png not found` | `assets/Icon.png` missing | Run `make icon` |
