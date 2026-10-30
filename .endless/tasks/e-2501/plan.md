# Plan: Land or drop uncommitted main changes

Gomion's main checkout had uncommitted work that predates this task, and Endless refuses to land any task while main is dirty. The goal is a clean main, with every change either landed through this task or deliberately dropped by the maintainer.

The snapshot is already taken: `wip/e-2501`, cut from main's HEAD (17bc7c5), holds one commit "WIP snapshot of main working tree" covering all 68 changed paths outside `.endless/`, content verified against main's working tree on 2026-10-30. The staged `.endless/worktrees/e-2290` gitlink was left out on purpose. Once main is cleared, the snapshot branch is the only copy of this work, so don't delete it until this task lands.

## Modules

Every directory with its own `go.mod` is a separate Go module, versioned independently. Gomion's modules are `cmd/gomion`, `gommod` and `test`; the snapshot also adds a `temp/` module. Analyze and report the changes per module, and list every module whose contents change.

## Steps

1. **Start from the snapshot.** Cut this task's branch from main's HEAD and bring in `wip/e-2501`'s changes so they can be regrouped, using a worktree, never the main checkout. Don't use `git stash`; the stash stack is shared across sessions.
2. **Analyze.** Work out why each change was made, from the code, nearby commits, PLAN.md and the TUI testing tasks it appears to belong to (E-605, E-607, E-609). Group the changes into coherent units, such as the gomtui adapter/drilldown rework, the teatest and golden suite moving to `test/`, and dependency bumps. Flag anything unfinished, accidental, generated or binary: `recording.json`, `tui-trace.log` and the `temp/` module look like debugging leftovers.
3. **Report to the user before landing anything.** Show the grouping, what each group is for, which existing tasks each belongs to, and anything you couldn't explain, then let them adjust it and say what to drop.
4. **Land the agreed groups in this task.** Commit each kept group to this task's branch as its own commit, its message saying what the group is for, then build and test every module. Several packages already fail on main's HEAD, because of local go-pkgs drift (go-tealeaves, and go-cfgstore's missing TruncateLog), a missing codex CLI, and CommitPlan tests that assume `.git` is a directory. A failure counts as pre-existing only when it is identical on HEAD. Split a group into its own task only when it is too large or risky to review with the rest, and only with the user's agreement.
5. **Settle the related tasks.** For each existing task the kept changes belong to, the user decides whether it is advanced, closed or left alone.

## Done when

Every change in the snapshot has landed through this task, been split out with the user's agreement, or is listed as "drop" with the user's agreement.
