#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

arch_from_uname() {
  case "$(uname -m)" in
    x86_64) echo "amd64" ;;
    aarch64|arm64) echo "arm64" ;;
    *)
      echo "unsupported" ;;
  esac
}

usage() {
  cat <<EOF
Install Callsmith as a local desktop app entry on Linux.

Usage:
  ./scripts/linux-install-to-desktop.sh [--tarball PATH] [--install-dir PATH] [--app-name NAME]

Options:
  --tarball PATH      Path to packaged tarball (default: build/callsmith-linux-<arch>.tar.gz)
  --install-dir PATH  Install directory for binary (default: ~/.local/opt/callsmith)
  --app-name NAME     Desktop app name (default: Callsmith)
  -h, --help          Show this help
EOF
}

if [[ "$(uname -s)" != "Linux" ]]; then
  echo "ERROR: install-desktop.sh is supported on Linux only."
  exit 1
fi

HOST_ARCH="$(arch_from_uname)"
if [[ "$HOST_ARCH" == "unsupported" ]]; then
  echo "ERROR: Unsupported host architecture: $(uname -m)"
  exit 1
fi

TARBALL="$REPO_ROOT/build/callsmith-linux-$HOST_ARCH.tar.gz"
INSTALL_DIR="$HOME/.local/opt/callsmith"
APP_NAME="Callsmith"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --tarball)
      TARBALL="$2"
      shift 2
      ;;
    --install-dir)
      INSTALL_DIR="$2"
      shift 2
      ;;
    --app-name)
      APP_NAME="$2"
      shift 2
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "ERROR: Unknown argument: $1"
      usage
      exit 1
      ;;
  esac
done

if [[ ! -f "$TARBALL" ]]; then
  echo "ERROR: Tarball not found at $TARBALL"
  echo "Run: make package"
  exit 1
fi

ICON_SOURCE="$REPO_ROOT/assets/Icon.png"
if [[ ! -f "$ICON_SOURCE" ]]; then
  echo "ERROR: Icon file not found at $ICON_SOURCE"
  exit 1
fi

APP_ID="callsmith"
BIN_PATH="$INSTALL_DIR/callsmith"
ICON_DIR="$HOME/.local/share/icons/hicolor/256x256/apps"
ICON_PATH="$ICON_DIR/$APP_ID.png"
DESKTOP_DIR="$HOME/.local/share/applications"
DESKTOP_FILE="$DESKTOP_DIR/$APP_ID.desktop"

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

tar xzf "$TARBALL" -C "$TMP_DIR"

if [[ ! -f "$TMP_DIR/callsmith" ]]; then
  echo "ERROR: Tarball does not contain callsmith binary at expected path."
  exit 1
fi

mkdir -p "$INSTALL_DIR" "$ICON_DIR" "$DESKTOP_DIR"
install -m 0755 "$TMP_DIR/callsmith" "$BIN_PATH"
install -m 0644 "$ICON_SOURCE" "$ICON_PATH"

cat > "$DESKTOP_FILE" <<EOF
[Desktop Entry]
Version=1.0
Type=Application
Name=$APP_NAME
Comment=Lightweight API client
Exec=$BIN_PATH
Icon=$APP_ID
Terminal=false
Categories=Development;Network;
StartupNotify=true
EOF

chmod +x "$DESKTOP_FILE"

if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database "$DESKTOP_DIR" >/dev/null 2>&1 || true
fi

echo "Installed $APP_NAME"
echo "Binary: $BIN_PATH"
echo "Launcher: $DESKTOP_FILE"
echo "Search for '$APP_NAME' in Ubuntu Activities."
