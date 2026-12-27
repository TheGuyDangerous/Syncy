#!/usr/bin/env bash
set -euo pipefail

ndk="$1"
mkdir -p "$2"
out="$(cd "$2" && pwd)"
api="$3"
tools="$(echo "$ndk"/toolchains/llvm/prebuilt/*/bin)"
export CGO_ENABLED=1 GOOS=android
cd "$(dirname "$0")/../../engine"

while read -r abi arch compiler; do
  GOARCH="$arch" CC="$tools/$compiler$api-clang" \
    go build -trimpath -buildmode=c-shared -ldflags "-s -w -extldflags=-Wl,-soname,libsyncy.so,-z,max-page-size=16384" \
    -o "$out/$abi/libsyncy.so" ./mobile
  rm "$out/$abi/libsyncy.h"
done <<'ABIS'
arm64-v8a arm64 aarch64-linux-android
armeabi-v7a arm armv7a-linux-androideabi
x86_64 amd64 x86_64-linux-android
ABIS
