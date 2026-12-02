#!/usr/bin/env bash
# Stoots
# Copyright (C) StuxieDev hello@stuxie.dev
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Prints the Go packages that test shard <index> of <total> should test, one per line.
#
# Every shard works out the same split: packages with tests are sorted by how long their
# tests took last time (.github/ci/test-timings.txt; unknown packages count as 30s) and
# each goes to whichever shard has the least work so far. So a new package is always
# tested by exactly one shard, even before the timings file knows about it.
#
#   .github/ci/test-shard.sh 0 8

set -euo pipefail

index="${1:?usage: test-shard.sh <index> <total>}"
total="${2:?usage: test-shard.sh <index> <total>}"
here="$(cd "$(dirname "$0")" && pwd)"

module="$(go list -m)"
go list -tags "netgo osusergo static_build" \
  -f '{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}' ./... |
  sed "s#^$module/##" |
  awk -v index_="$index" -v total="$total" -v module="$module" '
    # First file: the timings. Second: the packages that have tests.
    FNR == NR { if ($0 !~ /^#/ && NF == 2) w[$1] = $2; next }
    { n++; pkg[n] = $0; weight[n] = ($0 in w) ? w[$0] : 30 }
    END {
      # Heaviest first, ties by name, so every shard sorts the same way.
      for (i = 1; i <= n; i++) order[i] = i
      for (i = 2; i <= n; i++) {
        j = i
        while (j > 1 && (weight[order[j]] > weight[order[j-1]] || \
               (weight[order[j]] == weight[order[j-1]] && pkg[order[j]] < pkg[order[j-1]]))) {
          t = order[j]; order[j] = order[j-1]; order[j-1] = t; j--
        }
      }
      for (s = 0; s < total; s++) load[s] = 0
      for (i = 1; i <= n; i++) {
        k = order[i]; best = 0
        for (s = 1; s < total; s++) if (load[s] < load[best]) best = s
        load[best] += weight[k]
        if (best == index_) print module "/" pkg[k]
      }
    }
  ' "$here/test-timings.txt" -
