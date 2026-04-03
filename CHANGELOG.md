# Changelog

All notable changes to Callsmith are documented here.
Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Versioning follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [1.0.0-beta.1] - 2026-04-04

First public pre-release. The full MVP feature set is implemented and functional.
This release is aimed at developers who want to test AWS API Gateway endpoints
from their local machine without manual credential management.

### Added

- **Request composer** — HTTP method selector, URL bar, Params / Headers / Body
  tabs; query parameters stay in sync with the URL bar bidirectionally.
- **AWS Profile auth** — signs requests with AWS SigV4 using any named profile
  or active SSO session from `~/.aws/config` and `~/.aws/credentials`.
- **AWS Keys auth** — signs requests using explicitly provided Access Key ID,
  Secret Access Key, and optional Session Token; credentials held in memory
  only and never written to disk.
- **Standard auth methods** — No Auth, HTTP Basic, Bearer Token, API Key
  (send as header or query parameter).
- **Response viewer** — status code, response time (ms), pretty-printed JSON
  body, response headers tab, copy-to-clipboard.
- **Large-response handling** — displays first 32 KB; full body available
  via "Save full body…" for any response size.
- **Request history** — last 50 requests; click any entry to restore the full
  session including auth configuration.
- **SigV4 debug panel** — shows canonical request, string-to-sign, and masked
  access key ID for diagnosing signing issues.
- **Persistent settings** — last-used auth mode, AWS profile, region, and
  service are restored on next launch; no credentials ever written to disk.
- **Production build pipeline** — Makefile with `build`, `test`, `vet`,
  `package-darwin`, `package-linux`, `package-windows`, and `release-check`
  targets; version injected via ldflags from `FyneApp.toml`.
- **GitHub Actions CI** — vet + test + build gate on every push to `main`.
- **GitHub Actions release** — four-platform artifact build triggered by
  version tags; produces `callsmith-darwin-arm64.zip`,
  `callsmith-darwin-amd64.zip`, `callsmith-linux-amd64.tar.gz`,
  `callsmith-windows-amd64.zip`.

---

<!-- New releases: prepend a new ## [X.Y.Z] - YYYY-MM-DD block above this line -->
