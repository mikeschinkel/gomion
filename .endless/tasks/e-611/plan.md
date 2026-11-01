# E-611: VT emulator wired both ways for pty e2e tests

## What was built
- test/e2e_helpers_test.go (e2e build tag): buildGomion compiles cmd/gomion into a temp dir; spawnGomion runs it under an xpty pty of a given size, feeds the pty output into a charmbracelet/x/vt emulator, and writes the emulator's replies back to the pty, so terminal queries get answered; sendKeys, screen, waitForScreen and waitForScreenAbsent assert on the emulated screen.
- test/e2e_smoke_test.go: TestGomionBinary_StartsAndRenders and TestGomionBinary_QuitWithQ.
- The Makefile target test-e2e, which runs the TestGomionBinary tests with -tags e2e.
- test/e2e_drilldown_test.go uses the same helpers; E-609 owns that test.
- These tests need a buildable binary, which E-2501 restored (bare cliutil.RegisterCommand calls, go 1.27).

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
