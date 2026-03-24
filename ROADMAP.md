# Gomion Roadmap

This document tracks planned features and design decisions for Gomion.

---

## Project Philosophy

### Tool Consolidation Philosophy
Gomion is designed to consolidate one-off Go development tools into a single CLI:
- Prevents forgetting about previously built tools
- Avoids accidentally recreating existing functionality
- Makes tool discovery easier (all commands in one place)
- Reduces context switching between different CLIs

When adding new functionality, consider:
1. Does this replace repetitive Makefile tasks?
2. Is this multi-step orchestration that can't be done with a single `go` command?
3. Would this be useful across multiple projects?
4. Does this help manage multi-repo workflows?

If yes to any of these, it probably belongs in Gomion.

### DOs and DON'T
#### DO ADD
- Commands that orchestrate multiple `go` commands
- Commands that automate Makefile-style tasks
- Multi-repo orchestration commands

#### DO NOT ADD
- Commands that duplicate native `go` commands
  - Examples:
    - `gomion gomod` - use `go mod` directly
    - `gomion build` - Just use `go build`
    - `gomion tidy` - Just use `go mod tidy`


---

### Configurable gopls Version
**Status:** 🔴 Not Started
**Priority:** Low

Currently `gopls check` runs via `go run golang.org/x/tools/gopls@latest`. For reproducibility, users may want to pin a specific version.

**Proposed Solution**: Add configuration option similar to `LintVersion`:
- Config field: `GoplsVersion` (e.g., `"v0.18.1"`)
- Default: `"latest"` (current behavior)
- Location: Same as other verification tool configs

**When to Implement**:
- If users report issues with `@latest` breaking builds
- When adding general verification tool version configuration

---

### Enhanced Verification Log Viewer
**Status:** 🔴 Not Started
**Priority:** Medium

The current verification log viewer is basic. Add features for better navigation and analysis of verification results.

**Proposed Features**:

1. **Tool Navigation (Jump Keys)**
   - Quick jump to start of each tool's output (tidy, vet, test, lint, gopls)
   - Keybindings: `1`=tidy, `2`=vet, `3`=test, `4`=lint, `5`=gopls (or similar)
   - Visual markers/headers separating tool sections
   - "Next tool" / "Previous tool" navigation (e.g., `]` / `[`)

2. **Result Filtering**
   - Toggle to hide passed results, showing only failures
   - Filter by tool: show only vet output, only test output, etc.
   - Filter by severity (errors only, warnings+errors, all)
   - Search within output (highlight matches, jump between them)

3. **Export & External Editor**
   - Save verification output to text file
   - Open in external editor (respects `$EDITOR` or configurable)
   - Export formats: plain text, with ANSI colors stripped, markdown
   - Quick copy of specific error lines to clipboard

4. **Additional Enhancements** (Lower Priority)
   - Collapse/expand tool sections
   - Summary panel showing pass/fail counts per tool
   - Click/enter on file:line to open in editor (like compile errors)
   - Diff view for "tidy" showing what changed in go.mod/go.sum

5. **Modal Architecture**
   - Expanded view is a modal ON TOP of verification results modal (not a toggle)
   - [esc] returns from expanded view to verification results modal
   - [enter] Continue and [esc] Return should NOT be options in expanded view
   - Maintains modal stack: TUI → Verification Results → Expanded View

6. **Text Selection Support**
   - Allow mouse text selection for copying errors
   - Enable copying file:line references for googling or AI assistance
   - Consider terminal capabilities and limitations
   - (See also: TODO.md for broader TUI text selection feature)

**Implementation Notes**:
- Leverage existing Bubble Tea viewport for scrolling
- Add keymap for navigation and filtering
- Filter state persists during session but not across restarts
- Consider reusing patterns from diff viewer (similar navigation needs)

**When to Implement**:
- After core verification workflow is stable
- When verification output becomes unwieldy in large modules

---

## Planned Features

### Commit Plan Save/Load
**Status:** 🔴 Not Started
**Priority:** Medium

Manual saves create timestamped commit plan files that can be reloaded later.

**Problem:** Currently, manual save (Ctrl+S) is redundant - it just forces immediate auto-save instead of providing a way to preserve snapshots for later recall.

**Solution:** Manual saves create timestamped commit plan files that can be reloaded later.

#### File Naming Convention

**Working file (auto-saved):**
```
.git/info/gomion/commit-plan.json
```

**Manual saves (user-initiated via Ctrl+S):**
```
.git/info/gomion/commit-plan-YYYY-MM-DD_HH.MM.SS.json
```

**Auto-backups (created before loading a save):**
```
.git/info/gomion/commit-plan-backup-YYYY-MM-DD_HH.MM.SS.json
```

**After commit (includes commit hash):**
```
.git/info/gomion/commit-plan-YYYY-MM-DD_HH.MM.SS-{commit_hash}.json
```

**Timestamp format:** `YYYY-MM-DD_HH.MM.SS` (e.g., `2026-01-21_14.30.22`)

#### User Workflow

**1. Save (Ctrl+S or Cmd+S):**
- Saves current commit plan state to timestamped file
- No name prompt (timestamps sufficient since plans become obsolete after commit)
- Auto-save continues working on `.git/info/gomion/commit-plan.json`

**2. Load (Ctrl+L or Cmd+L):**
- Shows modal list of available saves (most recent first)
- Display format: Parsed timestamp + backup indicator (e.g., "2026-01-21 14:30:22" or "2026-01-21 14:28:15 (backup)")
- Before loading selected save:
  1. Auto-backup current working state as `commit-plan-backup-{timestamp}.json`
  2. Copy selected save to `.git/info/gomion/commit-plan.json` (or use existing save mechanism)
  3. Reload UI with loaded state
- Backup becomes selectable in future load operations (safety net)

#### Lifecycle Management

**Post-Commit Processing:**

When commit is created via Gomion UI:
- Rename all commit plan files: `commit-plan-{timestamp}.json` → `commit-plan-{timestamp}-{commit_hash}.json`
- This marks them as "obsolete" (associated with a specific commit)

**Cleanup (via background goroutine):**

Background process runs periodically (possibly after auto-save or as independent goroutine):

1. Check if commit hash still exists in recent git log: `git log -25 --pretty=format:"%H"`
2. For each file with commit hash:
   - If commit hash found: Delete file after 24 hours (commit is finalized, no longer relevant)
   - If commit hash NOT found (user did `git reset --soft HEAD^` or similar):
     - Remove hash from filename: `commit-plan-{timestamp}-{commit_hash}.json` → `commit-plan-{timestamp}.json`
     - File becomes "current" again (useful for redoing commits)

**Storage:**
- All files stored flat in `.git/info/gomion/` (no subdirectories needed)
- No .gitignore needed (files already in `.git/` directory, outside working tree)

#### Design Rationale

**Why no name prompts?**
- Reduces friction (one less decision per save)
- Timestamps are sufficient identification
- Commit plans are short-lived (obsolete after commit)
- Can add names/notes later if proven necessary

**Why auto-backup on load?**
- Safety net if loaded save isn't what user expected
- Backup appears in load list, can be selected to undo
- Minimal code complexity (just another timestamped file)

**Why smart commit hash lifecycle?**
- Handles common workflow: commit → realize mistake → `git reset --soft HEAD^` → redo
- Plans automatically restored to "current" state when commit is undone
- Prevents premature deletion of potentially useful state

**Why flat directory structure?**
- Simpler code (no subdirectory management)
- Fewer files (typically 1-5 saves at most)
- Easy to reason about and debug

**Why background goroutine for cleanup?**
- Non-blocking operation
- Can run periodically without interrupting user workflow
- Minimal overhead

#### Implementation Notes

**Keybindings:**
- Ctrl+S / Cmd+S: Save commit plan (create timestamped file)
- Ctrl+L / Cmd+L: Load commit plan (show modal, select file)

**Modal UI:**
- List saves sorted by timestamp (newest first)
- Show parsed timestamp and backup indicator
- Select with arrow keys, confirm with Enter
- Cancel with Esc

**File Operations:**
- Save: Copy current working file to timestamped file
- Load: Copy selected file to working file (reuse existing save mechanism if simpler)
- Backup: Same as save, but with `backup-` prefix

**Cleanup Task:**
- Run as background goroutine
- Check files with commit hashes, compare against `git log -25`
- Delete or rename based on commit presence and age

---

### Manage Non-Module Dependencies (go-doterr Model)

**Problem**: External dependencies create security risks when you update code (3rd party could inject exploits). `go mod vendor` causes too many problems.

**Solution**: Embed model for single-file utilities
- Reference: https://github.com/mikeschinkel/go-doterr
- Drop in a single .go file from a dependency (no go.mod dependency)
- Gomion can update one or all uses of that file in a workspace
- Not commonly used, but essential for specific use cases

**Hypothetical Function Gomion Commands**:
- `gomion embed add <url>` - Add a single-file dependency to project
- `gomion embed update <name>` - Update specific embedded file
- `gomion embed update --all` - Update all embedded files in workspace
- `gomion embed list` - Show all embedded dependencies in workspace

**Features** 
- Tracks original source URL and version for updates
- Verifies file hasn't been locally modified before updating

**Use Cases**:
- Utility packages like go-doterr (error handling)
- Single-file helpers that don't warrant a full dependency
- Security-sensitive code where you want to audit every line
- Stable utilities that rarely change

**Why This Matters**:
- Avoids supply chain attacks
- Full control over code in your repo
- Easy to audit (it's just a file)
- Can still benefit from upstream updates when you choose

---
### Go Experiments Tracking

**Concept**:
Gomion could track Go experiments (`GOEXPERIMENT`) per workspace/module using directives in `go.mod`.

**Directive Format** (in go.mod):
```go
module github.com/example/mymodule
//gomion:goexperiments=arenas,regabiwrappers
```

**Important**:
- This is a **Gomion directive**, not a Go toolchain directive
- The Go toolchain will ignore these comments
- Gomion will parse and apply these experiments when running commands
- Two types of experiments:
    1. **Must-have**: Required for code to work (e.g., jsonv2 needs specific experiments)
    2. **Nice-to-have**: Performance/behavior tweaks (e.g., GC experiments)
- For now, treat all experiments as must-have (no distinction in directives)

**Why in go.mod**:
- go.mod is the single source of truth for the module
- Keeps experiment config with the module it affects
- Avoids "man with two watches" problem of duplicating config

---

## Future Features

### Robust Module Classification
**Status:** 🔴 Not Started
**Priority:** Medium

**Problem**: Currently classify modules by heuristic of directory name (contains "/cmd/", "/test", etc.), which is imprecise.

**Solution**: Implement AST-based classification:
1. Has `main()` function → executable
2. Mostly `_test.go` files → test module
3. Otherwise → reusable library module

**Benefits**:
- More accurate classification
- Works with non-standard directory structures
- Can distinguish between library-with-tests vs test-only modules
- Foundation for better dependency analysis

**Implementation Approach**:
- Use `go/parser` and `go/ast` packages to analyze Go files
- Scan directory for `.go` files (excluding `_test.go` initially)
- Check for `main` package with `main()` function
- If not executable, check ratio of `_test.go` to regular `.go` files
- Cache results per module to avoid repeated parsing

### Elaborate Ignored Files UI (Maybe)
**Status:** 🔵 Maybe Someday
**Priority:** Low

**Current State**: Users can mark files with ignore/exclude intents in FileIntentUI, which writes to `.gitignore` and `.git/info/exclude`. For editing/recovery, users can:
1. Use their own text editor (MVP)
2. Use gomion's two-pane text editor (planned, see TODO.md)

**Potential Future Enhancement**: Dedicated ignored files management UI with:
- Visual list of all ignored/excluded files across the repo
- Filter/search capabilities
- Visual toggles to unignore/re-include files
- Show which ignore source applies (`.gitignore` vs `.git/info/exclude` vs pattern)
- Live preview of what files match ignore patterns

**Why "Maybe"**:
- Text editing `.gitignore` is simple and familiar
- Most developers already understand `.gitignore` patterns
- Added complexity may not justify the benefit
- Two-pane text editor (TODO.md) may be sufficient

**When This Might Make Sense**:
- If users frequently need to review/modify large ignore lists
- If pattern matching becomes confusing (e.g., many nested `.gitignore` files)
- If we add features like "why is this file ignored?" debugging

### File System Monitoring & Auto-Reload
**Status:** 🔴 Not Started
**Priority:** Low (Nice-to-have)

**Problem**: When users make changes outside gomion (edit files, git operations, IDE actions), the TUI displays stale state. Users must manually restart gomion or trigger a refresh to see current file status.

**Use Cases**:
- User commits files via `git commit` in another terminal → gomion still shows them as uncommitted
- User modifies/creates/deletes files in IDE → gomion doesn't reflect the changes
- External scripts or build tools modify files → gomion shows outdated state
- User runs `git reset` or `git checkout` → gomion tree doesn't update

**Proposed Solution**: Implement file system monitoring with intelligent reload.

**High-Level Design**:

1. **File System Watcher**
   - Use `fsnotify` or similar cross-platform library
   - Watch repo directory for file changes
   - Watch `.git/` directory for git operations
   - Filter out irrelevant events (temp files, editor backups, `.git/objects`)

2. **Event Debouncing**
   - Batch multiple rapid changes (IDE saves, build tools)
   - Wait period (e.g., 500ms) after last event before triggering reload
   - Avoid reload spam during bulk operations

3. **Smart Reload Strategy**
   - Detect *what* changed: file content, git status, tree structure
   - **Incremental updates** when possible (single file modified)
   - **Full reload** when necessary (git reset, branch switch, many files)
   - Preserve user state: cursor position, scroll offset, open nodes

4. **Conflict Handling**
   - User has unsaved intents + external changes → prompt to save or discard
   - User in middle of modal dialog → queue reload for after modal closes
   - Auto-save pending changes before reload (with backup)

5. **Performance Considerations**
   - Large repos (1000+ files) → only watch directories with uncommitted changes
   - Throttle reload rate (max once per second)
   - Background reload → don't block UI during refresh
   - Cache previous state to compute minimal diff

**Implementation Challenges** (Why This Is a Heavy Lift):

- **Cross-platform reliability**: fsnotify behavior varies by OS (inotify, kqueue, ReadDirectoryChangesW)
- **Git operation detection**: Some git commands (checkout, reset) are multi-step and generate many events
- **Race conditions**: Changes during reload, rapid successive git operations
- **Memory efficiency**: Watching large repos without excessive file descriptors
- **State preservation**: Maintaining user's place in tree across reloads
- **Conflict resolution**: Deciding when to auto-reload vs prompt user
- **Testing complexity**: Simulating file system events, timing-dependent behavior

**Alternatives**:
- **Manual refresh key** (Ctrl+R or F5) - simpler, gives user control
- **Periodic polling** (every 5s) - no fsnotify dependency, but wasteful
- **Reload on focus** - detect when gomion window gains focus, trigger reload

**When to Implement**:
- After core commit workflow is solid and well-tested
- If user feedback indicates stale state is a common pain point
- If we have bandwidth for ongoing cross-platform maintenance

**References**:
- `github.com/fsnotify/fsnotify` - Cross-platform file system notifications
- `github.com/radovskyb/watcher` - Alternative with polling fallback
- Similar features in: VSCode file watcher, IntelliJ file sync

### Configurable Keymaps
**Status:** 🔴 Not Started
**Priority:** Medium (after multi-commit selection is stable)

**Problem**: Different users prefer different keybindings, terminal emulators have varying key detection capabilities, and power users want customization options.

**Current State**:
- Keybindings are hardcoded in each component's keymap struct
- No user configuration mechanism exists
- Key conflicts may occur in some terminal emulators
- Users cannot adapt keybindings to their workflows or accessibility needs

**Proposed Solution**: Allow users to customize keybindings via configuration file.

**Configuration Approach**:

1. **Config File Location**:
   - User-level: `~/.config/gomion/keymaps.json`
   - Project-level: `.git/info/gomion/keymaps.json` (overrides user-level)

2. **Config Format**:
   ```json
   {
     "commit_review": {
       "assign_group_1": ["1"],
       "assign_group_2": ["2"],
       "assign_block_1": ["ctrl+1"],
       "clear_all": ["ctrl+shift+0", "alt+g 0"],
       "page_up": ["pgup", "ctrl+b"],
       "page_down": ["pgdown", "ctrl+f"]
     },
     "file_tree": {
       "expand_node": ["enter", "right"],
       "collapse_node": ["left"]
     }
   }
   ```

3. **Features**:
   - Support multiple keybindings per action (alternatives)
   - Support chord sequences (e.g., "alt+g 0")
   - Validate on load (detect conflicts, invalid keys)
   - Fallback to defaults for unmapped actions
   - Schema validation for JSON structure

**Implementation Notes**:
- Each keymap struct would load overrides from config on initialization
- Use `key.NewBinding()` with keys from config instead of hardcoded values
- Provide validation that warns about conflicts or unbound keys
- Consider adding `:keymap` command to show current bindings in UI

**Benefits**:
- Accessibility: Users with different physical needs can adapt controls
- Terminal compatibility: Work around terminal emulator limitations
- Workflow optimization: Match keybindings to user muscle memory from other tools
- Power user friendliness: Advanced users can create efficient custom layouts

**Challenges**:
- Key conflict detection across multiple views/modes
- Platform differences (Cmd vs Ctrl, terminal vs GUI)
- Help text generation (must reflect custom keybindings)
- Documentation (default keybindings vs user overrides)

**When to Implement**:
- After multi-commit line/block selection is stable
- After core keybindings are settled and well-tested
- When user feedback indicates customization is needed

**Related**:
- See also: Configurable UI Colors (below)
- Consider following Vim/Neovim or Emacs configuration patterns for familiarity

---

### Configurable UI Colors
**Status:** 🔴 Not Started
**Priority:** Low (after core UI is stable)

**Problem**: UI colors (selection highlight, change block background, gutter indicators) are hardcoded. Different users have different terminal themes, accessibility needs, and aesthetic preferences.

**Current State**:
- Colors are defined in `gommod/gomtui/diff_pane_colors.go`
- Uses 256-color palette (ANSI escape codes)
- Selection background: color 7 (light gray)
- Change block background: color 24 (dim cyan)
- Commit group colors: 8 predefined colors for groups 1-8

**Proposed Solution**: Allow users to customize UI colors via configuration file.

**Configuration Approach**:

1. **Config File Location**:
   - User-level: `~/.config/gomion/config.json`
   - Project-level: `.git/info/gomion/config.json` (overrides user-level)

2. **Config Format** (within existing config.json):
   ```json
   {
     "ui": {
       "colors": {
         "selection_background": "7",
         "change_block_background": "24",
         "commit_group_colors": [
           "#4CAF50", "#2196F3", "#FF9800", "#9C27B0",
           "#00BCD4", "#F44336", "#FFEB3B", "#795548"
         ]
       }
     }
   }
   ```

3. **Color Formats Supported**:
   - 256-color palette numbers: `"7"`, `"24"`, `"196"`
   - Hex colors: `"#4CAF50"` (for terminals with true color support)
   - Named colors: `"gray"`, `"cyan"` (subset of standard names)

4. **Features**:
   - Validate colors on load (warn about invalid values)
   - Fallback to defaults for invalid/missing colors
   - Consider terminal capabilities (true color vs 256-color vs 16-color)

**Implementation Notes**:
- `diff_pane_colors.go` would load overrides from config on initialization
- Use lipgloss color parsing for flexibility
- Provide defaults matching current hardcoded values

**Benefits**:
- Accessibility: Users with color vision deficiencies can choose high-contrast colors
- Theme compatibility: Match colors to user's terminal theme
- Personal preference: Let users customize their development environment

**When to Implement**:
- After multi-commit selection workflow is stable
- After configurable keymaps (if implemented)
- When user feedback indicates color customization is needed

**Related**:
- See also: Configurable Keymaps (above)
- Consider bundled theme presets (dark, light, high-contrast)

---

### Configure Tab Expansion
**Status:** 🔴 Not Started
**Priority:** Low (Nice-to-have)

**Problem**: Currently tab expansion is hardcoded to 2 spaces in the diff viewer. Different projects use different conventions (tabs, 2 spaces, 4 spaces, 8 spaces), and mixed tabs/spaces can cause alignment issues.

**Current State**:
- Tab characters are expanded to 2 spaces in split diff pane rendering
- This ensures consistent width calculations for border alignment
- Works for most Go code but may not match project conventions

**Proposed Solution**: Make tab expansion configurable per-project.

**Configuration Options**:

1. **EditorConfig Support** (Recommended)
   - Reference: https://editorconfig.org/
   - Read `.editorconfig` files to detect project conventions
   - Respect `indent_style` and `indent_size` properties
   - Benefits: Standard format, many editors already use it
   - Example:
     ```ini
     [*.go]
     indent_style = tab
     indent_size = 4
     ```

2. **Gomion Config**
   - Add `tab_width` setting to `~/.config/gomion/config.json`
   - Per-repo override in `.git/info/gomion/config.json`
   - Fallback to 2 spaces if not configured

3. **Auto-detection**
   - Analyze existing files to detect tab/space usage
   - Calculate most common indentation width
   - Display detected setting in UI with option to override

**Implementation Notes**:
- Tab expansion happens in `split_diff_pane_model.go` in `renderPaneLine()`
- Currently: `content = strings.ReplaceAll(content, "\t", "  ")`
- Would become: `content = strings.ReplaceAll(content, "\t", strings.Repeat(" ", tabWidth))`
- EditorConfig parser: Use existing Go library (e.g., `github.com/editorconfig/editorconfig-core-go`)

**Edge Cases**:
- **Mixed tabs and spaces**: Current approach (expand tabs to spaces) handles this correctly - tabs become spaces, spaces stay spaces
- **Variable tab stops**: Most editors use fixed-width tabs, but some allow alignment-based tab stops (complex, may not support)
- **Non-Go files**: May need different tab widths per file type (EditorConfig handles this)

**When to Implement**:
- After core commit workflow is stable
- When users report tab width issues with their projects
- If adding EditorConfig support provides other benefits (line endings, charset, etc.)

**Related**:
- Could extend to other EditorConfig properties: `end_of_line`, `charset`, `trim_trailing_whitespace`
- Consider showing "Format issues" indicators in file tree (files that don't match EditorConfig)

---

### Potential Integrations & Related Tools

#### GoReleaser
For projects that produce compiled binaries:
- Integration with GoReleaser for building cross-platform binaries
- Release workflow triggers GoReleaser after tests pass
- Interactive TUI for scaffolding .goreleaser.yml configuration

#### goyek (Task Runner)
Considering incorporating functionality from github.com/goyek/goyek:
- Alternative to Makefiles for task running
- May integrate or provide similar functionality
- Evaluate if/how to incorporate into Gomion's design

#### gomodguard
Reference: https://github.com/ryancurrah/gomodguard
- Tool for blocking/allowing specific Go modules (useful for organizations)
- Track for potential future integration
- Not a priority for sole developer use case, but may be valuable for teams

#### License Management
Future consideration: Tool to manage dependencies by OSS license
- Allow only specific licenses (e.g., Apache-2.0 but not GPL)
- Useful for organizations with legal/compliance requirements
- Track licenses of all dependencies in workspace
- Alert when new dependency uses prohibited license

#### Related Tools to Review
- aws-go-multi-module-repository-tools - Multi-module management (already identified as promising)
- Other multi-repo/workspace management tools as they're discovered

---

### Batch Archive Rotation
**Status:** 🔴 Not Started
**Priority:** Low

After 30 days, truncate old entries from `archive.jsonl`. Keep last 10 commits, delete older.

### Batch Merging
**Status:** 🔴 Not Started
**Priority:** Low

UI to merge assignments from multiple batches, with conflict resolution for overlapping assignments.

### Batch Recovery UI
**Status:** 🔴 Not Started
**Priority:** Low

Browse archived batches and restore deleted batches.

---

### File-Level Verification (Selective Go Vet/Test/Lint)

**Status:** 🔴 Not Started
**Priority:** Low (May not be feasible)

**Problem**: Currently `gomion verify` runs tools on entire modules (`./...`). Users may want to verify only selected files before commit, especially in large modules where full verification is slow.

**Challenge**: Go's type checking requires full module context:
- `go vet` needs type information from the entire package
- `go test` runs package-level tests, not file-level
- `golangci-lint` similarly needs package context

**Potential Approach** (Experimental):
1. Copy selected files + their dependencies to a temp directory
2. Generate minimal go.mod in temp directory
3. Run verification tools there
4. Clean up temp directory

**Known Issues**:
- Dependency resolution is complex (imports, test dependencies)
- May miss issues that only appear in full module context
- Performance overhead of file copying may negate time savings
- Cross-package dependencies complicate isolation

**Alternative Approaches**:
- Run tools on affected packages only (not whole module)
- Incremental verification based on git diff
- Cache verification results per-file hash

**When to Revisit**:
- If full-module verification becomes a significant user pain point
- After researching how other tools (editors, IDEs) handle partial verification
- May require changes to Go tooling itself

---

### Branch Handling

**Status:** 🔴 Not Started
**Priority:** Medium (will need eventually)

**Problem**: Gomion is currently oblivious to git branches. Real-world development involves feature branches, release branches, and coordination between them.

**Open Questions**:
- How should Gomion handle modules on different branches?
- Should version tagging be branch-aware?
- How do in-flux dependencies interact with branches (e.g., module A on `feature-x` depends on module B also on `feature-x`)?
- What happens when merging branches that have different replace directives?

**When to Address**:
- After core commit/release workflow is solid on single-branch usage
- When real-world usage surfaces specific pain points

---

### Recent Commit Explorer / Manipulation
**Status:** 🟡 Partially Implemented (viewing) / 🔴 Not Started (manipulation)
**Priority:** Medium

**Problem**: After committing, users sometimes realize they left out lines/files, made a typo in the commit message, or need to reset the last commit. Currently this requires dropping to the terminal and running manual git commands (`git reset --soft HEAD^`, `git commit --amend`, etc.).

**Motivation**: Common real-world scenario — you commit, then notice lines that should have been included. You want to reset the commit, add those lines to the assignment, and re-commit.

**Current State**: The TaggingUI (4th view) now provides commit viewing with a tree-based layout:
- Commits section: all commits since last tag, with lazy-loaded file children per commit
- Tags section: historical tags with lazy-loaded commit ranges
- Branches section: local branches with lazy-loaded unique commits
- Per-commit breaking change annotations with live version suggestion updates

**Planned — Commit Message Amendment**:
- Amend subject/body from the Commits tree view
- HEAD commit: `git commit --amend -m "new message"`
- Non-HEAD commits: interactive rebase (`git rebase -i`) with `reword`
- Safety: warn if commit has been pushed to remote

**Planned — Commit Removal / Rewriting**:
- Remove non-latest commits via interactive rebase (`git rebase -i` with `drop`)
- Reset last commit (`git reset --soft HEAD^`) for re-assignment in BatchAssignmentUI
- Safety concerns: block on pushed commits, require explicit confirmation for destructive operations

**Open Questions**:
- **Safety**: How to prevent destructive operations on pushed commits? Warn or block?
- **Integration**: After a reset, should gomion automatically reload the commit plan and return to BatchAssignmentUI with the changes ready for re-assignment?

**When to Implement**:
- Amendment and removal: after core commit+tagging workflow is stable
- When post-commit corrections become a frequent need

---

### Customizable AI Prompts and Fine-Grained AI Requests
**Status:** 🔴 Not Started
**Priority:** Medium

**Problem**: AI prompts for commit grouping recommendations and message generation are hardcoded. Users cannot tune them for their workflow, and the current AI interactions are coarse-grained (all-or-nothing).

**Goals**:

1. **Customizable Prompts**
   - Allow users to customize/override prompts used for AI tasks
   - Configuration UI for editing prompts (possibly a modal or dedicated view)
   - Support Go `text/template` files in `.gomion/` directory for advanced customization
   - Templates could reference variables like `{{.Files}}`, `{{.Diff}}`, `{{.Body}}`, etc.
   - Default templates ship with gomion; user templates override them

2. **Fine-Grained AI Requests**
   - Currently AI generates full recommendations (grouping + messages) in one shot
   - Support targeted requests, e.g.:
     - "Generate a subject line for this body" — user manually assigned lines and composed a body from pieces of other generated messages, now wants a matching subject
     - "Suggest a conventional commit prefix for this group" — just the prefix, not a full message
     - "Rewrite this body in a different style" — keep assignments, just rephrase
   - Each fine-grained operation would use its own prompt template (also customizable)

**Use Cases**:
- User manually creates a commit group, copies body items from other generated messages, wants AI to generate just the subject
- User prefers a specific commit message style different from the default prompt
- Teams want to enforce org-specific commit message conventions via shared templates

**When to Implement**:
- After core AI-assisted commit workflow is stable and patterns are well-understood
- When real usage reveals which fine-grained operations are most needed

## Build Cache Canary for Go Version Upgrades

Infrastructure exists in `goutils/verify.go` (`checkBuildCacheCanary()`) to detect stale build caches after Go version upgrades.

**How it works**:
- `checkToolchainVersion()` handles the primary case: GOROOT mismatches (e.g. switching between Go installs)
- `checkBuildCacheCanary()` is secondary: catches genuine stale build cache when GOROOT is the same but Go version changed (e.g. in-place upgrade)
- Together they ensure `go build` won't fail with confusing cache-related errors

**Related infrastructure**:
- `Makefile` targets `backup-cache` and `restore-cache` provide manual cache management
- These can be used before/after Go version upgrades to preserve working state

**Status**: Implemented and working. No further work needed unless Go's caching behavior changes.

---

### Go Version Sync Across Modules
**Status:** 🔴 Not Started
**Priority:** Medium

**Problem**: In a multi-module workspace, each module's `go.mod` declares its own Go version (e.g., `go 1.23`). When upgrading Go, you must manually update every `go.mod` across the workspace — easy to miss one, leading to inconsistent build behavior or confusing errors.

**Proposed Solution**: A gomion command to update/sync the Go version directive across all modules in the workspace.

**Open Questions**:
- Command name/UX: `gomion go-version sync`? `gomion sync go-version`? Subcommand of existing `sync`?
- Should it detect the installed Go version automatically, or require an explicit target version?
- Should it also run `go mod tidy` after updating each module?
- How to handle modules that intentionally pin an older Go version?
- Should it update `toolchain` directives (Go 1.21+) as well?

**When to Implement**:
- When multi-module workspace management is more mature
- When Go version upgrades become a recurring pain point across repos

---

### Configuration Editor TUI
**Status:** 🔴 Not Started
**Priority:** Medium
**Depends on:** [Bubble Tea Form Component (`teaform`)](https://github.com/mikeschinkel/go-tealeaves/blob/main/ROADMAP.md)

**Problem**: Gomion configuration lives in JSON files (`~/.config/gomion/config.json`, per-repo overrides). Users must hand-edit JSON to change settings — error-prone, requires knowing the schema, and provides no validation feedback until the next gomion run.

**Proposed Solution**: An interactive TUI for viewing and editing gomion configuration, built on the `teaform` general-purpose Bubble Tea form component.

**Envisioned Capabilities**:
- Browse all configuration options with descriptions and current values
- Edit values inline with immediate validation
- Show effective config (merged user + repo + defaults) with source indicators
- Create/edit per-repo overrides without leaving the TUI
- Support all config value types: strings, numbers, booleans, lists, enums

**Open Questions**:
- Command UX: `gomion config`? A view within the commit TUI? Both?
- How to represent nested config structures in a form?
- Should it support config "profiles" (e.g., work vs personal)?
- How to handle config migrations when schema changes between versions?

**When to Implement**:
- After the `teaform` component exists and is stable
- When the number of configuration options grows enough to warrant a dedicated editor

