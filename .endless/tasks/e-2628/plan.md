Replace gomion's Makefile with a justfile at the repo root and delete the Makefile.

**Recipes.** Carry over every Makefile recipe under its own name — build, install, test, test-all, test-e2e, test-update, lint, fmt, vet, tidy, work-sync, work-use, clean, ci, ensure-valid, backup-cache, restore-cache, clear-cache-backup — except `checkpoint`, which is dropped. `help` becomes the default recipe, running `just --list`, with one comment line per recipe as its description. The `linter` variable keeps the v2.15.0 pin. `GOEXPERIMENT=jsonv2` is dropped: Go 1.27 does not need it.

**Modules.** A `modules` variable finds every directory holding a go.mod, the way go-dt's justfile does (`find . -path ./.endless -prune -o -name go.mod -print`), and a `test_modules` variable is the subset under `gommod/*/test`. Neither is a hand-kept list.

**go.work (Mike: option B).** `work-use` runs `go work use {{modules}}`: it adds any module go.work lacks and removes nothing, so entries outside the repo (`../go-pkgs/*`) survive. test, test-all, vet, tidy and lint depend on it, so a checkout's go.work catches up on the first run after a land.

**Tags.** Every `go test` and `go vet` passes `-tags test`, as the Makefile does after E-2610. lint also covers each `gommod/*/test` module with `--build-tags test`, which the Makefile's lint did not.

**Docs.** CLAUDE.md's Development Commands and the `gommod/<pkg>/test/` notes name `just test` and `just work-use` instead of the make recipes.
