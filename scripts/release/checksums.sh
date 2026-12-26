#!/usr/bin/env bash
set -euo pipefail

cd "$1"
version="$2"
files=(
  "Syncy-$version-1.x86_64.rpm"
  "Syncy_${version}_amd64.AppImage"
  "Syncy_${version}_amd64.deb"
  "Syncy_${version}_universal.dmg"
  "Syncy_${version}_x64-setup.exe"
  "Syncy_${version}_x64_en-US.msi"
  "syncy-mobile-$version-arm64-v8a.apk"
  "syncy-mobile-$version-armeabi-v7a.apk"
  "syncy-mobile-$version-x86_64.apk"
  "syncyd_${version}_linux_amd64.tar.gz"
  "syncyd_${version}_macos_amd64.tar.gz"
  "syncyd_${version}_macos_arm64.tar.gz"
  "syncyd_${version}_windows_amd64.zip"
)

if ! diff <(printf '%s\n' "${files[@]}" | LC_ALL=C sort) <(LC_ALL=C ls); then
  echo "The files of this release are not the expected ones: < is missing, > is extra" >&2
  exit 1
fi
shasum -a 256 "${files[@]}" > SHA256SUMS.txt
shasum -a 256 -c SHA256SUMS.txt
