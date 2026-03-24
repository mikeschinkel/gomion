# Plan: Gomion

## Mission

Gomion streamlines commit and release workflows for Go developers managing multiple interdependent modules across repos—whether working solo or on a team.

## Vision

A world where Go developers can build and maintain portfolios of truly reusable modules without the friction that currently pushes everyone toward monorepos and copy-paste.

---

## Current Focus

Completing the TUI commit workflow.

### Implementation Order

1. **go mod tidy integration** - Add to verification flow, understand failure modes
2. **Replace directive handling** - Save/remove/restore around commit, wraps tidy
3. **Confirmation dialog** - Choices modal: "Commit" / "Edit message" / "Cancel"
4. **git commit execution** - Actual commit of staged files
5. **Post-commit UI updates** - Notification + tree refresh

### Verification Flow

```
go mod tidy (with replace directives) → go vet → go test → lint
```

Tidy runs with replace directives present - validates go.mod/go.sum for local dev.

**Tidy is invisible**: If tidy modifies go.mod/go.sum, auto-include them in commit. User never thinks about tidy - Gomion handles it. Notify user ("go.mod/go.sum updated") but require no action.

### Commit Execution Flow

When user selects "[c] Commit":

1. **Pre-commit validation**
   - Verification must have passed (no bypass option - use git directly if needed)
   - Check file staleness (checksums vs verification timestamp)
   - Check repo state (no merge/rebase in progress)

2. **Replace directive handling**
   - Save current external `replace` directives
   - Remove external `replace` directives from go.mod
   - Run `go mod tidy` (resolves real versions, enforces leaf-first - fails if deps unpublished)
   - Commit
   - Restore `replace` directives

Note: `go mod tidy` runs twice - once during verification (local dev check), once during commit (real version resolution). Tidy is fast, redundancy is fine.

3. **Confirmation dialog**
   - Choices modal: "Commit" / "Edit message" / "Cancel"
   - Preview: title + 3 body lines + "... and N more lines"

4. **Post-commit**
   - Bubble-up notification (parallel with tree refresh)
   - Tree refreshes to show new state
   - Committed item removed from BatchAssignmentUI

### Remaining Work

See TODO.md for detailed items.

**Commit Blocking Integration**: The `VerificationWarningModel.OpenBlocking()` UI is ready but deferred until git commit execution is implemented.

### Commit Execution on "c" Key Press

#### Readiness Assessment

All prerequisites are in place:
- `gitutils.StageFiles(moduleDir, paths...)` - stages specific files
- `gitutils.Commit(moduleDir, message)` - executes git commit, returns output
- `gitutils.UnstageAll(moduleDir)` - unstages all (to prevent contamination)
- `teamodal.ChoiceModel` - multi-option dialog with hotkeys (for confirmation)
- `ExecuteCommitMsg{GroupID}` - already defined and emitted by CommitMessageEditor
- `CommitGroup.Assignments[].FilePath` - file paths for staging
- `MessageCandidate.Title` / `.Body` / `.FullMessage()` - commit message data
- `BatchAssignmentModel.repo.Root` - repo root path for git operations

#### UI Flow (3 Phases)

**Phase 1: Confirmation Dialog (ChoiceModel)**
When "c" pressed and conditions met (has message, group selected, not generating):
- **Title**: "Commit Changes"
- **Message**: Commit title, first 3 body lines (+ "N more lines"), file count
- **Options**: `[Commit]` `[Cancel]` (default focus on Commit)
- Commit hotkey: `c`, Cancel: Esc

**Phase 2: Committing + Result (single CommitResultModal)**
On selecting "Commit":
- CommitResultModal opens in **Committing** state — centered "Committing..." text
- Git operations execute as `tea.Cmd`: UnstageAll → StageFiles → Commit
- On completion, modal transitions to **Result** state (commit is sub-second, so "Committing..." flashes briefly)

**Phase 3: Result Display (CommitResultModal in result state)**
Inspired by verification modal — styled output area with distinct background:
- **Success**: Title "Commit Successful", output area shows commit hash, file count, raw git output
- **Error**: Title "Commit Failed", output area shows exact raw error text from git (not sanitized)
- Output area has distinct background color to differentiate from dialog chrome
- Supports viewport scrolling if output is long
- Dismiss with ESC or Enter

#### Design Decisions

**D1: ChoiceSelectedMsg Disambiguation**
`ChoiceSelectedMsg` has no source ID. `BatchAssignmentModel` already uses `ChoiceModel` for exit confirmation.
Solution: Use `commitFlowState` flag. When `commitFlowConfirm` → route to commit handler. When `commitFlowIdle` (default) → route to exit handler.
The result modal is a custom type emitting its own `commitResultClosedMsg`, so no disambiguation needed there.

**D2: CommitResultModal — New Custom Modal in gomtui**
Not in teamodal (commit-specific). Two states:
- **Committing**: Centered "Committing..." with border (simple, like ProgressModal)
- **Result**: Title + styled output viewport + key hints (ESC/Enter to close)
Uses `bubbles/viewport` for scrollable output. Output area styled with distinct background via lipgloss.

**D3: File Staging**
Stage ONLY the specific files in `CommitGroup.Assignments`. UnstageAll first to prevent contamination from manually staged files. File paths are `dt.RelFilepath` relative to repo root, matching what `git add` expects when `cmd.Dir = repo.Root`.

**D4: Post-Commit Behavior**
After successful commit and result modal dismissal:
- Remove committed group from active batch
- Rebuild tree view
- Reset selection to first available node
- Save updated review state

#### Implementation Steps

**Step 1: New file: `commit_result_modal.go`**

Create `gommod/gomtui/commit_result_modal.go` with `CommitResultModal`:

```go
type commitResultState int
const (
    commitResultCommitting commitResultState = iota
    commitResultSuccess
    commitResultError
)

type CommitResultModal struct {
    Keys CommitResultKeyMap  // ESC/Enter to close, scroll keys

    state        commitResultState
    isOpen       bool
    title        string          // "Committing..." / "Commit Successful" / "Commit Failed"
    output       string          // Raw git output or error text
    viewport     viewport.Model  // Scrollable output area
    screenWidth  int
    screenHeight int

    // Styles
    borderStyle     lipgloss.Style
    titleStyle      lipgloss.Style
    outputBgStyle   lipgloss.Style  // Distinct background for output area
}
```

Key methods:
- `NewCommitResultModal(args)` — constructor
- `Open() CommitResultModal` — opens in Committing state
- `Complete(title, output string) CommitResultModal` — transitions to success state
- `Fail(output string) CommitResultModal` — transitions to error state
- `Update(msg) (CommitResultModal, tea.Cmd)` — handles ESC/Enter/scroll keys
- `View() string` — renders based on state
- `OverlayModal(background) string` — overlay rendering
- `Close() CommitResultModal` — closes modal
- `IsOpen() bool`
- `SetSize(w, h int) CommitResultModal`

Emits: `commitResultClosedMsg{}` when dismissed.

Key rendering details:
- **Committing state**: Centered "Committing..." in bordered box (similar to ProgressModal)
- **Result state**: Title at top, viewport in middle with output background style, key hints at bottom
- Output area uses lipgloss style with distinct `Background()` color (e.g., dark gray `#1a1a2e` or similar)
- Viewport supports up/down/pgup/pgdn scrolling

**Step 2: Add message types (`batch_assignment_messages.go`)**
```go
type commitCompleteMsg struct {
    groupID    int
    commitHash string
    fileCount  int
    title      string
    output     string  // raw git output
}

type commitErrorMsg struct {
    groupID int
    err     error
    output  string  // raw stderr/error output
}

type commitResultClosedMsg struct{}
```

**Step 3: Add state type and fields (`batch_assignment_model.go`)**

New type:
```go
type commitFlowState int
const (
    commitFlowIdle    commitFlowState = iota
    commitFlowConfirm                         // Confirmation ChoiceModel is open
    commitFlowCommit                          // CommitResultModal is open (committing or showing result)
)
```

New fields on `BatchAssignmentModel`:
```go
commitConfirmModal teamodal.ChoiceModel   // Confirmation dialog (Commit / Cancel)
commitResultModal  CommitResultModal          // Result modal (Committing... → Result)
commitFlowState    commitFlowState
commitGroupID      int                        // Group ID being committed
```

**Step 4: Initialize modals in `NewBatchAssignmentModel`**
Initialize both `commitConfirmModal` and `commitResultModal` with screen dimensions.
Add both to `WindowSizeMsg` handler.

**Step 5: New method: `showCommitConfirmation(groupID)`**
- Find group in active batch
- Get active message candidate (title, body)
- Build display: title + truncated body (3 lines max + "N more lines") + file count
- Create fresh `ChoiceModel` with Commit/Cancel options
- Open modal, set `commitFlowState = commitFlowConfirm`

**Step 6: New method: `startCommitExecution(groupID)`**
- Close confirmation modal
- Open `commitResultModal` in Committing state
- Set `commitFlowState = commitFlowCommit`
- Return `tea.Cmd` from `executeCommit(groupID)`

**Step 7: New method: `executeCommit(groupID) tea.Cmd`**
Runs in goroutine (via tea.Cmd):
1. Find group, get message and file paths (captured in closure)
2. `UnstageAll(repo.Root)` — clear pre-existing staged changes
3. `StageFiles(repo.Root, filePaths...)` — stage only this group's files
4. `Commit(repo.Root, fullMessage)` — execute commit
5. Parse commit hash from output
6. Return `commitCompleteMsg` (with raw output) or `commitErrorMsg` (with raw error)

**Step 8: New helper: `extractCommitHash(gitOutput) string`**
Parse `[branch shortHash]` from git commit output line format.

**Step 9: New method: `removeCommittedGroup(groupID)`**
- Remove group from active batch's Groups slice
- Rebuild tree
- Reset selection state
- Navigate to first available node

**Step 10: Update key handler (line ~820-825)**
Replace TODO:
```go
case key.Matches(msg, m.Keys.Commit):
    if m.showMessageEditor && m.selectedGroupID > 0 && m.messageEditor.hasMessage() {
        if !m.messageGenerationInProgress {
            m, cmd = m.showCommitConfirmation(m.selectedGroupID)
            cmds = appendCmd(cmds, cmd)
        }
    }
```

**Step 11: Update `ExecuteCommitMsg` handler (line ~528-532)**
Replace TODO with call to `showCommitConfirmation(msg.GroupID)`.

**Step 12: Update `ChoiceSelectedMsg` handler (line ~455-474)**
Add disambiguation: check `commitFlowState` first.
- `commitFlowConfirm` + `"commit"` → `startCommitExecution(m.commitGroupID)`
- `commitFlowConfirm` + `"cancel"` → reset state
- `commitFlowIdle` (default) → existing exit confirmation logic

**Step 13: Update `ChoiceCancelledMsg` handler**
Add disambiguation: if `commitFlowConfirm`, reset commit state.

**Step 14: Add `commitCompleteMsg` handler**
- Transition `commitResultModal` to success state with raw output

**Step 15: Add `commitErrorMsg` handler**
- Transition `commitResultModal` to error state with raw error text

**Step 16: Add `commitResultClosedMsg` handler**
- If last commit was successful: call `removeCommittedGroup`, save state
- Reset `commitFlowState = commitFlowIdle`

**Step 17: Add modal routing in Update()**
Before `exitConfirmModal.IsOpen()` check:
- If `commitConfirmModal.IsOpen()` → delegate to it
- If `commitResultModal.IsOpen()` → delegate to it

**Step 18: Add modal overlay in View()**
Before `exitConfirmModal.IsOpen()` check:
- If `commitResultModal.IsOpen()` → overlay it
- If `commitConfirmModal.IsOpen()` → overlay it

#### Files to Create
- `gommod/gomtui/commit_result_modal.go` — CommitResultModal (two-state: Committing → Result)

#### Files to Modify
- `gommod/gomtui/batch_assignment_model.go` — Core: fields, Update, View, new methods
- `gommod/gomtui/batch_assignment_messages.go` — New message types

#### Files Referenced (no changes)
- `gommod/gitutils/operations.go` — StageFiles, UnstageAll, Commit
- `gommod/teamodal/choice_model.go` — ChoiceModel API
- `gommod/gompkg/commit_review.go` — CommitGroup, FileAssignment, MessageCandidate
- `gommod/gomtui/verification_modal.go` — Reference for output viewport styling pattern

#### Verification
1. Build: `cd gommod && go build -o /dev/null ./gomtui/...`
2. Manual test: Run gomion commit, navigate to batch with commit messages, press "c"
3. Verify confirmation shows title/body preview/file count with Commit/Cancel buttons
4. Verify Cancel dismisses and returns to batch view
5. Verify Commit shows brief "Committing..." then transitions to result
6. Verify success result shows commit hash, file count, raw git output in styled area
7. Verify ESC/Enter dismisses result modal
8. Verify committed group is removed from tree after dismissal
9. Test error case: stage a file that doesn't exist to trigger git error, verify raw error shown

---

## Next Up

### 0. Companion Module Awareness — Remaining Issues

**Status**: Core implementation complete (all 3 phases from COMPANION_MODULE_PLAN.md). Dirty detection, `[c] Companions` choice modal, Enter routing, TaggingUI companion nodes, and `[h] Hide` toggle all work. See COMPANION_MODULE_PLAN.md for full design.

**Current routing behavior** (modified after initial implementation):
- Module dirty → Enter goes to FileIntentUI for the module
- Module clean + companions dirty → Enter goes to FileIntentUI with ALL dirty companion paths collected into `CompanionPaths []string` field on `DrillDownMsg`
- Module clean + companions clean → Enter goes to TaggingUI
- `[c] Companions` key → Opens vertical ChoiceModel to select a SINGLE companion, then drills to FileIntentUI with that one companion in `CompanionPaths`

#### Needs Visual Testing (implemented, not yet tested)

The following changes were implemented but not yet visually tested in a running TUI:

1. **Multi-companion Enter key**: Enter on a clean module with dirty companions now skips the companion selector modal and goes directly to FileIntent showing ALL dirty companions' files. Verify:
   - Select a clean module with dirty companions (e.g., `go-dt`), press Enter
   - FileIntent should show all dirty companions' files in the tree
   - Files from different companions (e.g., `dtx/test/`, `appinfo/test/`, `test/`) should all appear
   - `c` key should still open the companion selector for single-companion focus

2. **Multi-companion → BatchAssignment transition**: From multi-companion FileIntent, mark files as Commit, press Review. BatchAssignment should show the same files (no files "sneaking in").

3. **"Not Assigned" node assignment fix**: In BatchAssignment, pressing number keys (1-8, 0) on the "Not Assigned" node should do nothing. Previously it would assign all unassigned files to the pressed group number.

**Files changed:**
- `gommod/gomtui/ui_viewer.go` — `DrillDownMsg.CompanionPath string` → `CompanionPaths []string`
- `gommod/gomtui/commit_target_model.go` — Enter key, `handleCompanionSelected`, `HandleDrillDown`
- `gommod/gomtui/file_intent_model.go` — `CompanionPaths` field, `GetFileIntent`/`SetFileIntent` multi-companion bypass
- `gommod/gomtui/file_intent_tree_model.go` — `filterFilesByCompanions`, root name logic
- `gommod/gomtui/batch_assignment_model.go` — Removed `BANodeUnassigned` from allowed assignment node kinds

#### Issue A: Stale Batches in Companion BatchAssignmentUI

**Problem**: Companion modules share the same commit plan as their parent (keyed by `targetRepo.Root`). When a companion (e.g., `test/`) is selected, its BatchAssignmentUI shows stale batches from the parent module that were already committed/archived.

**Root cause**: `HandleDrillDown` calls `ctx.CommitPlans.GetOrLoad(targetRepo.Root, ...)` — companions in the same repo share the same commit plan, so the parent's batches are visible.

**Fix needed**: Companion modules need their own commit plan scope. The commit plan key should incorporate the companion path (e.g., `repoRoot::companionPath`) so companions don't load the parent's batches.

**Files likely affected:**
- `gommod/gomtui/commit_target_model.go` — `HandleDrillDown` commit plan loading
- `gommod/gompkg/commit_plan.go` — Scope commit plan loading by module/companion path
- `gommod/gomtui/batch_assignment_model.go` — May need scoping adjustments

#### Issue B: Ambiguous Breadcrumbs for Companions

**Problem**: When drilling into a companion module like `test/`, the breadcrumb shows just `test/` with no indication of which repo or parent module it belongs to. In a multi-repo workflow this is confusing.

**Fix needed:**
- Inner UIs (FileIntentUI, BatchAssignmentUI, etc.) should show the full module path in the breadcrumb
- Abbreviate the root repo to `<repo>.git` format (e.g., `go-dt.git`) so the breadcrumb reads like: `go-dt.git > test/ > Files to Commit`
- Companion breadcrumbs should include the parent context: `go-dt.git > test/ > Batch Assignment`

**Files likely affected:**
- `gommod/gomtui/ui_viewer.go` — Breadcrumb construction in `DrillDownMsg`
- `gommod/gomtui/app_model.go` — Breadcrumb rendering
- `gommod/gomtui/commit_target_model.go` — Breadcrumb text generation for drill-downs

See also TODO.md #2 (Breadcrumb Length and Clarity) for broader breadcrumb concerns.

#### Issue C: Deferred Items from COMPANION_MODULE_PLAN.md

The following items from the original plan were intentionally deferred:

1. **Root-as-companion**: Repos without a root module should treat the root as a companion (`/ (root)`). Root files can be tagged just like any module. Detection not yet implemented — address when a no-root-module repo is encountered.

2. **Companion group support in choice selector**: The `CompanionGroupV1` config schema exists in `gomcfg/repo_config_v1.go`, but the `[c] Companions` choice selector only shows individual dirty companions. It doesn't yet show groups from config (e.g., `/ + cmd/acme/`). The grouping UI for config management is deferred to ROADMAP.

3. **Companion grouping in tagging**: Groups should commit and tag as a single unit. Not yet wired up.

### 1. TaggingUI (4th View)

New view accessible from CommitTargetUI for version tagging workflow:
- Shows all commits since last published semver tag (on origin)
- Displays current tags, suggests next version
- Integrates go-nextver functionality for version suggestion
- Tag always points to HEAD (no commit selection needed)

### 2. CommitTargetUI State Expansion

CommitTargetUI becomes the "status dashboard" showing modules in all release states:

| State | Visible? | Available Actions |
|-------|----------|-------------------|
| Uncommitted changes | Yes | → FileIntentUI |
| Committed, untagged | Yes | → TaggingUI |
| Tagged, unpushed | Yes | → Push action |
| Tagged, pushed, unreleased | Yes | → ReleaseUI (if applicable) |
| Fully released | No | — |

Show unavailable actions greyed out with explanation on press (not hidden).

### 3. Version Cascade

After tag+push:
1. Update downstream go.mod files (`require` line only)
2. Those modules appear in CommitTargetUI as "has changes"
3. When each becomes leaf: `go mod tidy` → verify → commit

### 4. Breaking Change Detection

Port go-nextver functionality to enable version verdict:
- API diff using `golang.org/x/exp/apidiff`
- Test signal collection
- Verdict: Breaking / NonBreaking / Withheld

---

## Architecture Decisions

### precommit Package Dissolution

**Decision**: Dissolve `gommod/precommit/` - it doesn't fit naming conventions and is orchestration, not a cohesive domain.

**Redistribution**:

| Current | Moves To | Rationale |
|---------|----------|-----------|
| `FindBaselineTag()` | `gitutils` | Git operation |
| `ExportStagedFiles()` | `gitutils` | Git operation |
| Cached worktree logic | `gitutils` | Git operation |
| API diff logic | `goutils` | Go code analysis |
| Test signal collection | `goutils` | Go code analysis |
| AST diff | `goutils` | Go code analysis |
| `Analyze()` orchestration | `gompkg` | Gomion business rules |
| `computeOverallVerdict()` | `gompkg` | Gomion business rules |

**Rationale**: One package (`goutils`) with more files > multiple small packages. Package concerns (semver, naming, mental model) > file organization preferences.

### go-nextver Integration

**Source**: `~/Projects/go-cli/go-nextver`

**What to port to goutils**:
- `apidiffr/diff.go` → `goutils/api_diff.go` (API compatibility detection)
- `apidiffr/report.go` → `goutils/api_report.go` (APIReport types)
- `review/tests.go` → `goutils/test_signals.go` (test change detection)
- `modutils/versions.go` → already exists as `goutils/versions.go`

**Verdict unification**: Consolidate three different verdict enums into one (in `goutils` or `gomion`).

---

## Testing Requirements

### Verification Caching Tests

The verification caching system needs tests for:

1. **Cache hit with fresh files**
   - Run verification, confirm state saved
   - Request verification again, confirm cached result shown
   - Confirm "SUCCEEDED (cached)" status and "Re-verify" option

2. **Cache miss with stale files**
   - Run verification, confirm state saved
   - Modify a file marked for commit (change file intent)
   - Request verification, confirm fresh verification runs (hash mismatch)

3. **Re-verify functionality**
   - Show cached result, press "r" to re-verify
   - Confirm fresh verification runs

4. **go mod tidy integration**
   - Run verification on module with outdated go.mod/go.sum
   - Confirm tidy runs first (before vet/test/lint)
   - Confirm go.mod/go.sum auto-included if modified

### Test Location

Tests should be in `gommod/gomtui/` for TUI-specific behavior and `gommod/goutils/` for verification tool logic.

---

## Document Map

- **TODO.md** — Immediate work items for current focus
- **ROADMAP.md** — Future features and ideas
- **DONE.md** — Completed work (historical record)
- **adrs/** — Architecture Decision Records


