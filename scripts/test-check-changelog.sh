#!/usr/bin/env bash
# Tests scripts/check-changelog.sh against CHANGELOG.md and copies of it with
# one part of the 0.2.2 entry removed.
set -euo pipefail

dir="$(dirname "$0")"
check="$dir/check-changelog.sh"
changelog="$dir/../CHANGELOG.md"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
failures=0

expect() { # expect <want exit> <tag> <changelog> <case>
  local got=0
  "$check" "$2" "$3" >/dev/null 2>&1 || got=$?
  if [[ "$got" != "$1" ]]; then
    echo "FAIL: $4: exit $got, want $1"
    failures=$((failures + 1))
  fi
}

grep -v '^## \[0\.2\.2\] - ' "$changelog" >"$tmp/no-heading.md"
sed 's/^## \[0\.2\.2\] - 2026-12-21$/## [0.2.2]/' "$changelog" >"$tmp/no-date.md"
awk '/^## \[0\.2\.2\] - /{s=1; print; next} /^## /{s=0} !s' "$changelog" >"$tmp/no-content.md"
grep -v '^\[0\.2\.2\]: ' "$changelog" >"$tmp/no-link.md"

expect 0 v0.2.2 "$changelog" "a documented release"
expect 0 v0.2.2-rc.1 "$changelog" "an rc of a documented release"
expect 1 v9.9.9 "$changelog" "an undocumented release"
expect 1 0.2.2 "$changelog" "a tag without a leading v"
expect 1 v0.2.2-beta "$changelog" "a tag that is not a release or rc"
expect 1 v0.2.2 "$tmp/no-heading.md" "no version heading"
expect 1 v0.2.2 "$tmp/no-date.md" "a version heading without a date"
expect 1 v0.2.2 "$tmp/no-content.md" "no entries under the heading"
expect 1 v0.2.2 "$tmp/no-link.md" "no compare link"
expect 1 v0.2.2 "$tmp/missing.md" "no changelog"

if [[ "$failures" -gt 0 ]]; then
  exit 1
fi
echo "check-changelog: all cases pass"
