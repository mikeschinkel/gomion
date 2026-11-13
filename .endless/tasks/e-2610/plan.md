The unblocked half of moving gommod's tests out of the packages (split from E-2559 on 2026-11-12). Everything here needs no git repository.

**Layout.** One test module per package that has tests: `gommod/<pkg>/test/go.mod` with module path `github.com/mikeschinkel/gomion/gommod/<pkg>/test`, a `replace github.com/mikeschinkel/gomion/gommod => ../../..`, and the same go-pkgs replaces gommod's go.mod carries while those are in flux. Each module joins go.work. Test files use package `<pkg>_test` and import the package by path.

**Which files.** Every *_test.go under gommod except those that create a git repository (gompkg's repo setup test) and gommod/gitutils' tests, which leave with that package. Files already in an external test package move as they are. Of the in-package files, the gompkg module-scope and replace-management tests reach no unexported name and move as they are.

**Unexported names.** Where the test can be written against the exported function that calls the unexported one, rewrite it that way: goutils' local-path check through ClassifyReplace, gitutils' block extraction is not ours (leaves with the package), gompkg's commit-review helpers through the exported review entry point where it reaches them. Where it cannot, an exported wrapper lives in a file under build tag `test` beside the package code (`//go:build test`), and the test module is run with `-tags test`. gomtui's export_test.go becomes such a file. The tag name is `test` (Mike).

**Fixtures.** Plain go.mod trees are built with go-fsfix RootFixture, DirFixture and FileFixture; hand-rolled temp-dir writers go. go.mod text stays literal strings in this task; go-goutil's content builder sweeps them when it exists.

**Command.** A single documented command runs every test module with the tag (justfile or Makefile recipe plus a line in CLAUDE.md), so the tag is never forgotten.

**End state.** gommod/go.mod requires no test-only module; `go build ./...` and `go vet ./...` pass in gommod; `go test -tags test ./...` passes in every test module.
