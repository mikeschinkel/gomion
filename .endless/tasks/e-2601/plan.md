Rewritten 2026-11-15 after planning with Mike. Runs after E-2556 (gomion on go-gitutil) and E-2624 (gitutil's commit signals), so every git-shaped call lands on go-gitutil's final shapes once.

**Switch.** Every import of gomion/gommod/goutils becomes github.com/mikeschinkel/go-goutil, package goutil. gommod/go.mod requires it at its first tag (ED-1639: published version, no replace); go.work, which gomion gitignores, gains ../go-pkgs/go-goutil for local work. Symbols that kept their names (Module, ModulePath, ModuleInfo, FindingType, VerifyResult, SuggestNextVersions and the rest) need only the import change.

**Absorb what goutil dropped.**
- Commit signals: gompkg gets `CommitFindings{Finding goutil.FindingType; Signals gitutil.CommitSignals}` and a builder over `gitutil.SummarizeCommitSignals(commits, nil)`; gompkg/module_status.go and gomtui's tagging model and messages use it, reading counts from `Signals`. Per-commit classification in gomtui becomes `gitutil.ConventionalCommitSignal(subject, "")`, and `gitutil.CommitSignal` replaces `goutils.CommitSignalType`. gompkg is the home because gomtui imports gompkg and not the reverse.
- Timeouts: `DefaultTUITimeout` and `DefaultCLITimeout` move to gomcfg unchanged.
- FindRepoRoot: the eight callers use `gitutil.FindRepoRoot(ctx, dir, nil)`.
- RequireDirs: `moduleDirs.DirPaths()[0]` inside the existing `case 1:`, where the map has exactly one entry.

**Delete.** gommod/goutils goes, including its two tests, which E-2608 moved to go-goutil's test module. gogit/module_graph_test.go only changes its import.

**Verify.** Build, vet and tests across gommod, cmd/gomion and test.
