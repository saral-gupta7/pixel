#!/bin/sh
# pixel installer: downloads the latest release binary for this machine.
#   curl -fsSL https://pixel.srlgpta.xyz/install.sh | sh
# Options (env): PIXEL_VERSION=v0.1.0  PIXEL_INSTALL_DIR=/usr/local/bin
set -eu

REPO="saral-gupta7/pixel"
VERSION="${PIXEL_VERSION:-latest}"
DIR="${PIXEL_INSTALL_DIR:-$HOME/.local/bin}"

bold() { printf '\033[1m%s\033[0m\n' "$1"; }
info() { printf '  \033[38;2;124;156;255m●\033[0m %s\n' "$1"; }
fail() { printf '  \033[31m✕\033[0m %s\n' "$1" >&2; exit 1; }

os=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$os" in
  darwin|linux) ;;
  *) fail "unsupported OS '$os': grab a build from https://github.com/$REPO/releases" ;;
esac
arch=$(uname -m)
case "$arch" in
  x86_64|amd64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) fail "unsupported architecture '$arch'" ;;
esac

asset="pixel_${os}_${arch}.tar.gz"
if [ "$VERSION" = latest ]; then
  url="https://github.com/$REPO/releases/latest/download/$asset"
else
  url="https://github.com/$REPO/releases/download/$VERSION/$asset"
fi

bold "Installing pixel ($os/$arch)"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
info "downloading $url"
curl -fsSL "$url" -o "$tmp/$asset" || fail "download failed"
tar -xzf "$tmp/$asset" -C "$tmp"
mkdir -p "$DIR"
install -m 0755 "$tmp/pixel" "$DIR/pixel" 2>/dev/null || { cp "$tmp/pixel" "$DIR/pixel"; chmod 0755 "$DIR/pixel"; }
info "installed to $DIR/pixel"

case ":$PATH:" in
  *":$DIR:"*) ;;
  *) info "add $DIR to your PATH:  export PATH=\"$DIR:\$PATH\"" ;;
esac

if ! command -v magick >/dev/null 2>&1; then
  if command -v brew >/dev/null 2>&1; then
    info "pixel needs ImageMagick: brew install imagemagick"
  else
    info "pixel needs ImageMagick: see https://imagemagick.org"
  fi
fi
bold "Done. Run: pixel"
