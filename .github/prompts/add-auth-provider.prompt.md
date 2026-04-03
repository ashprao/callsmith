---
description: "Implement a new AuthProvider for Callsmith — creates the implementation file, wires it into the auth registry, and adds it to the UI auth mode selector"
name: "Add Auth Provider"
argument-hint: "Auth type name (e.g. oauth2, oidc, digest, hawk)"
agent: "agent"
tools: [read, edit, search]
---

You are adding a new authentication provider to the Callsmith desktop API client.

Before writing any code, read [.github/copilot-instructions.md](../copilot-instructions.md) and [docs/SPEC.md](../../docs/SPEC.md). Pay particular attention to the Auth Layer rules and the MVP non-goals — if this auth type is explicitly out of scope for the current phase, stop and say so clearly.

## Context

The auth system uses the strategy pattern:
- `internal/auth/provider.go` defines the `AuthProvider` interface: `Apply(req *http.Request) error`
- Each auth type is a separate file in `internal/auth/`
- The Application Layer (`internal/app/executor.go`) calls `provider.Apply(req)` without knowing the concrete type
- The UI (`internal/ui/authpanel.go`) shows a mode selector that maps to provider constructors

## What to implement for `$ARGUMENTS`

### Step 1 — Read existing providers first

Search and read all files in `internal/auth/` to understand the exact pattern in use before writing anything new. If `internal/auth/` does not yet exist, note that and scaffold the interface first.

### Step 2 — Create `internal/auth/<name>.go`

Implement the `AuthProvider` interface. Rules:
- Struct name: `<Name>Auth` (e.g. `OAuth2Auth`)
- Constructor: `New<Name>Auth(...)` — accept only the fields required to `Apply` the auth; do not accept the full `app.Session`
- `Apply` must only modify the `*http.Request`; it must not make network calls (no token refresh in v1 unless the SPEC explicitly lists it)
- Return a descriptive `error` if required fields are missing or malformed
- Do not log anything; return errors

Example shape:
```go
// Package auth provides authentication strategies for Callsmith requests.
package auth

import "net/http"

// <Name>Auth applies <description> authentication to outgoing requests.
type <Name>Auth struct {
    // fields needed to sign/decorate the request
}

// New<Name>Auth constructs a <Name>Auth. Returns an error if required fields are empty.
func New<Name>Auth(...) (*<Name>Auth, error) { ... }

// Apply adds <name> authentication headers/params to req.
func (a *<Name>Auth) Apply(req *http.Request) error { ... }
```

### Step 3 — Wire into the auth registry

Find where the Application Layer or UI maps auth mode strings to provider constructors. Add `$ARGUMENTS` to that map/switch. Do not change anything else.

### Step 4 — Add to the UI auth mode selector

Find the auth mode selector widget in `internal/ui/authpanel.go`. Add the new mode label. If a configuration sub-panel is needed (e.g. fields for client ID, secret), add it following the same pattern as the nearest existing auth panel — do not invent a new pattern.

### Step 5 — Confirm no upward-layer imports

The `internal/auth/` package must not import `internal/ui/` or `internal/app/`. Verify this is the case after your changes.

## Output

After all edits, summarise:
- Files created and files modified
- Fields the user must supply in the UI to use this provider
- Any Phase 2+ capabilities that were intentionally left out and why
