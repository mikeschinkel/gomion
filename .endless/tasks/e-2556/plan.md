Rewritten 2026-11-12 after go-gitutil's E-2548 brainstorm reshaped the work. go-gitutil already has Commit, UnstageAll and InfoStore; StageModuleFiles is being removed there, and the call-site rewrite onto goutil.FindNestedModules plus Repo.UnstageAll and Repo.Add is E-2601's. What remains for gomion:

**Drift first.** gomion's gommod/gitutils is newer than go-gitutil in file_status.go, ignored_files.go, info_store.go and repo.go. A go-gitutil task carries those changes over so the two copies agree; this task is blocked on it.

**Switch.** Every gommod import of github.com/mikeschinkel/gomion/gommod/gitutils becomes github.com/mikeschinkel/go-gitutil, package gitutil (singular, ED-1662). Callers of removed or reshaped API (OpenRepo, Streamer) move to the E-2600 shapes: NewRepo plus Open, Repo methods. gommod/go.mod requires go-gitutil at a published tag with no replace directive (ED-1639); go.work carries the local path for development.

**Tests.** gommod/gitutils' worktree and diff parser tests move into go-gitutil's test module (E-2602 creates it) with the package, rewritten onto its fixtures; this task is blocked on E-2602 so the tests have somewhere to go.

**Delete.** gommod/gitutils is removed. go build, go vet and the test modules pass.
