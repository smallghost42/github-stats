#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

out="dist"
rm -rf "$out"
mkdir -p "$out"

base_version="${VERSION:-}"
if [ -z "$base_version" ]; then
  base_version="$(git describe --tags --abbrev=0 2>/dev/null || echo 2.0.1)"
fi
base_version="${base_version#v}"

version="$base_version"
if command -v git >/dev/null 2>&1 && git rev-parse --git-dir >/dev/null 2>&1; then
  commit="$(git rev-parse --short=8 HEAD 2>/dev/null || true)"
  if [ -n "$commit" ]; then
    version="$base_version ($commit)"
  fi
fi

ldflags="-s -w -X 'main.version=$version'"

build() {
  local goos="$1" goarch="$2" name="$3"
  echo "building $name"
  CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" \
    go build -trimpath -ldflags "$ldflags" -o "$out/$name" .
}

build linux   amd64 x86_64-linux
build linux   arm64 aarch64-linux
build linux   386   x86-linux
build linux   arm   arm-linux
build darwin  amd64 x86_64-macos
build darwin  arm64 aarch64-macos
build windows amd64 x86_64-windows.exe
build windows arm64 aarch64-windows.exe
build freebsd amd64 x86_64-freebsd
build openbsd amd64 x86_64-openbsd

echo "release binaries in $out/"
