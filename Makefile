# Callsmith — build, package, and release tooling.
#
# Usage:
#   make build            Build a development binary (version = "dev")
#   make test             Run all tests
#   make vet              Run go vet
#   make package-darwin   Package a .app bundle for macOS (requires macOS host)
#   make package-linux    Build and tar the Linux binary
#   make package-windows  Build and zip the Windows binary (requires MinGW on PATH)
#   make clean            Remove all build and package artifacts
#   make release-check    Validate readiness before pushing a tag
#
# VERSION is read from FyneApp.toml by default.  Override for CI:
#   make build VERSION=1.0.0-beta.1

# ── Version ──────────────────────────────────────────────────────────────────
VERSION  ?= $(shell grep '^Version' FyneApp.toml | sed 's/Version *= *"\(.*\)"/\1/')
COMMIT   := $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
BUILD_DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

PKG       := github.com/ashprao/callsmith/internal/version
LDFLAGS   := -X '$(PKG).Version=$(VERSION)' \
             -X '$(PKG).Commit=$(COMMIT)' \
             -X '$(PKG).BuildDate=$(BUILD_DATE)'

# ── Output names ─────────────────────────────────────────────────────────────
BINARY    := Callsmith
APP_DARWIN_ARM64 := callsmith-darwin-arm64.zip
APP_DARWIN_AMD64 := callsmith-darwin-amd64.zip
APP_LINUX        := callsmith-linux-amd64.tar.gz
APP_WINDOWS      := callsmith-windows-amd64.zip

.PHONY: help build test vet package-darwin package-linux package-windows clean release-check icon

# ── Help (default) ───────────────────────────────────────────────────────────
help: ## Show this help message
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage: make \033[36m<target>\033[0m\n\nTargets:\n"} \
		/^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@printf "\nVERSION=%s  COMMIT=%s\n\n" "$(VERSION)" "$(COMMIT)"

# ── Development ──────────────────────────────────────────────────────────────
build: ## Build a binary with version injected from FyneApp.toml
	go build -ldflags "$(LDFLAGS)" -o $(BINARY) .

test: ## Run all tests
	go test ./...

vet: ## Run go vet static analysis
	go vet ./...

icon: ## Regenerate assets/Icon.png placeholder (run once; commit the result)
	go run ./tools/genicon

# ── Packaging ────────────────────────────────────────────────────────────────
# macOS: fyne package creates the .app bundle structure, then we swap its
# internal binary with one built using our full ldflags.  This is required
# because fyne package rebuilds the binary internally without ldflags support.
package-darwin: ## Package a .app bundle for macOS — requires macOS host and fyne CLI
	@echo "→ Building macOS binary with ldflags..."
	go build -ldflags "$(LDFLAGS)" -o $(BINARY) .
	@echo "→ Creating .app bundle via fyne package..."
	fyne package -os darwin -icon assets/Icon.png --appVersion $(VERSION) --appID io.github.ashprao.callsmith
	@echo "→ Swapping binary inside .app bundle..."
	cp $(BINARY) Callsmith.app/Contents/MacOS/Callsmith
	@echo "→ Zipping .app..."
	zip -r $(APP_DARWIN_ARM64) Callsmith.app
	@echo "✓ $(APP_DARWIN_ARM64)"

package-linux: ## Build and tar the Linux amd64 binary
	@echo "→ Building Linux binary with ldflags..."
	GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o callsmith .
	@echo "→ Creating tarball..."
	tar czf $(APP_LINUX) callsmith LICENSE README.md
	rm callsmith
	@echo "✓ $(APP_LINUX)"

package-windows: ## Build and zip the Windows amd64 binary — requires MinGW on PATH
	@echo "→ Building Windows binary with ldflags..."
	GOOS=windows GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -H windowsgui -o Callsmith.exe .
	@echo "→ Creating zip..."
	zip $(APP_WINDOWS) Callsmith.exe LICENSE README.md
	rm Callsmith.exe
	@echo "✓ $(APP_WINDOWS)"

# ── Release gate ─────────────────────────────────────────────────────────────
# Run this before pushing a tag.  It checks that FyneApp.toml version matches
# the intended tag, that CHANGELOG.md has an entry for it, and that vet + test pass.
release-check: ## Validate readiness before pushing a tag (version, changelog, vet, test)
	@echo "Version from FyneApp.toml: $(VERSION)"
	@grep -q "\[$(VERSION)\]" CHANGELOG.md || \
		(echo "✗ CHANGELOG.md has no entry for [$(VERSION)]" && exit 1)
	@echo "✓ CHANGELOG.md entry found"
	$(MAKE) vet
	$(MAKE) test
	@echo "✓ All checks passed — safe to: git tag v$(VERSION) && git push origin v$(VERSION)"

# ── Clean ─────────────────────────────────────────────────────────────────────
clean: ## Remove all build and package artifacts
	rm -f $(BINARY) Callsmith.exe
	rm -f $(APP_DARWIN_ARM64) $(APP_DARWIN_AMD64) $(APP_LINUX) $(APP_WINDOWS)
	rm -rf Callsmith.app
