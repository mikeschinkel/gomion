#!/usr/bin/env bash
# Belongs to E-2610's verify suite. DO NOT EDIT unless you ARE E-2610.
#
# Runs a go command in one of gomion's modules from this worktree.
#
# A worktree sits under the main checkout, so plain `go` picks up main's
# go.work, and the modules' relative replace paths (../../go-pkgs/...)
# resolve against the worktree's depth, not main's. So this writes a
# throwaway go.work that uses every module the worktree's go.work lists
# and points every replace at the directory main's relative paths reach.
#
# Usage: go.sh <module-dir> <go subcommand> [args...]
set -euo pipefail

mod="$1"; shift
wt="$(git rev-parse --show-toplevel)"
projects="$(cd "$(git rev-parse --git-common-dir)/../.." && pwd)"
work="$(mktemp -d)/go.work"
mods=()
while IFS= read -r m; do mods+=("$m"); done < <(
  sed -n '/^use (/,/^)/p' "$wt/go.work" | grep -E '^[[:space:]]+\./' | sed -E 's#^[[:space:]]+\./##'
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

cd "$wt/$mod"
GOEXPERIMENT="${GOEXPERIMENT:-jsonv2}" GOWORK="$work" go "$@"
