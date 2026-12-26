#!/usr/bin/env bash
set -euo pipefail

tag="$1"
number='(0|[1-9][0-9]*)'
if ! [[ "$tag" =~ ^v($number\.$number\.$number)(-[a-z]+(\.$number)?)?$ ]]; then
  echo "A tag looks like v0.2.0 or v0.2.0-alpha.1, not like $tag" >&2
  exit 1
fi
if [ "$(git rev-parse --is-shallow-repository)" = true ]; then
  echo "The build number counts all commits, so it needs the full history" >&2
  exit 1
fi

version="${tag#v}"
buildinfo=github.com/TheGuyDangerous/Syncy/engine/internal/buildinfo
commit="$(git rev-parse --short HEAD)"
date="$(git show -s --format=%cs HEAD)"

echo "version=$version"
echo "number=${BASH_REMATCH[1]}"
echo "build=$(git rev-list --count HEAD)"
echo "goflags='-ldflags=-X=$buildinfo.Version=$version -X=$buildinfo.Commit=$commit -X=$buildinfo.Date=$date'"
