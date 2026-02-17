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

---

## Next Up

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


