#!/usr/bin/env bash
set -euo pipefail

deb="$1"
dir="$(mktemp -d)"
dpkg-deb -R "$deb" "$dir"
sed -i '/^Version:/s/-/~/' "$dir/DEBIAN/control"
dpkg-deb --root-owner-group -Zxz -b "$dir" "$deb"
rm -r "$dir"
