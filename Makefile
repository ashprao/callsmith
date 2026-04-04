# Callsmith — build, package, and release tooling.
#
# Usage:
#   make build            Build a development binary
#   make test             Run all tests
#   make vet              Run go vet
#   make package          Package for the current host platform
#   make clean            Remove all build and package artifacts
#   make release-check    Validate readiness before pushing a tag
#
# FYNE_VERSION is read from FyneApp.toml [Details] (x.y.z, Apple/Windows metadata).
# RELEASE_VERSION is derived from the latest git tag (full semver, e.g. 1.0.0-beta.1).

# ── Version ──────────────────────────────────────────────────────────────────
# FYNE_VERSION: x.y.z from FyneApp.toml [Details] — used for Info.plist / manifest.
FYNE_VERSION   := $(shell grep 'Version' FyneApp.toml | sed 's/.*Version *= *"\(.*\)"/\1/')
# RELEASE_VERSION: full semver from latest git tag (v-prefix stripped).
# Falls back to FYNE_VERSION when no tag exists (e.g. fresh clone).
RELEASE_VERSION := $(shell git describe --tags --abbrev=0 2>/dev/null | sed 's/^v//' || echo "$(FYNE_VERSION)")
COMMIT   := $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
BUILD_DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

PKG       := github.com/ashprao/callsmith/internal/version
LDFLAGS   := -X '$(PKG).Version=$(RELEASE_VERSION)' \
             -X '$(PKG).Commit=$(COMMIT)' \
             -X '$(PKG).BuildDate=$(BUILD_DATE)'

# ── Host OS detection ────────────────────────────────────────────────────────
ifeq ($(OS),Windows_NT)
    HOST_OS := windows
else
    UNAME_S := $(shell uname -s)
    ifeq ($(UNAME_S),Darwin)
        HOST_OS := darwin
    else
        HOST_OS := linux
    endif
endif

# ── Build directory and output names ─────────────────────────────────────────
BUILD_DIR        := build
BINARY           := $(BUILD_DIR)/Callsmith
HOST_ARCH        := $(shell go env GOARCH)
APP_DARWIN_ARM64 := $(BUILD_DIR)/callsmith-darwin-arm64.zip
APP_DARWIN_AMD64 := $(BUILD_DIR)/callsmith-darwin-amd64.zip
APP_LINUX_AMD64  := $(BUILD_DIR)/callsmith-linux-amd64.tar.gz
APP_LINUX_ARM64  := $(BUILD_DIR)/callsmith-linux-arm64.tar.gz
APP_WINDOWS      := $(BUILD_DIR)/callsmith-windows-amd64.zip

.PHONY: help build test vet package package-darwin package-linux package-linux-amd64 package-linux-arm64 package-windows install-desktop clean release-check icon

# ── Help (default) ───────────────────────────────────────────────────────────
help: ## Show this help message
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage: make \033[36m<target>\033[0m\n\nTargets:\n"} \
		/^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@printf "\nFYNE_VERSION=%s  RELEASE_VERSION=%s  COMMIT=%s\n\n" "$(FYNE_VERSION)" "$(RELEASE_VERSION)" "$(COMMIT)"

# ── Development ──────────────────────────────────────────────────────────────
build: ## Build a binary (RELEASE_VERSION from git tag, FYNE_VERSION from FyneApp.toml)
	@mkdir -p $(BUILD_DIR)
	go build -ldflags "$(LDFLAGS)" -o $(BINARY) .

test: ## Run all tests
	go test ./...

vet: ## Run go vet static analysis
	go vet ./...

icon: ## Regenerate assets/Icon.png placeholder (run once; commit the result)
	go run ./tools/genicon

# ── Packaging ────────────────────────────────────────────────────────────────
package: ## Package for the current host platform
ifeq ($(HOST_OS),darwin)
	$(MAKE) package-darwin
else ifeq ($(HOST_OS),linux)
	$(MAKE) package-linux
else ifeq ($(HOST_OS),windows)
	$(MAKE) package-windows
else
	$(error Unsupported host OS: $(HOST_OS))
endif

# macOS: build the binary with ldflags first, then pass it to fyne package via
# --executable so fyne uses it directly instead of rebuilding without ldflags.
# fyne reads Name, ID, Version from FyneApp.toml [Details] automatically.
# Note: fyne will increment [Details] Build in FyneApp.toml after each
# successful package — this is intentional (monotonic Apple build counter).
package-darwin:
	@echo "Note: package-darwin only works on a macOS host. Use 'make package' for automatic host detection."
	@mkdir -p $(BUILD_DIR)
	@set -e; \
	 BUILDDIR="$(CURDIR)/$(BUILD_DIR)"; \
	 TMPBIN="$$BUILDDIR/callsmith"; \
	 APPROOT="$(CURDIR)/Callsmith.app"; \
	 trap "rm -f $$TMPBIN; rm -rf $$APPROOT" EXIT; \
	 echo "→ Building macOS binary with ldflags..."; \
	 go build -ldflags "$(LDFLAGS)" -o $$TMPBIN .; \
	 echo "→ Creating .app bundle via fyne package..."; \
	 fyne package -os darwin --executable $$TMPBIN -icon assets/Icon.png; \
	 mv $$APPROOT $$BUILDDIR/; \
	 echo "→ Zipping .app..."; \
	 cd $$BUILDDIR && zip -r callsmith-darwin-arm64.zip Callsmith.app; \
	 echo "✓ $(APP_DARWIN_ARM64)"

package-linux: ## Route Linux packaging to the host architecture target
	@echo "Routing Linux packaging for host arch: $(HOST_ARCH)"
ifeq ($(HOST_ARCH),amd64)
	$(MAKE) package-linux-amd64
else ifeq ($(HOST_ARCH),arm64)
	$(MAKE) package-linux-arm64
else
	$(error Unsupported Linux architecture: $(HOST_ARCH))
endif

package-linux-amd64: ## Package Linux amd64 artifact
	@echo "Note: package-linux only works on a Linux host. Use 'make package' for automatic host detection."
	@mkdir -p $(BUILD_DIR)
	@set -e; \
	 TMPBIN="$(CURDIR)/$(BUILD_DIR)/callsmith"; \
	 trap "rm -f $$TMPBIN" EXIT; \
	 echo "→ Building Linux amd64 binary with ldflags..."; \
	 GOOS=linux GOARCH=amd64 go build -ldflags "$(LDFLAGS)" -o $$TMPBIN .; \
	 echo "→ Creating tarball..."; \
	 tar czf $(APP_LINUX_AMD64) -C "$(CURDIR)/$(BUILD_DIR)" callsmith -C "$(CURDIR)" LICENSE README.md; \
	 echo "✓ $(APP_LINUX_AMD64)"

package-linux-arm64: ## Package Linux arm64 artifact
	@echo "Note: package-linux only works on a Linux host. Use 'make package' for automatic host detection."
	@mkdir -p $(BUILD_DIR)
	@set -e; \
	 TMPBIN="$(CURDIR)/$(BUILD_DIR)/callsmith"; \
	 trap "rm -f $$TMPBIN" EXIT; \
	 echo "→ Building Linux arm64 binary with ldflags..."; \
	 GOOS=linux GOARCH=arm64 go build -ldflags "$(LDFLAGS)" -o $$TMPBIN .; \
	 echo "→ Creating tarball..."; \
	 tar czf $(APP_LINUX_ARM64) -C "$(CURDIR)/$(BUILD_DIR)" callsmith -C "$(CURDIR)" LICENSE README.md; \
	 echo "✓ $(APP_LINUX_ARM64)"

package-windows:
	@echo "Note: package-windows only works on a Windows host. Use 'make package' for automatic host detection."
	@mkdir -p $(BUILD_DIR)
	@set -e; \
	 BUILDDIR="$(CURDIR)/$(BUILD_DIR)"; \
	 TMPBIN="$$BUILDDIR/callsmith-tmp.exe"; \
	 ROOTBIN="$(CURDIR)/Callsmith.exe"; \
	 DSTBIN="$$BUILDDIR/Callsmith.exe"; \
	 trap "rm -f $$TMPBIN $$ROOTBIN" EXIT; \
	 echo "→ Building Windows binary with ldflags..."; \
	 GOOS=windows GOARCH=amd64 go build -ldflags "-H windowsgui $(LDFLAGS)" -o $$TMPBIN .; \
	 echo "→ Embedding icon and manifest via fyne package..."; \
	 fyne package -os windows --executable $$TMPBIN -icon assets/Icon.png; \
	 mv $$ROOTBIN $$DSTBIN; \
	 echo "→ Creating zip..."; \
	 cd $$BUILDDIR && zip -j callsmith-windows-amd64.zip Callsmith.exe ../LICENSE ../README.md; \
	 echo "✓ $(APP_WINDOWS)"

install-desktop: package ## Package for host and install desktop launcher on Linux
ifeq ($(HOST_OS),linux)
	./scripts/linux-install-to-desktop.sh --tarball "$(BUILD_DIR)/callsmith-linux-$(HOST_ARCH).tar.gz"
else
	$(error install-desktop is supported on Linux hosts only)
endif

# ── Release gate ─────────────────────────────────────────────────────────────
# Run this before pushing a tag.  Checks that CHANGELOG.md has an entry for
# the RELEASE_VERSION (from git tag) and that vet + test pass.
release-check: ## Validate readiness before pushing a tag (version, changelog, vet, test)
	@echo "FYNE_VERSION (FyneApp.toml): $(FYNE_VERSION)"
	@echo "RELEASE_VERSION (git tag):   $(RELEASE_VERSION)"
	@grep -q "\[$(RELEASE_VERSION)\]" CHANGELOG.md || \
		(echo "✗ CHANGELOG.md has no entry for [$(RELEASE_VERSION)]" && exit 1)
	@echo "✓ CHANGELOG.md entry found"
	$(MAKE) vet
	$(MAKE) test
	@echo "✓ All checks passed — safe to: git tag v$(RELEASE_VERSION) && git push origin v$(RELEASE_VERSION)"

# ── Clean ─────────────────────────────────────────────────────────────────────
clean: ## Remove all build and package artifacts
	rm -rf $(BUILD_DIR)
	rm -f callsmith-ldflags-tmp callsmith Callsmith Callsmith.exe
	rm -rf Callsmith.app
