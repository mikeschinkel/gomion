Make `just lint` exit 0 by clearing every golangci-lint v2.15.0 finding in gommod. Find the full list with `golangci-lint run ./... --max-issues-per-linter=0 --max-same-issues=0` in gommod: the default output caps it.

**Config.** Add `.golangci.yml` at the repo root (version 2) disabling staticcheck's S1021 and QF1008 and nothing else.

**Commits, one per category, behaviour fixes first:**

1. *Dropped errors.* Each ineffassign finding where an error is built (NewErr, CombineErrs, a failed call's err) and then overwritten is changed to reach the function's return, under ClearPath's goto-end pattern.
2. *errcheck.* Handle the ignored Close, Remove, RemoveAll and PruneStaleFiles errors; a deferred Close joins its error into the named err return.
3. *staticcheck bug checks.* Fix the ineffective break in gomcfg's commit plan walk (the go.mod case falls through to the recording code without `break`), remove the dead field and variable stores (SA4005, SA4006), and fill or remove the empty branch (SA9003).
4. *Deprecated parsing.* In goutils' importability and production-imports code, choose files with go/build's Context.MatchFile and parse each with parser.ParseFile, replacing parser.ParseDir and ast.Package. Importability uses build.Default. Production imports unions the imports found under a build context for every GOOS/GOARCH pair `go tool dist list` prints.
5. *Intentional err clears.* Each remaining ineffassign `err = nil` gets `//nolint:ineffassign // <why the error is ignored>`.
6. *Unused code.* Delete each unused symbol Mike marked delete; mark each he marked keep with `//nolint:unused // <reason>`.
7. *Quick fixes and style.* QF1012 call sites use gompkg.StringBuilder's WriteStringf; apply the other QF suggestions (QF1001–QF1004) and fix the ST1005 error string.

After each commit, `just test` and `just vet` pass.
