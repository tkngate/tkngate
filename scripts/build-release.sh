#!/usr/bin/env bash
# Builds the downloads for one or more systems into dist/release.
# Usage: scripts/build-release.sh v2.9.0 [os/arch ...]
set -euo pipefail
cd "$(dirname "$0")/.."

version=${1:?usage: scripts/build-release.sh <version> [os/arch ...]}
shift
if [ $# -eq 0 ]; then
  set -- windows/amd64 darwin/arm64 darwin/amd64 linux/amd64 linux/arm64
fi

out=$PWD/dist/release
mkdir -p "$out"

for target in "$@"; do
  os=${target%/*} arch=${target#*/}
  name=tkngate-${os/darwin/macos}-${arch/amd64/x64}
  binary=tkngate
  [ "$os" = windows ] && binary=tkngate.exe

  stage=$(mktemp -d)
  mkdir "$stage/tkngate"
  echo "Building $name"
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath \
    -ldflags "-s -w -X tkngate/cmd.Version=$version -X tkngate/cmd.BuildDate=$(date -u +%Y-%m-%d)" \
    -o "$stage/tkngate/$binary" .
  cp README.md LICENSE "$stage/tkngate/"

  if [ "$os" = windows ]; then
    (cd "$stage" && zip -qr download.zip tkngate)
    mv -f "$stage/download.zip" "$out/$name.zip"
  else
    tar -czf "$out/$name.tar.gz" -C "$stage" tkngate
  fi
  rm -rf "${stage:?}"
done
