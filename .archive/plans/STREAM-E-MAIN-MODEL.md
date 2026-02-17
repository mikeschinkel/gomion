# Stream E: Main Model

**Status**: Depends on Streams B, C, D
**Dependencies**:
- Stream B (Git Diff Parsing) - for hunk data
- Stream C (Syntax Highlighting) - for code pane
- Stream D (Tree Infrastructure) - for tree pane

## Overview

Create the main `CommitReviewModel` that orchestrates the three-pane layout, handles navigation between panes, and manages commit assignments.

---

## Context

This is part of a larger CommitReviewModel UI. See `COMMIT_REVIEW_PLAN.md` for full context.

Layout:
```
┌─────────────┬──────────────────┬──────────────────┐
│ Tree Pane   │ Committed State  │ Current State    │
│ (pane 1)    │ (pane 2)         │ (pane 3)         │
└─────────────┴──────────────────┴──────────────────┘
```

- Tab cycles focus between pane 1 and pane 3
- Ctrl+1/2/3 toggles pane visibility
- Pane 3 has gutter for commit assignment

---

## 1. Key Bindings

**File**: `gommod/gomtui/commit_review_keymap.go`

```go
type CommitReviewKeyMap struct {
    // Global
    TogglePane1    key.Binding // Ctrl+1
    TogglePane2    key.Binding // Ctrl+2
    TogglePane3    key.Binding // Ctrl+3
    CycleFocus     key.Binding // Tab
    ToggleViewMode key.Binding // t
    NewGroup       key.Binding // n
    AskAI          key.Binding // A
    SwitchTake     key.Binding // s
    Exit           key.Binding // Esc

    // Tree pane
    TreeUp       key.Binding // ↑
    TreeDown     key.Binding // ↓
    TreeExpand   key.Binding // → or Enter
    TreeCollapse key.Binding // ←

    // Code pane
    CodeUp           key.Binding // ↑
    CodeDown         key.Binding // ↓
    CodeSelectUp     key.Binding // Shift+↑
    CodeSelectDown   key.Binding // Shift+↓
    AssignGroup1     key.Binding // 1
    AssignGroup2     key.Binding // 2
    AssignGroup3     key.Binding // 3
    // ... more as needed
    Unassign         key.Binding // 0 or u
}

func DefaultCommitReviewKeyMap() CommitReviewKeyMap
```

---

## 2. Main Model

**File**: `gommod/gomtui/commit_review_model.go`

```go
type FocusedPane int

const (
    FocusTree FocusedPane = iota
    FocusCode
)

type CommitReviewModel struct {
    // Dependencies
    Keys    CommitReviewKeyMap
    Logger  *slog.Logger
    context context.Context

    // Dimensions
    terminalWidth  int
    terminalHeight int

    // Pane visibility
    showPane1 bool // Tree
    showPane2 bool // Committed state
    showPane3 bool // Current state

    // Focus
    focusedPane FocusedPane

    // Child models
    treePane      CommitReviewTreeModel
    committedPane DiffPaneModel // Read-only, no gutter
    currentPane   DiffPaneModel // Editable gutter

    // Data
    review     *gompkg.CommitReview
    repo       *gitutils.Repo
    modulePath dt.RelDirPath
    fileHunks  map[dt.RelFilepath]*gompkg.FileHunkInfo

    // Current selection
    selectedFile dt.RelFilepath
}
```

### Constructor

```go
type CommitReviewModelArgs struct {
    Context    context.Context
    Logger     *slog.Logger
    Repo       *gitutils.Repo
    ModulePath dt.RelDirPath
    Review     *gompkg.CommitReview
    Width      int
    Height     int
}

func NewCommitReviewModel(args CommitReviewModelArgs) (CommitReviewModel, error)
```

### UIViewer Interface

Must implement `UIViewer` interface (see `gommod/gomtui/ui_viewer.go`):

```go
func (m CommitReviewModel) Init() tea.Cmd
func (m CommitReviewModel) Update(msg tea.Msg) (tea.Model, tea.Cmd)
func (m CommitReviewModel) View() string

func (m CommitReviewModel) OnEnter() tea.Cmd
func (m CommitReviewModel) OnExit() tea.Cmd
func (m CommitReviewModel) CanDrillDown() bool
func (m CommitReviewModel) CanDrillUp() bool
func (m CommitReviewModel) HandleDrillDown(msg DrillDownMsg, ctx AppDrillDownContext) (UIViewer, error)
func (m CommitReviewModel) CanView() bool
func (m CommitReviewModel) GetKeyBindings() []bubbleutils.KeyMeta
func (m CommitReviewModel) ContentHeight() int
func (m CommitReviewModel) ContentWidth() int
```

---

## 3. Key Behaviors

### Pane Toggle
```go
func (m CommitReviewModel) togglePane(pane int) CommitReviewModel {
    // Toggle visibility, ensure at least one pane visible
    // Recalculate pane widths
}
```

### Focus Cycling
```go
func (m CommitReviewModel) cycleFocus() CommitReviewModel {
    // Tab: Tree ↔ Code (skip pane 2)
    if m.focusedPane == FocusTree {
        m.focusedPane = FocusCode
    } else {
        m.focusedPane = FocusTree
    }
    return m
}
```

### File Selection
```go
func (m CommitReviewModel) selectFile(path dt.RelFilepath) CommitReviewModel {
    // Load file content into both code panes
    // Load hunk info
    // Update gutter based on assignments
}
```

### Line Assignment
```go
func (m CommitReviewModel) assignLinesToGroup(groupID int) CommitReviewModel {
    // Get selected lines from code pane
    // Find which hunks they belong to
    // Update assignments in current take
    // Update gutter display
}
```

---

## 4. Layout Calculation

```go
func (m CommitReviewModel) calculateLayout() (treeWidth, pane2Width, pane3Width int) {
    visiblePanes := 0
    if m.showPane1 { visiblePanes++ }
    if m.showPane2 { visiblePanes++ }
    if m.showPane3 { visiblePanes++ }

    // Tree pane: fixed width or percentage
    // Code panes: split remaining space
}
```

---

## 5. Add UISelector Constant

**File**: `gommod/gomtui/ui_viewer.go`

Add:
```go
const (
    CommitTargetUI UISelector = "commit-target"
    FileIntentUI   UISelector = "file-intent"
    CommitReviewUI UISelector = "commit-review"  // NEW
)
```

---

## 6. Navigation Integration

**File**: `gommod/gomtui/file_intent_model.go`

Add `HandleDrillDown` case for `CommitReviewUI`:

```go
func (m FileIntentModel) HandleDrillDown(msg DrillDownMsg, ctx AppDrillDownContext) (UIViewer, error) {
    switch msg.Selector {
    case CommitReviewUI:
        // Load or create CommitReview
        // Create CommitReviewModel
        // Return it
    }
}
```

---

## Files to Create/Modify

| File | Purpose |
|------|---------|
| `gommod/gomtui/commit_review_keymap.go` | Key bindings |
| `gommod/gomtui/commit_review_model.go` | Main model |
| `gommod/gomtui/ui_viewer.go` | Add UISelector constant |
| `gommod/gomtui/file_intent_model.go` | Add drill-down handler |

---

## Verification

1. Launch app, navigate to CommitReviewModel
2. Tab between tree and code pane
3. Ctrl+1/2/3 toggles panes
4. Select file in tree, verify code panes update
5. Select lines in code pane, assign to group, verify gutter updates
6. Esc exits back to FileIntentModel

---

## Notes for Implementation

- Follow existing pattern in `gommod/gomtui/file_intent_model.go`
- Load `CommitReview` from JSON on entry, save on exit
- Gutter updates should reflect current take's assignments
- When switching takes, rebuild gutter for all loaded files
- Consider debouncing file loading for large files
