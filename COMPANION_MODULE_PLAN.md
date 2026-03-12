# Plan: Companion Module Awareness in Commit & Tagging Workflows

## Context

In multi-module Go repos, "companion modules" (`test/`, `examples/`, `cmd/` subdirectories with their own `go.mod`) depend ON the main module but are not dependencies OF it. The dependency tree only shows dependency relationships, so companions never appear. Currently, `findSubmoduleDirs` discovers them and `StatusCounts` *excludes* them from dirty checks.

**Result**: A module like `go-dt/dtx` shows "All Committed" even when `dtx/test/go.mod` has changes. The drill-down routes to TaggingUI instead of FileIntentUI, making companion changes impossible to commit.

This pattern is pervasive: nearly all ~15 go-pkgs repos have `test/`, `examples/`, and sometimes `cmd/` companion modules.

Additionally, some repos have NO root module — the repo root contains files (README, CI configs, Makefiles) that aren't part of any Go module. The root itself is a companion-like entity that also needs to be committable and taggable.

**Goal**: Make companion module changes visible, committable, and taggable through the existing workflow, without restructuring the dependency tree.

---



## Design Decisions

These were settled during brainstorming and are **not open for re-discussion**:

### 1. "Companions Dirty" is Additive, Not Trinary

The companion status is an ADDITIONAL indicator alongside the existing module status. Both can be true simultaneously:
- Module: "Uncommitted changes" + Companions: "Dirty Companions: test/, cmd/acme/"
- Module: "All committed" + Companions: "Dirty Companions: test/"

### 2. Companion Navigation via `[c] Companions`

When companions are dirty, a `[c] Companions` status bar action appears. Pressing `c` opens a vertical ChoiceModel selector listing companions. Selecting one opens FileIntentUI scoped to that companion only.

The choice selector shows **both** groups (if configured) **and** individual paths, so the user can handle special cases by choosing an individual path even when a group exists.

### 3. FileIntentUI Scope

When entering FileIntentUI for a companion, only files belonging to that companion are shown. No mixing with parent module files.

### 4. Module Persistence

A module stays in the commit target list as long as ANY of its companions are dirty, even if the module itself is clean and tagged.

### 5. Tagging UI Shows All Modules/Companions

The tagging tree shows ALL modules and companions (not just those needing tagging). Entries that don't need tagging are shown collapsed. An optional `[h] Hide` menu toggles visibility of non-taggable entries.

### 6. Tagging Tree Node States

Each node in the tagging tree shows an indicator:
- **DIRTY** — has uncommitted changes, cannot be tagged
- **NOT-RELEASED** — committed but untagged, can be tagged
- **RELEASED** — already tagged, shown collapsed

### 7. Tagging Tree Ordering

Module first, then companions alphabetically.

### 8. Root-as-Companion

Repos without a root module treat the root as a companion (`/ (root)`). Root files can be tagged just like any module. They are not exempt from the tagging workflow.

### 9. Tag Convention

All companions use the same path-prefixed tag convention as Go submodules (e.g., `test/v0.1.0`, `cmd/acme/v0.2.0`). Root-level tags use bare versions (e.g., `v0.1.0`). Address edge cases later if they arise.

### 10. Companion Grouping

Some companions logically belong together (e.g., root files + `cmd/acme/`). Configuration supports grouping companions so they commit and tag as a single unit.

---

## Companion Grouping

### Configuration (`.gomion/config.json`)

```json
{
  "companion_groups": [
    {
      "paths": ["/", "cmd/acme/"],
      "tag_with": "cmd/acme"
    }
  ]
}
```

- `paths` — which companions are grouped (committed and tagged as one unit)
- `tag_with` — which path's tag prefix to use (`""` or `"/"` for root-level tags)
- **Default (no config)**: every companion is its own group — independent commit and tag

### Choice Selector Behavior

The `[c] Companions` selector shows:
1. **Groups** (if configured) — displayed as combined label, e.g., `/ + cmd/acme/`
2. **Individual paths** — always shown, even if part of a group, for special-case handling

Example with config above and three dirty companions:
```
Select companion:
  / + cmd/acme/        (group)
  / (root)             (individual)
  cmd/acme/            (individual)
  test/                (individual)
```

### Grouping UI

A UI for managing groups (creating/editing/deleting) is deferred to ROADMAP.md. For now, users edit `.gomion/config.json` manually.

---

## UI/UX Design

### Commit Target UI — Right Pane Status Section

When a module has dirty companions, the right pane shows an additional section:

```
Status
  ● Uncommitted changes        ← existing (when module itself is dirty)

Dirty Companions:               ← new section
  - test/
  - cmd/acme/
  - examples/basic/
```

Or for repos without a root module:

```
Dirty Companions:
  - / (root)
  - test/
```

The status bar shows `[c] Companions` when any companions are dirty.

### Commit Target UI — Status Indicator

The status indicator in the commit target list combines both states:
- Module dirty → "Uncommitted changes" (orange dot, existing behavior)
- Module clean, companions dirty → "Companions dirty" (orange dot)
- Module dirty AND companions dirty → "Uncommitted changes" (orange dot, takes precedence in indicator; companions listed in right pane)
- All clean → "All committed" / routes to TaggingUI (existing behavior)

### Companion Choice Selector

Triggered by `[c] Companions` status bar action. Uses a **vertical** ChoiceModel (requires adding orientation property to `go-tealeaves/teamodal/choice_model.go`).

Lists all dirty companions (and groups if configured). Selecting one opens FileIntentUI scoped to that companion/group.

### Tagging UI — Tree Structure

```
Assign Release Tag:
└▼ go-dt                           ← module (first, always)
   └▼ Next Tag — v0.5.1 or v0.6.0
      → [-] 3b7f46b chore: Update...
      → [-] a82593c fix: Changes...
      ...
└► test/                     DIRTY  ← companion, collapsed (dirty)
└▼ dtx                             ← companion (NOT-RELEASED, expanded)
   └▼ Next Tag — v0.2.1
      → [-] ...
└► examples/basic/        RELEASED  ← companion, collapsed (released)
```

- Module always first
- Companions alphabetical after module
- DIRTY/RELEASED shown as indicator, node collapsed
- NOT-RELEASED shown expanded with "Next Tag" and commits
- `[h] Hide` toggles visibility of RELEASED and DIRTY nodes
- Tagging actions (`[t] Create tag`) only available for NOT-RELEASED nodes

---

## Files to Modify

### Commit Workflow
1. `gommod/gomtui/commit_target_status.go` — data model + status detection
2. `gommod/gomtui/commit_target_model.go` — routing, cache, display, `[c] Companions` action
3. `gommod/gomtui/ui_viewer.go` — DrillDownMsg companion fields
4. `gommod/gomtui/file_intent_model.go` — companion scope args
5. `gommod/gomtui/file_intent_tree_model.go` — filterFilesByScope companion support

### Tagging Workflow
6. `gommod/gomtui/tagging_model.go` — companion nodes, indicators, `[h] Hide`
7. `gommod/gomtui/tagging_tree_model.go` — companion node provider
8. `gommod/gomtui/tagging_node_data.go` — companion node data types

### Vertical ChoiceModel
9. `go-tealeaves/teamodal/choice_model.go` — add orientation property (vertical layout)

### Configuration
10. `gommod/gomcfg/` — companion group config schema + loading

---

## Implementation Steps

### Phase 1: Foundation

#### Step 1: Vertical ChoiceModel
Add orientation support to `go-tealeaves/teamodal/choice_model.go`:
- Add `Orientation` field (horizontal/vertical) to ChoiceModel or its args
- Vertical layout renders choices as a column instead of a row
- Horizontal remains the default (no breaking changes)

#### Step 2: Companion Group Config
Add companion group config to `gommod/gomcfg/`:
- Define `CompanionGroup` struct with `Paths []string` and `TagWith string`
- Add `CompanionGroups []CompanionGroup` to appropriate config struct
- Load from `.gomion/config.json`
- Default: empty (every companion independent)

#### Step 3: Data Model (commit_target_status.go)
Add companion tracking:
```go
type companionModuleStatus struct {
    RelPath string // Relative to parent module (e.g., "test")
    IsDirty bool
}

// Add to moduleStatus and moduleStatusLoadedMsg:
CompanionDirty  bool
CompanionStatus []companionModuleStatus
```

### Phase 2: Commit Workflow

#### Step 4: Status Detection (commit_target_status.go)
Modify `loadModuleStatusCmd`:
- After existing `findSubmoduleDirs` + `StatusCounts`, iterate each discovered submodule
- Check dirty status per companion (with recursive sub-submodule exclusion)
- Also detect root-as-companion: if repo has files outside any module, treat root as companion
- Set `CompanionDirty = true` if any companion is dirty

#### Step 5: Cache + Right Pane Display (commit_target_model.go)
- Propagate companion fields into `statusCache`
- Add "Dirty Companions:" section to `renderStatusSection`
- Update `StatusIndicators` to show "Companions dirty" when applicable

#### Step 6: Drill-Down Routing Fix (commit_target_model.go)
Change routing condition: only route to TaggingUI when BOTH module AND all companions are clean:
```go
if status.Loaded && !status.IsDirty && !status.CompanionDirty {
    // → TaggingUI
}
```

#### Step 7: `[c] Companions` Action (commit_target_model.go)
- Add `[c] Companions` to status bar when companions are dirty
- On press, open vertical ChoiceModel listing dirty companions (+ groups if configured)
- On selection, create DrillDownMsg scoped to that companion

#### Step 8: FileIntentUI Companion Scope
- **ui_viewer.go**: Add companion scope fields to `DrillDownMsg`
- **file_intent_model.go**: Accept companion scope in args, pass to tree model
- **file_intent_tree_model.go**: `filterFilesByScope` limits to companion path when scoped

### Phase 3: Tagging Workflow

#### Step 9: Companion Nodes in Tagging Tree
- **tagging_node_data.go**: Add companion node data type with state (DIRTY/NOT-RELEASED/RELEASED)
- **tagging_tree_model.go**: Build companion nodes alongside module node, ordered module-first then alphabetical
- **tagging_model.go**: Load companion data (tags, commits, dirty status) for each companion

#### Step 10: Tagging Tree Indicators + Collapse
- DIRTY nodes: show indicator, collapsed, no tagging actions
- RELEASED nodes: show indicator, collapsed, no tagging actions
- NOT-RELEASED nodes: expanded with "Next Tag" and commits, tagging enabled
- `[h] Hide` status bar toggle to hide RELEASED and DIRTY nodes

---

## What Already Works (No Changes Needed)

- **Commit plan file loading**: `CommitPlanV1.loadFiles()` gets ALL files via `repo.FilesMap(ctx, nil)` and assigns by longest-prefix match. Companion files are already in the plan.
- **Batch assignment**: `GetFilesWithIntent()` iterates all files regardless of fileset. Companion files with `CommitIntent` flow through.
- **Git commit**: Operates at repo level — companion files committed alongside main module files naturally.
- **Tag creation**: `gitutils.Repo` already handles path-prefixed tags.

---

## Edge Cases

- **Companion of companion** (e.g., `dtx/test/subtest`): Handled — recursive `findSubmoduleDirs` discovers sub-submodules
- **Root-as-companion** (repo root with no go.mod): Treated as companion `/ (root)`, committable and taggable
- **Module dirty + companions dirty**: Module status takes precedence in indicator; companions listed in right pane; `[c] Companions` available
- **Module clean + companions clean**: Routes to TaggingUI. No change from current behavior
- **No companions**: `CompanionDirty=false`, `CompanionStatus=nil`. Behavior identical to current
- **Grouped companions, one dirty**: Group shows as dirty. Individual paths also available in selector
- **Companion with no semver tags**: "Next Tag" shows as first version (v0.1.0)

---

## Verification

1. `go build -o /dev/null ./gommod/gomtui/...` after each step
2. `go test ./gommod/gomtui/ -run TestFindSubmoduleDirs` (existing test still passes)
3. Manual test with `go-dt` repo:
   - Modify `dtx/test/go.mod`
   - Launch `gomion commit`
   - Navigate to `go-dt/dtx` → status shows "Dirty Companions: test/"
   - Press `c` → vertical choice selector with `test/`
   - Select `test/` → FileIntentUI showing only `test/` files
   - Commit `test/` files → companion becomes clean
   - Module now shows "All committed" → Enter routes to TaggingUI
   - TaggingUI shows go-dt (NOT-RELEASED) + test/ (NOT-RELEASED)
4. Test with clean companions: module with clean companions routes to TaggingUI, tagging tree shows companions as RELEASED (collapsed)
5. Test `[h] Hide`: toggle hides RELEASED and DIRTY nodes
