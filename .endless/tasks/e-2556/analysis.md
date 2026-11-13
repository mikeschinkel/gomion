Rewritten 2026-11-12 in the E-2546 session, after E-2548's outcome asked for this task's description to be revised.

**Drift.** A file-by-file diff on 2026-11-05 showed gommod/gitutils and go-gitutil are the same package with drift in file_status.go, ignored_files.go, info_store.go and repo.go; gomion's copies were last changed in late October 2026, go-gitutil's in April 2026, so gomion's win. No module in go-pkgs, go-cli or gomion requires go-gitutil yet, and go-gitutil has no tags, so the switch needs its first tag and the removal of its go.mod replace block (ED-1639). The carry-over changes go-gitutil, so it is filed there rather than done from gomion.

**Why blocked on E-2602.** Deleting gomion's gitutils tests without a home would lose coverage; go-gitutil's test module is where they belong, and E-2602 creates it.

**Why not Commit, StageModuleFiles, UnstageAll any more.** The original description listed them as things to carry over. Commit, UnstageAll and InfoStore already exist in go-gitutil; StageModuleFiles is removed because Go-module knowledge leaves go-gitutil (E-2548), and gomion composes goutil.FindNestedModules with Repo.UnstageAll and Repo.Add in E-2601.
