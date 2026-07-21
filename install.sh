#!/usr/bin/env bash
# Build chromakey-screen and install it for the current user:
#   - binary  -> $PREFIX/bin/chromakey-screen
#   - .desktop -> $XDG_DATA_HOME/applications/wivrn-chromakey.desktop
#
# Usage: ./install.sh            (PREFIX defaults to ~/.local)
#        PREFIX=/usr/local ./install.sh
set -euo pipefail
cd "$(dirname "$0")"

PREFIX="${PREFIX:-$HOME/.local}"
BIN_DIR="$PREFIX/bin"
APP_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/applications"

go build -o chromakey-screen .
install -Dm755 chromakey-screen "$BIN_DIR/chromakey-screen"

# The launcher (e.g. WayVR) may not have ~/.local/bin in PATH, so the
# Exec line must be an absolute path.
mkdir -p "$APP_DIR"
sed "s|@BINDIR@|$BIN_DIR|" wivrn-chromakey.desktop.in > "$APP_DIR/wivrn-chromakey.desktop"

if command -v update-desktop-database > /dev/null; then
	update-desktop-database "$APP_DIR" || true
fi

echo "installed: $BIN_DIR/chromakey-screen"
echo "installed: $APP_DIR/wivrn-chromakey.desktop"
