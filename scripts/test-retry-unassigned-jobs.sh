#!/usr/bin/env bash
# Tests scripts/retry-unassigned-jobs.sh with a fake gh that serves fixed jobs.
set -euo pipefail

scripts="$(cd "$(dirname "$0")" && pwd)"
retry="$scripts/retry-unassigned-jobs.sh"
workflows="$scripts/../.github/workflows"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
failures=0

cat >"$work/gh" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
case "$*" in
  "api --paginate repos/o/r/actions/runs/7/attempts/$ATTEMPT/jobs?per_page=100 --jq "*)
    jq -r "${!#}" <<<"$JOBS" ;;
  "api repos/o/r/check-runs/"*"/annotations --jq "*)
    id="${2#*check-runs/}"
    jq --argjson id "${id%/annotations}" '.jobs[] | select(.id == $id) | .annotations' <<<"$JOBS" | jq -r "${!#}" ;;
  "run rerun 7 --failed --repo o/r") touch "$RERUN" ;;
  *) echo "unexpected: gh $*" >&2; exit 1 ;;
esac
EOF
chmod +x "$work/gh"

expect() { # expect <rerun|leave> <jobs json> <case> [attempt]
  local got=leave attempt="${4:-2}"
  rm -f "$work/rerun"
  if ! PATH="$work:$PATH" GITHUB_REPOSITORY=o/r JOBS="{\"jobs\":$2}" RERUN="$work/rerun" ATTEMPT="$attempt" "$retry" 7 "$attempt" >/dev/null; then
    got=error
  elif [[ -e "$work/rerun" ]]; then
    got=rerun
  fi
  if [[ "$got" != "$1" ]]; then
    echo "FAIL: $3: $got, want $1"
    failures=$((failures + 1))
  fi
}

capacity='{"message":"Due to capacity constraints, jobs targeting macOS arm64 runners may experience longer queue times."}'
no_runner='{"message":"The job was not acquired by Runner of type hosted even after multiple attempts"}'
by_user='{"message":"The run was canceled by @someone."}'

passed='{"id":1,"name":"lint","conclusion":"success","annotations":[]}'
skipped='{"id":2,"name":"extra","conclusion":"skipped","annotations":[]}'
unassigned="{\"id\":3,\"name\":\"test (macos-latest)\",\"conclusion\":\"cancelled\",\"annotations\":[$no_runner,$capacity]}"
unassigned2="{\"id\":4,\"name\":\"install-scripts (macos-latest)\",\"conclusion\":\"cancelled\",\"annotations\":[$no_runner,$capacity]}"
stopped="{\"id\":5,\"name\":\"test (macos-latest)\",\"conclusion\":\"cancelled\",\"annotations\":[$by_user,$capacity]}"
failed='{"id":6,"name":"test (ubuntu-latest)","conclusion":"failure","annotations":[{"message":"Process completed with exit code 1."}]}'

expect rerun "[$passed,$skipped,$unassigned]" "one unassigned job"
expect rerun "[$unassigned,$passed,$unassigned2]" "two unassigned jobs"
expect leave "[$passed,$failed]" "a failed job"
expect leave "[$unassigned,$failed]" "a failed job after an unassigned one"
expect leave "[$passed,$stopped]" "a job cancelled by a person"
expect leave "[$unassigned2,$stopped]" "an unassigned job and one cancelled by a person"
expect leave "[${unassigned/cancelled/failure}]" "a failed job with the annotation"
expect leave "[$passed]" "no unsuccessful job"
expect rerun "[$unassigned]" "the fourth attempt" 4
expect leave "[$unassigned]" "the fifth attempt" 5

release_unassigned="${unassigned/test (macos/ci \/ test (macos}"
unpublished='{"id":7,"name":"goreleaser","conclusion":"skipped","annotations":[]}'
publish_failed='{"id":7,"name":"goreleaser","conclusion":"failure","annotations":[]}'
expect rerun "[$passed,$release_unassigned,$unpublished]" "a release with an unassigned job"
expect leave "[$passed,$publish_failed]" "a release that failed while publishing"

listens="$(sed -n 's/^    workflows: \[\(.*\)\]$/, \1,/p' "$workflows/retry-unassigned.yml")"
for file in ci.yml release.yml; do
  name="$(sed -n 's/^name: //p' "$workflows/$file")"
  if [[ "$listens" != *", $name,"* ]]; then
    echo "FAIL: retry-unassigned.yml does not listen for $name runs"
    failures=$((failures + 1))
  fi
done

if [[ "$failures" -gt 0 ]]; then
  exit 1
fi
echo "retry-unassigned-jobs: all cases pass"
