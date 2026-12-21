#!/usr/bin/env bash
# Decide whether a tag may be released: CHANGELOG.md must document its version.
#
#   scripts/check-changelog.sh TAG [CHANGELOG]
#
# TAG is the pushed tag, such as v0.2.2 or v0.2.2-rc.1. An rc tag is checked
# against the version it leads up to. The changelog needs a
# "## [VERSION] - YYYY-MM-DD" heading with at least one bullet before the next
# "## " heading, and a "[VERSION]: https://github.com/wassie-dev/simpleOTA-cli/compare/..."
# link. Otherwise it exits 1.
set -euo pipefail

COMPARE_URL="https://github.com/wassie-dev/simpleOTA-cli/compare/"
tag="${1:-}"
changelog="${2:-CHANGELOG.md}"

if [[ ! "$tag" =~ ^v([0-9]+\.[0-9]+\.[0-9]+)(-rc\.[0-9]+)?$ ]]; then
  echo "check-changelog: tag \"$tag\" is not vX.Y.Z or vX.Y.Z-rc.N" >&2
  exit 1
fi
version="${BASH_REMATCH[1]}"

if [[ ! -r "$changelog" ]]; then
  echo "check-changelog: cannot read $changelog" >&2
  exit 1
fi

problem="$(awk -v heading="## [$version] - " -v link="[$version]: $COMPARE_URL" '
  index($0, "## ") == 1 { in_section = 0 }
  index($0, heading) == 1 && substr($0, length(heading) + 1) ~ /^[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]$/ {
    found_heading = 1; in_section = 1; next
  }
  in_section && /^- / { found_bullet = 1 }
  index($0, link) == 1 { found_link = 1 }
  END {
    if (!found_heading) print "no \"" heading "YYYY-MM-DD\" heading"
    else if (!found_bullet) print "no entries under the \"" heading "\" heading"
    else if (!found_link) print "no \"" link "...\" link"
  }
' "$changelog")"

if [[ -n "$problem" ]]; then
  echo "check-changelog: $changelog has $problem for $tag" >&2
  exit 1
fi
echo "check-changelog: $changelog documents $version for $tag"
