#!/bin/sh
# Install the amd CLI binary for the current platform
# Usage: curl -fsSL https://raw.githubusercontent.com/chasef07/amd-cli/main/install.sh | sh
set -e

VERSION="v1.0.0"
BASE_URL="https://github.com/chasef07/amd-cli/releases/download/${VERSION}"

OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)

case "$ARCH" in
  x86_64)  ARCH="amd64" ;;
  aarch64) ARCH="arm64" ;;
  arm64)   ARCH="arm64" ;;
esac

BINARY="amd-${OS}-${ARCH}"
DEST="/usr/local/bin/amd"

echo "Installing amd CLI ${VERSION} (${OS}/${ARCH})..."
curl -fsSL "${BASE_URL}/${BINARY}" -o "${DEST}"
chmod +x "${DEST}"
echo "amd CLI installed to ${DEST}"
