# Gomion Implementation - Completed Work

This file tracks completed phases and tasks from PLAN.md.

## Phase 1: Modal Menu System (go-cliutil) - ✅ COMPLETE

**Status**: Completed in go-cliutil package

**Display Format:**
```
Main Menu: [f3] Explore [f4] Manage [f5] Compose — [f1] Help
Actions:   [1] Commit — [0] help [9] quit
Choice:
```

## Phase 2: Gomion Data Model - ✅ TASK 1 COMPLETE

### Task 1: Merge `commitmsg` into `gompkg` - ✅ COMPLETE

**Completed**: December 27, 2025

**Changes Made:**

1. **Created `gompkg/commit_message_types.go`**:
   - Renamed `Request` → `CommitMessageRequest`
   - Renamed `Result` → `CommitMessageResponse`
   - Moved sentinel errors: `ErrCommitMsg`, `ErrEmptySubject`

2. **Created `gompkg/commit_message_generator.go`**:
   - Moved `GenerateCommitMessage()` function
   - Made `BuildPrompt()` private → `buildCommitMessagePrompt()`
   - Made `ParseResponse()` private → `parseCommitMessageResult()`
   - Embedded templates via `//go:embed templates/*.tmpl`

3. **Created `gompkg/commit_message_workflow.go`**:
   - Moved `GenerateWithAnalysis()`, `GenerateMessage()`, `RegenerateMessage()`
   - **Fixed os/exec usage** - replaced with `gitutils` methods:
     - `exec.Command("git", "diff", "--cached", "--quiet")` → `repo.GetStagedFiles()` + length check
     - `exec.Command("git", "diff", "--cached")` → `repo.GetStagedDiff(ctx)`
     - `exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")` → `repo.Branch` (field already populated by `Open()`)

4. **Moved `gompkg/templates/`**:
   - `templates/default.tmpl`
   - `templates/breaking.tmpl`

5. **Updated `gomcliui/modes.go`**:
   - Changed import from `commitmsg` to `gompkg`
   - Updated all function calls: `commitmsg.RegenerateMessage` → `gompkg.RegenerateMessage`
   - Updated all function calls: `commitmsg.GenerateWithAnalysis` → `gompkg.GenerateWithAnalysis`

6. **Removed `gompkg/commitmsg/` package**:
   - Deleted entire directory after successful merge

**Verification**: ✅ Both `gompkg` and `cmd` modules build successfully with `GOEXPERIMENT=jsonv2`

**Notes**:
- No duplicate `doterr.go` removal needed - `gompkg` already had its own copy
- All API changes align with plan: types renamed, private functions made private
- No import aliasing used (following project convention)

### Task 5: Create `gomcfg/staging_plan_takes.go` - ✅ COMPLETE

**Completed**: December 27, 2025

**Status**: File already existed with most implementation complete. Added missing `ClearStagingPlanTakes()` function.

**Types Defined**:
- `StagingPlanTakes` - Container for 3 AI-generated perspectives on grouping changes
- `StagingPlanTake` - One AI perspective with a theme (e.g., "By Feature", "By Layer", "By Risk")
- `TakeGroup` - A suggested group within a take (name, rationale, files)

**Operations Implemented**:
1. ✅ `SaveStagingPlanTakes(cacheKey string, takes *StagingPlanTakes) error`
   - **DEPRECATED**: Previously saved to `~/.cache/gomion/analysis/{key}-takes.json`
   - **NEW**: PlanTakes now persisted in commit-plan.json (per State Management Architecture)
   - Creates cache directory if needed
   - JSON formatted with indentation

2. ✅ `LoadStagingPlanTakes(cacheKey string) (*StagingPlanTakes, error)`
   - **DEPRECATED**: Previously loaded from `~/.cache/gomion/analysis/{key}-takes.json`
   - **NEW**: PlanTakes now loaded from commit-plan.json
   - Returns error if file doesn't exist

3. ✅ `ClearStagingPlanTakes(cacheKey string) error` - **ADDED**
   - Deletes cached takes file
   - Gracefully handles "file not found" (not an error)

**Bonus Functions** (already existed):
- `ComputeAnalysisCacheKey(files []dt.RelFilepath, analysisInput string) string` - Generates SHA256-based cache key
- `getAnalysisCacheFile(cacheKey string) (dt.Filepath, error)` - Helper to compute cache file path

**Verification**: ✅ Package builds successfully with `GOEXPERIMENT=jsonv2`

**Notes**:
- Implementation uses `TakeGroup` instead of `TakePlan` from original plan (better naming)
- **DEPRECATED**: Cache directory `~/.cache/gomion/analysis/` - PlanTakes now in commit-plan.json
- **DEPRECATED**: Cache file format `{cacheKey}-takes.json` - PlanTakes now in commit-plan.json
- See PLAN.md State Management Architecture section for details on new persistence strategy

### Task 6: Add `.gomion/` directory management - ✅ COMPLETE

**Completed**: December 27, 2025

**Changes Made**:

1. **Enhanced `gompkg/gomion_init.go`**:
   - Added `InitGomionDirectoryArgs` struct with `ModuleDir` and `CommitChanges` fields
   - Modified `InitGomionDirectory()` to accept args struct and support optional git commit
   - Created `commitGomionStructure()` function to stage and commit `.gomion/` directory structure
   - Uses proper dt types throughout (`dt.RelFilepath`, `dt.PathSegment`)
   - Only converts to strings at boundary (when calling gitutils functions)

2. **Created `gitutils.StageFiles()` in `gitutils/operations.go`**:
   - Encapsulates `git add` functionality
   - Takes module directory and variadic list of paths to stage
   - Follows ClearPath pattern with single return at end

3. **Fixed logic bug in `gitutils/const.go`**:
   - **Issue**: `ContainsPathSegment()` and `ContainsFilename()` returned inverted results
   - **Root Cause**: Line 103 had `contains = !cf.containsLine(...)` (negated result)
   - **Fix**: Removed the `!` negation so functions return `true` when path IS found (not when it's NOT found)
   - **Updated Callers**: Modified `gomion_init.go` to use `if !needsArchive` instead of `if needsArchive`
   - **Impact**: Function semantics now match their names (ContainsX returns true when X is contained)

**Functionality**:
- ✅ Auto-creates `.gomion/` directory structure on first use
- ✅ Creates subdirectories: `plans/`, `candidates/`, `snapshots/`
- ✅ Creates archive subdirectories: `.archive/candidates/`, `.archive/snapshots/`
- ✅ Adds `.gitkeep` files to empty directories
- ✅ Adds `.gomion/.archive/` to `.gitignore` (if not already present)
- ✅ Adds `gomion.json` to `.git/info/exclude` (if not already present)
- ✅ Optionally commits `.gomion/` structure to git (when `CommitChanges=true`)
- ✅ Stages `.gomion/` directory and `.gitignore` if it exists
- ✅ Creates commit with message: "Initialize .gomion/ directory structure"

**Verification**: ✅ Both `gompkg` and `cmd` modules build successfully with `GOEXPERIMENT=jsonv2`

**Type Safety Notes**:
- All path operations use go-dt types (`dt.DirPath`, `dt.Filepath`, `dt.RelFilepath`, `dt.PathSegment`)
- String conversion only happens at boundaries (when calling `exec.Command`)
- Follows go-house-rules principle: use typed paths end-to-end

---

## GRU Phase 1: Foundation & Data Structures ✅ COMPLETE

**Completed:** 2025-12-30

**Goal:** CLI skeleton, basic types, cached repo setup

**Files Created:**
- `gommod/gomtui/types.go` - Core data structures (EditorState, ChangeSet, ViewMode, Pane, FileWithHunks, Hunk, HunkHeader)
- `gommod/gomtui/errors.go` - Error sentinels (ErrGit, ErrGitChangeSet, ErrGitIndex)
- `gommod/gomtui/doterr.go` - Error handling (copied from go-doterr)
- `gommod/gomtui/git_index.go` - Git index management with methods on ChangeSet type
- `gommod/gomtui/run.go` - TUI entry point with New() and Run() methods

**Files Modified:**
- `gommod/run.go` - Updated to call `gomtui.New(writer, logger).Run(args)`
- `gommod/gomion/options.go` - Commented out InputPath/OutputPath (not needed for TUI)
- `gommod/go.mod` - Added bubbletea and lipgloss dependencies
- `/Users/mikeschinkel/Projects/go-pkgs/go-dt/errors.go` - Added ErrNotImplemented sentinel

**Key Implementations:**

1. **TUI struct** - Clean OOP design with Writer and Logger properties
2. **ChangeSet methods** - Following user's guidance to use methods instead of package functions:
   - `CreateIndex(projectRoot)` - Creates Git index file in `<projectRepo>/.git/info/changesets/<id>/index`
   - `LoadIndex(projectRoot)` - Loads existing index file
   - `StageHunk()` - Placeholder for hunk staging (uses GIT_INDEX_FILE env var)
   - `GetMetaPath()` / `GetPatchPath()` - Path helpers with caching
3. **Path management** - Using dt package methods (no String() casting):
   - `dt.DirPathJoin3()`, `dt.FilepathJoin()` for path construction
   - `fp.ReadFile()`, `fp.WriteFile()`, `fp.Stat()`, `fp.Exists()` for file operations
   - `dir.MkdirAll()`, `dir.Exists()` for directory operations
4. **Error handling** - Proper doterr usage:
   - Each package has its own doterr.go copy
   - Using `NewErr()` with sentinels and key-value pairs
   - Adding context once at `end:` label with `WithErr()`
   - No fmt.Errorf or string formatting in errors
5. **Constants** - Using gitutils.InfoPath instead of hardcoding `.git/info`

**Testing Results:**
```bash
$ GOEXPERIMENT=jsonv2 ./gomion .
GRU TUI initialized successfully
Module: .
Cached repo: /Users/mikeschinkel/Library/Caches/repos/gomion-ebab9c1a4878840e
```

**Deliverables Met:**
- ✅ gomion binary builds
- ✅ Opens cached repo successfully
- ✅ Basic EditorState struct ready
- ✅ Unit test placeholders (git_index functions ready for testing)

**Design Decisions:**
- Used methods on ChangeSet type instead of package-level functions with many parameters
- Cached ChangeSet paths in map for performance
- Used const declarations for directory/file names
- TUI type with New() constructor and Run() method for clean API

---

## GRU Phase 2: Takes Generation & Loading ✅ COMPLETE

**Completed:** 2025-12-30

**Goal:** Generate Takes via AI, load into gru, establish gomcfg/gompkg architecture

**Files Created:**
- `gompkg/plan_takes.go` - Domain types with validated types (time.Time, dt.RelFilepath)
  - PlanTakes, PlanTake, ChangeSet types for runtime use
  - Parse*() functions to convert gomcfg → gompkg
  - ToCfg() methods to convert gompkg → gomcfg
  - Save/Load/Clear wrapper functions delegating to gomcfg
- `gompkg/plan_takes_generator.go` - AI generation logic
  - GeneratePlanTakes() - Calls AI to generate 3 takes
  - CreateDefaultTake() - Fallback "stage everything" take
  - Uses text/template with //go:embed for prompt
- `gompkg/plan_takes_prompt.tmpl` - AI prompt template
  - Instructs AI to generate 3 takes with different strategies
  - By Feature, By Layer, By Risk
  - Returns structured JSON response

**Files Modified:**
- `gompkg/gomcfg/plan_takes.go` - Converted to scalar types only
  - Changed Timestamp from `time.Time` to `string` (RFC3339 format)
  - Changed Files from `[]dt.RelFilepath` to `[]string`
  - Now used ONLY for JSON serialization
- `cmd/gru/grumod/grupkg/parse.go` - Fixed for scalar type changes
  - Line 200: Format time.Time to RFC3339 string
  - Line 268-271: Convert []dt.RelFilepath to []string
- `cmd/gru/grumod/grutui/run.go` - Added load/generate logic
  - loadOrGenerateTakes() - Loads from cache or generates via AI
  - Placeholder methods: getChangedFiles(), getGitDiff(), generateTakesViaAI()

**Key Architectural Decisions:**

1. **Two-Layer Type System:**
   - **gomcfg types** (e.g., gomcfg.PlanTakes): ONLY scalar built-in types, ONLY for JSON serialization
   - **gompkg types** (e.g., gompkg.PlanTakes): Validated types (dt.RelFilepath, time.Time, etc.), for runtime use
   - Parse*() functions convert gomcfg → gompkg
   - ToCfg() methods convert gompkg → gomcfg

2. **Template-Based Prompts:**
   - AI prompts use text/template with //go:embed
   - Easier to tweak than string building
   - Clean separation of prompt content from code logic

3. **Graceful Degradation:**
   - Try cache first
   - Try AI generation
   - Fall back to default take if AI fails
   - Non-fatal cache write failures (just warn)

4. **Caching Strategy:**
   - Cache key based on hash of files + diff content
   - Stored in ~/.cache/gomion/analysis/{key}-takes.json
   - Automatic cache hit detection

**Implementation Status:**

✅ **Complete - No TODOs, No Placeholders:**
- gomcfg/gompkg architecture established
- AI prompt template created (text/template + //go:embed)
- GeneratePlanTakes() function fully implemented
- CreateDefaultTake() implemented
- Parse*() and ToCfg() conversion functions
- Save/Load/Clear wrappers
- Cache key computation
- GetChangedFiles() method in gitutils
- GetWorkingDiff() method in gitutils
- loadOrGenerateTakes() with cache, AI, and default fallback
- generateTakesViaAI() using askai.Agent with Claude CLI provider
- NewAgent() defaults to Claude CLI provider
- Graceful degradation when AI unavailable (falls back to default take)

**Testing:**
```bash
$ cd /Users/mikeschinkel/Projects/gomion/cmd/gru
$ make build
Building gru...
Built to ./bin/gru

$ cd /Users/mikeschinkel/Projects/gomion/gommod
$ GOEXPERIMENT=jsonv2 go build ./...
# Success - all packages compile
```

**Design Patterns Established:**

1. **Scalar-Only Config Types:**
   - All gomcfg types use ONLY scalar built-in types
   - No time.Time, dt.DirPath, dt.RelFilepath in gomcfg
   - Enforces clean JSON serialization boundary

2. **Parse/ToCfg Conversion:**
   - Parse*() functions validate and convert config → service
   - ToCfg() methods convert service → config for saving
   - Bidirectional conversion without data loss

3. **Template Embedding:**
   - //go:embed for templates
   - text/template for rendering
   - Keeps prompt content maintainable

---

## Phase 2.5: File Intent View ✅ COMPLETE

**Completed:** 2026-01-21

**Goal:** Interactive TUI for assigning file intents (commit, omit, gitignore, gitexclude) before generating takes

**Architecture Established:**

Three-layer architecture for state management:
1. **gomcfg layer** - Configuration/serialization (scalar types only for JSON)
2. **gompkg layer** - Runtime/domain types (dt.DirPath, dt.RelFilepath, time.Time, etc.)
3. **gomtui layer** - UI/presentation (Bubble Tea models)

**Files Created:**

1. **`gommod/gomtui/app_model.go`** - Main TUI coordinator
   - Renamed from EditorState → AppModel
   - Manages view modes (FileIntentsView, TakesView, FilesView)
   - Handles global keybindings (Ctrl+S, Ctrl+R, q)
   - Auto-save with 3-second debouncing
   - Alert system integration (bubbleup)
   - ViewMode dispatching to appropriate sub-models

2. **`gommod/gomtui/file_intent_model.go`** - File intent assignment UI
   - Two/three-pane layout (tree, content/table, header/footer)
   - FolderTree (FileIntentTreeModel) for hierarchical file navigation
   - FileContent display (FileContentModel) for viewing file contents
   - FilesTable (FilesTableModel) for directory contents
   - Pane focus management (left/right switching)
   - Module/repo scope toggling

3. **`gommod/gomtui/file_intent_tree_model.go`** - Tree view for files
   - Wraps teagrid.TreeModel
   - Custom node provider (FileIntentNodeProvider)
   - Renders files with intent indicators

4. **`gommod/gomtui/file_intent_node.go`** - Tree node representation
   - FileNode wrapping teagrid.File
   - Intent visualization in tree

5. **`gommod/gomtui/file_content_model.go`** - File content display
   - Syntax highlighting (via chroma)
   - Large file handling (32KB threshold, 128KB max preview)
   - Error display for unreadable files

6. **`gommod/gomtui/files_table_model.go`** - Directory contents table
   - List all files in selected directory
   - Shows file intent status
   - Quick navigation within directories

7. **`gommod/gomtui/command_invoker.go`** - Message/command orchestration
   - Centralized command creation
   - Bootstrap, load, save, error handling messages

8. **`gommod/gomtui/change_set.go`** - ChangeSet type definition
   - Placeholder for future Takes/ChangeSet features

9. **`gommod/gomtui/view_mode.go`** - ViewMode enum
   - FileIntentsView, TakesView, FilesView constants

10. **`gommod/gomtui/pane.go`** - Pane enum (LeftPane, RightPane)

11. **`gommod/gomtui/util.go`**, **`gommod/gomtui/const.go`**, **`gommod/gomtui/errors.go`**, **`gommod/gomtui/doterr.go`**
    - Utility functions, constants, error handling

12. **`gommod/teagrid/` package** - Reusable tree component
    - `tree.go` - Core tree model
    - `renderer.go` - Tree rendering logic
    - `options.go` - Configuration options
    - `file_tree.go` - File-specific tree integration
    - Generic tree view for any hierarchical data

13. **`gommod/gompkg/commit_plan.go`** - Runtime commit plan
    - Slice-based Filesets (not map-based)
    - filesIntentMap, filesObjectMap (SafeMaps for lookups)
    - Eager metadata loading (loadFilesMeta)
    - GetFile, SetFile, HasFile methods

14. **`gommod/gomcfg/commit_plan_v1.go`** - Config layer
    - Scalar types only for JSON serialization
    - CommitPlanV1, PlanFilesetV1, PlanIntentsV1 types
    - LoadCommitPlanV1 - discovers modules, loads git status
    - Save to `.git/info/gomion/commit-plan.json`

**Key Features Implemented:**

✅ **File Tree Navigation:**
- Hierarchical tree view of repository files
- Navigate with arrow keys, Enter to expand/collapse
- Real-time intent indicators on each file

✅ **Intent Assignment:**
- Cycle through intents with Space key
- Intents: commit, omit, gitignore, gitexclude
- Visual feedback (colors, icons)
- Persists to commit-plan.json automatically

✅ **Auto-Save:**
- Debounced auto-save (3 seconds after last change)
- Manual save with Ctrl+S
- Alert notifications on save
- No data loss between sessions

✅ **Module/Repo Scope Toggle:**
- Default: module-scoped (files within current go.mod)
- Toggle to repo-scope (all files in repository)
- Ctrl+T to toggle (or assigned keybinding)

✅ **File Content Display:**
- Right pane shows selected file contents
- Syntax highlighting for code files
- Handles large files gracefully (previews only)
- Error messages for unreadable files

✅ **Directory Table View:**
- When directory selected, shows all child files
- Quick overview of directory contents
- Navigate and assign intents in table

✅ **Alert System:**
- Top-right notifications
- Success, error, info messages
- Auto-dismiss after timeout
- ESC to close manually

**Architecture Decisions:**

1. **Slice-Based Filesets:** Replaced map-based with slice-based Filesets for deterministic ordering
2. **Eager Metadata Loading:** Load file metadata in ParseCommitPlan (fast: 1-5ms for 100 files)
3. **Three-Layer State:** gomcfg (JSON) → gompkg (domain) → gomtui (UI)
4. **Auto-Save Only:** No manual "save" workflow - changes persist automatically
5. **Single Persistence File:** All state in `.git/info/gomion/commit-plan.json` (no separate files)
6. **SafeMaps:** Thread-safe maps for file lookups (filesIntentMap, filesObjectMap)

**Verification:**

```bash
$ cd ~/Projects/gomion
$ make build
$ ./bin/gomion
# TUI launches successfully
# File tree displays repository files
# Can assign intents and navigate
# Auto-save persists changes to commit-plan.json
```

**Lessons Learned:**

1. **State Management:** Keep state in domain layer (gompkg), not UI layer (gomtui)
2. **Eager vs Lazy:** Eager metadata loading is fast enough and simpler than lazy loading
3. **Type Safety:** Use dt types end-to-end, only convert to strings at boundaries
4. **Component Reusability:** teagrid package is reusable for any tree view
5. **Debouncing:** Auto-save with debouncing provides good UX without excessive I/O

**Technical Notes:**

- Uses GOEXPERIMENT=jsonv2 for enhanced JSON handling
- Requires terminal size of at least 80x24
- Bubble Tea for TUI framework
- lipgloss for styling
- chroma for syntax highlighting (via go-cliutil)

---

## teadd Component ✅ COMPLETE

**Completed:** 2026-01-22

**Goal:** Create a general-purpose Bubble Tea dropdown component with intelligent positioning

**Location:** `~/Projects/gomion/gommod/teadd/`

**Files Created:**

1. **Core Component Files:**
   - `doterr.go` - Error handling (embedded from go-doterr)
   - `errors.go` - Sentinel errors (ErrDropdown, ErrInvalidIndex, ErrEmptyItems, ErrInvalidBounds)
   - `messages.go` - Message types (ItemSelectedMsg, DropdownCancelledMsg) and Position enum
   - `styles.go` - Default lipgloss styles and functional options
   - `positioning.go` - Position calculation logic (calculatePosition, popupPosition type)
   - `rendering.go` - View rendering (renderDropdown, CompositeViews, truncateWithEllipsis)
   - `model.go` - Core tea.Model implementation (DropdownModel, Init, Update, View)

2. **Example Application:**
   - `example/go.mod` - Separate module for example
   - `example/main.go` - Interactive demo with progressive disclosure configuration UI

3. **Documentation:**
   - `README.md` - Component documentation with API reference, positioning rules, styling guide
   - `example/README.md` - How to run the example and what it demonstrates
   - `LICENSE.txt` - MIT license

**Key Features Implemented:**

✅ **Intelligent Positioning:**
- Automatically displays below or above field based on available space
- Horizontal positioning with shift-left if extends beyond screen
- Handles edge cases (corners, small terminals)

✅ **Scrolling Support:**
- Shows up to 5 items at once
- Automatic scrolling for larger lists
- Selected item kept in middle when possible

✅ **Truncation:**
- Items exceeding width truncated with ellipsis (…)
- Configurable via item width parameter

✅ **Customizable Styling:**
- Default styles via lipgloss
- Functional options for customization
- BorderStyle, ItemStyle, SelectedStyle

✅ **Modal Behavior:**
- Clean message consumption pattern
- Returns non-nil cmd when handling message, nil when not
- Parent uses `if cmd != nil { goto end }` pattern
- No state checking needed in parent

✅ **String Compositing:**
- Overlay approach for easy integration
- CompositeViews() function merges dropdown onto base view
- No ANSI escape code complexity

**Example Application Features:**

✅ **Progressive Disclosure Configuration:**
- 4 interactive selectors (using promptkit/selection)
- Location (9 positions: top-left through bottom-right)
- Number of Items (3, 7, or 25 items)
- Item Width (short, medium, long)
- Start Open (yes/no)

✅ **Interactive Demo Mode:**
- Space to toggle dropdown
- ↑↓/k/j to navigate items
- Enter to select, Esc to cancel
- r to reconfigure

**Testing Results:**

```bash
$ cd ~/Projects/gomion/gommod/teadd/demo
$ go build
# Success - builds without errors

$ go run main.go
# Interactive TUI launches (requires TTY)
# Can configure all parameters via selectors
# Dropdown demonstrates positioning and behavior
```

**Architecture Decisions:**

1. **Flat Package Structure:** teadd stays in gommod module (no separate go.mod)
2. **Example Has Own Module:** example/go.mod for standalone testing
3. **ClearPath Style:** All production code follows ClearPath (goto end, single return, no else)
4. **Embedded doterr:** Copy of go-doterr/doterr.go (non-dependency pattern)
5. **Error Suffix:** All errors have "error" suffix (users see message text)
6. **CMD-Based Consumption:** Dropdown returns non-nil cmd when handling, nil when not

**Positioning Rules:**

1. **Vertical:** Prefer below, show up to 5 items, scroll if more, switch to above if < 5 rows available
2. **Horizontal:** Left border starts 2 columns left of field's first character, shift left if extends beyond screen
3. **Overflow:** Scroll vertically, truncate horizontally with ellipsis

**API Overview:**

```go
type DropdownModel struct {
    Row, Col      int           // Position in parent view
    Items         []string      // Selectable items
    Selected      int           // Current selection index
    IsOpen        bool          // Open/closed state
    ScreenWidth   int           // Screen dimensions
    ScreenHeight  int
    BorderStyle   lipgloss.Style
    ItemStyle     lipgloss.Style
    SelectedStyle lipgloss.Style
}

func New(items []string, row, col int, opts ...Option) DropdownModel
func (m *DropdownModel) Open() tea.Cmd
func (m *DropdownModel) Close() tea.Cmd
func (m *DropdownModel) SetPosition(row, col int)
func (m *DropdownModel) SetItems(items []string)
func (m *DropdownModel) SetSize(width, height int)
func CompositeViews(baseView, dropdownView string, row, col int) string
```

**Deliverables Met:**

- ✅ Core dropdown component (all .go files)
- ✅ Intelligent above/below positioning
- ✅ Scrolling for long lists
- ✅ Truncation for wide items
- ✅ Customizable styling
- ✅ Interactive example with 162 possible configurations (9×3×3×2)
- ✅ Complete documentation (README.md, example/README.md)
- ✅ MIT license
- ✅ Clean modal behavior (no parent "infection")

**Design Patterns Established:**

1. **Modal Message Consumption:** Component returns cmd to signal whether it handled message
2. **String Compositing:** Overlay dropdown by merging strings at coordinates
3. **Progressive Disclosure:** Configuration UI shows all options but focuses on one at a time
4. **Functional Options:** Styling customization via functional options pattern
5. **Embedded Dependencies:** doterr.go copied in (non-dependency pattern)

**Future Publishing:**

Designed for eventual publication as standalone package:
- Clean API surface
- Minimal dependencies (bubbletea, lipgloss)
- Comprehensive documentation
- Working example
- MIT license

---

## Already Implemented (Pre-existing)

The following tasks were already implemented before this session:

### Phase 2: Gomion Data Model

- ✅ Task 2: `gompkg/staging_plan.go` (StagingPlan, FilePatchRange, HunkHeader)
- ✅ Task 3: `gompkg/commit_candidate.go` (CommitCandidate persistence)
- ✅ Task 4: `gompkg/staging_snapshot.go` (StagingSnapshot, git integration)

### Phase 3: Gomion Modes (Text-Based)

- ✅ Task 1: `gompkg/mode_state.go` (GomionModeState - shared state)
- ✅ Task 2: `gompkg/main_mode.go` (Main mode - F2)
- ✅ Task 3: `gompkg/explore_mode.go` (Explore mode - F3)
- ✅ Task 4: `gompkg/manage_mode.go` (Manage mode - F4)
- ✅ Task 5: `gompkg/compose_mode.go` (Compose mode - F5)

---

## Phase 2.4.5: Commit Target UI ✅ COMPLETE

**Completed:** 2026-01-27

**Goal:** Create upstream view for selecting repo/module from dependency tree before drilling into File Intent UI.

**Architecture Implemented:**

✅ **UIViewer Interface:**
- Standardized interface for all UI views
- `OnEnter()`, `OnExit()` lifecycle methods
- `CanDrillDown()`, `CanDrillUp()` navigation methods
- `HandleDrillDown()` for creating child viewers
- `CanView()` for initialization checks
- `ContentHeight()`, `ContentWidth()` for layout

✅ **ViewStack Navigation:**
- Stack-based navigation between viewers
- Push/pop operations for drill-down/drill-up
- Breadcrumb tracking
- State preservation when navigating back

✅ **CommitTargetModel:**
- Uses teadep.PathViewerModel for dependency tree
- Displays repos and modules from dependency tree
- Supports drill-down to FileIntentUI
- Integrated with AppModel as root viewer

✅ **Drill-Down Flow:**
- CommitTargetUI → FileIntentUI (when selecting module)
- FileIntentUI → FileIntentUI (when selecting nested module)
- Breadcrumbs show navigation path
- Each viewer gets shared CommitPlan from service

**Files Created:**
- `gommod/gomtui/ui_viewer.go` - UIViewer interface and types
- `gommod/gomtui/view_stack.go` - ViewStack navigation
- `gommod/gomtui/commit_target_model.go` - Commit target selection UI
- `gommod/gomtui/breadcrumbs.go` - Breadcrumb rendering

**Files Modified:**
- `gommod/gomtui/app_model.go` - Integrated ViewStack, removed direct FileIntentModel
- `gommod/gomtui/file_intent_model.go` - Implements UIViewer interface

**Key Features:**

✅ **Dependency Tree Display:**
- Shows repos with their modules
- Visual hierarchy using teadep
- In-flux filtering (only shows modules with changes)

✅ **Module Selection:**
- Arrow keys to navigate tree
- Enter to drill into module
- Esc to go back

✅ **Service Integration:**
- CommitPlanService provides single instance per repo
- Shared across all viewers drilling into same repo
- Save operations use service

---

## CommitPlanService & Save Bug Fixes ✅ COMPLETE

**Completed:** 2026-01-27

**Goal:** Fix save data mismatch where displayed file intents didn't match saved JSON.

**Root Causes Identified:**

1. **Multiple CommitPlan Instances:**
   - AppModel had its own CommitPlan copy
   - FileIntentModel had a different CommitPlan copy
   - AppModel was auto-saving its stale copy while UI modified a different instance

2. **ToConfigV1() Prefix Bug:**
   - For root modules (`RelPath == ""`), modPath became `"/"` instead of `""`
   - Files like `"file.go"` failed prefix check `!fp.HasPrefix("/")`
   - All root module files remained in `remainingFiles` with stale intents

3. **Skip Logic Bug:**
   - `ToConfigV1()` was skipping ALL filesets where `RelPath == ""`
   - This prevented root module filesets from being processed
   - Caught-all empty fileset was used instead

**Solutions Implemented:**

✅ **CommitPlanService (Registry Pattern):**

**Files Created:**
- `gommod/gomtui/commit_plan_service.go` - Service with registry pattern

**Key Components:**
```go
type CommitPlanService struct {
    plans  map[dt.DirPath]*gompkg.CommitPlan // One instance per repo
    ctx    context.Context
    logger *slog.Logger
}

func (s *CommitPlanService) GetOrLoad(repoRoot, args) (*gompkg.CommitPlan, error)
func (s *CommitPlanService) Save(repoRoot, modulePath, showAlert) tea.Cmd
```

**Architecture Changes:**
- AppModel removed `commitPlan` field, added `commitPlans *CommitPlanService`
- AppDrillDownContext changed from `CommitPlan *gompkg.CommitPlan` to `CommitPlans *CommitPlanService`
- All viewers request CommitPlan from service, get same pointer
- Save operations look up plan by repoRoot from service

✅ **ModuleAtRoot Detection:**

**Files Modified:**
- `gommod/gomcfg/commit_plan_v1.go` - Added `ModuleAtRoot bool` field (not persisted)
- `gommod/gompkg/commit_plan.go` - Added `ModuleAtRoot bool` field

**Detection Logic:**
- Set during `loadFilesets()` when `go.mod` found at repo root
- Propagated from config to runtime layer in `ParseCommitPlan()`
- Used in `ToConfigV1()` to distinguish catch-all from root module

✅ **ToConfigV1() Fixes:**

**Files Modified:**
- `gommod/gompkg/plan_fileset.go` - Fixed prefix handling for root modules

**Changes:**
```go
// Before: modPath = fs.RelPath + "/" (became "/" for root)
// After:
var modPath dt.PathSegments
if fs.RelPath != "" {
    modPath = fs.RelPath + "/"  // "gommod/" for non-root
} else {
    modPath = ""                // "" for root (not "/")
}
```

```go
// Before: Always skipped RelPath == "" (caught both catch-all AND root module)
// After:
if !cp.ModuleAtRoot && fs.RelPath == "" {
    // Skip non-module fileset (catch-all for repos without root module)
    continue
}
```

✅ **Nested Module Filtering:**

**Files Modified:**
- `gommod/gomtui/file_intent_tree_model.go` - Enhanced `filterFilesByScope()`

**Features:**
- Builds list of nested module prefixes from Filesets
- Excludes files in nested modules when viewing parent
- Proper directory boundary checking (prevents "gommod" matching "gommod2")
- Example: Viewing "go-dt" excludes files in "dtx/" subdirectory

**Verification:**

✅ **Data Flow:**
1. User changes file intent in FileIntentUI
2. `m.commitPlan.SetFileIntent()` updates THE shared instance
3. User triggers save (Ctrl+S or auto-save)
4. `saveCommitPlanMsg` sent with repoRoot
5. AppModel calls `m.commitPlans.Save(repoRoot, ...)`
6. Service looks up THE instance by repoRoot
7. `ToConfigV1()` reads from `filesIntentMap`
8. Correct intents written to JSON

✅ **Testing:**
- Files persist with correct intents across save/reload cycles
- Root module files (go-dt) save correctly
- Nested module files (go-dt/dtx) save correctly
- No duplication in tree view (dtx shows as dtx/files, not dtx/dtx/files)

---

## Phase 2.6: Ignore/Exclude Intent Application ✅ COMPLETE

**Completed:** 2026-01-28

**Goal:** Allow users to apply ignore/exclude intents by writing to `.gitignore` and `.git/info/exclude` files, then remove applied files from the commit plan.

**Architecture Implemented:**

✅ **CommitPlan Refactoring (Major Performance/Simplicity Win):**

**Problem:** Dual-structure synchronization complexity
- `Filesets[].Intents[]` - array structure (mirrored JSON)
- `filesIntentMap` + `filesObjectMap` - maps (for performance)
- `SetFileIntent()` was 40+ lines of sync logic
- Lazy map initialization risks

**Solution:** Map-based single source of truth
- `Files map[dt.RelFilepath]*FileEntry` - single source of truth
- `FileEntry` struct holds file + intent + fileset assignment
- `Filesets[]*PlanFileset` - metadata only (no file lists)

**Files Modified:**
- `gommod/gompkg/commit_plan.go` - New FileEntry type, simplified methods
- `gommod/gompkg/plan_fileset.go` - Removed Intents field, simplified methods
- `gommod/gompkg/commit_plan_test.go` - Updated all tests
- `gommod/gomtui/file_intent_model.go` - Updated call sites
- `gommod/gompkg/apply_ignores.go` - Updated iteration pattern

**Key Changes:**
```go
// Before: 40+ lines with complex sync logic
func (cp *CommitPlan) SetFileIntent(fp dt.RelFilepath, newIntent gomion.FileIntent) {
    // Find fileset, remove from old intent group, add to new intent group
    // Multiple array scans, slice manipulation, sync bugs
}

// After: 5 lines - single map update
func (cp *CommitPlan) SetFileIntent(fp dt.RelFilepath, intent gomion.FileIntent) {
    if entry, ok := cp.Files[fp]; ok {
        entry.Intent = intent
    }
}
```

**Benefits Achieved:**
- ✅ Simplicity: Single source of truth, no sync bugs
- ✅ Performance: O(1) lookups, no array scanning
- ✅ Maintainability: Adding features just requires fields on FileEntry
- ✅ Testability: Easier to test - just check map state
- ✅ Scalability: Ready for per-file metadata (notes, AI tags, etc.)

✅ **Apply Ignore/Exclude Logic:**

**Files Created:**
- `gommod/gompkg/apply_ignores.go` - Core application logic

**Key Functions:**
```go
func ApplyIgnoreIntents(ctx, commitPlan, repoRoot) (ignoredFiles, excludedFiles, error)
- Collects files marked with ignore/exclude intents
- Writes patterns to .gitignore and .git/info/exclude
- Unstages files from git index
- Returns lists of applied files

func appendToGitignore(files, repoRoot) error
- Converts file paths to ignore patterns
- Handles duplicates
- Appends to .gitignore (creates if needed)

func appendToGitExclude(files, repoRoot) error
- Same as gitignore but for .git/info/exclude
- File always exists (created by git init)

func unstageFiles(ctx, repo, files) error
- Removes files from git staging area
- Uses gitutils.UnstageFiles()
```

**Pattern Conversion:**
- Files: exact path relative to repo root (e.g., `debug.log`)
- Directories: append trailing `/` (e.g., `build/`)
- Duplicate detection: checks existing patterns before appending

✅ **Confirmation Dialog Integration:**

**Files Modified:**
- `gommod/gomtui/file_intent_model.go` - Added confirmation workflow

**Keybinding:** Alt+A (apply ignore/exclude intents)

**User Flow:**
1. User presses Alt+A
2. System checks for ignore/exclude intent files
3. If none: Shows "No ignore/exclude intents to apply" alert
4. If found: Shows detailed confirmation modal with file lists:
   ```
   Apply ignore/exclude patterns?

   .gitignore (repo-wide):
     • debug.log
     • build/
     [Plus 3 more files]

   .git/info/exclude (local only):
     • .idea/

   [Yes] [No]
   ```
5. User confirms with Yes/No/Esc
6. System applies patterns, unstages files, removes from plan
7. Success alert: "Applied 3 ignore patterns, 1 exclude pattern"

**Modal Integration:**
- Reused teamodal component (already complete from Phase 2.6 Step 0)
- Yes/No confirmation with detailed file list
- ESC to cancel
- Tab to switch between buttons

✅ **Surgical Tree Node Removal (Major UX Win):**

**Problem:** Tree rebuild lost cursor position and expansion state

**Solution:** Surgical node removal with automatic focus management

**Files Modified:**
- `gommod/gomtui/file_intent_model.go` - Surgical removal implementation
- `gommod/gomtui/file_intent_tree_model.go` - Tree/SetFocusedNode methods

**Key Functions:**
```go
func (m FileIntentModel) removeDeletedFilesFromTree()
- Builds set of files still in plan
- Walks tree to collect nodes to remove
- Saves focused node before removal
- Finds safe fallback focus if current will be removed
- Removes nodes surgically
- Restores focus

func (m FileIntentModel) findSafeFocusNode(current, toRemove)
- Priority: next sibling → prev sibling → parent → any visible
- Ensures cursor always visible after removal

func (m FileIntentModel) removeNode(node)
- Removes node from parent by ID
- Recursively removes empty parent directories
- Clean automatic cleanup
```

**Focus Management:**
- Detects if focused node will be removed
- Finds safe fallback using smart priority
- Restores focus after removal
- Handles edge cases (all siblings removed, etc.)

**Benefits:**
- ✅ Preserves expansion state automatically (no save/restore needed)
- ✅ Preserves cursor position (or moves to nearest valid node)
- ✅ No metadata issues (existing nodes keep existing File objects)
- ✅ Faster (only touches affected nodes)
- ✅ Simpler (no complex state preservation)
- ✅ Better UX (tree feels like living data structure)

✅ **Intent Change Optimization:**

**Problem:** Changing intent (press 'i', 'o', 'c', 'x') unnecessarily rebuilt tree

**Solution:** Removed tree rebuild for intent changes

**Rationale:**
- Intent markers rendered dynamically via `IntentFunc` callback
- Tree structure unchanged (only display markers change)
- Automatic update on next render cycle
- No rebuild needed

**Result:**
- ✅ Cursor stays exactly where it was
- ✅ Zero latency for intent changes
- ✅ No flash/flicker from rebuild

**Files Modified:**
- `gommod/gomtui/file_intent_model.go` (removed `refreshIntentLayoutCmd()` call)

**Implementation Steps Completed:**

✅ **Step 1: Create Apply Logic** - `gompkg/apply_ignores.go` with full implementation
✅ **Step 2: Add Confirmation Dialog** - Alt+A keybinding with teamodal
✅ **Step 3: Update Tree After Apply** - Surgical node removal with focus management
✅ **Step 4: Update CommitPlan** - `removeAppliedFilesFromPlan()` deletes from Files map

**Testing Results:**

```bash
$ cd ~/Projects/gomion
$ make build
$ ./bin/gomion commit

# Mark files with 'i' (ignore) and 'x' (exclude) intents
# Press Alt+A
# Confirmation modal appears with file list
# Press Yes
# Files written to .gitignore and .git/info/exclude
# Files unstaged from git
# Files surgically removed from tree
# Cursor moves to nearest valid node
# Success alert shown
# Restart gomion - ignored files no longer appear
```

**Verification:**

✅ **Pattern Writing:**
- .gitignore updated with correct patterns
- .git/info/exclude updated with correct patterns
- No duplicates added
- Patterns work correctly (git ignores files)

✅ **Tree Updates:**
- Applied files disappear from tree immediately
- Cursor moves to logical next position
- Expansion state preserved for other nodes
- Empty parent directories cleaned up

✅ **State Persistence:**
- CommitPlan.Files map updated (files removed)
- commit-plan.json saved with updated state
- Restart gomion shows updated state

**Architecture Notes:**

**Future: Move to teagrid Library**
- Surgical node removal should be first-class teagrid feature
- `tree.RemoveNodes(predicate)` with automatic focus management
- Makes tree component more generally useful

**User Workflow Summary:**

1. Navigate tree, press 'i' on files to ignore (or 'x' to exclude)
2. Visual feedback: `debug.log [i]`, `.idea/ [x]`
3. Press Alt+A when ready
4. Review confirmation modal showing what will be applied
5. Confirm with Yes (or cancel with No/Esc)
6. System writes patterns, unstages files, removes from view
7. Success alert confirms operation
8. Continue working with commit intent files

**Recovery:**
- Users edit `.gitignore` or `.git/info/exclude` directly if needed
- Restart gomion to see updated file list

**Known Limitations:**

- Tree rebuild still used for refreshTreeMsg (when called explicitly)
  - Could be eliminated entirely with surgical add/remove operations
  - Not critical since apply ignores uses surgical removal

**Future Enhancements (See ROADMAP.md):**

- Two-pane text editor for .gitignore/.git/info/exclude
- Visual toggles for ignored files
- Undo/redo for pattern additions

---

## Phase 2.7: BubbleTea Help System & KeyRegistry ✅ COMPLETE

**Completed:** 2026-01-29

**Goal:** Replace verbose status bar with clean KeyRegistry-based help system and categorized help overlay

**Problem:**
- Status bar was verbose and hard to read (showed all keys)
- No comprehensive keyboard reference
- Help text duplicated across views
- No clean separation between key definition and presentation

**Solution:** KeyRegistry pattern with view-owned key bindings

**Files Created:**

1. **`gommod/teautils/` package** - Reusable key registry and rendering
   - `doterr.go` - Embedded error handling
   - `errors.go` - Sentinel errors (ErrEmptyKeyID, ErrKeyNotFound, etc.)
   - `key_identifier.go` - Validated dotted identifier type (e.g., "app.help", "file-intent.commit")
   - `key_registry.go` - Registry for managing key bindings with display metadata
   - `render_statusbar.go` - Styled status bar rendering (colored, minimal)
   - `render_help_visor.go` - Categorized help overlay (visor-up model from status bar)
   - `README.md` - Package documentation
   - `go.mod` - Module definition

2. **KeyMeta Structure:**
```go
type KeyMeta struct {
    ID             KeyIdentifier  // Unique identifier
    Binding        key.Binding    // Standard Bubble Tea binding
    StatusBar      bool           // Show in status bar?
    StatusBarLabel string         // Short label (e.g., "Menu", "Back")
    HelpModal      bool           // Show in help modal?
    Category       string         // Help modal category
    HelpText       string         // Extended description
}
```

**Files Modified:**

1. **`gommod/gomtui/ui_viewer.go`** - Added GetKeyBindings() to interface
```go
type UIViewer interface {
    // ... existing methods ...
    GetKeyBindings() []teautils.KeyMeta  // View-specific key bindings
}
```

2. **`gommod/gomtui/app_model.go`** - Integrated KeyRegistry
   - Added `keyRegistry *teautils.KeyRegistry` field
   - Added `showHelp bool` field (replaced old help system)
   - Removed `help help.Model` field
   - Added `registerAppKeysFirst()` - High-priority app keys (Help)
   - Added `registerAppKeysLast()` - Low-priority app keys (ForceQuit, Refresh)
   - Added `registerViewKeys()` - Merges app + view keys in correct order
   - Added `renderHelpOverlay()` - ANSI-safe overlay using teamodal pattern
   - ESC handler to close help overlay
   - Status bar rendering with leading space (starts at column 2)

3. **`gommod/gomtui/file_intent_model.go`** - Implements GetKeyBindings()
   - Returns 7 key bindings (tab, back, commit, omit, ignore, exclude, save)
   - Tab and Back marked for status bar (StatusBar: true)
   - All marked for help modal
   - Organized by category (Navigation, File Actions, Actions)

4. **`gommod/gomtui/commit_target_model.go`** - Implements GetKeyBindings()
   - Returns Select and Quit key bindings
   - Both marked for status bar
   - Added `appModel *AppModel` field to access Quit key

**Key Features Implemented:**

✅ **Clean Status Bar:**
- **Before:** `esc back to commit targets • tab switch pane • c mark for commit • o omit from commit • i add to .gitignore • x add to .git/info/exclude • ctrl+s save commit plan`
- **After:** ` [?] Menu  [tab] Switch pane  [esc] Back` (for FileIntent)
- **After:** ` [?] Menu  [enter] Select  [q] Quit` (for CommitTarget)
- Leading space starts at column 2 instead of column 1

✅ **Help Overlay (Press ?):**
```
┌─ Keyboard Shortcuts ─────────────────────┐
│ System                                     │
│   [?]        Toggle this help screen      │
│   [ctrl+c]   Force quit immediately       │
│   [ctrl+r]   Refresh cached data          │
│                                            │
│ Navigation                                 │
│   [esc]      Return to commit targets     │
│   [tab]      Switch between panes         │
│                                            │
│ File Actions                               │
│   [c]  Mark file for commit                │
│   [o]  Omit file from commit              │
│   [i]  Add to .gitignore                  │
│   [x]  Add to .git/info/exclude           │
│                                            │
│ Press [?] or [esc] to close               │
└────────────────────────────────────────────┘
```
- Grows upward from status bar (visor-up model)
- Bottom border overlaps with status bar (not visible)
- Anchored bottom-left (starts at column 5)
- Categorized by context
- ESC or ? to close

✅ **View-Owned Key Bindings:**
- Each UIViewer implements `GetKeyBindings()`
- Views define their own keys (separation of concerns)
- AppModel just merges app keys + view keys
- No switch statement or type checking needed

✅ **Proper Key Ordering:**
- High-priority app keys registered first (Help)
- View-specific keys registered second (Select, Tab, Back, etc.)
- Low-priority app keys registered last (Quit, ForceQuit, Refresh)
- Ensures logical status bar order: `?, <view-keys>, q`

✅ **Context-Aware Keys:**
- Quit only shows in CommitTarget view (top level)
- FileIntent shows Tab+Back (navigation within view)
- CommitTarget shows Select (drill down)
- Keys automatically update when drilling down/up

✅ **ANSI-Safe Rendering:**
- Uses `teamodal.OverlayModal()` pattern
- No manual string slicing (avoids ANSI corruption)
- Uses `ansi.Truncate()` and `ansi.TruncateLeft()` internally
- Proper handling of styled text with color codes

**Architecture Decisions:**

1. **Registry Pattern:**
   - Centralized registry in AppModel
   - Views register keys via GetKeyBindings()
   - Registry cleared and rebuilt when switching views
   - Single source of truth for key presentation

2. **Separation of Concerns:**
   - **Views** define key bindings (standard `key.Binding`)
   - **AppModel** controls presentation (StatusBar vs HelpModal)
   - **KeyRegistry** maps keys to display contexts
   - **teautils** provides rendering utilities

3. **Order Management:**
   - `registerAppKeysFirst()` - Help (shown before view keys)
   - `view.GetKeyBindings()` - View-specific keys
   - `registerAppKeysLast()` - Quit, ForceQuit, Refresh (shown after view keys)
   - Preserves insertion order via `dtx.OrderedMap`

4. **Global vs View Keys:**
   - **Global:** Help (?) - available in all views, shows current view's keys
   - **View-specific:** Everything else - only shown in relevant view
   - Quit moved from global to CommitTarget-only (only valid at top level)

**Implementation Details:**

**KeyRegistry Methods:**
```go
func (r *KeyRegistry) Register(meta KeyMeta) error
func (r *KeyRegistry) MustRegister(meta KeyMeta)
func (r *KeyRegistry) RegisterMany(metas []KeyMeta) error
func (r *KeyRegistry) MustRegisterMany(metas []KeyMeta)
func (r *KeyRegistry) Get(id KeyIdentifier) (*KeyMeta, error)
func (r *KeyRegistry) Clear()
func (r *KeyRegistry) ForStatusBar() []KeyMeta
func (r *KeyRegistry) ForHelpModal() []KeyMeta
func (r *KeyRegistry) ByCategory() map[string][]KeyMeta
```

**Status Bar Rendering:**
```go
func RenderStatusBar(keys []KeyMeta, style StatusBarStyle) string
func RenderStatusBarDefault(keys []KeyMeta) string
// Renders: " [?] Menu  [tab] Switch pane  [esc] Back"
// Leading space for column 2 start
```

**Help Visor Rendering:**
```go
func RenderHelpVisor(keysByCategory map[string][]KeyMeta, style HelpVisorStyle) string
func RenderHelpVisorDefault(keysByCategory map[string][]KeyMeta) string
// Renders categorized help with borders, no bottom border for visor effect
```

**Styling:**
- Status bar: Cyan bold keys `[?]`, gray labels
- Help visor: Purple title, cyan category headers, cyan bold keys, gray descriptions
- Customizable via functional options or style structs

**Testing Results:**

```bash
$ cd ~/Projects/gomion
$ make build
$ ./bin/gomion commit

# Status bar shows: " [?] Menu  [enter] Select  [q] Quit"
# Press ? → Help overlay appears with all shortcuts
# Press ESC → Help closes
# Press Enter on module → Drills to FileIntent
# Status bar updates: " [?] Menu  [tab] Switch pane  [esc] Back"
# Press ? → Help shows FileIntent shortcuts
# Press ESC to close help
# Press ESC to drill back up
# Status bar updates back to: " [?] Menu  [enter] Select  [q] Quit"
```

**Verification:**

✅ **Status Bar:**
- Clean and minimal (only essential keys)
- Correct keys for each view
- Proper ordering (?, view keys, q)
- Leading space (starts at column 2)

✅ **Help Overlay:**
- Shows all shortcuts organized by category
- Correct category order (System, Navigation, File Actions, Actions)
- ESC and ? both close the overlay
- Visor-up positioning (grows from status bar)
- Bottom border hidden (overlaps with status bar)

✅ **View Switching:**
- Keys update when drilling down/up
- Each view shows only its relevant keys
- Quit only appears in CommitTarget (top level)
- No stale keys from previous view

✅ **ANSI Rendering:**
- No literal escape codes displayed
- Colors render correctly
- Overlay positioning works properly
- No corruption from string slicing

**Benefits Achieved:**

✅ **Better UX:**
- Status bar readable at a glance
- Full help available on demand
- Context-appropriate shortcuts shown

✅ **Better Architecture:**
- Views own their key definitions
- No centralized switch statement
- Easy to add new views
- Ecosystem compatible (standard `key.Binding`)

✅ **Maintainable:**
- Single source of truth for keys
- No duplication
- Clear separation of concerns
- Testable components

✅ **Extensible:**
- Easy to add new keys
- Easy to customize styling
- Easy to add new views
- Registry pattern scales well

**Design Patterns Established:**

1. **View-Owned Keys:** Each UIViewer defines its own keyboard shortcuts
2. **Registry Pattern:** Centralized registry for presentation control
3. **Order Preservation:** Using `dtx.OrderedMap` to maintain key order
4. **ANSI-Safe Overlays:** Using teamodal patterns for safe string composition
5. **Separation of Presentation:** Views define bindings, app controls display

**Future Enhancements:**

- Extract `teautils` as standalone `go-teautils` package
- Add search/filter to help overlay for large key lists
- Add keyboard shortcuts quick reference card
- Support for key chord bindings
- Customizable help categories per view

---

## Bottom Border Warning for Blocked Modules ✅ COMPLETE

**Completed:** 2026-02-05

**Goal:** Show warning in FileIntentUI bottom border when module has blocking dependencies.

**Implementation:**
- Added warning label to bottom border of tree when module is blocked
- Visual indicator: `╰──[⚠ HAS IN-FLUX DEPENDENCIES - VIEW ONLY]───────╯`
- Allows viewing and setting intents on any module (valuable for preparation)
- Clear text-based warning (not relying only on color for accessibility)

**Note:** Active Feedback (commit attempt dialog) not yet implemented - no logic exists to trigger commits from FileIntentUI yet. Will be added when commit execution is implemented.

---

## Commit Review UI: Foundation Infrastructure ✅ COMPLETE

**Completed:** 2026-02-07

**Goal:** Establish data structures, AI integration, rendering infrastructure, and keybinding definitions for the multi-commit line/block selection system in the Commit Review UI.

**Data Structures (Refactored to Change Blocks):**
- `ChangeBlockInfo.SavedGroupID` field stores group assignment (0=unassigned, 1-8)
- `FileBlockInfo` provides block-level assignment storage per file
- `CommitReview` with multiple `Take` objects
- `Take` with `CommitGroup` arrays containing `FileAssignment` with `BlockAssignment`
- Full persistence via `CommitReviewDataV1` JSON serialization with `BlockAssignmentV1`
- **NOTE**: Refactored from Git "hunks" to "Change Blocks" - a Change Block is ONLY additions or ONLY deletions, aligned with `SplitPaneRow.BlockIndex`

**AI Integration:**
- `RequestAIGrouping()` calls AI to suggest commit groups
- `ParseAIResponse()` extracts grouping from AI JSON
- Take creation with source tracking (User, AI, AIWithContext)
- All takes preserved in commit plan
- `SummarizeBlocks()` provides change summary for AI context

**Rendering Infrastructure:**
- Gutter rendering works in both `DiffPaneModel` and `SplitDiffPaneModel`
- `CommitGroupColors` array with 8 colors defined
- `updateGutterFromBlocks()` generates gutter chars/colors from block assignments
- `SetGutter()` method implemented in `SplitDiffPaneModel`
- Gutter uses `row.BlockIndex` to look up assignments (correct alignment with UI rows)

**Keybindings Defined:**
- `AssignGroup1-8` keys defined (keys 1-8)
- `Unassign` key defined (key 0)
- `CodeSelectUp/Down` defined (Shift+↑/↓)
- `groupIDFromKeyMsg()` extracts group ID from key press

---

## Commit Review UI Phase 1: Restore Gutter Rendering in Split Pane ✅ COMPLETE

**Completed:** 2026-02-07

**Goal:** Display commit group indicators (1-8) in colored gutter column on both left and right panes.

**Includes major architectural refactor from Git "hunks" to "Change Blocks":**
- Created `gompkg/file_block_info.go` with `ChangeBlockInfo`, `FileBlockInfo`, `LoadFileBlockInfo()`
- Updated config layer (`gomcfg/commit_review_v1.go`) to use `BlockAssignmentV1`
- Updated runtime layer (`gompkg/commit_review.go`) to use `BlockAssignment`
- Implemented `updateGutterFromBlocks()` using `row.BlockIndex` for correct alignment
- Added `SplitDiffPaneModel.RowCount()` and `Rows()` methods for gutter iteration
- Updated AI integration to use `FileBlockInfo` and `SummarizeBlocks()`

**Changes Completed:**

1. **Add gutter state to SplitDiffPaneModel** (split_diff_pane_model.go):
   ```go
   gutterChars  []rune            // One per row in m.rows
   gutterColors []lipgloss.Color  // One per row in m.rows
   ```

2. **Implement SetGutter()** (line 157):
   - Store chars and colors in model fields
   - Validate arrays match `len(m.rows)`

3. **Update renderPaneLine()** (lines 669-773):
   - Reserve 2 characters at start: `[gutter char][space]`
   - Apply gutter color to gutter char
   - Adjust content width calculation to account for gutter

4. **Update layout calculations** (line 50):
   ```go
   const gutterWidth = 2
   m.width = borderWidth + 2*splitContentWidth + gutterWidth*2
   ```

5. **Call updateGutterFromHunks()** after loading file:
   - Already implemented in `commit_review_model.go:888-921`
   - Already calls `m.splitPane.SetGutter()`, just needs implementation

**Visual Layout:**
```
[1][ ][line# ][content]  ║  [1][ ][line# ][content]
 ↑   ↑                        ↑   ↑
 |   margin                   |   margin
 gutter (colored)             gutter (colored)
```

---

## Commit Review UI Phase 2: Implement Line/Block Assignment ✅ COMPLETE

**Completed:** 2026-02-07

**Goal:** Allow users to assign selected lines or entire blocks to commit groups (1-8).

**Note:** Phase was reordered from original Phase 3 since assignment is more immediately useful than multi-select.

**Implementation Summary:**

1. **Added getter methods to SplitDiffPaneModel**:
   - `CursorIndex()` - returns current cursor row index
   - `GetBlockRange()` - returns start/end of block at cursor
   - `GetBlockIndexAtCursor()` - returns BlockIndex (1-based) at cursor

2. **Implemented assignLinesToGroup()** (commit_review_model.go):
   - Gets cursor position or selection range
   - Uses `row.BlockIndex` to find affected blocks (proper alignment with UI rows)
   - Updates `ChangeBlockInfo.SavedGroupID` for each affected block
   - Calls `updateGutterFromBlocks()` to refresh gutter display

3. **Keybinding flow**:
   - `handleCodePaneFocus()` checks for 1-8/0/u keys via `groupIDFromKeyMsg()`
   - When matched, calls `assignLinesToGroup(groupID)`
   - Gutter immediately updates to show colored number

**How to use:**
1. Press Tab to focus the code pane
2. Navigate to a change block (highlighted with dim cyan background)
3. Press 1-8 to assign that block to a commit group
4. Press 0 or u to unassign

**Remaining TODOs (carried forward):**
- Persistence of assignments back to commit-plan.json (currently in-memory only)
- `takeModified` flag for prompting save on exit
- Ctrl+1-8 for explicit block assignment (currently 1-8 already assigns the block under cursor)

---

## Commit Review UI Phase 3: Restore Multi-Select in Split Pane ✅ COMPLETE

**Completed:** 2026-02-07

**Goal:** Allow users to select ranges of lines using Shift+↑/↓ and block selection with Ctrl+A.

**Note:** Phase was reordered from original Phase 2 since assignment was more immediately useful.

**Implementation Summary:**

1. **Added selection state to SplitDiffPaneModel**:
   ```go
   selectionStart int  // -1 if no selection
   selectionEnd   int  // -1 if no selection
   lastSelectAction SelectAction  // Track Ctrl+A toggle state
   ```

2. **Implemented ExtendSelectionUp()**: Start or extend selection upward
3. **Implemented ExtendSelectionDown()**: Start or extend selection downward
4. **Implemented ClearSelection()**: Reset selection state
5. **Implemented GetSelectedLines()**: Return selection range
6. **Implemented SelectCurrentBlock()**: Select block at cursor using `getBlockRange()`
7. **Implemented SelectAllBlocks()**: Select all blocks with `BlockIndex > 0`
8. **Implemented Ctrl+A toggle logic**: Current block → all blocks → none
9. **Updated rendering to highlight selection**: Selection background color in `renderPaneLine()`
10. **Wired keybindings** in `commit_review_model.go`:
    ```go
    case key.Matches(msg, m.Keys.CodeSelectUp):
        m2.splitPane = m2.splitPane.ExtendSelectionUp()
    case key.Matches(msg, m.Keys.CodeSelectDown):
        m2.splitPane = m2.splitPane.ExtendSelectionDown()
    case key.Matches(msg, m.Keys.CodeSelectAll):  // Ctrl+A
        m2.splitPane = m2.splitPane.ToggleBlockSelection()
    ```

**Reference Implementation:** `diff_pane_model.go:189-249` (working selection methods).

---

## teamodal List Modal ✅ COMPLETE

**Completed:** 2026-02-07

**Goal:** Create a generic list modal component in `teamodal` for selecting from a list of items, to be used for Commit Alternative (Take) Management & Switching.

**Note:** Originally planned as Phase 6.2 "Generic Confirmation Modal" but evolved into a more capable List Modal component. The naming of "Takes" has been changed to "Commit Alternatives."

---

## Terminology Rename: Alternative → Batch ✅ COMPLETE

**Completed:** 2026-02-08

**Goal:** Rename "Alternative" to "Batch" throughout the codebase for clearer semantics.

**Files Renamed:**
- `commit_review_model.go` → `batch_assignment_model.go`
- `commit_review_keymap.go` → `batch_assignment_keymap.go`
- `commit_review_tree_model.go` → `batch_assignment_tree_model.go`
- `commit_review_node_data.go` → `batch_assignment_node_data.go`
- `commit_review_node_provider.go` → `batch_assignment_node_provider.go`
- `commit_review_tree_model_test.go` → `batch_assignment_tree_model_test.go`

**Type/Constant Renames:**
- `CommitAlternative` → `CommitBatch`
- `AlternativeSource` → `BatchSource`
- `ActiveAlternativeID` → `ActiveBatchID`
- `CRNode*` → `BANode*` (e.g., `CRNodeFile` → `BANodeFile`)
- `CommitReviewNodeData` → `BatchAssignmentNodeData`

**Domain Types Updated:**
- `gompkg/commit_review.go`: `CommitBatch`, `BatchSource`, batch management methods
- `gomcfg/commit_review_v1.go`: `BatchV1` for JSON persistence

---

## Block Assignment Keys (Ctrl+1-8) ✅ COMPLETE

**Completed:** 2026-02-08

**Goal:** Implement Ctrl+1-8 for explicit block assignment within change blocks.

**Implementation:**
- Added `AssignGroup1` through `AssignGroup8` key bindings (`ctrl+1` through `ctrl+8`)
- Added `Unassign` key binding (`ctrl+0` or `u`)
- `groupIDFromKeyMsg()` extracts group ID from key press
- `assignLinesToGroup()` handles the assignment logic:
  - If explicit selection (Shift+arrow): assigns only selected lines
  - If no selection and block is unassigned: assigns ALL lines in block
  - If no selection and block is already assigned: assigns only cursor line

**Files Modified:**
- `gommod/gomtui/batch_assignment_keymap.go` - Key bindings defined (lines 42-50, 166-202)
- `gommod/gomtui/batch_assignment_model.go` - Implementation (lines 649-737, 1080-1108)

---

## Bulk Assignment Keys (Ctrl+Shift+0/1) ✅ COMPLETE

**Completed:** 2026-02-08

**Goal:** Implement bulk assignment operations for clearing or setting all blocks.

**Implementation:**
- `Ctrl+Shift+0` - Clear all block assignments in current file
- `Ctrl+Shift+1` - Assign all blocks in current file to group 1
- Both trigger auto-save via `requestSaveCmd()`

**Key Methods:**
```go
func (m BatchAssignmentModel) clearAllAssignments() (BatchAssignmentModel, tea.Cmd)
func (m BatchAssignmentModel) assignAllToGroup(groupID int) (BatchAssignmentModel, tea.Cmd)
```

**Files Modified:**
- `gommod/gomtui/batch_assignment_keymap.go` - Key bindings (lines 53-54, 204-212)
- `gommod/gomtui/batch_assignment_model.go` - Implementation (lines 741-792)

**Note:** Alt+G modal sequence was NOT implemented - only direct Ctrl+Shift keybindings.

---

## Layout Toggle (Alt+t) ✅ COMPLETE

**Completed:** 2026-02-08

**Goal:** Replace confusing 3-pane individual toggles with simple 2-state round-robin toggle.

**Implementation:**
- Removed individual `TogglePane1`, `TogglePane2`, `TogglePane3` keys
- Added single `ToggleLayout` key bound to `alt+t`
- 2-state cycle:
  1. **Full view**: Tree + Split diff panes (default)
  2. **Code-only**: Split diff panes only (tree hidden)

**Focus Management:**
- When toggling to code-only while tree is focused, focus automatically moves to code pane

**Method:**
```go
func (m BatchAssignmentModel) toggleLayout() BatchAssignmentModel {
    m.showPane1 = !m.showPane1
    if !m.showPane1 && m.focusedPane == FocusTree {
        m.focusedPane = FocusCode
        m.splitPane = m.splitPane.Focus()
    }
    m = m.recalculateLayout()
    return m
}
```

**Files Modified:**
- `gommod/gomtui/batch_assignment_keymap.go` - Key binding (lines 69-72)
- `gommod/gomtui/batch_assignment_model.go` - Implementation (lines 559-572)

---

## Dynamic Breadcrumb for Active Batch ✅ COMPLETE

**Completed:** 2026-02-08

**Goal:** Update breadcrumbs to show the active batch label dynamically.

**Implementation:**
- Added `DynamicBreadcrumb` interface to `ui_viewer.go`
- `BatchAssignmentModel` implements `DynamicBreadcrumb`
- `ViewStack.Breadcrumbs()` checks for interface and calls `CurrentBreadcrumb()`

**Interface:**
```go
type DynamicBreadcrumb interface {
    CurrentBreadcrumb() string
}
```

**Method:**
```go
func (m BatchAssignmentModel) CurrentBreadcrumb() string {
    batch := m.review.ActiveBatch()
    if batch == nil {
        return "Batch Assignment"
    }
    return batch.Label
}
```

**Files Modified:**
- `gommod/gomtui/ui_viewer.go` - Interface definition
- `gommod/gomtui/view_stack.go` - Updated `Breadcrumbs()` to check interface
- `gommod/gomtui/batch_assignment_model.go` - Implementation (lines 118-129)

---

## Help Categories Consolidated ✅ COMPLETE

**Completed:** 2026-02-08

**Goal:** Reduce help visor size by consolidating from 5 categories to 3.

**Before:** Navigation, Tree, Code, Actions, System
**After:** Navigation, Actions, System

**Implementation:**
- `GetKeyBindings()` in `BatchAssignmentModel` uses only "Navigation" and "Actions" categories
- System keys (Help, ForceQuit, Refresh) handled by `AppModel`
- Tree and Code pane keys consolidated into Navigation

**Files Modified:**
- `gommod/gomtui/batch_assignment_model.go` - `GetKeyBindings()` method (lines 485-543)

---

## Batch Selector Modal ✅ COMPLETE

**Completed:** 2026-02-08

**Goal:** Allow users to switch between, rename, and delete commit batches via modal UI.

**Implementation:**
- Uses `teamodal.ListModel[BatchListItem]` component
- `Alt+a` opens batch selector modal

**Modal Features:**
- `↑`/`↓` - Navigate batches
- `Space` - Preview-select (switches batch, keeps modal open)
- `Enter` - Accept selection and close modal
- `n` - Create new batch
- `e` - Edit/rename batch label (inline)
- `d` - Delete batch (with validation)
- `Esc` - Close modal without changes

**Constraints:**
- Cannot delete active batch (shows "Cannot delete the [ACTIVE] selection")
- Cannot delete last batch (shows "Cannot delete the last batch")
- Deleted batches archived to `.git/info/gomion/archive.jsonl`

**Key Methods:**
```go
func (m BatchAssignmentModel) openBatchSelector() BatchAssignmentModel
func (m BatchAssignmentModel) switchToBatch(batchID int) (BatchAssignmentModel, tea.Cmd)
func (m BatchAssignmentModel) createNewBatch() (BatchAssignmentModel, tea.Cmd)
func (m BatchAssignmentModel) updateBatchLabel(batchID int, newLabel string) BatchAssignmentModel
func (m BatchAssignmentModel) deleteBatch(batchID int) (BatchAssignmentModel, tea.Cmd)
```

**Files Modified:**
- `gommod/gomtui/batch_assignment_model.go` - All modal handling and CRUD operations
- `gommod/gompkg/commit_review.go` - `ActiveBatch()`, `GetBatchByID()`, `RemoveBatch()`, `NextBatchID()`
- `gommod/gompkg/archive.go` - `ArchiveBatch()` for JSONL archiving

---

## Assignment Persistence & Auto-Save ✅ COMPLETE

**Completed:** 2026-02-08

**Goal:** Persist block group assignments to commit-plan.json with auto-save.

**Implementation:**
- `syncToBatch()` writes fileBlocks state back to active batch
- `requestSaveCmd()` triggers debounced save
- Changes persist across quit/restart

**Auto-Save Triggers:**
- Any line/block assignment (Ctrl+1-8 or direct 1-8)
- Bulk operations (Ctrl+Shift+0, Ctrl+Shift+1)
- Batch switching
- Batch creation/deletion

**Data Flow:**
1. User assigns lines to group
2. `assignLinesToGroup()` updates `FileBlockInfo.ChangeBlockInfo.LineGroupIDs`
3. `syncToBatch()` writes to `CommitBatch.Groups[].Assignments[]`
4. `requestSaveCmd()` triggers debounced save
5. JSON written to `.git/info/gomion/commit-plan.json`

**Files Modified:**
- `gommod/gomtui/batch_assignment_model.go` - `syncToBatch()`, `requestSaveCmd()`
- `gommod/gompkg/file_block_info.go` - Per-line assignment tracking

---

## Manual Testing Checklist ✅ COMPLETE

**Completed:** 2026-02-08

**Goal:** Create comprehensive checklist for manual verification of Gomion features.

**File Created:** `test/CHECKLIST.md`

**Coverage:**
1. Commit Target View - Navigation, display
2. File Intent View - Navigation, file operations, drill-down
3. Batch Assignment View - Layout, navigation, assignment, batch management, AI
4. Help System - Visor, status bar
5. System Keys - Global shortcuts, alerts
6. Edge Cases - Empty states, resize, large files, special characters
7. Persistence - Commit plan, archive

**Format:**
- Markdown checklist with `[ ]` items
- Organized by feature area
- Includes notes section for issues
- Version history table

---

## Loading Dialog for Commit Assignment Recommendations ✅ COMPLETE

**Completed:** 2026-02-13

**Goal:** Show visual feedback when user presses `a` to request AI recommendations.

**Implementation:**
- Added `isPreparing bool` state to `RecommendationModel`
- Added `PreparingOpen()` method that shows "Preparing..." dialog immediately
- Modal transitions to full recommendation view when `SetData()` called
- ESC key cancels the in-progress AI request

**Files Modified:**
- `gommod/gomtui/recommendation_modal.go` - Preparing state and rendering
- `gommod/gomtui/batch_assignment_model.go` - Show preparing dialog, handle cancel

---

## Tree UI State Persistence ✅ COMPLETE

**Completed:** 2026-02-13

**Goal:** Restore expanded/collapsed tree state across sessions.

**Implementation:**
- Added `TreeUIState` struct with `ExpandedNodes` map and `FocusedNodeID`
- `CaptureTreeState()` saves current tree state before save
- `RestoreTreeState()` applies saved state after tree rebuild
- Layout recalculated after restore to handle expanded width

**Files Modified:**
- `gommod/gomtui/batch_assignment_tree_model.go` - Capture/restore methods
- `gommod/gomtui/batch_assignment_model.go` - Hook into save/load lifecycle
- `gommod/gompkg/commit_review.go` - `TreeUIState` struct
- `gommod/gomcfg/commit_review_v1.go` - `TreeUIStateV1` for JSON persistence
- `gommod/gompkg/commit_review_parse.go` - Parse/serialize tree state

---

## Exit Confirmation Modal ✅ COMPLETE

**Completed:** 2026-02-13

**Goal:** Show confirmation when exiting with divergent file assignments.

**Implementation:**
- Uses `teamodal.ChoiceModel` for multi-option confirmation
- Options: "Reorg & exit", "Save & exit", "Cancel"
- Shown when pressing ESC with divergent assignments (files reassigned but not reorganized)

**Files Modified:**
- `gommod/gomtui/batch_assignment_model.go` - Modal integration
- `gommod/teamodal/` - ChoiceModel implementation (separate session)

---

## Phase 3: Verification Workflow ✅ COMPLETE (Items 1-3 of 4)

**Completed:** 2026-02-15

Items 1-3 from `PHASE3_PLAN.md` are complete. Item 4 (Commit Blocking Integration) is deferred until commit execution is implemented in the TUI.

**Note on Item 3 (AI Recommendation Warning):** Instead of gating the `a` key inside BatchAssignmentUI as originally planned, verification is gated at *entry* to BatchAssignmentUI from FileIntentUI. This is a better approach — it catches all actions in the view, not just AI requests. A persistent `[UNVERIFIED]` warning is shown if the user chooses "Continue anyway."

### Verification Gating with Checksum Persistence ✅ COMPLETE

**Goal:** Gate entry to BatchAssignmentUI (3rd level) based on verification status, with checksum-based staleness detection to invalidate verification when files change.

**Implementation Summary:**

1. **Verification State Persistence:**
   - Added `VerificationState` field to runtime `CommitPlan` struct
   - Updated `ParseCommitPlan` to preserve verification state from config
   - Updated `ToConfigV1` to include verification state when creating config
   - Saves verification result with SHA256 hash of commit file paths

2. **Gate Entry to BatchAssignmentUI:**
   - `r` key in FileIntentUI checks verification before drilling down
   - Shows warning modal (ChoiceModel) when verification missing/stale/failed
   - Modal options: "Continue anyway", "Run verification", "Cancel"
   - `IsVerified` flag tracks verification status on DrillDownMsg

3. **"[UNVERIFIED]" Warning Indicator:**
   - Displayed on bottom border of BatchAssignmentUI tree pane
   - Only shows when entered without valid verification
   - Uses `VerifiedStateUpdater` interface to update cached viewer state

4. **"Continue to review" After Verification:**
   - Verification modal shows "[enter] Continue  [esc] Stay" when passed
   - Enter continues directly to BatchAssignmentUI
   - ESC closes modal and stays in FileIntentUI

5. **Checksum-Based Staleness Detection:**
   - Hash computed from files marked with CommitIntent
   - Stored in `VerificationStateV1.FilesHash`
   - Verification invalidated when file set changes

**Files Modified:**
- `gommod/gompkg/commit_plan.go` - Added VerificationState field
- `gommod/gomtui/app_model.go` - Save verification state, handle verifyContinueToReviewMsg
- `gommod/gomtui/ui_viewer.go` - Added VerifiedStateUpdater interface, IsVerified field
- `gommod/gomtui/batch_assignment_model.go` - isVerified field, SetVerified method
- `gommod/gomtui/verification_modal.go` - Simplified key handling, styled help text
- `gommod/gomtui/verification_messages.go` - Added verifyContinueToReviewMsg
- `gommod/gomtui/file_intent_model.go` - Updated DrillDownMsg to use IsVerified

**Dead Code Removed:**
- Removed `VerificationWarningModel` (~330 lines)
- Removed duplicate bubbleup alert in verifyCompleteMsg handler
- Removed unused message types

**Bug Fixes:**
- Fixed verification state saved to wrong repo (now uses moduleInfo.RepoRoot)
- Fixed double-ESC required to close verification modal
- Fixed cached viewer not updating verification state

---

## Phase 6 Partial: AI Workflow Foundation ✅ COMPLETE

**Completed:** 2026-02-13

**Goal:** AI-powered commit grouping suggestions via the batch assignment workflow.

**Items Completed:**

1. **Unassigned block state preservation** — `LoadFileBlockInfo()` correctly sets `GroupID=0` when no saved assignment exists, preserving unassigned state through save/load cycles.

2. **AI request flow** — Full pipeline implemented:
   - User presses `a` for "Ask AI"
   - `requestRecommendation()` calls AI for grouping suggestions
   - `RecommendationToBatch()` creates a new `CommitBatch` from AI response
   - New batch added to `review.Batches[]` and tracked via `lastRecommendationBatchID`
   - Tree and gutters refresh to show assignments

**Remaining Phase 6 items** (tracked in TODO.md):
- Start batches with NO assignments (currently pre-assigns to group 1)
- Status bar guidance messages based on assignment state

---

## Bug Fixes (2026-02-13)

### Auto-Expand Single Commit Group
- When only one commit group exists, tree now auto-expands to show files
- Previously all groups started collapsed

### AI Recommendation "a" Key Fix
- Now checks ANY batch for recommendations, not just active batch
- Added `getLatestRecommendationBatch()` helper method
- Prevents unnecessary AI calls when recommendations already exist

### Tree Width on Reload Fix
- Layout now recalculates AFTER restoring tree state
- Fixed wrapped file names when tree was expanded on restore

### Default Group Name
- Changed from "Changes" to "All Files" for clearer semantics

### Claude CLI Non-Interactive Mode
- Added `--permission-mode dontAsk` flag to prevent hanging on permission prompts
- Captures stderr for better error messages when CLI fails
- Increased timeout to 3x provider setting (default 180s)

---

## teastatus Package & Status Bar Retrofit (2026-02-15)

### Overview

Created `gommod/teastatus/` — a generic, reusable Bubble Tea status bar component with:
- **Left side**: dynamically visible `[key] label` menu items
- **Right side**: zero or more text indicators with configurable separators

Retrofitted all three gomion UIs (CommitTarget, FileIntent, BatchAssignment) to use it, replacing the `teautils.RenderStatusBar*` system.

**Key design boundary**: `teastatus` is a generic Bubble Tea component with NO knowledge of gomion. All dynamic behavior (which menu items to show, what indicators to display) is the caller's responsibility.

### New Package: `gommod/teastatus/`

No separate `go.mod` — sub-package of `gommod`, same as `teadd`, `teadep`, `teagrid`.

**Files created (7)**:

1. **`doterr.go`** — Embedded error handling (copied from `teadd/doterr.go`, package name changed)
2. **`errors.go`** — Sentinel errors: `ErrStatusBar`, `ErrInvalidWidth`
3. **`types.go`** — Core types:
   - `MenuItem` — key/label/binding for left-side menu items
   - `NewMenuItemFromBinding()` — creates MenuItem from `key.Binding`
   - `StatusIndicator` — text/style for right-side indicators
   - `NewStatusIndicator()`, `WithStyle()` — indicator constructors
   - `SeparatorKind` — `PipeSeparator`, `SpaceSeparator`, `BracketSeparator`
4. **`styles.go`** — `Styles` struct with `DefaultStyles()` matching existing cyan/gray scheme
5. **`messages.go`** — `SetMenuItemsMsg`, `SetIndicatorsMsg` tea.Msg types (future flexibility)
6. **`model.go`** — Core `tea.Model`:
   - `New()`, `WithStyles()`, `SetSize()`, `SetMenuItems()`, `SetIndicators()`
   - `Init()`, `Update()`, `View()` — standard Bubble Tea interface
   - `View()` renders left menu + gap fill + right indicators using `ansi.StringWidth()`
7. **`render.go`** — Pure rendering helpers:
   - `renderMenuItems()`, `buildMenuString()` — left side
   - `renderIndicators()`, `renderSeparatedIndicators()`, `renderBracketIndicators()` — right side
   - `indicatorStyle()` — uses type assertion for `lipgloss.NoColor` check
   - `formatKey()` — converts raw key names to display names

### UIViewer Interface Changes

**File**: `gommod/gomtui/ui_viewer.go`

Added two new methods to the `UIViewer` interface:

```go
StatusMenuItems() []teastatus.MenuItem
StatusIndicators() []teastatus.StatusIndicator
```

**Why separate from `GetKeyBindings()`?**
- `GetKeyBindings()` is called once at view-switch time to populate the help visor registry
- `StatusMenuItems()` is called every render cycle for dynamic visibility
- These are orthogonal concerns (help visor = static categories, status bar = dynamic flat list)

### UI Implementations

**CommitTargetModel** (`commit_target_model.go`):
- `StatusMenuItems()` — returns Select, Quit
- `StatusIndicators()` — returns nil (no indicators needed)

**FileIntentModel** (`file_intent_model.go`):
- `StatusMenuItems()` — returns Switch pane, Back, Review, Verify
- `StatusIndicators()` — returns "DEPS IN-FLUX" (yellow) when `m.hasDependencies` is true

**BatchAssignmentModel** (`batch_assignment_model.go`):
- `StatusMenuItems()` — returns Back, Focus, Layout, Recs, conditionally Reorg (only when `m.hasDivergentAssignments()`), Batch
- `StatusIndicators()` — returns batch count and "Unverified" (red) when applicable

### AppModel Integration

**File**: `gommod/gomtui/app_model.go`

1. Added `statusBar teastatus.Model` field
2. Initialized in `NewAppModel()`: `statusBar: teastatus.New()`
3. Width propagation in `WindowSizeMsg` handler: `m.statusBar = m.statusBar.SetSize(msg.Width)`
4. Replaced `View()` rendering from:
   ```go
   statusBar := " " + teautils.RenderStatusBarDefault(m.keyRegistry.ForStatusBar())
   ```
   to:
   ```go
   m.statusBar = m.statusBar.SetMenuItems(m.buildStatusBarMenuItems()).
       SetIndicators(m.buildStatusBarIndicators())
   statusBarStr := " " + m.statusBar.View()
   ```
5. Added `buildStatusBarMenuItems()` — prepends app-level `[?] Menu`, then appends current view's items
6. Added `buildStatusBarIndicators()` — delegates to current view's `StatusIndicators()`

### Deprecations

**File**: `gommod/teautils/render_statusbar.go`

Added `// Deprecated:` comments to:
- `StatusBarStyle` type
- `DefaultStatusBarStyle()` function
- `RenderStatusBar()` function
- `RenderStatusBarDefault()` function

These are NOT deleted yet — they remain for backward compatibility until all references are removed.

### What Was NOT Changed

- **Help visor system** — `KeyRegistry`, `GetKeyBindings()`, `teautils.RenderHelpVisor*` all remain unchanged
- **Key bindings** — all existing keymaps untouched
- **Help overlay positioning** — lines 630-658 of `app_model.go` unchanged

### Technical Notes

- **lipgloss v1.1.0**: `NoColor` is a type (`NoColor{}`), not a value. Must use type assertion: `_, isNoColor := style.GetForeground().(lipgloss.NoColor)`
- **ANSI-aware width**: All width calculations use `ansi.StringWidth()`, never `len()`
- **Immutable struct pattern**: All Model methods return updated Model copies
- **No border**: `teastatus.Model` does not add its own border — parent decides

---

## Verification System Enhancement: Streaming, Status Bar, Re-view (2026-02-16)

### Overview

Enhanced the verification system with real-time streaming output, status bar indicators, and re-view capability. All 6 planned steps implemented.

### Step 1: Streaming Infrastructure in `goutils`

**Files Modified:**
- `gommod/goutils/verify_types.go` — Added `OnOutputLine func(toolName, line string)` callback to `VerifyArgs` and `ToolRunnerArgs`; replaced `DefaultTimeout` with `DefaultCLITimeout` (10min) and `DefaultTUITimeout` (24h)
- `gommod/goutils/verify.go` — Added `runCommandWithStreaming` helper using `cmd.StdoutPipe()` + `cmd.StderrPipe()` with `bufio.Scanner` goroutines; passes `OnOutputLine` through to tool runners
- `gommod/goutils/verify_vet.go` — Replaced `bytes.Buffer` + `cmd.Run()` with pipe+scanner via `runCommandWithStreaming`
- `gommod/goutils/verify_gotest.go` — Same pipe+scanner refactor
- `gommod/goutils/verify_lint.go` — Same pipe+scanner refactor

### Step 2: TUI Channel-Based Streaming

**Files Modified:**
- `gommod/gomtui/verification_messages.go` — Added `verifyOutputLineMsg`, `verifyToolDoneMsg`, `verifyChannelMsg` message types
- `gommod/gomtui/command_invoker.go` — Replaced `runVerifyCmd` with `startVerifyCmd` (launches goroutine, returns channel) + `listenVerifyCmd` (reads one message from channel)
- `gommod/gomtui/app_model.go` — Added `verifyCh <-chan tea.Msg` field; handles `verifyChannelMsg`, `verifyOutputLineMsg`, `verifyToolDoneMsg` with re-listen pattern

### Step 3: Modal Enhancement

**File Modified:** `gommod/gomtui/verification_modal.go`

- Added `outputLineCount`, `isExpanded`, `lastOutputLines` fields
- `AddOutputLine()` — increments counter, appends to buffer, scrolls viewport
- `ToggleExpand` key (`e`) — switches between compact (line counter) and expanded (full viewport) during execution
- `ShowLastOutput()` — reopens modal with preserved output and result
- `OutputLineCount()`, `HasLastResult()` accessors for status bar and Alt+v guard
- `Complete()` preserves `lastOutputLines` and `lastResult`

### Step 4: Status Bar Indicator

**File Modified:** `gommod/gomtui/app_model.go` — `buildStatusBarIndicators()`

App-level indicators injected before view indicators:
- `VERIFYING <n>` — yellow, bold — shown while running/backgrounded, `<n>` = line count
- `VERIFIED` — green, bold — shown after successful completion
- `VERIFY FAILED` — red, bold — shown after failure

Updates every render cycle automatically.

### Step 5: Re-view Last Verification (Alt+v)

**Files Modified:**
- `gommod/gomtui/app_keymap.go` — Added `ViewVerification` key binding (`alt+v`)
- `gommod/gomtui/app_model.go` — Handles Alt+v: if `m.verifyModal.HasLastResult()`, calls `ShowLastOutput()` to reopen modal with last verification output

Registered in help system with category "Actions".

### Step 6: CLI `--verbose` Flag

**File Modified:** `gommod/gomcmds/verify_cmd.go`

- Added `--verbose`/`-v` flag to `verifyOpts`
- When enabled, `OnOutputLine` prints `[toolName] line` to stdout in real time
- CLI uses `DefaultCLITimeout` (10min) as fallback; TUI uses `DefaultTUITimeout` (24h)

### Behavioral Summary

- **TUI always streams** — `OnOutputLine` always set in `startVerifyCmd`, no flag needed
- **CLI requires `--verbose`** — streaming output only when `-v` flag is passed
- **Compact mode** (default while running) — shows "Processing output... (47 lines)"
- **Expanded mode** — press `e` while running to see full scrolling viewport
- **Background mode** — press `b` to close modal, status bar shows `VERIFYING <n>`
- **Re-view** — press `Alt+v` from any view to reopen last verification output

---

## Replace Directive Management, Push Workflow, and Dependency Cascade - COMPLETE

Implementation of 9 tasks across 5 phases:

### Phase 1: Replace Directive Classification & Management

- **RPC** — Replace classification in `goutils/replace.go`: `ReplaceKind` type, `ClassifyReplace()`, `ClassifyReplaces()`, `ExternalReplaces()`, `IntraRepoReplaces()`, `isLocalPath()`, `isUnderDir()`. Tests in `replace_test.go`.
- **RPM** — Replace manipulation API in `gompkg/replace_management.go`: `ReplaceBackup`, `SaveAndRemoveExternalReplaces()`, `RestoreGoMod()`, `FindExternalReplaces()`. Full-file backup strategy. Key discovery: `modfile.ParseLax` silently drops local-path replace directives — must use `modfile.Parse`. Tests in `replace_management_test.go`.
- **RPC-CFG** — Config additions in `gomcfg/repo_config_v1.go`: `AutoRemoveExternalReplaces`, `AutoPushAfterCommit`, `AutoPushAfterTag` fields. `SaveRepoConfigV1()` function.

### Phase 2: Verification Flow with Replace Handling

- **VRF** — Replace handling wired into verification: `replace_confirm_modal.go`, `replace_confirm_messages.go`. Modified `app_model.go` with multi-step message chain: `verifyStartMsg` → `checkExternalReplacesBeforeVerify` → confirmation modal → `replaceRemovedMsg` → verification. Restore on failure/cancel.
- **VRF-EXIT** — Restore replaces on all exit paths: quit, drill-up, cancel, verification failure. `restoreAllReplaceBackups()` called from `tea.Quit` and `DrillUpMsg` handlers.

### Phase 3: Post-Commit Push Workflow

- **PSH-CMT** — Push offer after commit: `push_modal.go`, `push_messages.go`. `PushModal` with three modes (code/tags/all). Git push methods added to `gitutils/repo.go`: `Push()`, `PushTags()`, `PushAll()`. Wired into `app_model.go` and `batch_assignment_model.go`.

### Phase 4: Post-Tag Push Workflow

- **PSH-TAG** — Push offer after tagging: Reused `PushModal` with tag-specific modes. Wired into `tagging_model.go` (emits `tagPushOfferMsg` after tag creation) and `app_model.go` (handles tag push messages).

### Phase 5: Dependency Cascade After Tag+Push

- **CSC** — Reverse dependency index: `Dependent` type and `Dependents()` method on `ModuleGraph` in `goutils/module_graph.go`. Tests in `module_graph_test.go`.
- **CSC-UI** — Cascade selection modal: `cascade_modal.go`, `cascade_messages.go`, `gompkg/dependency_cascade.go`. Business logic: `FindDependents()`, `ApplyCascadeUpdate()`, `ReadModulePath()`. Modal shows checkbox list of dependents with current→new version, Update/Skip buttons. Triggered after `tagPushCompleteMsg` in `app_model.go`.

### Key Files Created
- `goutils/replace.go` (extended), `goutils/replace_test.go`, `goutils/module_graph_test.go`
- `gompkg/replace_management.go`, `gompkg/replace_management_test.go`, `gompkg/dependency_cascade.go`
- `gomtui/replace_confirm_modal.go`, `gomtui/replace_confirm_messages.go`
- `gomtui/push_modal.go`, `gomtui/push_messages.go`
- `gomtui/cascade_modal.go`, `gomtui/cascade_messages.go`

---
