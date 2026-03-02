#!/usr/bin/env bash
set -euo pipefail

REPO_DIR="$(cd "$(dirname "$0")/.." && pwd)"
BINARY_NAME="focus"
INSTALL_DIR="/usr/local/bin"

echo "Building $BINARY_NAME..."
go build -ldflags "-X main.version=1.0.0" -o "$REPO_DIR/$BINARY_NAME" "$REPO_DIR"

echo "Installing to $INSTALL_DIR/$BINARY_NAME..."
if ! mv "$REPO_DIR/$BINARY_NAME" "$INSTALL_DIR/$BINARY_NAME" 2>/dev/null; then
  echo "Permission denied — retrying with sudo..."
  sudo mv "$REPO_DIR/$BINARY_NAME" "$INSTALL_DIR/$BINARY_NAME"
fi

echo "Installed $BINARY_NAME $(focus --version 2>/dev/null || echo '(version unknown)')"
echo "Done."
