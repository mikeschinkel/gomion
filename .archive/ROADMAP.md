# Gomion Roadmap

This document tracks planned features and enhancements for Gomion.

## Status Key

- 🔴 **Not Started** - Feature planned but not yet begun
- 🟡 **In Progress** - Feature currently being implemented
- 🟢 **Completed** - Feature implemented and merged
- 🟠 **On Hold** - Feature pending or in-progress, but on-hold.

---

## Planned Features

### Policy File Sync & Drop-in Manager

**Status:** 🔴 Not Started
**Priority:** Medium
**Related Configs:** `~/.config/gomion/config`, `<project>/.gomion/config`

**Description:**

Provide a framework for keeping files in sync across projects based on declarative rules. This enables a shared "policy" source (a home base repo or a base camp directory like `~/Projects`) to distribute standardized files such as `.golangci.yml`, `.editorconfig`, or license templates. It also generalizes the "drop-in" concept discussed in `~/Projects/go-pkgs/go-doterr/cmd/sync-doterr/docs/PRD_COMPARISON.md`, where Go file drop-ins are a specific use case of a broader sync engine.

**Desired Behavior:**

```bash
# Sync using user-level policy rules
gomion sync

# Sync using a project-level policy config
gomion sync --project=/path/to/base-camp

# Preview changes without writing
gomion sync --dry-run
```

**Rule Model (Sketch):**

- Source rules defined in user config or project config
- Target selectors for one or many repos/projects
- Actions: copy, template, merge, or drop-in (language-aware)
- Optional ignore/override rules per target repo
- Report differences and conflicts with clear remediation steps

**Use Cases:**

- Enforce consistent linting policy files across many repos
- Share common CI workflows or repo templates
- Apply Go "drop-in" files (e.g., `.go` snippets) to multiple modules

**Implementation Notes:**

1. Parse sync rules from `~/.config/gomion/config` and `<project>/.gomion/config`
2. Support a "home base" repo or base camp directory as a source of truth
3. Provide dry-run, diff output, and selective apply
4. Include a file-type strategy for Go drop-ins (AST-aware merge) vs plain file sync
5. Allow per-repo overrides or opt-outs

**Acceptance Criteria:**

- `gomion sync` applies user-level policy rules without modifying unrelated files
- `gomion sync --project` uses the specified base camp config for target repos
- Dry-run shows planned actions and conflicts
- Supports both plain file sync and Go drop-in merges

**Related Documentation:**

- `~/Projects/go-pkgs/go-doterr/cmd/sync-doterr/docs/PRD_COMPARISON.md`
- `~/Projects/go-pkgs/go-doterr/cmd/sync-doterr/README.md`

---

### External Module Dependencies (`--all` flag for `requires-tree`)

**Status:** 🔴 Not Started
**Priority:** Medium
**Related Command:** `gomion requires-tree`

**Description:**

Add support for the `--all` flag to the `requires-tree` command to include external (non-Gomion-managed) modules in the dependency tree visualization.

**Current Behavior:**

The tree currently only shows Gomion-managed modules (those discovered via `DiscoverModules` from `.gomion/config.json`). External dependencies are not included in the visualization.

**Desired Behavior:**

When `--all` is specified:
- Include external Go modules that are required by Gomion-managed modules
- Show the complete dependency tree, not just internal modules
- Use `go list -m -json` or similar tooling to discover external module metadata
- Handle cases where external module information is unavailable gracefully

**Implementation Notes:**

1. Extend `retinue.ModuleSet` to support external modules
2. Add discovery logic to query external dependencies via Go toolchain
3. Consider depth limits to avoid overly deep trees
4. Handle network/proxy issues when resolving external modules
5. Optionally cache external module metadata for performance

**Acceptance Criteria:**

- `gomion requires-tree . --all` includes both internal and external modules
- External modules are visually distinguishable (or documented as such)
- Command handles missing/unreachable external modules without crashing
- Performance is acceptable for typical Go projects (hundreds of dependencies)

**Related Documentation:**

- PRD: `docs/gomion-cli-tree-command-prd.md` (Section 6.2)
- Phase 2 PRD: `docs/gomion-phase-2-prd.md`

---

### API Stability Management

**Status:** 🔴 Not Started
**Priority:** High
**Related ADRs:** `go-dt/adrs/adr-2025-12-20-stability-levels.md`, `go-doterr/adrs/adr-2025-12-20-error-sentinel-strategy.md`

**Description:**

Implement cross-repository stability management features to orchestrate API stability contracts across all Gomion-managed Go packages. This includes automated changelog generation from Contract: annotations, cross-repo stability validation, and coordinated deprecation management.

**Goals:**

1. **Automated Changelog Generation** - Extract Contract: annotations from code and generate CHANGELOG entries
2. **Cross-Repo Orchestration** - Validate stability across all dependent modules
3. **Deprecation Tracking** - Track and coordinate RemoveAfter dates across packages
4. **Breaking Change Coordination** - Warn if changes in one package affect consumers

#### Feature: Changelog Generation from Contract: Annotations

**Description:**

Automatically generate CHANGELOG.md entries by parsing Contract: annotations from Go source code across all Gomion-managed modules.

**Desired Behavior:**

```bash
# Generate changelog for specific version
gomion changelog generate v1.7.0

# Preview changelog without writing
gomion changelog preview v1.7.0

# Update existing changelog with new entries
gomion changelog update --since v1.6.0

# Generate changelog across all modules
gomion changelog generate-all v1.7.0
```

**Generated Output Example:**

```markdown
## v1.7.0 (2024-07-15)

### Added
- `ErrNotFound` - General not found error (stable)
- `ProcessAsync` - Asynchronous processing (experimental)

### Changed
- `RetryConfig` - Added exponential backoff options (evolving)

### Deprecated
- `ErrRecordNotFound` - Use `ErrNotFound` instead
  - Removal date: No earlier than 2026-01-15 (18 month notice)
  - Target version: v2.0.0

### Fixed
- Configuration validation now handles edge cases (stable)

### Internal
- `testHelper` - Updated test infrastructure (internal)
```

**Implementation Notes:**

1. **Parse Contract: Annotations**
   - Scan Go files for Contract: comment blocks
   - Extract: Stability, Since, RemoveAfter, UseInstead, Note
   - Group by stability level

2. **Classify Changes**
   - New symbols with current version in Since field → "Added"
   - Changed symbols (signature/type changes) → "Changed"
   - Stability: deprecated → "Deprecated"
   - Stability: obsolete → "Deprecated" (but note won't be removed)
   - Bug fixes (from commit messages or annotations) → "Fixed"
   - Stability: internal → "Internal" section

3. **Format Generation**
   - Follow Keep a Changelog format
   - Include removal dates and target versions for deprecated items
   - Note stability levels in parentheses
   - Link to migration guides

4. **Integration Points**
   - Use git diff to detect changes between versions
   - Parse commit messages for context
   - Cross-reference with go-tuipoc breaking change detection
   - Support semver-based section ordering

**Acceptance Criteria:**

- `gomion changelog generate` creates valid CHANGELOG.md entries
- All Contract: annotations are captured
- Deprecated items show removal dates and alternatives
- Changelog follows Keep a Changelog format
- Works across all Gomion-managed modules
- Can preview without writing
- Can update existing changelog

#### Feature: Contract Enforcement Tooling

**Description:**

Automated validation and enforcement of Contract: annotations in Go source code.

**Planned Capabilities:**

- Extract Contract: blocks from Go source files into JSON index
- Validate that Deprecated items include RemoveAfter and Replacement metadata
- Use golang.org/x/exp/apidiff to detect breaking changes between versions
- Fail CI builds when Stable contracts are broken without major version bump
- Cross-module validation to ensure coordinated deprecations

**Integration with doterr:**

- Detect MsgErr usage and suggest sentinel promotion
- Validate error sentinel naming against ADR conventions
- Track error sentinel stability across packages

**Implementation Notes:**

1. **Contract Extraction**
   - Parse Go source files for Contract: comment blocks
   - Extract: Stability, Since, RemoveAfter, UseInstead, Note fields
   - Generate JSON index for all contracts across modules

2. **Validation Logic**
   - Check Deprecated items have RemoveAfter and Replacement
   - Verify time-based constraints are met before breaking changes
   - Ensure stability level transitions follow policy

3. **Breaking Change Detection**
   - Integrate with golang.org/x/exp/apidiff
   - Compare current code against previous tagged version
   - Flag violations of stability contracts

4. **Error Sentinel Analysis (doterr-specific)**
   - Scan for MsgErr() usage patterns
   - Identify frequently-used ad-hoc error messages
   - Suggest promotion to sentinel errors
   - Validate sentinel names follow ADR naming conventions

**Acceptance Criteria:**

- Extracts Contract: blocks from all Go files
- Validates deprecation metadata completeness
- Detects breaking changes in Stable symbols
- Provides actionable error messages for violations
- Integrates with CI/CD pipelines
- Supports doterr-specific analysis

#### Feature: Cross-Repo Stability Validation

**Description:**

Validate API stability across all dependent Gomion-managed modules to ensure breaking changes are coordinated.

**Desired Behavior:**

```bash
# Check stability across all modules
gomion stability check

# Check if specific module has breaking changes affecting others
gomion stability check --module=go-doterr

# Show removal dates across all modules
gomion stability removal-dates

# Check if ready to remove deprecated items
gomion stability ready-to-remove
```

**Example Output:**

```
Stability Status Across Modules:

go-dt:
  ✅ No stability violations
  📅 1 item ready for removal (RemoveAfter passed)
     - ErrOldName (RemoveAfter: 2024-01-01, passed 530 days ago)

go-doterr:
  ⚠️  2 items with upcoming removals
     - ErrRecordNotFound (RemoveAfter: 2025-07-01, 197 days remaining)
     - ErrBadInput (RemoveAfter: 2025-09-15, 273 days remaining)

  ❌ 1 breaking change detected
     - ErrUserNotFound changed before 6 month notice (evolving)
     - Since: v1.5.0 (2024-05-01), only 4 months elapsed

go-cliutil:
  ⚠️  Depends on go-dt.ErrOldName (deprecated, will be removed)
  💡 Update to use go-dt.ErrNotFound before v2.0.0

Summary:
- 3 modules checked
- 1 breaking change
- 2 upcoming removals
- 1 dependent package needs updating
```

**Implementation Notes:**

1. **Module Discovery**
   - Use Gomion's existing module discovery
   - Build dependency graph
   - Identify cross-module dependencies

2. **Stability Analysis**
   - Parse Contract: annotations from all modules
   - Run go-tuipoc stability checks per module
   - Aggregate results across modules
   - Track cross-module symbol usage

3. **Dependency Impact Analysis**
   - Detect when Module A uses deprecated symbol from Module B
   - Calculate removal timeline impact
   - Warn about cascading breaking changes

4. **Coordination Logic**
   - Ensure RemoveAfter dates are coordinated across dependencies
   - Warn if Module B removes symbol before Module A updates
   - Suggest migration order

**Acceptance Criteria:**

- Validates stability across all Gomion-managed modules
- Detects cross-module dependencies on deprecated symbols
- Warns about uncoordinated RemoveAfter dates
- Provides actionable migration guidance
- Integrates with go-tuipoc for per-module checks

#### Feature: RemoveAfter Date Coordination

**Description:**

Coordinate RemoveAfter dates across packages to ensure dependencies have time to migrate before symbols are removed.

**Desired Behavior:**

```bash
# Show all RemoveAfter dates in dependency order
gomion stability timeline

# Check if RemoveAfter dates are safe
gomion stability validate-timeline

# Suggest RemoveAfter date for new deprecation
gomion stability suggest-removal-date --symbol=ErrOldName --module=go-dt
```

**Example Output:**

```
Removal Timeline (Dependency-Safe Order):

2025-07-01:
  ✅ go-dt.ErrOldName (no dependents)

2025-09-15:
  ⚠️  go-doterr.ErrBadInput
     Depends on: go-dt.ErrInvalid (stable, no removal planned)
     ✅ Safe to remove

2026-01-15:
  ❌ go-doterr.ErrRecordNotFound
     Used by: go-cliutil (3 occurrences)
     💡 go-cliutil should migrate to go-doterr.ErrNotFound
     💡 Recommend: Extend RemoveAfter to 2026-06-15 (give consumers 6 months)
```

**Implementation Notes:**

1. **Timeline Visualization**
   - Collect all RemoveAfter dates
   - Sort by date
   - Group by module
   - Show dependency relationships

2. **Dependency Checking**
   - Parse imports across modules
   - Track symbol usage
   - Identify consumers of deprecated symbols

3. **Safety Validation**
   - Ensure removing package has no dependents still using symbol
   - Or dependents have deprecated their usage with earlier RemoveAfter
   - Or dependents have migrated away

4. **Suggestion Logic**
   - Calculate minimum safe RemoveAfter based on dependents
   - Add buffer time for consumer migration
   - Respect stability level minimums (18mo for stable, 6mo for evolving)

**Acceptance Criteria:**

- Shows removal timeline in dependency order
- Detects unsafe removal dates
- Suggests safe RemoveAfter dates
- Accounts for transitive dependencies
- Provides migration guidance

#### Feature: Breaking Change Reports

**Description:**

Generate comprehensive reports of breaking changes across all modules, with impact analysis.

**Desired Behavior:**

```bash
# Report breaking changes between versions
gomion breaking-changes --from=v1.6.0 --to=v1.7.0

# Report across all modules
gomion breaking-changes --from=v1.6.0 --to=v1.7.0 --all-modules

# Check if version bump is safe
gomion version-check v1.7.0

# Suggest next version based on changes
gomion suggest-version
```

**Example Output:**

```
Breaking Changes Analysis: v1.6.0 → v1.7.0

Module: go-doterr
  ❌ 2 BREAKING changes detected

  1. ErrUserNotFound removed
     - Stability: deprecated
     - RemoveAfter: 2026-01-01 (199 days remaining)
     - ❌ Cannot remove yet
     - Impact: Breaking for any consumer checking errors.Is()

  2. ProcessData signature changed
     - Stability: stable
     - Since: v1.5.0 (2024-05-01)
     - Only 14 months elapsed (minimum: 18 months)
     - ❌ Changed too soon
     - Impact: All callers must update

Module: go-dt
  ✅ No breaking changes
  ✅ 2 new symbols added (backward compatible)

Cross-Module Impact:
  ⚠️  go-cliutil uses go-doterr.ProcessData
     Must be updated if go-doterr changes are released

Semver Recommendation:
  ❌ Cannot release as v1.7.0 (breaking changes present)
  💡 Either:
     1. Fix breaking changes, then release as v1.7.0
     2. Release as v2.0.0 (but RemoveAfter dates not yet reached)
  💡 Recommended: Fix issues, release as v1.7.0
```

**Implementation Notes:**

1. **Per-Module Analysis**
   - Use go-tuipoc for each module
   - Collect breaking changes
   - Categorize by severity

2. **Cross-Module Impact**
   - Track symbol usage across modules
   - Identify affected dependents
   - Calculate blast radius

3. **Semver Recommendation**
   - Analyze changes (breaking vs compatible)
   - Check time-based constraints
   - Suggest appropriate version bump
   - Flag if version number doesn't match changes

4. **Integration with go-tuipoc**
   - Aggregate per-module results
   - Add cross-module analysis layer
   - Provide unified report

**Acceptance Criteria:**

- Detects breaking changes across all modules
- Analyzes cross-module impact
- Provides semver recommendations
- Flags time-based constraint violations
- Suggests fixes or alternative versions

#### Integration Points

**With go-tuipoc:**
- Use go-tuipoc for per-package stability validation
- Aggregate results across all Gomion-managed modules
- Add cross-module dependency analysis layer

**With Git:**
- Parse commit messages for changelog context
- Track changes between versions
- Coordinate tagging across modules

**With Module Discovery:**
- Leverage existing `DiscoverModules` functionality
- Use dependency graph from `requires-tree`
- Track module relationships

#### Future Enhancements

1. **Interactive Migration Planning**
   - TUI for planning deprecations across modules
   - Preview timeline changes
   - Simulate impact of RemoveAfter adjustments

2. **Automated PRs**
   - Generate PR descriptions with stability info
   - Auto-update changelogs on merge
   - Create follow-up issues for deprecations

3. **Stability Dashboard**
   - Web UI showing stability status
   - Upcoming removal calendar
   - Migration progress tracking

4. **Release Coordination**
   - Suggest release order based on dependencies
   - Coordinate version bumps across modules
   - Automate tagging workflow

**Related Documentation:**

- `go-dt/adrs/adr-2025-12-20-stability-levels.md` - General stability levels
- `go-doterr/adrs/adr-2025-12-20-error-sentinel-strategy.md` - Error-specific stability
- `go-tuipoc/PLAN.md` - Stability compliance checks
- `docs/gomion-phase-2-prd.md` - Multi-repo orchestration

---

### Interactive Commit Workflow with LLM Generation

**Status:** 🟡 In Progress
**Priority:** High
**Related Files:** `COMMIT_MSG_BRIEF.md`, `gompkg/gomioncmds/next_cmd.go`

**Description:**

Enhance the `gomion next` interactive workflow with AI-powered commit message generation and a custom BubbleTea editor for crafting commit messages. This replaces the manual git workflow with an intelligent, guided process.

**Current Implementation (Completed):**

- ✅ Interactive menu in `gomion next` for dirty repos
- ✅ `[s]tatus` - Show git status
- ✅ `sta[g]e` - Stage files belonging to current module (excluding nested modules)
- ✅ `[u]nstage` - Unstage all files
- ✅ `[c]ommit-msg` - Generate commit message via Claude Code CLI
- ✅ Message review with options: `[y]es` (commit), `[r]egenerate`, `[e]dit` (placeholder), `[b]ack`
- ✅ Moved `ReadSingleKey()` and `IsInteractive()` to `cliutil` package

**Desired Behavior:**

```bash
# Interactive workflow
gomion next ~/Projects/myrepo

# User stages files with 'g' → only current module files staged
# User presses 'c' → AI generates commit message from staged diff
# User reviews message:
#   - 'y' to commit with message
#   - 'r' to regenerate
#   - 'e' to open BubbleTea editor
#   - 'b' to go back
```

**Remaining Work:**

#### 1. BubbleTea Commit Message Editor (🔴 Not Started)

**Description:**
Custom TUI editor specifically designed for commit messages, not a general-purpose editor.

**Features:**
- **Structured Fields:**
  - Title field (50 char limit with counter)
  - Body field (72 char wrap, multi-line)
  - Character counters visible
- **Live Preview:**
  - Split-pane or toggle view
  - Rendered markdown preview using glamour
  - Show conventional commit formatting
- **Context Display:**
  - Files being committed
  - Diff stats
  - Module name
- **Actions:**
  - AI suggest/improve integration
  - Save/load drafts from `~/.config/gomion/commit-drafts/`
  - Preview mode
  - Validation (title required, length limits)
- **Keybindings:**
  - Tab: switch between title/body
  - Ctrl+P: toggle preview
  - Ctrl+S: save draft
  - Ctrl+L: load draft
  - Ctrl+G: regenerate with AI
  - Enter: commit (when valid)
  - Esc: cancel

**Implementation Location:**
- Package: TBD (options: `gompkg/commitmsg`, extend `cliutil`, or new `gompkg/tuiutil`)
- Components: BubbleTea models, glamour for rendering
- Reference: `~/Projects/go-pkgs/go-tuipoc` for patterns

**Package Design Decision Needed:**
- Don't create packages on a whim
- Only if: import cycles require it OR very specific domain
- Options to consider:
  - `gompkg/commitmsg` - commit message domain (generation + editing)
  - Extend `cliutil` - if generally useful for CLI
  - `gompkg/tuiutil` - if multiple TUI components needed
- **Decision**: Defer until scope is clearer

#### 2. LLM Provider Configuration (🔴 Not Started)

**Description:**
Make LLM provider configurable and support multiple backends.

**Config Structure (from COMMIT_MSG_BRIEF.md):**

```json
{
  "llm": {
    "enabled": true,
    "provider": "claude_cli",  // "claude_cli" | "codex_cli"
    "claude_exe": "claude",
    "codex_exe": "codex",
    "system_prompt_file": "~/.config/gomion/prompts/commitmsg_agent.txt",
    "max_diff_bytes": 200000,
    "timeout_seconds": 60,
    "output": "json",  // "json" | "text"
    "conventional_commits": true,
    "strip_env": ["ANTHROPIC_API_KEY", "OPENAI_API_KEY"]
  }
}
```

**Current Implementation:**
- Hardcoded Claude CLI invocation
- No config system
- No timeout handling
- No diff size limits

**Needed:**
- Add LLM config to `gompkg/gomioncfg/`
- Implement provider factory pattern
- Support both Claude Code CLI and OpenAI Codex CLI
- Add timeout context
- Implement diff truncation
- Secret redaction (PEM blocks, tokens)

#### 3. Enhanced Prompt Engineering (🔴 Not Started)

**Description:**
Improve prompt quality for better commit messages.

**Current Prompt:**
Simple inline string requesting conventional commits.

**Desired:**
- Support `system_prompt_file` for custom agent prompts
- Structured JSON output with schema validation
- Context-aware prompts (repo, branch, conventional commits setting)
- Diff size enforcement and truncation markers

**JSON Output Schema:**
```json
{
  "type": "object",
  "properties": {
    "subject": {"type": "string"},
    "body": {"type": "string"}
  },
  "required": ["subject", "body"],
  "additionalProperties": false
}
```

#### 4. Draft Management (🔴 Not Started)

**Description:**
Persist commit message drafts for later editing.

**Features:**
- Save drafts to `~/.config/gomion/commit-drafts/{module-name}-{timestamp}.txt`
- Load most recent draft for current module
- List available drafts
- Clean up old drafts (configurable retention)

**Implementation Notes:**
- Use `go-cfgstore` patterns for file management
- Support both auto-save (on editor close) and manual save
- Load draft on editor open if exists

#### 5. Non-Interactive Subcommand (🔴 Not Started)

**Description:**
Standalone command for scripting and testing.

```bash
gomion commitmsg [--repo <dir>] [--format json|text] [--output <file>]
```

**Use Cases:**
- CI/CD integration
- Scripting
- Testing
- Independent of `gomion next` workflow

**Acceptance Criteria:**

- ✅ Interactive workflow: stage → generate → review → commit
- ✅ AI generation works with Claude Code CLI
- ✅ Module-aware staging (excludes nested modules)
- 🔴 BubbleTea editor for message refinement
- 🔴 Configurable LLM providers (Claude/ChatGPT)
- 🔴 Draft save/load functionality
- 🔴 JSON output with schema validation
- 🔴 Diff size limits and truncation
- 🔴 Standalone `gomion commitmsg` command

**Design Principles:**

1. **No Full-Screen Editors** - Custom TUI, not vim/nano
2. **Context-Aware** - Show files, stats, module info
3. **AI-Assisted but User-Controlled** - Suggestions, not automation
4. **Module-Scoped** - Respects nested module boundaries
5. **Workflow-Integrated** - Part of `gomion next`, not standalone git wrapper

**Related Documentation:**

- `COMMIT_MSG_BRIEF.md` - Detailed implementation spec (AI-generated, informative not authoritative)
- `~/Projects/go-pkgs/go-tuipoc` - BubbleTea reference implementation
- `~/Projects/go-pkgs/go-cliutil/terminal.go` - Terminal utilities

---

### `tree` command

1. `TREE_PLAN.md` contains in-flight ideas that are currently on-hold but will be resumed at some point.

## Completed Features

### Module Discovery & Dependency Ordering

**Status:** 🟢 Completed
**Completed:** Phase 2

- Module discovery from `.gomion/config.json`
- Dependency-safe ordering via topological sort
- Module classification (lib/cmd/test)
- Versioned vs non-versioned heuristics

### Basic Dependency Tree Visualization

**Status:** 🟢 Completed
**Completed:** 2025-12-11

- ASCII tree rendering of internal module dependencies
- `--show-dirs` flag for directory-based labels
- `--show-all` flag for module path + location
- Markdown embedding with `--embed`, `--before`, `--after` flags
- Flag validation for mutual exclusivity

---

### gopls Integration

**Status:** 🔴 Not Started
**Priority:** High
**Related Commands:** `gomion verify`, TUI verify view

**Description:**

Integrate gopls as an additional verification tool alongside `go vet` and `golangci-lint`. gopls provides 236+ analyzers including type-level analysis, modern Go idiom checks, and workspace-aware diagnostics that complement the existing toolchain.

**Tool Execution Strategy:**

Use `go run golang.org/x/tools/gopls@<version>` by default (same pattern as golangci-lint). No installation required. Version configurable in Gomion config.

```json
{
  "tools": [
    {
      "name": "gopls",
      "version": "latest",
      "local": false
    }
  ]
}
```

When `local` is `true`, Gomion uses the locally installed `gopls` binary instead of `go run`.

**Planned Capabilities:**

1. **Verify Integration** — Run `gopls check` as part of `gomion verify`, if gopls is available or configured. Gracefully degrade if not present.
2. **Workspace Consistency Canary** — `gopls check` failures due to stale `go.work` entries serve as an early warning. Gomion should detect these failures, report which modules are missing/stale, and offer interactive repair (with user approval).
3. **Code Modernization** — Leverage gopls's modernization analyzers (`rangeint`, `minmax`, `slicescontains`, `stringscut`, `mapsloop`, `testingcontext`, `newexpr`, etc.) to suggest and apply modern Go idioms across workspace modules. Track modernized files by checksum so modernization can run as a pre-commit prerequisite.
4. **Analyzer Profiles** — Use `gopls api-json` output to programmatically discover available analyzers and offer curated profiles (e.g., "strict", "moderate", "ClearPath-aligned") via the Go Project Configuration TUI.

**Acceptance Criteria:**

- `gomion verify` runs `gopls check` when configured
- Graceful fallback when gopls is not available
- go.work inconsistencies detected and interactive repair offered
- Modernization tracking by file checksum

---

### Tool Runner Configuration

**Status:** 🔴 Not Started
**Priority:** High

**Description:**

Provide unified configuration for external tools used by Gomion (`golangci-lint`, `gopls`, and future tools). All tools use `go run <module>@<version>` by default, with an option to use a locally installed binary instead.

```json
{
  "tools": [
    {
      "name": "golangci-lint",
      "version": "v2.6.2",
      "local": false
    },
    {
      "name": "gopls",
      "version": "latest",
      "local": false
    }
  ]
}
```

Note: Tools are stored as an array (not a map) to ensure deterministic ordering in Go's `encoding/json`.

**Key Points:**

- `go run` is the default — zero installation friction, version-pinned, works in CI
- `"local": true` uses the binary from `$PATH` (for developers who prefer their own install)
- Version is configurable per-workspace, per-repo, or per-module (config merging)
- Future: validate that local binary version matches expected version

---

### Go Project Configuration TUI (Flagship Feature)

**Status:** 🔴 Not Started
**Priority:** High

**Description:**

A unified interactive TUI for managing Go project tooling configuration. This is a **flagship feature** — the kind of tool most likely to get new developers to install Gomion, because it solves a universal pain point that requires no explanation.

The core problem isn't editing YAML — it's *knowing what to put in the YAML*. Which linters exist? What do they do? Which should I choose and why? What's the entire universe of options? Developers shouldn't need to read pages of documentation and cross-reference analyzer lists to configure their tooling. Gomion's Configuration TUI does that thinking for the developer, presenting the full universe of options with descriptions, examples, and curated starting points, then letting them pick and choose interactively.

Configuration is stored in `.gomion/config.json` (or `.gomion.json`) and Gomion generates the corresponding tool config files (`.golangci.yml`, `.gopls.json`, etc.).

**Managed Configurations:**

1. **golangci-lint** (`.golangci.yml`)
   - Browse the full universe of available linters with descriptions and examples
   - Understand what each linter catches and why you might want it
   - Select/deselect linters interactively
   - Start from curated profiles ("recommended", "strict", "minimal")
   - Configure linter-specific options
   - Preview generated `.golangci.yml`

2. **gopls** (`.gopls.json`)
   - Browse all 236+ analyzers with descriptions, examples, and defaults
   - Understand which analyzers are on by default and which require opt-in
   - Enable/disable analyzers interactively
   - Start from curated profiles
   - Configure build options, diagnostics settings
   - Preview generated `.gopls.json`

3. **Pre-commit Pipeline** (see Pre-commit Pipeline section)
   - Configure which checks run at pre-commit vs pre-push vs CI
   - Enable/disable: modernization, vuln checks, go generate, formatting

**Curated Profiles:**

- **Minimal** — Only high-confidence, low-noise checks
- **Recommended** — Balanced set for most projects
- **Strict** — All stable analyzers enabled
- **ClearPath** — Analyzers aligned with ClearPath style (no-else, goto-end, etc.)

**Why This Is a Flagship Feature:**

The Configuration TUI doesn't need explaining. Anyone who has struggled with linter configuration immediately understands the value. "If you are explaining, you are losing" — this feature sells itself. Once developers have Gomion for configuration, they naturally discover `gomion verify`, `gomion next`, and everything else.

**Design Notes:**

- ClearPath is an *option*, not a requirement. People should use Gomion regardless of coding style preference.
- Similarly, linter choices should never be a barrier to Gomion adoption. The TUI empowers developers to choose what works for them.
- The TUI should educate — show what each linter does, with examples, so developers make informed choices.
- Generated config files should have a comment header indicating they are managed by Gomion.

---

### ClearPath Linter

**Status:** 🔴 Not Started
**Priority:** Medium

**Description:**

A custom linter for the ClearPath coding style, available as an *optional* analyzer profile in Gomion. ClearPath is never a requirement for using Gomion — it is offered as a choice for developers who prefer this style.

**ClearPath Rules:**

- `goto end` instead of early returns
- Named return variables
- No `else` statements
- All variables declared before first `goto`
- No `:=` after first `goto end`
- Only one `end:` label per function; no `end:` label if no `goto end`

**Implementation Options:**

1. Custom `go/analysis` analyzer (integrates with both gopls and golangci-lint)
2. Standalone linter invoked by Gomion directly
3. Combination: analyzer for integration, standalone for richer reporting

**Integration:**

- Available via `gomion verify --clearpath` or as a profile in the Configuration TUI
- Some gopls analyzers naturally complement ClearPath (e.g., QF1003 "Convert if/else-if chain to tagged switch")
- ClearPath profile in the Configuration TUI pre-selects aligned analyzers

---

### Pre-commit Pipeline

**Status:** 🔴 Not Started
**Priority:** Medium

**Description:**

A configurable pipeline of checks that Gomion can run before commits, pushes, or as CI steps. Developers choose which checks apply at which stage via the Configuration TUI or `.gomion/config.json`.

**Available Checks:**

| Check | Pre-commit | Pre-push | CI | Notes |
|-------|-----------|---------|-----|-------|
| `go fmt` | default | - | default | Fast, always safe |
| `go vet` | default | - | default | Fast |
| `golangci-lint` | optional | default | default | Can be slow on large codebases |
| `gopls check` | optional | optional | default | Workspace-aware |
| Modernization | optional | optional | optional | Track by file checksum |
| Vuln check (cached) | optional | - | - | Offline-safe, uses cached vuln DB |
| Vuln check (full) | - | optional | default | Hits network, can be slow |
| `go generate` | optional | optional | optional | Ensure generated code is current |
| Dep health | optional | optional | default | Are deps tidy? Do they resolve? |

**Modernization Tracking:**

- Run gopls modernization analyzers on changed files
- Track processed files by content checksum in `.gomion/modernized.json`
- Only re-process files whose checksum has changed
- Can be a pre-commit gate: "these files have unapplied modernizations"

**Vulnerability Check Tiering:**

- **Cached** (pre-commit safe): Use locally cached vuln DB, no network calls
- **Full** (pre-push/CI): Fetch latest vuln DB, comprehensive scan
- Configurable per-stage in `.gomion/config.json`

**Dependency Health (not upgrades):**

- Verify `go.mod` is tidy
- Verify dependencies resolve
- Warn about known issues
- Note: dependency *upgrades* are deliberately NOT a pre-commit action — they should be an explicit, reviewed operation via `gomion deps upgrade`

---

### go generate Orchestration

**Status:** 🔴 Not Started
**Priority:** High

**Description:**

Ensure that generated code is up-to-date before commits. Gomion orchestrates `go generate` across workspace modules in dependency order, tracks what has been generated, and can be configured as a pre-commit check.

**Key Features:**

1. **Workspace-wide generation** — Run `go generate ./...` across all workspace modules, respecting dependency order
2. **Selective generation** — Only run generators for modules with changes
3. **Pre-commit integration** — Detect stale generated files and warn/block commit

**Opt-out/Opt-in Approaches (Under Consideration):**

Several approaches are being considered for controlling which `//go:generate` directives Gomion manages. The right approach will be informed by user feedback.

- **Option A: Source directive opt-out** — `//gomion:no-generate` comment on a `//go:generate` line tells Gomion to skip that generator. Pros: lives right next to the code it affects; visible to anyone reading the source; serves as passive Gomion virality (people see `//gomion:` and Google it). Cons: adds Gomion-specific comments to source files.

- **Option B: Config-based opt-in** — List managed generators in `.gomion/config.json`. Pros: centralized control. Cons: difficult to keep in sync if a user has multiple `//go:generate` lines and edits them — the config becomes a *second* source of truth that can drift from the actual source files, which is the opposite of "one source of truth."

- **Option C: Hybrid** — Default to managing all generators; use `//gomion:no-generate` to opt out specific ones. Config provides workspace-level overrides.

The source-directive approach (A or C) has an additional benefit: `//gomion:` directives in `.go` files increase discoverability. Developers who encounter them in a project may search for "gomion" and discover the tool.

**Staleness Detection:**

- Hash the inputs to each generator (source files, templates, schemas)
- Compare against stored hashes in `.gomion/generated.json`
- Flag files that need regeneration

**Commands:**

```bash
gomion generate              # Run all generators across workspace
gomion generate --changed    # Only modules with changes
gomion generate --check      # Check for stale generated files (no-op, exit code)
```

---

### go.work Auto-repair

**Status:** 🔴 Not Started
**Priority:** Medium
**Related:** gopls Integration, Workspace Management

**Description:**

When `go.work` references modules that don't exist on disk (as discovered by `gopls check` failures or direct validation), Gomion should detect the inconsistency and offer interactive repair.

**Behavior:**

1. Detect stale/missing entries in `go.work`
2. Present findings to the user with context (when was the module last seen? was it renamed/moved?)
3. Offer repair options:
   - Remove stale entries
   - Update paths (if module was moved)
   - Add missing entries (if new modules discovered)
4. Apply changes only with user approval
5. Run `go work sync` after modifications

**Integration:**

- Part of `gomion verify` — workspace consistency check
- Part of `gomion workspace discover` — reconcile discovered modules with go.work
- Triggered automatically when `gopls check` fails due to workspace issues

---

### Dependency Management

**Status:** 🔴 Not Started
**Priority:** Medium

**Description:**

Workspace-aware dependency management commands. Gomion is an interactive-first tool — it streamlines interactive work and then empowers CI to work with decisions made interactively.

**Commands:**

```bash
gomion deps check             # Check health: tidy, resolvable, known issues
gomion deps upgrade           # Interactive upgrade with review
gomion deps upgrade --direct  # Only direct dependencies
gomion deps vuln              # Run vulnerability check across workspace
```

**Dependency Health Reports:**

Background goroutines can collect dependency intelligence so a developer can quickly scan a report before committing, pushing, tagging, or releasing:

- Has any dependency been archived?
- How far behind are our dependency versions?
- Are there known vulnerabilities? (similar to vulncheck reports)
- Are all `go.mod` files tidy and resolvable?

This is not a "periodic check" — it's information gathered on-demand as part of the interactive workflow (verify, pre-commit, pre-push, pre-tag).

**Selective Auto-upgrade (Future):**

While global auto-upgrade of dependencies is risky and should not be a default, there may be cases where a developer wants *specific* dependencies always upgraded (e.g., internal packages under active co-development). This could be configured per-dependency in `.gomion/config.json`. Low priority — documenting as a future option that user feedback will inform.

**Key Principle:**

Dependency upgrades are explicit and reviewed by default. Pre-commit checks verify dependency *health* (are they tidy? do they resolve?), not dependency *currency*. Selective auto-upgrade is an advanced opt-in for specific dependencies, not a global behavior.

---

### Dependency License Compliance

**Status:** 🔴 Not Started
**Priority:** Medium

**Description:**

Many organizations prohibit dependencies with unapproved licenses (e.g., GPL in a proprietary codebase). Gomion can allow developers to specify allowed (or disallowed) licenses and check all dependencies against that policy.

**Commands:**

```bash
gomion deps licenses                # List all dependency licenses across workspace
gomion deps licenses --check        # Check against configured policy, exit non-zero on violation
gomion deps licenses --unknown      # Show dependencies with undetectable licenses
```

**Configuration:**

```json
{
  "licenses": {
    "allowed": ["MIT", "BSD-2-Clause", "BSD-3-Clause", "Apache-2.0", "ISC", "MPL-2.0"],
    "denied": ["GPL-2.0", "GPL-3.0", "AGPL-3.0"],
    "mode": "allowlist"
  }
}
```

- `"mode": "allowlist"` — only explicitly listed licenses are permitted (strictest)
- `"mode": "denylist"` — everything except denied licenses is permitted (more permissive)
- Undetectable/missing licenses should be flagged for manual review

**Integration Points:**

- Part of `gomion verify` — license violations reported alongside lint/vet/test results
- Part of the Pre-commit Pipeline — configurable per-stage
- Part of Dependency Health Reports — "2 dependencies have unapproved licenses"
- **Profile Registry** — License policies are a natural publishable artifact. An org publishes their approved license policy; team members consume it via `gomion profile use acme-corp/license-policy`. This is an inherently organizational concern — solo developers rarely care, but orgs *mandate* it.

**Implementation Notes:**

- Use `go-licenses` (google/go-licenses) or parse LICENSE files directly
- Cache license detection results to avoid repeated scanning
- Handle edge cases: dual-licensed dependencies, custom licenses, no LICENSE file
- Transitive dependencies must be checked, not just direct dependencies

**Real-World Context:**

Organizations like SingleStore enforce strict license policies across all dependencies. Today this typically requires custom scripts or third-party SaaS tools. Gomion can provide this natively, integrated into the existing verification workflow.

---

### Vendoring Management

**Status:** 🔴 Not Started
**Priority:** Low

**Description:**

Workspace-aware vendoring support. Vision TBD — this is a placeholder for future design work. Vendoring interacts with `go.work`, `replace` directives, and multi-module workspaces in ways that need careful thought.

**Open Questions:**

- How does vendoring interact with Gomion's replace directive management?
- Per-module or workspace-wide vendoring?
- How to handle vendor directories across multiple modules?
- Integration with the pre-commit pipeline (vendor freshness checks?)

---

---

## Future Considerations

These are ideas for future exploration, not yet committed to the roadmap:

- **Release Planning & Tagging** - Automated versioning and git tag management
- **Changelog Generation** - Automatic changelog creation from commit history
- **Multi-Repo Orchestration** - Commands that operate across multiple related repositories
- **GitHub Workflow Management** - Ensure standard workflows across all repos
- **GoReleaser Integration** - Scaffolding and automation for compiled binaries
- **TUI Mode** - Interactive terminal UI for complex operations
