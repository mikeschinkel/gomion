# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

# CLAUDE Golang ⚠️ CRITICAL INSTRUCTIONS - MUST READ!!!

You MUST read and follow instructions in:

    - .claude/CLAUDE-golang-critical-instructions.md

---

## Project Purpose

Gomion is a TUI CLI for Go developers to manage commits and version tagging for Go modules across multiple locally-cloned repos

**Key Features**:
- Manage `replace` directives in go.mod for multi-repo development (go.work alone is insufficient in practice)
- Orchestrate tests/lints/vets across dependency trees
- Configuration via `~/.config/gomion/config.json`
- Replace project-specific Makefiles with consistent CLI commands
- GitHub workflow management (ensure consistent workflow .yaml files)
- Version tagging integrated with CI/CD (optionally via GitHub Actions)
- GoReleaser integration for compiled binaries

**Design Principle**: Only add commands that would otherwise require Makefiles, scripts, or multiple manual steps. Do not duplicate native `go` commands.

**Open Source Vision**: Designed for others to adopt, use, and contribute to - not just a personal tool.

**Simplicity Over Premature Optimization**: Always optimize for simplicity and robustness first. Do NOT add complexity for performance reasons unless there is a measured, demonstrated problem. In practice, performance has not been an issue in this project — the one exception (long-running work in Bubble Tea `Update()` instead of async via messages) was resolved long ago. When choosing between a simpler implementation and a "faster" one, choose simpler. Only optimize when profiling shows an actual bottleneck.

## Development Commands

- `just test` — runs every test with `-tags test`: gommod, each per-package
  test module (`gommod/<pkg>/test`) and `test/`. Use it rather than a bare
  `go test`, which skips the `test` tag the per-package modules need.

## Architecture

### Go Workspace Structure
This project uses Go workspaces (go.work) with multiple modules:
- **cmd/gomion** — CLI binary entry point
- **gommod** — Core library module (all packages)
- **test** — Integration test module
- **gommod/<pkg>/test** — One test module per gommod package that has tests (see `gommod/<pkg>/test/` under Package Responsibilities)

**Important**: Each module has its own go.mod. Use `go work sync` after modifying dependencies.

**Critical Reality**: go.work alone is insufficient for multi-repo development. In practice, you MUST use both go.work AND `replace` directives in go.mod to successfully build projects with local dependencies. Tools that assume otherwise (like x/mod/gohack or standard go work commands) don't handle real-world development workflows. Gomion manages both go.work and go.mod replace directives together.

### Command Registration Pattern

If you are adding CLI commands to Gomion you MUST read and follow this:

    - .claude/CLAUDE-goland-command-registration.md

### Configuration

If you are adding implementing configuration file storage or files in ~/.configyou MUST read and follow this:

    - .claude/CLAUDE-golang-configuration-pattern.md


### Execution Flow

```
cmd/gomion/main.go
  → gommod.RunCLI()
    → Set up the file logger (go-cfgstore)
    → cliutil.NewCmdRunner(Config: cfgstore.CLIConfigFunc[gomcfg.RootConfigV1],
                           Options: gomion.NewOptions)
    → runner.Run(os.Args[1:])
      → Parse global and command flags and operands into the command's fields
      → Load *gomcfg.RootConfigV1; a command needing it calls
        gompkg.ParseConfig from its ApplyConfig
      → command.Handle(cliutil.HandleArgs)
    → os.Exit(cliutil.ExitCode(err))
```

### Package Responsibilities

#### Gomion Specific
**`gommod/`**
- Go module `github.com/mikeschinkel/gomion/gommod`
- `run_cli.go` - Entry point: sets up the logger, runs one go-cliutil CmdRunner
- Contains many sub-packages; see below
- Contains **ALL** Gomion functionality

**`cmd/gomion/`**
- Entry point for `gomion` executable
- This is COMPLETE
- NO new code here

**`test/`**
- Status: Planned
- Integration tests
- Tests MUST NOT use `testify`
- Tests MUST use functionality in `go-testutil`, `go-fsfix`
- Tests MUST NOT duplicate functionality in `go-testutil`, `go-fsfix`

**`gommod/<pkg>/test/`**
- One test module per gommod package that has tests, module path
  `github.com/mikeschinkel/gomion/gommod/<pkg>/test`; go.work is gitignored,
  so `just work-use` adds them to it (test, test-all, vet, tidy and lint run it first)
- Test files use package `<pkg>_test` and import the package by path, so
  gommod/go.mod requires no test-only module (go-fsfix, go-testutil)
- A test reaches behaviour through the package's exported API; where it
  cannot, an exported wrapper lives beside the package code in a file marked
  `//go:build test` (e.g. `gommod/gomtui/test_exports.go`)
- Run with `just test`, which passes `-tags test`
- Exceptions still beside the code: tests that create a git repository
  (`gompkg/repo_setup_test.go`) and `gommod/gitutils`' tests

**`gommod/gomion/`**
- Shared types: `Config`, `Options`, constants
- Singleton management: logger, writer

**`gommod/gomcfg/`**
- Configuration file structures
- All Loading, Saving MUST go here. 
- Loading, Saving managed via `go-cfgstore` 

**`gommod/gomcmds/`**
- All command implementations
- Each command in separate file: `*_cmd.go`
- Commands MUST be thin-layer around `gompkg` functionality

**`gommod/gompkg/`**
- "Business rules"
- Core logic of app
- Most non-TUI code goes here
- Planned: pre-commit orchestration (`Analyze()`, `computeOverallVerdict()`) moving here from dissolved `precommit` package

**`gommod/gomtui/`**
- TUI for `gomion commit` command
- All TUI code goes here
- Planned: TaggingUI (4th view) for version tagging workflow

#### General Purpose

Bubble Tea UI packages (teadd, teadep, teamodal, teastatus, teatextsel, teagrid, teautils) have been extracted to `go-tealeaves` (`~/Projects/go-pkgs/go-tealeaves/`). Imported via `github.com/mikeschinkel/go-tealeaves/tea*`.

**`gommod/askai/`**
- API for interacting with AI.
- Uses CLI commands to interact with Claude Code, Codex, etc.
- ALL AI interactions should be localized to this package

**`gommod/gitutils/`**
- API for interacting with Git via CLI
- ALL git commands should be localized to this package
- Planned: `FindBaselineTag()`, `ExportStagedFiles()`, cached worktree logic moving here from dissolved `precommit` package

**`gommod/goutils/`**
- API for interacting with Go AST and related
- ALL Go AST and related should be localized to this package
- Planned: API diff, test signal collection, AST diff moving here from dissolved `precommit` package
- Planned: go-nextver port (API compatibility detection, test change detection, verdict unification)



## Key Dependencies
All `github.com/mikeschinkel/go-*` packages can be found locally in `~/Projects/go-pkgs/go-*` 

When In-flux, use via `replace` directive to access not-yet-published updates. 

### go-cliutil (Command Framework)
Location: `github.com/mikeschinkel/go-cliutil/`

Provides:
- Command registration and tree building
- Flag parsing
- Help generation
- CmdRunner orchestration

### go-cfgstore (Config Management)
Location: `github.com/mikeschinkel/go-cfgstore/`

Provides:
- Multi-location config file management
- Config merging (user-level overrides project-level)
- Versioned config schema support

### go-dt (Type-Safe Data Types)
Location: `github.com/mikeschinkel/go-dt/`

Provides type-safe wrappers for:
- `dt.Filepath`, `dt.DirPath`, `dt.RelFilepath`
- `dt.Version`, `dt.URL`
- `appinfo.AppInfo` - Application metadata container

## Important Conventions

### Error Handling with goto
Use consistent pattern for cleanup:
```go
func DoSomething() (err error) {
    result, err := Step1()
    if err != nil {
        goto end
    }

    err = Step2(result)
    if err != nil {
        goto end
    }

end:
    return err
}
```

### gopls LSP Cache Issues

**Problem**: This project uses `go.work` multi-module workspace. gopls often shows stale LSP diagnostics that don't reflect actual compiler state, especially after rapid edits.

**Standard Check** (run after making Go code edits):

1. **Verify with compiler**:
   ```bash
   cd <package-dir> && go build -o /dev/null .
   ```

2. **If build succeeds but LSP shows errors**:
   - LSP diagnostics are stale cache artifacts
   - **Automatically run**: `pkill gopls` (no approval needed)
   - Inform user: "Build succeeded. Clearing stale gopls cache..."

3. **Nuclear option** (if pkill doesn't help):
   ```bash
   rm -rf $(go env GOMODCACHE)/cache/gopls && pkill gopls
   ```

**When to run this check**:
- After editing multiple files in sequence
- When you see `<new-diagnostics>` warnings that seem inconsistent
- When build succeeds but LSP complains

**Trust hierarchy**: `go build` output > LSP diagnostics



## Core Concepts

### go.work and replace Directive Management

**Reality of Multi-Repo Development**:
- go.work alone is insufficient - you MUST also use `replace` directives in go.mod
- Gomion treats go.work and go.mod replace directives as **orthogonal knobs**
- Gomion keeps them consistent with workspace/user/repo/module config

**Key Operations**:
- **Enable local dev mode**: Add modules to go.work + add replace directives to relevant go.mod files
- **Disable local dev mode**: Remove from go.work + remove replace directives (prepare for release)
- **Ensure consistency**: Verify go.work and replace directives match workspace config
- **Manage .gitignore**: Ensure go.work and go.work.sum are in .gitignore
- **Discover modules**: Read go.mod files to find module information (don't duplicate in config)

**go.mod Parsing**:
Use golang.org/x/mod/modfile package:
- `Parse()` - Full validation (use when go.mod should be buildable)
- `ParseLax()` - Syntax-only validation (use when go.mod may not be buildable yet, which is expected during local dev)

### Commands

#### `gomion sync` 
Adds `replace` statements where needed
- Status: Not yet implemented
- Format: Stdio 
- Run from a Root, scans all Targets 
- Adds `replace` for Target in Upstream if both are In-flux
- Removes `replace` for Target from Upstream if Target not In-flux

#### `gomion commit`
Manages committing and publishing Go modules
- Status: In development
- Format: Bubble Tea TUI
- Manages In-flux Go modules
- Finds Targets which themselves have no in-flux Targets
- Uses AI to group Filesets for commit of a Target
- Ensures Fileset ready for commit:
- Runs Prep and local Validation
- Uses AI to generate commit message for filesets
- Pushes and tags or manages tagging via Github Actions
- Verifies Github Actions validation, if applicable
- Manages releases
- Triggers GoReleaser if applicable

**Current focus**: Completing TUI commit workflow:
1. `go mod tidy` integration in verification flow
2. Replace directive handling (save/remove/restore around commit)
3. Confirmation dialog (Commit / Edit message / Cancel)
4. git commit execution
5. Post-commit UI updates (notification + tree refresh)

**Verification flow**: `go mod tidy` → `go vet` → `go test` → lint. Tidy auto-includes go.mod/go.sum changes if modified.

**Commit execution flow**: Pre-commit validation → remove external `replace` directives → `go mod tidy` (real version resolution) → commit → restore `replace` directives.

**Planned views**:
- **TaggingUI** (4th view) — Shows commits since last published semver tag, suggests next version via go-nextver
- **CommitTargetUI state expansion** — Status dashboard: uncommitted → committed/untagged → tagged/unpushed → tagged/pushed/unreleased
- **Version cascade** — After tag+push, update downstream go.mod `require` lines, triggering commit flow for dependents
- **Breaking change detection** — API diff via `golang.org/x/exp/apidiff`, test signals, verdict: Breaking / NonBreaking / Withheld

#### Other (TBD)
Other ideas go here
- GoReleaser scaffolding - Interactive setup of .goreleaser.yml




<!-- endless (managed by `endless project init`) -->
## Endless

This project's work is tracked with Endless. Run `endless guide` before
starting work.
