The git-backed remainder after the split (2026-11-12): the tests that build a git repository, today gompkg's repo setup test with its hand-rolled init, add and commit helpers.

**Fixture.** The repo fixture comes from go-fsfix RepoFixture creating a real repository (E-2568) on go-gitutil's Init, Add and Commit (E-2600). The negative-case go.mod files under dtx/testdata and .endless/worktrees are committed because gomion reads tracked files only; the fixture adds with force so a developer's global excludes cannot drop them. The three fixture shapes (root and nested, root only, no root) become fixture declarations.

**Where.** The test moves into gommod/gompkg/test, the module the unblocked half creates, as package gompkg_test. After it, gommod/gompkg holds no *_test.go.

**Helpers.** The repoFixture map type, goModFile, runGit, newFixtureRepo and writeFixtureFile are deleted. go.mod text stays literal strings here; go-goutil's content builder sweeps later.

**Not here.** gommod/gitutils' two tests leave with the package when gomion switches to go-gitutil.
