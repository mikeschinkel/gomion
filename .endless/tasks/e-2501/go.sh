#!/usr/bin/env bash
# Belongs to E-2501's verify suite. DO NOT EDIT unless you ARE E-2501.
#
# Runs a go command in one of gomion's modules from this worktree.
#
# A worktree sits under the main checkout, so plain `go` picks up
# main's go.work and either tests main's modules or refuses the worktree's.
# The modules' relative replace paths (../../go-pkgs/...) also resolve
# against the worktree's depth, not main's. So this writes a throwaway
# go.work that uses the worktree's modules and points every replace at the
# directory the main checkout's relative paths reach.
#
# Usage: go.sh <module-dir> <go subcommand> [args...]
set -euo pipefail

mod="$1"; shift
wt="$(git rev-parse --show-toplevel)"
projects="$(cd "$(git rev-parse --git-common-dir)/../.." && pwd)"
work="$(mktemp -d)/go.work"
mods=(cmd/color-viewer cmd/gomion gommod test)

{
  echo "go 1.27"
  echo "use ("
  for m in "${mods[@]}"; do echo "  $wt/$m"; done
  echo ")"
  for m in "${mods[@]}"; do grep -h "^replace" "$wt/$m/go.mod" || true; done \
    | grep -v 'gomion/gommod' \
    | sed -E "s#=> (\./)?(\.\./)+#=> $projects/#" \
    | awk '!seen[$2]++ {print $1, $2, $3, $4}'
} > "$work"

cd "$wt/$mod"
GOWORK="$work" go "$@"
