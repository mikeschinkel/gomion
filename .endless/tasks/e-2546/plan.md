# Open questions: what test fixtures gomion needs from go-fsfix

Written 2026-11-02 from a survey of gomion's tests and of go-fsfix, go-testutil and go-gitutil as they stand. The questions stay open here for Mike to answer; E-2547 (go-fsfix design) and E-2548 (go-gitutil operations) take the answers as requirements.

Terms:

- **fixture**: a temporary directory tree a test builds, uses and discards.
- **repo fixture**: a fixture that is a real git repository, meaning `git rev-parse --show-toplevel` and `git status` work in it.
- **declaration**: the Go code in a test that says what files and contents a fixture holds.
- **hand-rolled**: fixture code written inline in a test file with `t.TempDir`, `os.MkdirAll`, `os.WriteFile` and `exec.Command("git", ...)`.

## What gomion builds by hand today

Nine test files build fixtures by hand; none uses go-fsfix. By shape:

1. **Repo fixture with committed files**, `gommod/gompkg/repo_setup_test.go`: a flat map of relative path to content (go.mod files, a .go file, a workflow file, decoy go.mod files under `testdata/` and `.endless/worktrees/`), written to a temp dir, then `git init`, `git add -A -f`, `git commit`, with a fixed author identity. Three shapes: root-and-nested, root-only, no-root. One test then modifies a committed go.mod to exercise the dirty-tree refusal.
2. **Origin, clone and linked worktree**, `gommod/gitutils/worktree_repo_test.go`: `git init -b main` an origin, an empty commit, `git clone` it, `git worktree add -b feature`.
3. **Plain directory trees with go.mod and go.sum files, no git**: `gommod/gompkg/replace_management_test.go`, `require_check_test.go`, `gommod/gogit/module_scope_test.go`, `test/commit_target_status_test.go`, `test/fake_data_test.go`.
4. **Golden files on disk** under `gommod/gompkg/testdata/repo_setup/`, loaded with `testutil.LoadFile`.
5. **A built binary in a temp dir**, `test/e2e_helpers_test.go`: not a fixture.

E-2540 adds two more users of shape 1: gomcmds seam tests and a `test/` module end-to-end test through `RunCLI`, which also needs an isolated user config directory.

What the packages offer today: go-fsfix has RootFixture, RepoFixture (creates an empty `.git` directory only), DirFixture and FileFixture with a hierarchical `Add*` builder and `FileFixtureArgs` content. go-testutil has buffered and null loggers, `LoadFile`, a buffered writer. go-gitutil has diff parsing, conventional commits, ignore files, a cached worktree and `FindRepoRoot`; it has no init, add, commit, clone or worktree-add. gomion's own `gommod/gitutils` duplicates much of go-gitutil and additionally has `Commit`, `StageModuleFiles` and `UnstageAll`.

## Q1. Which hand-rolled fixtures does the migration cover?

**A. Shape 1 only**, the repo_setup tests that triggered this.
- Pros: smallest change; every requirement it raises is needed by E-2540 anyway.
- Cons: leaves five files of shape 3 and the clone-and-worktree test hand-rolled, so the next task that touches them faces the same choice.

**B. Shapes 1 and 3**: every test that writes a go.mod tree, with or without git.
- Pros: one way to declare a module tree across gompkg, gogit and the test module; shape 3 needs nothing from git, so it does not wait on E-2548.
- Cons: touches seven test files for a change that alters no behaviour.

**C. Shapes 1, 2 and 3.**
- Pros: no hand-rolled fixture remains in gomion; clone and linked-worktree creation becomes a go-gitutil capability gomion's worktree handling will want in non-test code too.
- Cons: clone and worktree-add are the largest new git requirement and only one test uses them today.

Recommendation: C as the requirement set handed to E-2547 and E-2548, with the migration itself staged: shape 3 first since it waits on nothing, then 1, then 2 when the capability ships.

## Q2. How does a test declare a repo fixture's contents?

**A. go-fsfix's hierarchical builder as it is**: `AddDirFixture`, `AddFileFixture`, `AddFileFixtures` with args structs.
- Pros: nothing new in go-fsfix.
- Cons: the three repo_setup shapes become nested builder calls several times longer than the flat maps they replace; a decoy file under `.endless/worktrees/a/go.mod` needs three nested directory fixtures to say one line.

**B. A flat declaration**: a map or list of relative path to content that go-fsfix expands into directories and files.
- Pros: matches how every gomion test already thinks about a tree; a shape is readable in one screen.
- Cons: none.

**C. Both, B implemented on top of A.**
- Pros: B for the common case, A when a file needs permissions, times or generated content.
- Cons: none beyond B.

Recommendation: C, as a requirement on E-2547.

## Q3. What does "real repo" have to mean?

**A. `git init` only.**
- Pros: the smallest git capability; enough for `FindRepoRoot`.
- Cons: every file is untracked, so the dirty-tree refusal test and any status-based test cannot be expressed.

**B. `git init`, add every file, commit, with a fixed author identity and a fixed default branch name.**
- Pros: covers every shape-1 test, including the one that modifies a file after the commit; the branch name and identity make the fixture the same on every machine.
- Cons: none for gomion's current tests.

**C. B plus further operations on the fixture after creation**: add, commit, branch, clone, worktree add.
- Pros: covers shape 2 and gomion's commit-flow tests, which stage and commit through `gitutils.StageModuleFiles` and `Commit` and need a fixture to do it in.
- Cons: the fixture package starts to expose a git API of its own, which is go-gitutil's job unless go-fsfix simply hands back the directory and the test calls go-gitutil directly.

Recommendation: B as the fixture's creation behaviour, and for C the fixture hands back its directory and tests call go-gitutil; so the operations in C are requirements on E-2548, not on go-fsfix.

## Q4. Where do the git operations go-fsfix runs live?

**A. In go-gitutil; go-fsfix depends on it.**
- Pros: one implementation of init, add and commit, shared by fixtures and by gomion's non-test code; matches Mike's placement of git behaviour in go-gitutil.
- Cons: go-fsfix gains a dependency, and gomion then holds both go-gitutil and its own `gommod/gitutils`, which duplicate each other, until that duplication is resolved.

**B. go-fsfix shells out to git itself, as its own TODO suggests.**
- Pros: no new dependency for go-fsfix.
- Cons: a second git implementation beside go-gitutil, which is the duplication Mike objected to in gomion's tests.

**C. go-fsfix takes a small interface for the git operations it needs, and the caller supplies go-gitutil's implementation.**
- Pros: go-fsfix stays dependency-free and testable without git.
- Cons: every test wires the implementation in, or a helper does it for them, which is one more thing per consuming repo.

Recommendation: A.

## Q5. How does the end-to-end test isolate the user config directory?

**A. A go-fsfix fixture for a user config directory** that lays out the per-application config directory under a temporary home and hands back a dirs provider.
- Pros: reusable by every go-cfgstore application's tests, endless-go included.
- Cons: go-fsfix learns go-cfgstore's layout, which couples two packages that are otherwise unrelated.

**B. A plain go-fsfix directory, passed to gomion through `RunCLIArgs` as the config dirs provider.**
- Pros: nothing new in go-fsfix; the layout knowledge stays in go-cfgstore where it belongs.
- Cons: each application writes the few lines that turn a directory into a dirs provider.

Recommendation: B, with the dirs-provider construction offered as a helper in go-cfgstore if a second application wants it.

## Q6. Where do gomion's shared fixture declarations live?

The three repo shapes are needed by gompkg, by gomcmds and by the `test/` module, which is a separate Go module and cannot import an `internal/` package of gommod.

**A. Each package declares its own copies.**
- Pros: no new package.
- Cons: three copies of three shapes, drifting apart.

**B. An exported package in gommod, such as `gommod/testfix`, holding the declarations.**
- Pros: one copy, importable by every gomion module.
- Cons: an exported package that exists only for tests ships in the gommod module.

**C. The shapes as real directory trees under a `testdata/` directory, copied into a fresh repo fixture by go-fsfix.**
- Pros: a shape is browsable on disk and needs no Go code; decoy files and odd paths are literal.
- Cons: go-fsfix needs a copy-tree capability; git-ignored or empty directories in the source tree do not survive a checkout, so some shapes cannot be stored literally.

Recommendation: B.

## Decided without asking

- Golden files stay on disk under `testdata/` and load with `testutil.LoadFile`; they are expected outputs, not fixtures.
- The built-binary helper in `test/e2e_helpers_test.go` is not a fixture and is untouched.
- go-testutil needs nothing new for this; a go-testutil brainstorm is filed only if an answer above creates a need.

## Observed, not asked

gomion's `gommod/gitutils` and go-gitutil duplicate each other almost file for file, and go-gitutil lacks the `Commit`, `StageModuleFiles` and `UnstageAll` that gomion's package has. Q4-A makes that duplication visible inside gomion's dependency graph. Resolving it is its own task, in whichever direction Mike wants the extraction to run.
