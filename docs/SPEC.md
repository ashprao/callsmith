# Callsmith — Product Specification v0.1

> **Status:** Draft · April 2026
> **Stack:** Go · Fyne v2 · Desktop (macOS, Linux, Windows)

---

## 1. Product Vision

Callsmith is a lightweight, professional desktop API client purpose-built for developers who test REST endpoints on AWS API Gateway. It removes the friction of configuring SigV4 signing, switching AWS profiles, and resolving credentials that generic clients force users to solve manually every session. It also works cleanly with any public REST API using standard auth, so developers do not need a second tool.

The guiding principle: **do one thing extremely well, and the other thing well enough.**

---

## 2. Target Users

| Persona | Description |
|---|---|
| **AWS backend developer** | Builds or maintains APIs deployed to API Gateway; needs fast, repeatable request testing with named AWS profiles or SSO sessions |
| **Full-stack developer** | Works across AWS-backed and external REST APIs; wants one lightweight client that handles both without tab-switching |
| **Platform/infrastructure engineer** | Troubleshoots signed requests and credential chains; needs a debug mode that exposes signing details without leaking secrets |

**Out of scope for v1:** QA engineers running automated test suites, teams needing shared collections, or anyone requiring API platform management.

---

## 3. Primary Use Cases

1. Fire a signed request to an API Gateway endpoint using a locally-configured AWS profile or SSO session, without touching the terminal.
2. Switch AWS profiles and regions quickly mid-session.
3. Inspect the full response — status, headers, formatted body — without copy-pasting into another tool.
4. Send standard REST requests to public endpoints with bearer token, basic auth, or API key auth.
5. Re-run a recent request with a single click and optionally tweak it.
6. Debug a SigV4 signing problem by examining canonical request details without exposing raw credentials.

---

## 4. MVP Feature List

### 4.1 Request Composer
- HTTP method selector: GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS
- URL input bar with inline validation
- Query parameter editor: key/value table, add/delete rows, auto-syncs with URL
- Header editor: key/value table, add/delete rows
- Request body editor: JSON (with syntax highlighting) and raw text modes
- Send button with non-blocking execution (UI stays responsive during request)

### 4.2 Response Viewer
- Status code, status text, and response time shown prominently
- Response headers table
- Response body viewer with pretty-print JSON formatting
- Copy-to-clipboard for body
- Error display for network failures or signing failures

### 4.3 AWS Credential and Signing Support
- Read named profiles from `~/.aws/config` and `~/.aws/credentials`
- Support SSO-backed profiles that are already resolved locally (no in-app SSO login flow in v1)
- Support assume-role chains that are locally resolved
- Support environment-variable credentials (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN`, `AWS_PROFILE`)
- Two AWS auth modes:
  - **AWS Profile** — selects a named profile from `~/.aws/config`; credentials are resolved by the AWS SDK chain (SSO, assume-role, static keys in the config file, environment variables)
  - **AWS Keys** — explicit entry of Access Key ID, Secret Access Key, and optional Session Token directly in the UI; useful for temporary credentials, cross-account testing, or environments without a local profile
- AWS SigV4 signing applied automatically when either AWS auth mode is selected
- Region selector bound to the active AWS workflow (can be overridden per request)
- Profile and region selection visible at a glance in the main UI

### 4.4 Standard Auth Support (non-AWS)
- No Auth
- Basic Auth (username + password, encoded at send time)
- Bearer Token
- API Key (header or query parameter, configurable key name)

### 4.5 History
- Persist the last N requests (target: 50) between launches
- History panel showing method, URL, status, and timestamp
- Click a history entry to reload it into the composer
- Clear history action

### 4.6 Persistence
- Remember last used AWS profile, region, auth mode, and request state across launches
- No account or cloud sync; local file storage only
- Sensitive values (secrets, tokens) stored with OS-level protection where feasible; never in plaintext in easily-discovered locations

### 4.7 Debug Mode
- Toggle to reveal signing diagnostics: canonical request, string-to-sign, signed headers list
- Credential values (secret key, session token) masked with `****`; access key ID partially visible
- Debug panel does not appear in the default layout; it is opt-in per-session

---

## 5. Non-Goals for MVP

These are explicit out-of-scope items. They are candidates for future versions but must not creep into v1.

- Postman-level feature parity of any kind
- Collection management or folder organization
- Scripting, pre-request hooks, or test automation
- OpenAPI / Swagger import or generation
- GraphQL support
- Team collaboration, shared workspaces, or cloud sync
- Plugin or extension architecture
- Embedded relational database (SQLite or similar) — use flat-file persistence unless clearly justified
- In-app AWS SSO login flow (rely on already-resolved local sessions)
- WebSocket or gRPC support
- Certificate pinning or mTLS configuration
- Proxy configuration UI
- Mock server

---

## 6. UX Principles

1. **First-class, not bolted-on.** The AWS workflow — profile picker, region, SigV4 — is part of the primary layout, not buried in settings.
2. **Low friction for repetition.** Sending the same request twice, or a small variation, requires minimal steps.
3. **Context always visible.** Selected auth mode, AWS profile, and region are always readable at a glance; the user is never guessing what context a request will run in.
4. **Opt-in complexity.** Debug details, extra headers, and body options are available without cluttering the default surface.
5. **Professional, not toylike.** Typography, spacing, and color choices should feel like a productivity tool, not a demo app. Fyne's default theme should be augmented or tuned rather than used raw.
6. **Errors are actionable.** Every error message tells the user what went wrong and what to check. Generic "request failed" messages are not acceptable.
7. **Desktop-native feel.** Keyboard shortcuts for Send, switching panels, and clearing fields are expected; mouse-only workflows are not the target.

---

## 7. Functional Requirements

### FR-01: Request Composition
- The user must be able to compose and send any of the seven supported HTTP methods.
- Query parameters edited in the table must reflect immediately in the URL bar and vice versa (bidirectional sync).
- The body editor must accept raw text and attempt JSON formatting on paste when the content-type is `application/json`.
- The user must be able to disable body input for methods that do not accept a body (GET, HEAD, DELETE by default, overridable).

### FR-02: Auth Selection
- Auth mode (No Auth, Basic, Bearer, API Key, AWS Profile, AWS Keys) is selected per-request.
- Switching auth mode replaces the auth configuration panel without clearing unrelated request fields.
- **AWS Profile** mode exposes a profile selector, region input, and optional service name field (default: `execute-api`).
- **AWS Keys** mode exposes Access Key ID, Secret Access Key, Session Token (optional), region, and service name fields. Secret Access Key and Session Token are masked in the UI. Neither value is persisted to disk.

### FR-03: AWS Credential Resolution
- On launch, Callsmith must discover available profiles from the standard AWS config files.
- It must resolve credentials lazily (at request time), not eagerly at startup.
- If a profile's credentials are expired or unresolvable, the error must be shown clearly before the request is sent.
- Environment credentials must take precedence when `AWS_ACCESS_KEY_ID` is set and "Environment" is the selected source.

### FR-04: SigV4 Signing
- Signing must conform to AWS Signature Version 4 specification.
- Canonical URI, query string, headers, and payload hash must be computed correctly.
- The `host`, `x-amz-date`, and `authorization` headers must be added automatically; the user must not need to set them manually.
- For requests with session tokens, `x-amz-security-token` must be included.

### FR-05: Response Display
- Status code and response time must be displayed immediately after the response arrives.
- Body content must be automatically pretty-printed if the response content-type is `application/json` or the body parses as valid JSON.
- Response headers must be viewable as a scrollable table.
- A failed network request (timeout, DNS failure, connection refused) must surface a clear message, not a crash.

### FR-06: History
- Every completed request (success or HTTP-level error) must be appended to local history.
- History must survive application restart.
- Clicking a history entry must restore the method, URL, headers, query params, body, and auth config to the composer.
- History must be capped at 50 entries by default; the oldest entries are dropped when the limit is exceeded.

### FR-07: Persistence
- The last active request state, auth mode, AWS profile, and region must be restored on next launch.
- Persistence must use a local file in the OS-appropriate config directory (`os.UserConfigDir()`).
- Tokens and credentials must not be persisted to disk. Only the profile name and auth mode selection are saved; secrets are re-read from the OS credential store or AWS files at runtime.

### FR-08: Debug Mode
- A debug panel must be activatable per-session.
- It must display: canonical request string, string-to-sign, signed headers list, and resolved access key ID (partially masked).
- It must never display the secret access key or session token in any form, masked or otherwise.
- Debug mode state does not persist between launches.

### FR-09: Non-blocking Execution
- Sending a request must not block the UI thread.
- A progress indicator must be visible while a request is in-flight.
- The user must be able to cancel an in-flight request.

---

## 8. Non-Functional Requirements

| ID | Requirement |
|---|---|
| NFR-01 | **Performance:** Request round-trip overhead from Callsmith (excluding network latency) must be under 50 ms for any request |
| NFR-02 | **Startup time:** Cold start to interactive UI on a developer MacBook must be under 2 seconds |
| NFR-03 | **Memory:** Idle memory footprint must stay under 80 MB |
| NFR-04 | **Crash safety:** A failed request must never crash the application; all goroutine panics must be recovered and surfaced as error messages |
| NFR-05 | **Portability:** Must build and run on macOS (arm64, amd64), Linux (amd64), and Windows (amd64) from a single codebase without platform-specific build tags except where strictly necessary |
| NFR-06 | **Security:** No credentials written to disk; no telemetry; no network calls except those explicitly initiated by the user |
| NFR-07 | **Binary size:** Single self-contained binary; target under 30 MB on macOS |
| NFR-08 | **Accessibility:** Support system font scaling; do not hard-code pixel sizes for text |
| NFR-09 | **Large response handling:** The response viewer must remain responsive and scroll smoothly for JSON payloads up to 5 MB. JSON pretty-printing must run off the main goroutine. Payloads exceeding 5 MB must be displayed up to a cap (first 5 MB rendered) with a visible truncation notice and an option to save the full body to a file; the UI must not buffer the entire body into memory before beginning to render |

---

## 9. Architecture Principles

### 9.1 Layer Map

```
┌─────────────────────────────────────────────────┐
│                   UI Layer                       │
│  Fyne widgets, layouts, event handlers           │
│  No business logic; no direct HTTP calls         │
└────────────────────┬────────────────────────────┘
                     │ calls
┌────────────────────▼────────────────────────────┐
│               Application Layer                  │
│  Request builder, session state, history manager │
│  Orchestrates auth, transport, persistence       │
└──────┬─────────────┬───────────────┬────────────┘
       │             │               │
┌──────▼──────┐ ┌────▼─────┐ ┌──────▼──────┐
│ Auth Layer  │ │ AWS Layer│ │ Persistence │
│ No Auth     │ │ Profile  │ │ Layer       │
│ Basic       │ │ resolver │ │ JSON files  │
│ Bearer      │ │ SigV4    │ │ OS config   │
│ API Key     │ │ signer   │ │ dir         │
│ SigV4 →────┼─┘          │ └─────────────┘
└─────────────┘ └──────────┘
                     │
┌────────────────────▼────────────────────────────┐
│              Transport Layer                     │
│  net/http client, timeout config, cancellation  │
│  No auth logic; receives a fully-built request  │
└─────────────────────────────────────────────────┘
                     │
┌────────────────────▼────────────────────────────┐
│            Diagnostics Layer                     │
│  Request/response logger, debug capture         │
│  Masking rules for sensitive fields             │
└─────────────────────────────────────────────────┘
```

### 9.2 Key Principles

- **Auth is a strategy, not a switch statement.** Define an `AuthProvider` interface. Each auth type is an implementation. AWS SigV4 is one implementation that depends on the AWS Layer. The request execution path calls `provider.Apply(req)` without knowing which type is active.
- **The AWS Layer is isolated.** AWS credential resolution, profile parsing, and SigV4 signing live in a dedicated package (`internal/awsauth`). No other package imports AWS-specific logic directly; it is accessed through the `AuthProvider` interface.
- **The UI layer owns no state.** Request state, history, and session state live in the Application Layer. The UI reads from and writes to the Application Layer via explicit data bindings or method calls; it does not model state internally.
- **Goroutines are owned, not leaked.** Each in-flight request runs in a managed goroutine with a `context.Context` for cancellation. The transport layer returns results on a channel; the UI layer receives them via Fyne's `fyne.Do()` or equivalent safe update mechanism.
- **Persistence is boring by design.** Use JSON marshaling to a config file in `os.UserConfigDir()`. No ORM, no embedded database, no migrations in v1. If the schema evolves, handle it with a version field and migration logic in the persistence package.
- **No global state.** Pass dependencies explicitly. The application struct is constructed once at startup and carries references to auth registry, history store, and config. No `init()` functions that mutate global variables.
- **Errors bubble up, not sideways.** Every function that can fail returns an error. Errors are not logged-and-swallowed inside packages; they are returned to the caller and ultimately surfaced in the UI as actionable messages.

### 9.3 Package Structure (Target)

```
callsmith/
├── main.go                    # Entry point, wires dependencies
├── internal/
│   ├── ui/                    # All Fyne UI code
│   │   ├── app.go             # Root window and layout
│   │   ├── composer.go        # Request composer panel
│   │   ├── response.go        # Response viewer panel
│   │   ├── history.go         # History panel
│   │   ├── authpanel.go       # Auth configuration panel
│   │   ├── awspanel.go        # AWS profile/region panel
│   │   └── debugpanel.go      # Debug overlay panel
│   ├── app/                   # Application layer
│   │   ├── session.go         # Current request state
│   │   ├── executor.go        # Orchestrates build→sign→send→parse
│   │   └── history.go         # History manager
│   ├── auth/                  # Auth abstraction
│   │   ├── provider.go        # AuthProvider interface
│   │   ├── noauth.go
│   │   ├── basic.go
│   │   ├── bearer.go
│   │   ├── apikey.go
│   │   └── sigv4.go           # Delegates to awsauth package
│   ├── awsauth/               # AWS-specific logic
│   │   ├── profiles.go        # Profile discovery and resolution
│   │   ├── credentials.go     # Credential resolution chain
│   │   └── signer.go          # SigV4 implementation
│   ├── transport/             # HTTP execution
│   │   └── client.go          # http.Client wrapper, cancellation
│   ├── persistence/           # Local storage
│   │   ├── config.go          # App config read/write
│   │   └── history.go         # History read/write
│   └── diagnostics/           # Debug and logging
│       ├── capture.go         # Request/response detail capture
│       └── mask.go            # Sensitive value masking rules
└── go.mod
```

---

## 10. Risks and Tradeoffs

| Risk | Likelihood | Impact | Mitigation |
|---|---|---|---|
| Fyne rendering quality does not meet "professional" bar | Medium | High | Audit default theme early; budget time to tune colors, spacing, and typography before MVP |
| AWS credential resolution edge cases (SSO, assume-role) are subtle | High | Medium | Use the official `aws-sdk-go-v2/config` loader rather than hand-rolling; wrap it, don't replace it |
| SigV4 signing bugs are hard to debug from the user side | Medium | High | Build the debug mode early; it is both a feature and a critical development tool |
| Fyne's cross-platform widget behavior differs across OSes | Medium | Medium | Test on all three target platforms before calling MVP done |
| History/persistence schema changes after users have data | Low | Medium | Version the config file schema from day one; even if migration is a no-op in v1, the mechanism must exist |
| Performance regression if response body is large (>1 MB) | Medium | Low | Stream response body; do not buffer the full body before rendering; consider a display cap with a "show more" option |
| JSON pretty-printing large payloads blocks the UI | Low | Medium | Run JSON formatting off the main goroutine |

**Key tradeoff:** Using Fyne v2 means accepting some constraint on visual polish compared to native widgets. The tradeoff is correct for this project because single-binary cross-platform deployment and a Go-native codebase are higher-priority than pixel-perfect native rendering.

---

## 11. Phased Roadmap

### Phase 1 — MVP (current spec)
All features in section 4. Functional, polished, shipped.

### Phase 2 — Power User
- Collection management: group requests into named collections, save to local disk
- Environment variables: define variables (e.g., `{{base_url}}`) and swap environment sets
- Response body comparison: diff two responses side by side
- Keyboard-first navigation finalization
- In-app AWS SSO login trigger (calls `aws sso login` subprocess)
- Export request as `curl` command

### Phase 3 — Workflows
- Pre-request and post-response scripting (embedded Tengo or Starlark; keep Go-native)
- Request chaining: use a response value as input to the next request
- OpenAPI 3 import: populate composer from a spec file
- Variable extraction from responses
- Basic assertion display (not test automation, but inline pass/fail indicators)

### Phase 4 — Team and Platform
- Collection sync via Git repository (local-first, no proprietary backend)
- Shared environment definitions in version-controlled YAML
- Optional lightweight embedded backend for teams (evaluate whether demand justifies it)
- Plugin API for additional auth providers

---

## 12. MVP Acceptance Criteria

The MVP is complete when all of the following pass:

### Request Composition
- [ ] User can send GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS requests to any reachable URL
- [ ] Query params edited in the table update the URL bar; params edited in the URL bar update the table
- [ ] Headers can be added, edited, enabled/disabled, and deleted
- [ ] Body editor accepts JSON and raw text; JSON is syntax-highlighted
- [ ] Send is non-blocking; a cancel button is available while the request is in-flight

### AWS Auth
- [ ] All named profiles from `~/.aws/config` are listed in the profile selector on first launch (AWS Profile mode)
- [ ] Environment credentials are available as a selectable source within AWS Profile mode
- [ ] A request to an API Gateway endpoint signed with a valid local profile returns the expected response
- [ ] A request with an expired or missing credential surfaces a clear error before sending
- [ ] AWS Keys mode accepts Access Key ID, Secret Access Key, and optional Session Token and produces a correctly signed request
- [ ] Secret Access Key and Session Token fields in AWS Keys mode are masked (password-style input) and are never written to disk
- [ ] Debug mode shows canonical request and string-to-sign; no raw secret key is displayed under any condition

### Standard Auth
- [ ] No Auth, Basic, Bearer, and API Key modes each produce a correctly-structured HTTP request verifiable by inspection of the debug panel or a test server
- [ ] Switching auth mode does not clear the URL, parameters, headers, or body

### Response Viewer
- [ ] Status code, status text, and response time are displayed after every completed request
- [ ] JSON response bodies are pretty-printed automatically
- [ ] Response headers are displayed in a scrollable list
- [ ] A network error (e.g., unreachable host) shows an actionable message, not a panic or blank screen

### History and Persistence
- [ ] Last 50 requests are retained across application restarts
- [ ] Clicking a history entry restores the full request state to the composer
- [ ] Last used AWS profile, region, and auth mode are restored on restart
- [ ] No tokens or secret credentials are written to any file on disk

### Non-Functional
- [ ] Cold start to interactive UI is under 2 seconds on a 2022-era MacBook
- [ ] Binary size is under 30 MB on macOS
- [ ] Application does not crash on any request error or malformed response
- [ ] UI remains responsive during a 10-second in-flight request
- [ ] Application builds cleanly on macOS arm64, macOS amd64, Linux amd64, and Windows amd64

---

*End of Callsmith MVP Specification v0.1*
