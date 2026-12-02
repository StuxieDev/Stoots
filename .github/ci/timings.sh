#!/usr/bin/env bash
# Stoots
# Copyright (C) StuxieDev hello@stuxie.dev
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Rewrites .github/ci/test-timings.txt from a finished CI run's test logs, so the test
# shards stay balanced as packages grow. Needs the GitHub CLI.
#
#   .github/ci/timings.sh <run id>

set -euo pipefail

run="${1:?usage: timings.sh <CI run id>}"
here="$(cd "$(dirname "$0")" && pwd)"
module="$(cd "$here/../.." && go list -m)"

{
  echo "# Seconds each package's tests took in CI (one run, SQLite). Used only to balance the"
  echo "# test shards; it doesn't need to be exact. Refresh with .github/ci/timings.sh <run id>."
  gh run view "$run" --log |
    sed -E 's/^.*Z //' |
    awk -v m="$module/" '$1 == "ok" && index($2, m) == 1 {
      sub(m, "", $2); sub(/s$/, "", $3); printf "%s %d\n", $2, $3 + 0.5
    }' |
    sort -k2,2nr -k1,1
} > "$here/test-timings.txt.new"
mv "$here/test-timings.txt.new" "$here/test-timings.txt"
echo "Wrote $(grep -vc '^#' "$here/test-timings.txt") packages to $here/test-timings.txt"
