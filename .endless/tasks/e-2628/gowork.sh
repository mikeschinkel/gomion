#!/usr/bin/env bash
# Belongs to E-2628's verify suite. DO NOT EDIT unless you ARE E-2628.
#
# Writes a throwaway go.work for running just recipes from this worktree and
# prints its path, for GOWORK.
#
# A worktree sits under the main checkout, so the modules' relative replace
# paths (../../go-pkgs/...) resolve against the worktree's depth, not main's.
# This go.work uses every module in the worktree by absolute path and points
# every replace at the directory main's relative paths reach.
set -euo pipefail

wt="$(git rev-parse --show-toplevel)"
projects="$(cd "$(git rev-parse --git-common-dir)/../.." && pwd)"
work="$(mktemp -d)/go.work"
mods=()
while IFS= read -r m; do mods+=("${m%/go.mod}"); done < <(
  cd "$wt" && find . -path ./.endless -prune -o -name go.mod -print | sed 's#^\./##' | sort
)

{
  echo "go 1.27.3"
  echo "use ("
  for m in "${mods[@]}"; do echo "  $wt/$m"; done
  echo ")"
  for m in "${mods[@]}"; do grep -h "^replace" "$wt/$m/go.mod" || true; done \
    | grep -v 'gomion/gommod' \
    | sed -E "s#=> (\./)?(\.\./)+#=> $projects/#" \
    | awk '!seen[$2]++ {print $1, $2, $3, $4}'
} > "$work"

echo "$work"
