# TODO

## CommitTargetUI Architecture

### 1. Repo as Root of Dependency Tree

The CommitTargetUI currently treats everything as Go modules, and if I start `gomion commit` in a repo root that does not have a go.mod (as all go.mod files are in subdirectories) then gomion fails to load.

**Requirements:**
- It should load and its dependencies should be all of the modules found in the repo
- The repo itself should be the root of the CommitTargets tree
- **Open Question**: Should we insert a repo into the dependency tree above a Go module that is a dependency if that Go module is in a subdirectory of the repo?
  - The repo itself is not a proper dependency
  - But if we don't somehow surface it then users of this tool will never get an opportunity to commit the repo root unless they handle it manually
  - This needs more thought because maybe we surface the non-module files in a repo in some other way
  - **Minimally**: We definitely want a repo to be the root of the dependency tree

### 2. Breadcrumb Length and Clarity

Currently breadcrumbs could quickly get too long for a normal terminal window.

**Current State:**
- For its own repo, the breadcrumb for Gomion in the CommitTargetUI is `git@github.com:mikeschinkel/gomion.git`
- For FileIntentUI, breadcrumb might be `go-dt`

**Considerations:**
- When we drill down, maybe abbreviate breadcrumb to just `gomion`
- **OR** maybe the breadcrumb can be just `github.com:mikeschinkel/gomion` while it is represented as `git@github.com:mikeschinkel/gomion.git` in the dependency tree (to differentiate as a repo vs. a module)
- For FileIntentUI, breadcrumb should probably be either `github.com/mikeschinkel/go-dt` or `mikeschinkel/go-dt` because otherwise it is not completely clear
  - **OR** maybe the content area makes it clear?

**Decision Needed:**
Hash this out when ready to implement - consider:
- Terminal width constraints
- Clarity of what module/repo is being viewed
- Consistency between CommitTargetUI and FileIntentUI breadcrumbs
- Whether to use different representations in tree vs. breadcrumbs

### 3. Two-Pane Editor for Ignore Files

Users can mark files with ignore/exclude intents in FileIntentUI, which writes to `.gitignore` and `.git/info/exclude`. For recovery/editing, users currently must use their own text editor.

**Future Enhancement:**
- Add a simple two-pane text editor viewer in gomion
- Left pane: `.gitignore` (repo-wide, tracked in git)
- Right pane: `.git/info/exclude` (local-only, not tracked)
- Basic edit/save functionality

**Why Not MVP:**
- Users already have text editors
- Can edit these files outside gomion
- Nice-to-have for convenience, not essential

### 4. Undo System

**Problem**: Users may make mistakes when setting file intents (commit, omit, ignore, exclude). Currently no way to undo changes without manually editing commit-plan.json or restarting gomion.

**Solution**: Implement undo/redo system for intent changes.

**Scope**:
- Undo intent changes (c/o/i/x key presses)
- Undo apply ignore/exclude operations (restore files to tree, remove from .gitignore/.git/info/exclude)
- Redo previously undone actions
- Maintain undo stack per FileIntentUI session (cleared on drill-up)

**Key Design Decisions**:
- **Keybinding**: Ctrl+Z (undo), Ctrl+Shift+Z or Ctrl+Y (redo)
- **Stack limit**: 50 actions (prevent memory bloat)
- **What to track**: Intent changes, cascade operations (directory intent changes affecting children), apply ignore/exclude
- **What NOT to track**: Navigation, view changes, saves (these are side effects, not primary actions)

**Implementation**:
- Add undo stack to FileIntentModel
- Each action creates an UndoAction with:
  - Action type (SetIntent, ApplyIgnores, etc.)
  - Previous state (to restore)
  - Inverse operation (to undo)
- Undo applies inverse operation and pushes to redo stack
- Redo re-applies original operation and moves back to undo stack

**Future Considerations**:
- Persist undo stack to commit-plan.json for cross-session undo?
- Visual indicator showing "Undo available" in footer?
- Undo for commits (git reset --soft HEAD^) - probably too dangerous

### 5. Configurable Line Numbers in Diff Pane

**Problem**: The DiffPaneModel shows syntax-highlighted code with commit group indicators in the gutter. Users may want to see line numbers for reference when reviewing code.

**Solution**: Add configurable line numbers display in the diff pane.

**Configuration**:
- Add `ShowLineNumbers bool` field to `~/.config/gomion/config.json`
- Managed via gomcfg package
- Default: `false` (line numbers off)
- Persistent across sessions

**UI Design**:
```
Without line numbers (current):
┌─────────────────────────────────────┐
│1 func foo() {                       │
│1     // added in commit 1           │
│2     // added in commit 2           │
│  }                                  │
└─────────────────────────────────────┘

With line numbers enabled:
┌─────────────────────────────────────┐
│1   1 func foo() {                   │
│1   2     // added in commit 1       │
│2   3     // added in commit 2       │
│    4 }                              │
└─────────────────────────────────────┘
```

**Implementation Requirements**:
- Add `ShowLineNumbers bool` to config schema in gomcfg
- Pass config to DiffPaneModel
- Modify `renderLine()` to conditionally include line numbers
- Adjust gutter width calculation based on config
- Line numbers should be right-aligned with consistent width (e.g., 4-5 chars)
- Line numbers appear between commit group indicator and code

**Related**:
- Implemented in Stream C: Syntax Highlighting
- Gutter currently shows only commit group indicators ('1', '2', 'c', ' ')
- Selection/cursor highlighting uses reverse video including gutter

### 6. Normalize UI Colors Across All Views

**Problem**: Colors are currently defined ad-hoc in each UI component. Border colors, focus indicators, menu styling, and text colors may be inconsistent across CommitTargetUI, FileIntentUI, and BatchAssignmentUI.

**Goal**: After MVP functionality is complete, audit and normalize all colors for a cohesive visual experience.

**Areas to Audit**:
- **Border colors**: Selected/focused vs unfocused pane borders should use consistent colors across all views
- **Focus indicators**: Highlight color when pane/element is focused
- **Menu/modal styling**: Batch selector modal, help visor, confirmation dialogs
- **Tree node colors**: Directory, file, commit group indicators
- **Gutter colors**: Commit group 1-8 color palette
- **Status bar**: Key hint styling, separator colors
- **Alert/notification colors**: Success, error, info messages
- **Selection highlighting**: Cursor line, multi-line selection

**Implementation**:
1. Create `gommod/gomtui/colors.go` with centralized color constants
2. Define semantic color names (e.g., `FocusBorderColor`, `UnfocusedBorderColor`, `SelectionBgColor`)
3. Update all UI components to use these centralized constants
4. Consider adding light/dark theme support (future enhancement)

**Current Color Locations** (need consolidation):
- `gommod/gomtui/directory_styles.go` - Tree styling
- `gommod/gomtui/diff_pane_colors.go` - Diff pane colors
- `gommod/gomtui/batch_assignment_node_provider.go` - CommitGroupColor()
- `gommod/gomtui/rgb_color.go` - RGBColor type
- Various inline lipgloss.Color() calls throughout models

**Why Post-MVP**:
- Colors are functional, just inconsistent
- Functionality takes priority
- Easier to normalize once all UIs are complete and stable

### 7. Phase 6 Remaining: Start Batches Unassigned

**Problem**: `NewCommitReviewWithFiles()` pre-assigns all files to group 1. The intended workflow is for files to start unassigned so the user presses "Ask AI" to get suggestions.

**Changes Needed**:
1. Create batch with NO assignments (all blocks unassigned, not pre-assigned to group 1)
2. Don't pre-assign files in `NewCommitReviewWithFiles()`

### 8. Phase 6 Remaining: Status Bar Guidance

**Problem**: No contextual guidance in the status bar based on assignment state.

**Changes Needed**:
- When all blocks unassigned: Show "Press 'a' to ask AI for commit grouping suggestions"
- After AI completes: Show "AI suggested N commits. Press 1-8 to refine"

### 9. Extract SplitDiffPaneModel into bubblediff Package

**Problem**: The `SplitDiffPaneModel` in `gommod/gomtui/` is a reusable split-pane diff viewer component that could benefit other Bubble Tea applications. Currently it's tightly coupled to gomtui.

**Goal**: Extract into a standalone `bubblediff` package under `gommod/bubblediff/` for reuse.

**Current State**:
- `split_diff_pane_model.go` - Main model with left/right synchronized scrolling
- `diff_builder.go` - Builds diff rows from git changes
- `diff_pane_colors.go` - Color schemes for additions/deletions
- `dff_line.go` - Line types (TextLine, PlaceholderLine)

**Design Considerations**:
- **Alert handling**: Currently sends `onInfoMsg` to parent AppModel for display. Should support both:
  - Self-contained mode: Component handles its own alerts/status messages
  - Delegated mode: Component emits messages for parent to handle
- **Dependencies**: Minimize imports from gomtui-specific packages
- **Configuration**: Make colors, gutter width, line numbers configurable via options

**Implementation Steps**:
1. Create `gommod/bubblediff/` package
2. Move diff-related types and models
3. Add `Option` pattern for configuration
4. Define interface for alert/message delegation
5. Update gomtui to import from bubblediff

**Why Post-MVP**:
- Works correctly as-is within gomtui
- Extraction is a refactoring effort, not new functionality
- Can be done incrementally after MVP

### 10. Linked Assignment for Replacement Blocks

**Problem**: When a diff contains "replacement" changes (related additions and deletions that together represent modified code), full-block assignments (`Alt+1` through `Alt+8`) don't keep them in sync. The user must manually assign both the add block and the delete block to the same commit group, which is error-prone.

**Example**:
```diff
- old_function_name()    ← delete block
+ new_function_name()    ← add block
```
These are logically one change (a rename), but currently assigning the add block to commit 2 leaves the delete block assigned to commit 1 (or wherever it was).

**Potential Solutions**:

1. **Automatic linking**: When assigning a block, automatically assign its "partner" block (the corresponding add/delete on the same lines) to the same commit group.

2. **Prompt the user**: When assigning a block that has a partner, ask "Also assign the related [add/delete] block? (y/n)"

**Open Questions**:

- **UX tradeoff**: Is automatic assignment too inflexible? Is prompting too intrusive?
- **Partial overlaps**: What about asymmetric replacements?
  - 3 added lines replacing 4 deleted lines
  - 5 added lines replacing 2 deleted lines
  - Should we link ALL lines, or only the overlapping portion?
- **Detection logic**: How do we reliably identify which add/delete blocks are "partners"?
  - Same line range in old vs new?
  - Adjacent in the hunk?
  - Git's diff algorithm already groups them, but we'd need to preserve that relationship
- **Multiple partners**: Can a single add block have multiple delete "partners" or vice versa?

**Why TODO (not do-now)**:
- Requires design decisions about UX and behavior
- Edge cases need analysis before implementation
- Current behavior works, just requires user awareness

### 11. Global Keymap "System" Menu Option

**Problem**: Users cannot discover all available keyboard shortcuts. Many keys (like cmd+up/g for go-to-top, G for go-to-bottom) are undocumented and require users to guess or read source code.

**Solution**: Add a "System" menu option (accessible via `?` or similar) that displays all available keybindings for the current view.

**Implementation Considerations**:
- Modal overlay showing categorized keybindings
- Context-aware: show only keys relevant to current view/mode
- Categories: Navigation, Selection, Assignment, Scrolling, Actions
- Similar to help pages in vim (`:help`) or less (`h`)

**Why TODO**:
- UI works without it
- Requires comprehensive audit of all keybindings across views
- Nice-to-have for discoverability, not essential for MVP
