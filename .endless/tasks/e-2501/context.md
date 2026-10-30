Gomion's main checkout has uncommitted work that was never committed or assigned to a task: 69 paths, most of them staged. Endless refuses to land any task while main is dirty, so it blocked E-2454's land even though E-2454 touches none of those paths.

What was there on 2026-10-30, .endless/ aside:

- A gomtui rework: new tree and right-pane adapters for batch assignment, file intent and tagging, a drilldown adapter, pane.go and view_stack.go deleted, and edits to app_model.go, colors.go, errors.go and other models; gommod/run.go, gommod/go.mod and go.sum changed.
- A teatest and golden test suite moved or added under test/ (e2e, golden and teatest files plus testdata goldens), with test/go.mod and go.sum changed. This looks like the TUI testing work tracked by E-605, E-607 and E-609.
- Makefile, PLAN.md and a new .gitattributes.
- Files that look accidental: recording.json, tui-trace.log, and a temp/ module (temp/go.mod, temp/main.go).
- Under .endless/, the gitlink .endless/worktrees/e-2290 was staged, recording E-2290's worktree as if it were a submodule. It must not be committed.

E-2454 parked the work, .endless/ aside, on a wip/ branch named in this task's plan so main can be cleared and E-2454 can land.
