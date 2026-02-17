# Stream D: Tree Infrastructure

**Status**: Depends on Stream A (Data Model)
**Dependencies**: Stream A must complete first (needs `CommitReview`, `Take`, `CommitGroup` types)

## Overview

Create the tree view component for file/directory navigation with support for two view modes:
- **File-First**: Browse files/directories, select file to see in code pane
- **Commit-First**: Browse by commit group, see which files belong to each

---

## Context

This is part of a larger CommitReviewModel UI. See `COMMIT_REVIEW_PLAN.md` for full context.

Key points:
- Tree shows files only - no child commit nodes under files
- Commit assignments are shown in the code pane gutter, not the tree
- Files with splits appear under multiple commit groups in commit-first view

---

## 1. Node Data Type

**File**: `gommod/gomtui/commit_review_node_data.go`

```go
type CommitReviewNodeKind int

const (
    CRNodeDirectory CommitReviewNodeKind = iota
    CRNodeFile
    CRNodeCommitGroup // Only used in commit-first view
)

// CommitReviewNodeData is the payload for tree nodes
type CommitReviewNodeData struct {
    Kind     CommitReviewNodeKind
    FilePath dt.RelFilepath      // For file/dir nodes
    GroupID  int                 // For commit group nodes (commit-first view)
    GroupName string             // For commit group nodes
}
```

---

## 2. Node Provider

**File**: `gommod/gomtui/commit_review_node_provider.go`

Implements `bubbletree.NodeProvider[CommitReviewNodeData]` for styling.

```go
type CommitReviewNodeProvider struct {
    review   *gompkg.CommitReview
    viewMode gompkg.ReviewViewMode
}

// Required interface methods:
func (p *CommitReviewNodeProvider) Text(node *bubbletree.Node[CommitReviewNodeData]) string
func (p *CommitReviewNodeProvider) Suffix(node *bubbletree.Node[CommitReviewNodeData]) string
func (p *CommitReviewNodeProvider) Style(node *bubbletree.Node[CommitReviewNodeData], tree *bubbletree.Tree[CommitReviewNodeData]) lipgloss.Style
func (p *CommitReviewNodeProvider) Icon(node *bubbletree.Node[CommitReviewNodeData]) string
func (p *CommitReviewNodeProvider) ExpanderControl(node *bubbletree.Node[CommitReviewNodeData]) bubbletree.ExpanderControl
func (p *CommitReviewNodeProvider) BranchStyle() bubbletree.BranchStyle
```

### Styling Notes

- **Directories**: Folder icon, expandable
- **Files**: File icon, selectable
- **Commit Groups** (commit-first view): Colored indicator matching commit group color
- **Focused node**: Reverse video

---

## 3. Tree Model

**File**: `gommod/gomtui/commit_review_tree_model.go`

```go
type CommitReviewTreeModel struct {
    model    bubbletree.Model[CommitReviewNodeData]
    viewMode gompkg.ReviewViewMode
    review   *gompkg.CommitReview
    Logger   *slog.Logger
}

// Constructor
func NewCommitReviewTreeModel(
    review *gompkg.CommitReview,
    files []dt.RelFilepath,
    height int,
    logger *slog.Logger,
) CommitReviewTreeModel

// View mode switching
func (m CommitReviewTreeModel) SetViewMode(mode gompkg.ReviewViewMode) CommitReviewTreeModel

// Get selected file
func (m CommitReviewTreeModel) SelectedFile() (dt.RelFilepath, bool)

// BubbleTea interface
func (m CommitReviewTreeModel) Update(msg tea.Msg) (CommitReviewTreeModel, tea.Cmd)
func (m CommitReviewTreeModel) View() string
```

### Tree Building

```go
// buildFileFirstTree creates tree with files/directories only
func (m CommitReviewTreeModel) buildFileFirstTree(files []dt.RelFilepath) []*bubbletree.Node[CommitReviewNodeData]

// buildCommitFirstTree creates tree grouped by commit
// Files with splits appear under multiple commit groups
func (m CommitReviewTreeModel) buildCommitFirstTree(take *gompkg.Take) []*bubbletree.Node[CommitReviewNodeData]
```

---

## 4. Tree Structures

**IMPORTANT**: CommitReviewModel operates on a **single Go module** at a time. All files shown are within the module specified by `CommitPlanV1.module_path`. The tree root displays the module directory name for context.

### File-First View
```
📁 gommod/
  📁 gomtui/
    📄 app_model.go
    📄 commit_review_model.go
  📁 gompkg/
    📄 commit_review.go
  📄 go.mod
```

All files are within the single module being reviewed (`gommod/` in this example).

### Commit-First View
```
[1] Add feature X
  📁 gommod/
    📁 gomtui/
      📄 app_model.go
      📄 commit_review_model.go
    📁 gompkg/
      📄 commit_review.go

[2] Fix bug Y
  📁 gommod/
    📁 gomtui/
      📄 commit_review_model.go  ← same file, split hunks (separate node instance)
    📁 gompkg/
      📄 types.go
    📄 go.mod
```

All files are within the single module. Files with split hunks appear as **separate node instances** under each commit group that contains hunks from that file.

---

## 5. Implementation Notes

**Single Module Scope**:
- Tree only displays files from the module specified in `CommitPlanV1.module_path`
- File paths are relative to the module root
- No cross-module files appear in the tree

**Split Hunks in Commit-First View**:
- Use **separate node instances** (not shared nodes with multiple parents)
- Each commit group builds its own subtree
- If a file has hunks in groups 1 and 2, create two distinct `Node` instances with the same `FilePath`
- Simpler architecture: tree remains a simple hierarchy, not a DAG

---

## 6. Unit Tests

**File**: `gommod/gomtui/commit_review_tree_model_test.go`

Test cases:
1. File-first tree builds correctly from file list
2. Commit-first tree groups files by commit group
3. Files with splits appear as separate instances in multiple groups (commit-first)
4. View mode switching rebuilds tree
5. Selected file returns correct path
6. Verify single-module scope (no cross-module files)

---

## 7. Files to Create

| File | Purpose |
|------|---------|
| `gommod/gomtui/commit_review_node_data.go` | Node data type |
| `gommod/gomtui/commit_review_node_provider.go` | Node styling |
| `gommod/gomtui/commit_review_tree_model.go` | Tree model wrapper |
| `gommod/gomtui/commit_review_tree_model_test.go` | Unit tests |

---

## 8. Verification

1. Build a tree from sample file list, verify structure
2. Test view mode switching
3. Run: `cd gommod && go test ./gomtui/... -v`

---

## 9. Additional Implementation Notes

- Follow existing patterns in `gommod/gomtui/file_intent_tree_model.go`
- Use `bubbletree.Model[CommitReviewNodeData]` as underlying tree
- Reuse `bubbletree.BuildFileTree` logic for file/directory structure
- Commit-first view needs to iterate `take.Groups` and collect files per group
- Each commit group builds its own independent subtree with separate node instances
