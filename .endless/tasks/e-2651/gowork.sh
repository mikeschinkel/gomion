#!/usr/bin/env bash
# Belongs to E-2651's verify suite. DO NOT EDIT unless you ARE E-2651.
#
# Writes a throwaway go.work for running just recipes from this worktree and
# prints its path, for GOWORK.
#
# A worktree sits under the main checkout, so the modules' relative replace
# paths (../../go-pkgs/...) resolve against the worktree's depth, not main's.
# This go.work uses every module in the worktree by absolute path and points
# every replace at the directory main's relative paths reach.
#
# A replace target whose repo has uncommitted changes to tracked files under
# it is exported from its HEAD into a temp dir instead, so another session's
# in-flight edit in a dependency cannot decide this task's verdict.
set -euo pipefail

wt="$(git rev-parse --show-toplevel)"
projects="$(cd "$(git rev-parse --git-common-dir)/../.." && pwd)"
tmp="$(mktemp -d)"
work="$tmp/go.work"
mods=()
while IFS= read -r m; do mods+=("${m%/go.mod}"); done < <(
  cd "$wt" && find . -path ./.endless -prune -o -name go.mod -print | sed 's#^\./##' | sort
)

# committed_dir prints dir itself when its tracked files are clean, else a
# temp export of dir as committed at HEAD.
committed_dir() {
  local dir="$1" top prefix out
  if [ -z "$(git -C "$dir" status --porcelain --untracked-files=no -- . 2>/dev/null)" ]; then
    echo "$dir"
    return
  fi
  top="$(git -C "$dir" rev-parse --show-toplevel)"
  prefix="$(git -C "$dir" rev-parse --show-prefix)"
  out="$tmp/head/${dir#"$projects"/}"
  mkdir -p "$out"
  git -C "$top" archive --format=tar "HEAD:${prefix}" | tar -x -C "$out"
  echo "$out"
}

{
  echo "go 1.27.3"
  echo "use ("
  for m in "${mods[@]}"; do echo "  $wt/$m"; done
  echo ")"
  for m in "${mods[@]}"; do grep -h "^replace" "$wt/$m/go.mod" || true; done \
    | grep -v 'gomion/gommod' \
    | sed -E "s#=> (\./)?(\.\./)+#=> $projects/#" \
    | awk '!seen[$2]++ {print $2, $4}' \
    | while read -r mod dir; do echo "replace $mod => $(committed_dir "$dir")"; done
} > "$work"

echo "$work"
