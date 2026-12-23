#!/usr/bin/env bash
# Decide whether a run may publish its tag: the tag must still point at the
# run's commit and must have no published release.
#
#   GITHUB_REPOSITORY=OWNER/REPO scripts/check-release-tag.sh TAG SHA
#
# Otherwise, or if GitHub cannot be asked, it exits 1.
set -euo pipefail

tag="$1"
sha="$2"
repo="repos/$GITHUB_REPOSITORY"

tagged="$(gh api "$repo/commits/refs/tags/$tag" --jq .sha)"
if [[ "$tagged" != "$sha" ]]; then
  echo "check-release-tag: $tag points at $tagged, not $sha" >&2
  exit 1
fi

published="$(gh api --paginate "$repo/releases?per_page=100" --jq '.[] | select(.draft | not) | .tag_name')"
if grep -qxF -- "$tag" <<<"$published"; then
  echo "check-release-tag: $tag is already released" >&2
  exit 1
fi
echo "check-release-tag: $tag points at $sha and is not released"
