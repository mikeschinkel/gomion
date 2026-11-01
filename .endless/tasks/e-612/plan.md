# E-612: deterministic BatchAssignment file order

## What was built
- gommod/gomtui/batch_assignment_tree_model.go, getUnassignedFiles: the unassigned files are collected by ranging over a map, so their order changed from run to run and the BatchAssignment golden files could not be stable. It now sorts the paths before returning them (sort.Slice, added in 703d471). buildFileTreeNodes already sorted its files.
- The golden tests in test/golden_batch_assignment_test.go (owned by E-607) are what showed the instability.

## Verify idea
Run the BatchAssignment golden and teatest tests many times (-count=20 or more) and confirm they never fail; and add a unit test in gommod/gomtui (or test/) with enough unassigned files that a map-order bug would show, asserting sorted order.

## Background shared by E-606, E-607 and E-609 to E-612

This task predates the current Endless process. Its code was written in April 2026 but never committed. It sat in main's uncommitted working tree until E-2501 committed it, and it reached main when E-2501 landed on 2026-11-01:
- test/ suite: commit 8d728ab ("Add teatest, golden and e2e tests for the gomion TUI")
- gomtui on tealayout, including the BatchAssignment sort: 703d471
- the drill-up fixes the e2e drill-down test needed: b5ed4b8

So this task writes no new feature code. It records what was built and proves it with a verify suite. If a check turns up a real gap against a plan item, fix it in this task.

## Steps

1. Read the files listed below on main and confirm they do what the plan items say. Where they fall short, fix them in this worktree.
2. Copy .endless/tasks/e-2501/go.sh into this task's directory and run every go command through it. From a worktree, plain `go` picks up main's go.work, whose relative replaces resolve at the wrong depth; go.sh builds a throwaway go.work with absolute replaces.
3. Write .endless/tasks/<this task>/verify.toml with one [[check]] per plan item, running only this task's tests (by -run pattern or file). Use -count=1.
4. Run the suite under a temp HOME and confirm it passes. Reconcile, then set unverified.

Do not touch the other TUI tasks' files except to fix a shared helper, and say so if you do.
