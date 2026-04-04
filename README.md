# Callsmith

A lightweight desktop API client for macOS, Linux, and Windows, written in Go with [Fyne v2](https://fyne.io).

Callsmith's primary focus is **frictionless testing of AWS API Gateway endpoints** using the local AWS credentials and SSO sessions already configured on your machine — no browser login, no credential copy-paste, no Postman AWS plugin.

---

## Features

- **AWS Profile auth** — signs requests using any named profile or active SSO session from `~/.aws/config` and `~/.aws/credentials`; no re-authentication required
- **AWS Keys auth** — signs requests using an explicitly provided Access Key ID, Secret Access Key, and optional Session Token; credentials are held in memory only and never written to disk
- **Standard auth methods** — Bearer token, HTTP Basic, API Key (header or query param), or no auth
- **Request composer** — HTTP method selector, URL bar, Params / Headers / Body tabs; query parameters stay in sync with the URL bar bidirectionally
- **Response viewer** — status code, response time, pretty-printed JSON body, response headers tab
- **Large-response handling** — displays first 32 KB instantly; full body available via "Save full body…" for any response size
- **Request history** — last 50 requests, click any entry to restore the full session
- **SigV4 debug panel** — shows the canonical request, string-to-sign, and masked access key ID for diagnosing signing issues
- **Persistent settings** — last-used auth mode, AWS profile, and region are restored on next launch; no credentials ever written to disk

---

## Screenshots

![Callsmith — AWS SigV4 request composer](assets/screenshot.png)

---

## Download

> **Pre-release:** the release pipeline is in place but no binaries have been published yet.
> The first tagged release (`v1.0.0-beta.1`) is coming shortly.

Once released, pre-built binaries will be available on the [Releases](https://github.com/ashprao/callsmith/releases) page. Until then, build from source using the instructions below.

| Platform | File (when available) |
|---|---|
| macOS (Apple Silicon) | `callsmith-darwin-arm64.zip` → `Callsmith.app` |
| macOS (Intel) | `callsmith-darwin-amd64.zip` → `Callsmith.app` |
| Linux amd64 | `callsmith-linux-amd64.tar.gz` → `callsmith` binary |
| Windows amd64 | `callsmith-windows-amd64.zip` → `Callsmith.exe` |

macOS: unzip, then move `Callsmith.app` to `/Applications`. On first launch, right-click → Open (Gatekeeper will block an unsigned app on double-click until you do this once).

Linux: extract the tarball, move the binary to somewhere on your `$PATH` (e.g. `~/.local/bin`).

AWS credentials are read from the standard locations (`~/.aws/config`, `~/.aws/credentials`, environment variables). Run `aws sso login --profile <name>` before launching if your SSO token has expired.

---

## Install via `go install`

If you already have Go installed you can install Callsmith directly without cloning the repository:

```bash
# Install a specific release (recommended while pre-release tags are the latest)
go install github.com/ashprao/callsmith@v1.0.0-beta.1

# Once stable releases are published, @latest will resolve correctly
go install github.com/ashprao/callsmith@latest
```

The `callsmith` binary is placed in `$GOPATH/bin` (typically `~/go/bin`). Make sure that directory is on your `$PATH`.

**Prerequisites** — Fyne requires a C compiler and OS graphics libraries, same as [Build from Source](#build-from-source):

| Platform | Requirement |
|---|---|
| macOS | Xcode Command Line Tools — `xcode-select --install` |
| Linux | `libgl1-mesa-dev` and `xorg-dev` via apt |
| Windows | A MinGW-w64 C compiler on `PATH` |

**Caveats**

- The version string shown in the app will read `dev` — `go install` does not inject build-time ldflags. This is cosmetic only.
- On macOS, `go install` produces a plain command-line binary, **not** a `.app` bundle. Run it from a terminal (`callsmith`) or add `~/go/bin` to your `$PATH`. There is no Dock icon. Use the release `.app` bundle from the [Download](#download) section if you want native macOS integration.

---

## Build from Source

Required only if you want to develop Callsmith or build for a platform not covered by the release artifacts.

### Prerequisites

| Dependency | Version | Notes |
|---|---|---|
| Go | 1.25+ | `go version` to check |
| Xcode Command Line Tools | latest | macOS only — `xcode-select --install` |
| `libgl1-mesa-dev` + `xorg-dev` | via apt | Linux only |
| `fyne` CLI | v2.7.3 | `go install fyne.io/fyne/v2/cmd/fyne@v2.7.3` |

### Commands

```bash
# Run directly without building
go run .

# Build a binary with version injected from FyneApp.toml
make build

# Run all tests
make test

# Package for the current platform
make package

# See all available targets
make
```

### Linux Desktop Launcher (Source Build)

If you have cloned the repository and want Callsmith to appear in your app menu (Activities), run:

```bash
make install-desktop
```

This packages for the current Linux host architecture and runs `scripts/linux-install-to-desktop.sh` to install locally to `~/.local/opt/callsmith` and create a launcher in `~/.local/share/applications`.

For the full contributor workflow — branching, versioning, and the release checklist — see [CONTRIBUTING.md](CONTRIBUTING.md).

---

## CI/CD

Two automated workflows run on [GitHub Actions](https://github.com/ashprao/callsmith/actions) — free for public repositories, no sign-up required.

| Workflow | Trigger | What it does |
|---|---|---|
| **CI** | Every push to `main` and every Pull Request | Runs `go vet`, `go test ./...`, and `go build` — must pass before any merge |
| **Release** | Pushing a version tag (e.g. `git push origin v1.0.0-beta.1`) | Builds and packages for all four platforms in parallel; creates a GitHub Release with downloadable artifacts |

Release artifacts produced per tag:

| File | Contents |
|---|---|
| `callsmith-darwin-arm64.zip` | `Callsmith.app` for Apple Silicon Macs |
| `callsmith-darwin-amd64.zip` | `Callsmith.app` for Intel Macs |
| `callsmith-linux-amd64.tar.gz` | Binary + LICENSE + README for Linux |
| `callsmith-windows-amd64.zip` | `Callsmith.exe` for Windows |

For a plain-English walkthrough of how the pipeline works and a full technical reference for contributors, see [docs/CICD.md](docs/CICD.md).

---

## Project Layout

```
callsmith/
├── main.go                    # Dependency wiring; starts the UI
├── FyneApp.toml               # App ID, version, copyright
├── Makefile                   # Build, package, and release targets
├── CHANGELOG.md               # Release history
├── CONTRIBUTING.md            # Branching, versioning, release checklist
├── assets/Icon.png            # App icon (placeholder; replace before stable release)
├── docs/
│   ├── SPEC.md                # Full product spec and phased roadmap
│   └── CICD.md                # CI/CD pipeline reference
├── tools/genicon/             # Placeholder icon generator (stdlib only)
└── internal/
    ├── version/     Build-time version, commit, and date variables
    ├── ui/          Root window, composer, response viewer, history, auth panels
    ├── app/         Session, executor, history manager
    ├── auth/        AuthProvider interface + NoAuth, Basic, Bearer, APIKey, SigV4, AWSKeys
    ├── awsauth/     AWS profile discovery, credential resolution, SigV4 signer
    ├── transport/   http.Client wrapper with context and cancellation
    ├── persistence/ Config and history JSON read/write
    └── diagnostics/ Canonical request capture and credential masking
```

---

## Security

- Credentials, session tokens, and secret keys are **never written to disk** under any circumstances.
- The `diagnostics` package masks the AWS secret access key and session token entirely; only a partially-obscured access key ID is shown in the debug panel.
- URL input is validated to reject non-HTTP/HTTPS schemes before any network call is made.
- No telemetry, no analytics, no network traffic except the single request triggered by the user pressing **Send**.

---

## Roadmap

| Phase | Status |
|---|---|
| Core request/response with SigV4 | ✅ MVP |
| Request history | ✅ MVP |
| SigV4 debug panel | ✅ MVP |
| Custom request timeout setting | Phase 2 |
| Environment / variable substitution | Phase 2 |
| Response search | Phase 2 |
| Collections and saved requests | Phase 3 |
| OpenAPI import | Phase 4 |

Full roadmap: [docs/SPEC.md](docs/SPEC.md)

---

## Built with AI

Callsmith was specified and built end-to-end using **[GitHub Copilot](https://github.com/features/copilot)** in agent mode, powered by the **Claude Sonnet 4.6** model.

The AI agent was used for:
- Authoring the full product spec ([docs/SPEC.md](docs/SPEC.md)) including architecture decisions, phased roadmap, and acceptance criteria
- Implementing all packages across every layer (UI, app, auth, AWS, transport, persistence, diagnostics)
- Diagnosing and fixing runtime issues (large-response hang, macOS menu duplication)
- Writing this README and the initial commit message

All code was reviewed and accepted by the human author. The architecture, product decisions, and security requirements were directed by the human author throughout.

---

## License

MIT © 2026 Ashwin Rao
