#!/usr/bin/env bash
set -euo pipefail

version="$1"
notes="$(awk -v title="## [$version]" '/^## / { inside = index($0, title) == 1; next } inside' CHANGELOG.md)"
if [ -z "${notes//[[:space:]]/}" ]; then
  echo "CHANGELOG.md has nothing under \"## [$version]\"" >&2
  exit 1
fi
echo "$notes"
