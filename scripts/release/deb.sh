#!/usr/bin/env bash
set -euo pipefail

deb="$1"
dir="$(mktemp -d)"
dpkg-deb -R "$deb" "$dir/deb"
sed -i '/^Version:/s/-/~/' "$dir/deb/DEBIAN/control"
dpkg-deb --root-owner-group -Zxz -b "$dir/deb" "$deb"
rm -r "$dir"
