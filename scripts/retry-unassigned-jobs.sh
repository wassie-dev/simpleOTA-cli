#!/usr/bin/env bash
# Run a workflow run's unsuccessful jobs again if GitHub cancelled every one of
# them because it assigned no hosted runner.
#
#   GITHUB_REPOSITORY=OWNER/REPO scripts/retry-unassigned-jobs.sh RUN_ID ATTEMPT
#
# GitHub marks such a job with a "not acquired by Runner of type hosted"
# annotation. If any job failed, or was cancelled for another reason, nothing
# is run again and the run keeps its result. The same goes for a run that has
# used all its attempts.
set -euo pipefail

UNASSIGNED="The job was not acquired by Runner of type hosted"
MAX_ATTEMPTS=5
run_id="$1"
attempt="$2"
repo="repos/$GITHUB_REPOSITORY"

if ((attempt >= MAX_ATTEMPTS)); then
  echo "retry-unassigned-jobs: run $run_id has used all $MAX_ATTEMPTS attempts"
  exit 0
fi

jobs="$(gh api --paginate "$repo/actions/runs/$run_id/attempts/$attempt/jobs?per_page=100" \
  --jq '.jobs[] | select(.conclusion != "success" and .conclusion != "skipped") | "\(.id) \(.conclusion) \(.name)"')"
if [[ -z "$jobs" ]]; then
  echo "retry-unassigned-jobs: run $run_id has no unsuccessful job"
  exit 0
fi

while read -r id conclusion name; do
  annotations="$(gh api "$repo/check-runs/$id/annotations" --jq '.[].message')"
  if [[ "$conclusion" != "cancelled" || "$annotations" != *"$UNASSIGNED"* ]]; then
    echo "retry-unassigned-jobs: $name is $conclusion, and not for lack of a runner; leaving run $run_id as it is"
    exit 0
  fi
  echo "retry-unassigned-jobs: $name was assigned no runner"
done <<<"$jobs"

gh run rerun "$run_id" --failed --repo "$GITHUB_REPOSITORY"
echo "retry-unassigned-jobs: running the unassigned jobs of run $run_id again"
