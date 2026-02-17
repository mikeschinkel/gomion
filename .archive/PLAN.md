# Gomion Implementation Plan

**Last Updated**: 2026-01-31

## Critical Constraints (MUST FOLLOW)

1. **All git operations in gitutils** - Never call git commands directly
2. **doterr error handling** - Each package has own `doterr.go`, use `NewErr()` with sentinels
3. **dt package for paths** - No `string(...)` casting, use `dt` methods directly instead
4. **ClearPath style** - Single return, `goto end`, no `else`
5. **Scalar types in gomcfg** - NO `time.Time`, `dt.DirPath` in config types (JSON only)
6. **Parse functions** - `gomcfg` → `gompkg` conversion with `Parse*()` validation
7. **GOEXPERIMENT=jsonv2** - Required for build
8. **State vs Cache** - Minimize caches, prefer state in `CommitPlan`

See `adrs/` directory for architecture decisions.

---

## NEXT: CommitReviewModel

A new TUI view for reviewing and organizing file changes into logical commits with AI assistance. Adds hunk-level granularity (split files across commits), multiple takes (user + AI grouping suggestions), and side-by-side diff display.

**Scope**: CommitReviewModel operates on a **single Go module** at a time, as specified by `CommitPlanV1.module_path`. All files shown are within that module.

### Navigation Flow

```
CommitTargetModel → FileIntentModel → CommitReviewModel (NEW)
                                              ↓
                                      Execute commits (TBD)
```

Entry: User presses key in FileIntentModel to enter commit review for the current module.

---

## 1. Unified Diff Format Adherence

**Critical Design Principle**: All hunk representation must adhere to Git's unified diff format for interoperability.

### Git Unified Diff Format

```diff
@@ -10,5 +10,7 @@
 context line
-removed line
+added line
 context line
```

The `@@` header defines a hunk:
- `-10,5` → old file: starts at line 10, spans 5 lines
- `+10,7` → new file: starts at line 10, spans 7 lines

### JSON Representation

Use Git's standard `@@` header format in config layer (not redundant parsed fields):

```json
{
  "file": "foo/bar.go",
  "checksum": "abc123def456...",
  "hunks": [
    {
      "header": "@@ -10,5 +10,7 @@",
      "checksum": "789abc012...",
      "group": 1
    }
  ]
}
```

- **Checksums**: SHA256 (implicit, no prefix needed)
- **File checksum**: Hash of entire file content - quick validity check
- **Hunk checksum**: Hash of the changed line content (`+`/`-` lines) - survives line number shifts

### Why This Matters

1. **Staging hunks** → Reconstruct valid unified diff for `git apply --cached`
2. **External tool interop** → Other tools can consume/produce our JSON
3. **Round-trip fidelity** → Parse from Git, store, reconstruct back to valid patch
4. **Line-precise splitting** → When splitting a hunk, must recalculate valid `@@` headers
5. **Session persistence** → Checksums detect if prior work is still valid

### Checksum Validation Workflow

On UI load:
1. Load saved assignments from JSON
2. Run `git diff` to get current hunks
3. For each saved file:
   - **File checksum matches** → All assignments valid, use as-is
   - **File changed, hunk checksum matches** → Content exists, may need to find new location
   - **Hunk checksum mismatch** → Content changed, invalidate assignment, notify user

This allows user's prior work to survive:
- Unrelated edits elsewhere in file
- Line number shifts from additions/deletions above
- Only invalidates when the actual assigned content changes

### Implementation Notes

- `gitutils/diff_parser.go` parses `git diff` output into `DiffHunk` structs
- Runtime layer stores parsed header values for manipulation
- Config layer stores `@@` header string (standard format)
- Checksums computed via SHA256 of content
- When staging, reconstruct patch file and pipe to `git apply --cached`
- Validate that reconstructed patches apply cleanly before committing

---

## 2. Data Model

### Config Layer (gomcfg/) - JSON Persistence

**IMPORTANT**: Commit review data is stored in the existing `commit-plan.json`, not a separate file.

**Extend existing type: `gommod/gomcfg/commit_plan_v1.go`**

Add these fields to `CommitPlanV1`:
```go
// New fields for commit review (optional, not present in basic file intent mode)
CommitReview *CommitReviewDataV1 `json:"commit_review,omitempty"`
```

**New types in: `gommod/gomcfg/commit_review_v1.go`**

| Type | Purpose |
|------|---------|
| `CommitReviewDataV1` | Takes[], active_take_id, view_mode (embedded in CommitPlanV1) |
| `TakeV1` | ID, source (user/ai/ai_context), context_prompt, label, commit_groups[], created_at |
| `GroupV1` | ID, name, message (draft), files[] |
| `FileAssignmentV1` | file, checksum (file-level), hunks[] |
| `HunkAssignmentV1` | header (`@@` string), checksum (content), group ID |

Storage: `.git/info/gomion/commit-plan.json` (single file for all commit planning state)

### Runtime Layer (gompkg/) - Domain Types

**File: `gommod/gompkg/commit_review.go`**

| Type | Purpose |
|------|---------|
| `CommitReview` | Runtime with dt.* types, index structures for fast lookup |
| `Take` | Source enum, Groups slice |
| `CommitGroup` | Assignments, computed FileCount/HunkCount |
| `HunkAssignment` | FilePath, HunkSpans, back-reference to Group |
| `FileHunkInfo` | Parsed diff hunks for a file |
| `DiffHunk` | OldStart/Count, NewStart/Count, Lines |

---

## 3. Tree Structure

**IMPORTANT**: CommitReviewModel operates on a **single Go module** at a time (specified by `CommitPlanV1.module_path`). All files shown are within that module. Tree shows files only - no child commit nodes. Commit assignments shown in code pane gutter.

### File-First View (default)
```
📁 gommod/
  📁 gomtui/
    📄 app_model.go
    📄 commit_review_model.go
  📁 gompkg/
    📄 commit_review.go
  📄 go.mod
```

Tree root shows the module directory name for context. All files are within the single module being reviewed.

### Commit-First View (toggle)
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

Files with split hunks appear as **separate node instances** under each commit group containing hunks from that file.

**Node Types:**
- `CommitReviewNodeData` - NodeKind (dir/file/commit-group), FilePath, optional GroupID
- `CommitReviewNodeProvider` - implements `bubbletree.NodeProvider[CommitReviewNodeData]`

---

## 4. Code Pane Gutter Indicators

Commit assignments shown via single-character gutter with colored reverse background, followed by one space before code.

### Multi-Commit Mode (2+ commit groups)
```
1 func foo() {
1     // added in commit 1
2     // added in commit 2
2     return nil
  }  // context, unchanged
```
- Each commit number (1, 2, 3...) has its own color with reverse background
- Unchanged/context lines: two spaces (no gutter char, no highlight)

### Single-Commit Mode (1 commit group)
```
c func foo() {
c     // added
c     // more added
c     return nil
  }  // context, unchanged
```
- "c" with single color reverse background for all committed lines
- Unchanged/context lines: two spaces (no gutter char, no highlight)

### Code Pane Selection
- `Tab` to focus code pane (from tree pane)
- `↑/↓` moves cursor (reverse video highlight on current line)
- `Shift+↑/↓` extends to multi-line selection
- `↑/↓` without Shift collapses selection to single line (macOS Finder behavior)
- Number keys `1/2/3...` assign selected line(s) to that commit group

---

## 5. Three-Pane Layout

```
┌─────────────┬──────────────────┬──────────────────┐
│ Tree Pane   │ Committed State  │ Current State    │
│ (files/     │ (syntax high-    │ (syntax high-    │
│  dirs)      │  lighted, shows  │  lighted, shows  │
│             │  last committed) │  working copy +  │
│             │                  │  gutter)         │
└─────────────┴──────────────────┴──────────────────┘
```

- Any pane toggleable via `Ctrl+1/2/3` (min 1 visible)
- `Tab` cycles focus: Tree (pane 1) ↔ Current State (pane 3)
- Pane 2 (Committed State) is reference-only, no selection needed

**Navigation behavior:**
- Select file in tree → code panes show that file
- Gutter in pane 3 shows commit assignments with colored indicators

---

## 6. Takes System

- **User takes** (1+): manual grouping by user
- **AI takes** (1+): generated via askai package
- Each take has: ID, Source, ContextPrompt (for AI), Label, CommitGroups
- User can:
  - Switch between takes freely
  - Ask AI for new suggestion (saves current as user take)
  - Ask AI with context: "try again but consider X"
  - All takes persist until that commit is executed

---

## 7. Files to Create/Modify

### New Files

| File | Purpose |
|------|---------|
| `gommod/gomcfg/commit_review_v1.go` | JSON types |
| `gommod/gompkg/commit_review.go` | Domain types, conversion |
| `gommod/gompkg/commit_review_ai.go` | AI prompt building, response parsing |
| `gommod/gitutils/diff_parser.go` | Parse unified diff into hunks |
| `gommod/gomtui/commit_review_model.go` | Main tea.Model, UIViewer impl |
| `gommod/gomtui/commit_review_keymap.go` | Key bindings |
| `gommod/gomtui/commit_review_tree_model.go` | Tree wrapper, view mode builders |
| `gommod/gomtui/commit_review_node_provider.go` | Node styling |
| `gommod/gomtui/diff_pane_model.go` | Code display with syntax highlighting |

### Modifications

| File | Change |
|------|--------|
| `gommod/gomtui/ui_viewer.go` | Add `CommitReviewUI UISelector` constant |
| `gommod/gomtui/file_intent_model.go` | Add HandleDrillDown for CommitReviewUI |

---

## 8. Parallel Work Streams

Each stream has its own detailed plan in the `plans/` directory.

| Stream | Plan File | Status | Dependencies |
|--------|-----------|--------|--------------|
| A | `plans/STREAM-A-DATA-MODEL.md` | Independent | None |
| B | `plans/STREAM-B-GIT-DIFF-PARSING.md` | Independent | None |
| C | `plans/STREAM-C-SYNTAX-HIGHLIGHTING.md` | Independent | None |
| D | `plans/STREAM-D-TREE-INFRASTRUCTURE.md` | Depends on A | Stream A |
| E | `plans/STREAM-E-MAIN-MODEL.md` | Depends on B, C, D | Streams B, C, D |
| F | `plans/STREAM-F-AI-INTEGRATION.md` | Depends on A | Stream A |

### Recommended Start Order

1. **Start immediately (parallel)**: Streams A, B, C
2. **After A completes**: Streams D, F
3. **After B, C, D complete**: Stream E

---

## 9. Key Bindings (Proposed)

### Global
| Key | Action |
|-----|--------|
| `Tab` | Cycle focus: Tree ↔ Code pane |
| `Ctrl+1/2/3` | Toggle pane 1/2/3 visibility |
| `t` | Toggle file-first / commit-first tree view |
| `n` | New commit group |
| `A` | Ask AI for grouping |
| `s` | Switch take |
| `Esc` | Exit to FileIntentModel |

### Tree Pane (when focused)
| Key | Action |
|-----|--------|
| `↑/↓` | Navigate files |
| `←/→` | Collapse/expand directories |
| `Enter` | Select file (show in code panes) |

### Code Pane (when focused)
| Key | Action |
|-----|--------|
| `↑/↓` | Move line cursor |
| `Shift+↑/↓` | Extend multi-line selection |
| `1/2/3...` | Assign selected line(s) to commit group N |
| `0` or `u` | Unassign selected line(s) |

---

## 10. Design Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| **Hunk format** | Git unified diff format | Ensures interop with Git and external tools. Round-trip fidelity. |
| **Selection granularity** | Always line-level | No separate modes. Git hunks are starting point; user can refine to any line boundary. |
| **Tree structure** | Files only, no child commit nodes | Simpler tree. Gutter in code pane shows assignments. |
| **Gutter indicators** | Colored reverse background | Numbers (1,2,3) for multi-commit, "c" for single-commit, space for unchanged. |
| **AI response format** | JSON structured | Only practical option for reliable parsing by Go code |
| **Commit group colors** | Fixed palette | Use consistent colors (similar to intent colors). Can revisit if users request. |

---

## 11. Verification

1. **Unit tests**: Data model serialization, diff parsing, tree building
2. **Manual testing**:
   - Enter CommitReviewModel from FileIntentModel
   - Toggle between file-first and commit-first views
   - Assign hunks to different commit groups
   - Request AI grouping, switch between takes
   - Exit and re-enter (state preserved)
   - Toggle panes on/off
3. **Integration**: Full flow from CommitTargetModel → FileIntentModel → CommitReviewModel → execute commit

---

## FUTURE: Later Phases

### Execute Commits (TBD)
- Stage hunks using `git apply --cached`
- Execute commits in dependency order
- Handle multi-commit workflows
- Cleanup after successful commits

### Post-MVP Enhancements
1. **Commit highlight mode**: Key to highlight one commit's lines while dimming others
2. **Unified diff view**: Toggle option (currently only side-by-side planned)
3. **In-pane editing**: Edit code directly in review pane (large scope, deferred)

---

## Build & Run

```bash
# Build
make build

# Run
./bin/gomion

# Test specific package
cd gommod/gompkg && GOEXPERIMENT=jsonv2 go test -v ./...
```

---

## Reference Documentation

- **plans/** - Stream-specific implementation plans
- **adrs/** - Architecture Decision Records
- **DONE.md** - Completed implementation details
- **ROADMAP.md** - Long-term vision and planned features
- **README.md** - Project overview
- **CLAUDE.md** - AI-assisted development guide
