# What gomion tests need from go-fsfix and go-gitutil

Brainstorm with Mike, 2026-11-02 to 2026-11-03. Requirements, not design: E-2547 (go-fsfix) and E-2548 (go-gitutil) carry the design and now hold these requirements in their analysis fields.

## What changed from the seed

The seed treated this as "replace hand-rolled helpers with go-fsfix calls". Three findings reframed it:

1. **gommod's go.mod carries no test dependency today.** Only the root test/ module requires go-fsfix and go-testutil. Using go-fsfix from a *_test.go file inside gompkg would pull go-fsfix, and through it go-gitutil, into the library module. That is why the helpers were hand-rolled.
2. **The eight in-package test files are Claude's, not Mike's.** Mike has always put tests in test/ modules and tests only the exported API. The migration is therefore a relocation into test modules, not a rewrite in place.
3. **go-fsfix's builder already takes nested relative paths** (FileFixture creation does MkdirAll), so the plan's Q2 premise was wrong. The gap in go-fsfix is a committed repository, not declaration shape.

## Decisions Mike made

- **Tests live in test modules, not in *_test.go beside the code** (ED-1650). Per-package test/ dirs hold unit tests; the root test/ module holds integration and end-to-end tests; other kinds get slotted when they arise. Unexported functions that truly need a test get a build-tagged exported wrapper.
- **Extraction runs from gomion into go-gitutil.** gommod/gitutils is the richer copy (Commit, StageModuleFiles, UnstageAll, InfoDir/InfoStore); it moves out, gomion imports go-gitutil.
- **go-fsfix depends on go-gitutil** for the git operations a repo fixture needs. Mike's amendment to the Go proverbs: a dependency is better than large cases of duplication; dependencies within his package ecosystem are expected.
- **Scope is every hand-rolled fixture in gomion** (plan's option C), because each migrated test is a use case that validates the package designs before they are tagged. Staged: plain go.mod trees first (no git), then committed repos, then origin/clone/worktree.
- **Repo fixture defaults**: branch name and author identity are constants, overridable by the test through RepoFixtureArgs.
- **Config isolation is not a go-fsfix concern.** go-fsfix supplies a plain directory; go-cfgstore supplies constructors that turn a dt.DirPath into a DirsProvider; gomion threads one DirsProvider from RunCLIArgs through gomcfg and gompkg. Neither go-fsfix nor go-cfgstore imports the other.
- **go.mod content generation is not a go-fsfix concern.** It belongs in a module extracted from gommod/goutils, built on x/mod/modfile.

## Requirements handed to E-2547 (go-fsfix)

- RepoFixture can produce a real repository: init, forced add of every declared file (decoy paths under .endless/ and testdata/ must be tracked), one commit. Opt-in via RepoFixtureArgs; the empty-.git behaviour stays.
- Default branch and identity constants, overridable.
- Git operations come from go-gitutil; no shelling out from go-fsfix, no caller-supplied git interface.
- A map form (relative path to content) as a convenience over the builder; the builder stays for permissions, times and ContentFunc.
- Adding or modifying a file in an already-created fixture must be a supported path.
- Shapes: three committed-repo layouts (root plus nested modules, root only, nested only); origin/clone/linked worktree where go-fsfix hands back directories and the test calls go-gitutil; plain go.mod trees.

## Requirements handed to E-2548 (go-gitutil)

- For fixtures: init with branch name, forced add-all, commit with message and explicit identity.
- For tests directly: empty commit, clone to a directory, worktree add with new branch; stage and commit a file set (gomion's commit flow).
- Real git via the CLI, no mocking; every operation takes a directory and never assumes the process cwd.
- Extraction direction as above.

## Follow-ups filed

- E-2555 gomion: Make RunCLI take RunCLIArgs with StdIO and DirsProvider (after E-2540, relates to E-2551).
- E-2558 go-cfgstore: Add DirsProvider constructors for tests under a temp root.
- E-2559 gomion: Move gommod's in-package tests into test modules (blocked by E-2547, E-2548; implements ED-1650).
- E-2556 gomion: Extract gommod/gitutils into go-gitutil (the part E-2548 does not cover).
- E-2557 gomion: Extract gommod/goutils go.mod handling into its own module.
- Lesson recorded in .endless/LESSONS.md: put tests in test/ modules, not *_test.go beside the code.

## Open, deliberately

- Whether the gomion repo should grow per-package test/ modules now (E-2559) or after gomion can manage many small modules in go.work; Mike said both tiers exist, not when the per-package tier starts.
- Whether E-2555 folds into E-2540, since E-2540 is the task giving RunCLI its parameters.

## Not needed

- Nothing new in go-testutil.
- Golden files stay on disk under testdata/, loaded with testutil.LoadFile.
- The built-binary helper in test/e2e_helpers_test.go is not a fixture.
