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

### 4. TUI Text Selection

Currently the TUI does not allow selecting text with the mouse for copying.

**Problem:**
- Users cannot copy error messages for googling
- Cannot copy file:line references for AI assistance
- Affects verification log viewer, diff pane, and other text displays

**Considerations:**
- Terminal capabilities vary (some support mouse selection, some don't)
- Bubble Tea captures mouse events which may interfere with native selection
- May need "selection mode" toggle or use terminal's native selection when available
- Alternative: keyboard-driven "copy line" or "copy error" commands

**Potential Solutions:**
1. Add `y` (yank) keybinding to copy current line/selection
2. Implement visual selection mode (vim-like)
3. Disable Bubble Tea mouse capture in specific contexts
4. Provide "export to clipboard" for specific content types

### 5. Undo System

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

### 6. Configurable Line Numbers in Diff Pane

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

### 7. Normalize UI Colors Across All Views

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

### 8. Phase 6 Remaining: Start Batches Unassigned

**Problem**: `NewCommitReviewWithFiles()` pre-assigns all files to group 1. The intended workflow is for files to start unassigned so the user presses "Ask AI" to get suggestions.

**Changes Needed**:
1. Create batch with NO assignments (all blocks unassigned, not pre-assigned to group 1)
2. Don't pre-assign files in `NewCommitReviewWithFiles()`

### 9. Phase 6 Remaining: Status Bar Guidance

**Problem**: No contextual guidance in the status bar based on assignment state.

**Changes Needed**:
- When all blocks unassigned: Show "Press 'a' to ask AI for commit grouping suggestions"
- After AI completes: Show "AI suggested N commits. Press 1-8 to refine"

### 10. Extract SplitDiffPaneModel into teadiff Package

**Problem**: The `SplitDiffPaneModel` in `gommod/gomtui/` is a reusable split-pane diff viewer component that could benefit other Bubble Tea applications. Currently it's tightly coupled to gomtui.

**Goal**: Extract into a standalone `teadiff` package in `go-tealeaves/teadiff/` for reuse.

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
1. Create `go-tealeaves/teadiff/` package
2. Move diff-related types and models
3. Add `Option` pattern for configuration
4. Define interface for alert/message delegation
5. Update gomtui to import from teadiff

**Why Post-MVP**:
- Works correctly as-is within gomtui
- Extraction is a refactoring effort, not new functionality
- Can be done incrementally after MVP

### 11. Linked Assignment for Replacement Blocks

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

### 12. Global Keymap "System" Menu Option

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

### 13. Fix bubble-table Left-Right Scrolling Cursor Loss

**Problem**: The left-right scrolling in `bubble-table` loses the cursor at times. We thought this was fixed previously but the issue has resurfaced.

**Possible Solution**: Write our own `teagrid` component (using "grid" as an alternative name meaning table) to replace `bubble-table` entirely, giving us full control over scrolling and cursor behavior.

**Why teagrid**:
- We already maintain a local fork of `bubble-table` at `../../go-pkgs/bubble-table`
- Continued patching of an upstream library has diminishing returns
- A purpose-built component can be designed around our exact scrolling and cursor needs
- "Grid" avoids name confusion with `bubble-table`

**Scope**:
- Investigate the current cursor loss conditions more thoroughly
- Decide: patch `bubble-table` fork again vs. build `teagrid` from scratch
- If building `teagrid`: define minimum feature set needed (cell cursor, horizontal scroll, column resize, row selection)

### 14. Commit Confirmation Modal UI Polish

**Problem**: The "Commit Changes" confirmation modal needs visual improvements for better readability and consistency.

**Changes Needed**:
1. **Title**: Change from "Commit Changes" to "Changes to Commit"
2. **Title color**: Use the "accent" color (BG:0/FG:46 green — same color used for key hints like `[f]` in modals)
3. **Body background**: Add a highlighted background to the body content area, similar to how the verification expand viewer highlights its output
4. **File count line**: Center the `<n> file(s) to commit` text, and highlight the `<n>` number in the accent color (FG:46)

**Reference**: See screenshot from 2026-02-22 showing current state.

**Why TODO**:
- Functional as-is, purely cosmetic
- Should be done as part of or after the color normalization effort (TODO #7)

### 15. Remove "enter" from Commit Successful Dialog Close Hint

**Problem**: The "Commit Successful" dialog shows `[enter/esc] Close` but should only show `[esc] Close` since enter is not needed as a dismiss key for an informational result dialog.

**Change**: Update the key hint from `[enter/esc]` to `[esc]`.

### 16. Make FileIntentUI Content Pane Useful and Attractive

**Problem**: When the FileIntentUI was created, no effort was put into making the right-side content pane useful or attractive. It needs attention to become a valuable part of the UI rather than wasted space.

**Potential Approach**: Extract a generic diff viewer from the existing `SplitDiffPaneModel` (related to TODO #10's teadiff extraction), then have each UI (FileIntentUI, BatchAssignmentUI) layer on its own view-specific requirements. The generic viewer would handle core diff display while each consumer adds its own context (e.g., FileIntentUI might show file preview/diff for the selected file, BatchAssignmentUI adds commit group gutter indicators).

**Not Yet Defined**: Specifics to be discussed when this is picked up — what content to show, how to present it, what interactions to support.

### 17. Structured Status Bar Menu System

**Problem**: The status bar menu items (e.g. `[?] Menu`, `[tab] Switch pane`, `[esc] Back`, `[r] Review`, `[v] Verify`) are currently composed and colored ad-hoc by each UI view. This means every UI bears the burden of ordering, formatting, and styling menu items, leading to inconsistencies like `[esc]` appearing in the middle instead of always being last.

**Goal**: Create a structured menu system where views declare their menu items declaratively, and a shared component handles ordering, formatting, and coloring consistently.

**Specific Issues**:
- `[esc]` should always be the last menu item (it's a "go back / dismiss" action), but currently appears in the middle in FileIntentUI
- Menu item ordering rules should be centralized (e.g., `[?]` first, navigation keys next, action keys, `[esc]` last)
- Styling/coloring of key hints should be consistent without each view reimplementing it

**Interim Rule** (until centralized system is built):
- Every `StatusMenuItems()` implementation MUST place `[esc] Back` as the **last** item in the returned slice — never first or in the middle.
- TaggingModel already follows this rule. FileIntentUI, CommitTargetUI, BatchAssignmentUI, and CommitMessageEditor need auditing.
- When the structured menu system is built, it should enforce this ordering automatically so individual views cannot get it wrong.

**Implementation Considerations**:
- Could extend `teastatus` or create a menu item ordering/rendering layer within it
- Views provide unordered menu items with metadata (key, label, category/priority)
- Renderer sorts and formats them according to consistent rules

### 18. Audit UI Names, Labels, and Keybindings

**Problem**: Some UI labels and keybindings need revisiting. For example, `[r] Review` in the FileIntentUI status bar — the label "Review" may not clearly convey what the action does, and the keybinding may not be the most intuitive choice.

**Goal**: Do a comprehensive review of all user-facing names, labels, and keyboard shortcuts across all views to ensure they are clear, consistent, and intuitive.

**Scope**:
- Status bar menu item labels (e.g., "Review" → TBD)
- View/mode names shown in breadcrumbs
- Modal titles and button labels
- Keybinding choices (are the keys intuitive for their actions?)
- Terminology consistency (do we use the same word for the same concept everywhere?)

### 19. Commit Group Node Text and Numbering

**Problem**: In the BatchAssignmentUI tree, commit group node text (e.g., "Update error definitions and doterr pattern") differs from the generated commit subject (e.g., "feat: Add func, method and error sentinels"). There is also no way to edit the node text in the tree.

**Changes Needed**:
1. **Use subject as node text**: The initial AI-generated "theme" can seed the node text, but once a commit subject is generated, the node text should update to match the subject
2. **Stable auto-numbering**: Nodes in the tree should be auto-numbered (1, 2, 3, ...). Numbers should be stable — already-numbered nodes keep their number even if earlier nodes are removed, allowing gaps (e.g., 1, 3, 4 if group 2 was deleted)
3. **AI prompt: conventional commit prefixes**: Modify the recommendation-generating prompt to ask the AI to assign a conventional commit prefix (feat, fix, refactor, docs, etc.) to each recommended group

**Open Questions**:
- When the user manually edits the subject, should the node text update to match?
- Should renumbering ever happen (e.g., a "compact numbers" action), or always preserve gaps?

### 20. Add Left Padding to Subject Text Input in Commit Message Editor

**Problem**: In the "Editing Commit Message" view, the subject text input has no left margin/padding, making the text feel cramped against the left border.

**Change**: Add 1 column of left padding to the subject text input.

### 21. Add [C] Commit Shortcut to Commit Message Editor and Rename Title

**Changes Needed**:
1. **Add `[C] Commit` menu item**: Pressing `c` in the commit message editor should save (equivalent to Ctrl+S) and then trigger the commit confirmation dialog — a shortcut to avoid save-then-exit-then-press-c
2. **Rename title**: Change "Editing Commit Message" to "Edit Commit Message" (drop the "-ing")

### 22. Standardize Keystroke Indicators to ProperCase

**Problem**: Keystroke indicators in the status bar are inconsistently cased. Currently: `[tab]`, `[ctrl+s]`, `[alt+c]`, `[esc]`, `[c]`. Should be: `[Tab]`, `[Ctrl+S]`, `[Alt+C]`, `[Esc]`, `[C]`.

**Changes Needed**:
1. **Standardize display**: All keystroke indicators should use ProperCase — `[Tab] Switch`, `[Ctrl+S] Save`, `[Alt+C] Clear`, `[Esc] Cancel`, `[C] Commit`, etc.
2. **Case-insensitive key handling**: Ensure both `c` and `Shift+C` trigger the same action for single-letter keys. This should be handled centrally (e.g., in the menu/status bar model's `Update()` method) so individual UIs don't each have to handle case variants themselves

### 23. Fix Subject Field Horizontal Scrolling on Overflow

**Problem**: When pasting or typing text that exceeds the subject field width, the cursor disappears off the right edge. The field does not scroll horizontally to keep the cursor visible.

**Expected Behavior**: The field should scroll to keep the cursor visible, showing the cursor position and as much trailing text as fits in the field width (similar to how a standard single-line text input works).

### 24. Polish Commit Prefix Dropdown in Commit Message Editor

**Problems**:
1. **No focus indicator**: When the prefix dropdown has focus, there is no visual cue distinguishing it from unfocused state. Options: reverse-highlight when focused, or auto-open the dropdown when it receives focus. TBD which is best.
2. **Excess whitespace after caret**: When a shorter prefix is selected (e.g., "refactor"), there is too much whitespace between the down-caret (▼) and the right edge of the prefix area. Should be only 1 column after the caret.
3. **Inconsistent caret position**: The caret appears 1 space after the prefix text, but its position varies with prefix length. Instead, the caret should be at a fixed position — placed so there is 1 column of whitespace between it and the longest prefix ("refactor"), keeping the layout stable regardless of which prefix is selected.

### 25. Handle Go Projects Without Git Repos on Startup

**Problem**: When `gomion commit` starts, it scans for project directories and writes "Git repository not found for ..." warnings directly to stdio for any Go project directories that lack a git repo. This produces noisy output and offers no way for the user to address or suppress the warnings.

**Changes Needed**:
1. **Notification method**: Decide how to surface these warnings — options include:
   - TUI notification/modal after startup (instead of raw stdio output)
   - Log file only (silent unless user checks logs)
   - Status bar indicator showing count of non-git projects
2. **Ignore list**: Allow users to suppress warnings for specific directories, similar to `.gitignore` functionality:
   - Config-based ignore list (e.g., in `~/.config/gomion/config.json`)
   - Pattern matching (glob patterns for directory paths)
   - Per-directory `.gomionignore` file (alternative approach)
3. **`git init` option**: Optionally offer to initialize a git repo for uninitialized directories:
   - Interactive prompt or modal in the TUI
   - Batch init option for multiple directories

**Open Questions**:
- Should the ignore mechanism be config-based, file-based (`.gomionignore`), or both?
- Should `git init` be offered automatically or only via an explicit command/action?
- Should ignored directories be completely hidden from gomion, or just suppress the warning?

**Why TODO**:
- Functional as-is (warnings are informational, not blocking)
- Requires design decisions about UX for notification and ignore mechanisms
- Should align with overall config strategy in gomcfg

## 26. teagrid: Hide cell cursor when grid has no rows

**Problem**: When a teagrid table has column headers but no data rows (e.g., the FileIntent right pane when a directory node is selected), the cell cursor is still rendered in an empty first row. This creates a visual artifact — a highlighted empty cell below the headers.

**Fix**: teagrid should suppress the cell cursor when there are no rows to display. The cursor should only appear when there is at least one data row.

**Package**: `go-tealeaves/teagrid`

**Why TODO**:
- Cosmetic issue, not a blocker
- Requires a change in the go-tealeaves dependency, not gomion itself

### 27. Auto-Sequenced Commit for Companion Modules

**Problem**: When committing grouped companion modules that require their anchor module, the user must manually sequence: commit+tag anchor → update companion requires → commit companion. This is tedious and error-prone.

**Goal**: Automate the sequencing so that when committing a group of related modules, the system handles the dependency-aware ordering automatically.

**How It Would Work**:
1. Detect that a companion module's go.mod requires its anchor module
2. Auto-sequence: commit+tag anchor first → update companion's require line to new anchor version → commit companion
3. The `RequireCheckResult` infrastructure (from the require version check feature) provides the foundation for detecting stale requires and applying updates

**Prerequisites**:
- Require version checking (REQCHK) must be complete (provides `CheckRequireVersions()` and `ApplyRequireUpdates()`)
- Tag+push workflow must be complete
- Cascade update workflow must be complete

**Why TODO**:
- Requires all prerequisite workflows to be stable
- Complex orchestration with multiple git operations
- The manual workflow works, just requires more user steps
