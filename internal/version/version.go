// Package version exposes build-time metadata injected via -ldflags.
// All variables default to safe sentinel values so the binary is always
// runnable in development without any special build flags.
//
// To inject values at build time:
//
//	go build -ldflags "\
//	  -X github.com/ashprao/callsmith/internal/version.Version=1.0.0-beta.1 \
//	  -X github.com/ashprao/callsmith/internal/version.Commit=abc1234 \
//	  -X github.com/ashprao/callsmith/internal/version.BuildDate=2026-04-04T00:00:00Z" .
package version

// Version is the semver string for this build (e.g. "1.0.0-beta.1").
// Injected from the git tag by the Makefile and the release CI workflow.
var Version = "dev"

// Commit is the short git SHA of the commit this binary was built from.
var Commit = "none"

// BuildDate is the UTC timestamp at which the binary was compiled (ISO-8601).
var BuildDate = "unknown"
