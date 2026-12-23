#!/usr/bin/env bash
# Tests scripts/check-release-tag.sh with a fake gh that serves fixed answers.
set -euo pipefail

check="$(cd "$(dirname "$0")" && pwd)/check-release-tag.sh"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
failures=0

cat >"$work/gh" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
case "$*" in
  "api repos/o/r/commits/refs/tags/v1.0.0 --jq "*) answer="$COMMIT" ;;
  "api --paginate repos/o/r/releases?per_page=100 --jq "*) answer="$RELEASES" ;;
  *) echo "unexpected: gh $*" >&2; exit 2 ;;
esac
[[ -n "$answer" ]] || exit 1
jq -r "${!#}" <<<"$answer"
EOF
chmod +x "$work/gh"

expect() { # expect <message or empty> <want exit> <commit json> <releases json> <case>
  local got=0 output
  output="$(PATH="$work:$PATH" GITHUB_REPOSITORY=o/r COMMIT="$3" RELEASES="$4" "$check" v1.0.0 abc 2>&1)" || got=$?
  if [[ "$got" != "$2" || "$output" != *"$1"* ]]; then
    echo "FAIL: $5: exit $got, want $2: $output"
    failures=$((failures + 1))
  fi
}

same='{"sha":"abc"}'
moved='{"sha":"def"}'
older='{"tag_name":"v1.0.0-rc.1","draft":false}'
draft='{"tag_name":"v1.0.0","draft":true}'
released='{"tag_name":"v1.0.0","draft":false}'

expect "is not released" 0 "$same" "[$older]" "a new tag"
expect "is not released" 0 "$same" "[$draft,$older]" "only an unpublished draft"
expect "points at def" 1 "$moved" "[]" "a moved tag"
expect "already released" 1 "$same" "[$released,$older]" "a released tag"
expect "" 1 "" "[]" "the tag cannot be read"
expect "" 1 "$same" "" "the releases cannot be read"

if [[ "$failures" -gt 0 ]]; then
  exit 1
fi
echo "check-release-tag: all cases pass"
