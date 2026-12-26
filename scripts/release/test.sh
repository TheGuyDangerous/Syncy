#!/usr/bin/env bash
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

fail() {
  echo "FAILED: $1" >&2
  exit 1
}
refuses() {
  local what="$1"
  shift
  if "$@" > /dev/null 2>&1; then fail "$what was accepted"; fi
}
commit() {
  git -c user.name=test -c user.email=test@example.com commit -q --allow-empty -m "$1"
}

git init -q "$work/repo"
cd "$work/repo"
commit one
commit two
out="$("$here/version.sh" v0.2.0-alpha.1)"
grep -qx 'version=0.2.0-alpha.1' <<< "$out" || fail "version of the tag"
grep -qx 'number=0.2.0' <<< "$out" || fail "number for the MSI"
grep -qx 'build=2' <<< "$out" || fail "build number"
grep -q 'buildinfo.Version=0.2.0-alpha.1 ' <<< "$out" || fail "version for the engine"
commit three
out="$("$here/version.sh" v0.2.0)"
grep -qx 'build=3' <<< "$out" || fail "build number that rises"
for tag in 0.2.0 v0.2 v0.02.0 v0.2.0_1 v0.2.0-Alpha 'v0.2.0 x' 'v0.2.0;ls'; do
  refuses "tag $tag" "$here/version.sh" "$tag"
done
git clone -q --depth 1 "file://$work/repo" "$work/shallow"
cd "$work/shallow"
refuses "a clone without history" "$here/version.sh" v0.2.0

cd "$work"
printf '%s\n' '# Changelog' '' '## [Unreleased]' '' '## [0.2.0] - 2027-01-01' '' '### Fixed' '- New' '' '## [0.2.0-alpha]' '- Old' > CHANGELOG.md
[ "$("$here/notes.sh" 0.2.0)" = $'\n### Fixed\n- New' ] || fail "notes of one version"
[ "$("$here/notes.sh" 0.2.0-alpha)" = '- Old' ] || fail "notes of the oldest version"
refuses "an empty section" "$here/notes.sh" Unreleased
refuses "a missing section" "$here/notes.sh" 0.3.0

mkdir files
refuses "a release without files" "$here/checksums.sh" files 0.2.0
"$here/checksums.sh" files 0.2.0 2> /dev/null | sed -n 's/^< //p' > names || true
while read -r name; do echo "$name" > "files/$name"; done < names
"$here/checksums.sh" files 0.2.0 > /dev/null || fail "a complete release"
[ "$(wc -l < files/SHA256SUMS.txt)" -eq "$(wc -l < names)" ] || fail "a checksum for every file"
(cd files && shasum -a 256 -c SHA256SUMS.txt > /dev/null) || fail "checksums"
rm files/SHA256SUMS.txt
touch files/syncy-mobile-1.0.0-x86_64.apk
refuses "a file of another version" "$here/checksums.sh" files 0.2.0

if command -v dpkg-deb > /dev/null; then
  mkdir -p tree/DEBIAN
  printf '%s\n' 'Package: test' 'Version: 0.2.0-alpha.1' 'Architecture: all' 'Maintainer: test' 'Description: test-package' > tree/DEBIAN/control
  dpkg-deb -b tree test.deb > /dev/null
  "$here/deb.sh" test.deb > /dev/null
  version="$(dpkg-deb -f test.deb Version)"
  dpkg --compare-versions "$version" lt 0.2.0 || fail "a final .deb that replaces its test version"
  content="$(dpkg-deb -c test.deb)"
  [[ "$content" == drwxr-xr-x* ]] || fail "permissions in the .deb"
fi

echo "All release scripts work."
