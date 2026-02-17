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

## Development Commands

To be determined

## Architecture

### Go Workspace Structure
This project uses Go workspaces (go.work) with three modules:
- **cmd/** - Thin binary entry point
- **gompkg/** - Core library (importable by other projects)
- **test/** - Test module (avoids circular dependencies)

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
    → Parse CLI args (cliutil.ParseCLIOptions)
    → Load configs (gomioncfg.LoadRootConfigV1)
    → Transform to runtime config
    → Setup logger/writer
    → gommod.Run()
      → Create CmdRunner
      → Parse command from args
      → Execute command.Handle()
```

### Package Responsibilities

**`gompkg/`**
- `run_cli.go` - Entry point, options/config parsing, initialization
- `run.go` - Core execution, command runner orchestration
- `parse_config.go` - Config transformation
- `parse_options.go` - Options transformation

#### Gomion Specific
**`gommod/`**
- Go module `github.com/mikeschinkel/gomion/gommod`
- Contains many sub-packages; see below
- Contains **ALL** Gomion functionality

**`cmd/`**
- Entry point for `gomion` executable
- This is COMPLETE
- NO new code here

**`test/`**
- Status: Planned
- Integration tests
- Tests MUST NOT use `testify`
- Tests MUST use functionality in `go-testutil`, `go-fsfix`
- Tests MUST NOT duplicate functionality in `go-testutil`, `go-fsfix`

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

**`gommod/gomtui/`**
- TUI for `gomion commit` command
- All TUI code goes here

**`gommod/precommit/`**
- Unsure if we still need this.
- Functionality should be moved, likely to `gompkg`

#### General Purpose

These are destined to be extracted and published as independent modules

**`gommod/askai/`**
- API for interacting with AI. 
- Uses CLI commands to interact with Claude Code, Codex, etc.
- ALL AI interactions should be localized to this package

**`gommod/bubbledd/`**
- Dropdown component for Bubble Tea

**`gommod/bubbledep/`**
- Dependency Path UI for Bubble Tea
- Requires `bubbledd`

- **`gommod/bubbletree/`**
- TreeView UI for Bubble Tea

- **`gommod/gitutils/`**
- API for interacting with Git via CLI
- ALL git commands should be localized to this package

- **`gommod/goutils/`**
- API for interacting with Go AST and related 
- ALL Go AST and related should be localized to this package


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

#### Other (TBD)
Other ideas go here
- GoReleaser scaffolding - Interactive setup of .goreleaser.yml



