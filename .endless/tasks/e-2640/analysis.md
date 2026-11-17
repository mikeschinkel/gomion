Mike's answers on 2026-11-16:

- Q1 A: disable staticcheck S1021 in a root .golangci.yml. S1021 asks to merge `var x T` with the next-line assignment, which contradicts ClearPath's rule to declare every variable before the first goto.
- Q2 B: keep each `err = nil` that clears a deliberately ignored error, marked `//nolint:ineffassign` with its reason, rather than delete it; the explicit clear guards against a later edit returning a stale error.
- Q3 B, then all delete: Mike reviewed the unused symbols grouped by feature on 2026-11-16 and marked every one for deletion; all are orphans left by an earlier, less capable agent, not parts of planned features.
- Q4 D with the extra scan: replace go/parser.ParseDir and go/ast.Package with go/build file matching plus parser.ParseFile, which honours build constraints without running the go command or needing a buildable module. production_imports.go scans every GOOS/GOARCH pair from `go tool dist list` so an import that appears only in an OS-specific file is still found.
- Q5 B: disable staticcheck QF1008, keeping explicit selectors through embedded fields such as Writer and Logger.
- Q6 A: one task, one commit per category, so each behaviour fix can be reviewed and reverted apart from cosmetic churn.
- QF1012 (WriteString of fmt.Sprintf) is fixed with gompkg.StringBuilder's WriteStringf, which Mike added for this; gompkg.StringBuilder later gives way to dtx.StringBuilder in its own task.

Decided without asking, and shown to Mike: ineffassign findings that drop a real error (an err assigned from NewErr or CombineErrs and overwritten before return) are bugs and get returned; errcheck findings are handled, with deferred Close errors joined into err; staticcheck SA4005, SA4006, SA4011 and SA9003 are fixed at each site; the remaining QF suggestions and ST1005 are applied; the config sits at the repo root so every module's lint reads it.
