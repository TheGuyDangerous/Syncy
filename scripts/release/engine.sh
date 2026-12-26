#!/usr/bin/env bash
set -euo pipefail

version="$1"
mkdir -p "$2"
out="$(cd "$2" && pwd)"
export CGO_ENABLED=0
cd "$(dirname "$0")/../../engine"

for system in linux/amd64 darwin/amd64 darwin/arm64 windows/amd64; do
  export GOOS="${system%/*}" GOARCH="${system#*/}"
  name="syncyd_${version}_${GOOS/darwin/macos}_$GOARCH"
  dir="$(mktemp -d)"
  cp ../LICENSE "$dir"
  go build -trimpath -o "$dir/" ./cmd/syncyd
  if [ "$GOOS" = windows ]; then
    zip -jq "$out/$name.zip" "$dir"/*
  else
    tar -czf "$out/$name.tar.gz" -C "$dir" LICENSE syncyd
  fi
  rm -r "$dir"
done
