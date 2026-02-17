# Stream A: Data Model

**Status**: Independent - can start immediately
**Dependencies**: None

## Overview

Create the config layer (JSON persistence) and runtime layer (domain types) for the CommitReviewModel. This is the foundation that other streams depend on.

---

## Context

This is part of a larger CommitReviewModel UI. See `COMMIT_REVIEW_PLAN.md` for full context.

Key concepts:
- **Takes**: Multiple grouping perspectives (user and AI generated)
- **Commit Groups**: One or more commits within a take
- **Hunk Assignments**: Which lines of which files go to which commit group
- **Checksums**: SHA256 hashes to detect if prior work is still valid

---

## 1. Config Layer (JSON Persistence)

**IMPORTANT**: All commit review data is stored in the existing `commit-plan.json` file, NOT a separate file.

### Files to Modify

**File**: `gommod/gomcfg/commit_plan_v1.go`

Add this field to `CommitPlanV1` struct:
```go
// New field for commit review (optional, not present in basic file intent mode)
CommitReview *CommitReviewDataV1 `json:"commit_review,omitempty"`
```

### Types to Create

**File**: `gommod/gomcfg/commit_review_v1.go`

```go
// CommitReviewDataV1 is embedded in CommitPlanV1
// Storage: .git/info/gomion/commit-plan.json (NOT a separate file)
type CommitReviewDataV1 struct {
    Takes        []TakeV1 `json:"takes"`
    ActiveTakeID int      `json:"active_take_id"`
    ViewMode     string   `json:"view_mode"` // "file_first" or "commit_first"
}

type TakeV1 struct {
    ID            int       `json:"id"`
    Source        string    `json:"source"` // "user", "ai", "ai_context"
    ContextPrompt string    `json:"context_prompt,omitempty"`
    Label         string    `json:"label"`
    CommitGroups  []GroupV1 `json:"commit_groups"`
    CreatedAt     string    `json:"created_at"` // RFC3339
}

type GroupV1 struct {
    ID      int                `json:"id"`
    Name    string             `json:"name"`
    Message string             `json:"message"` // draft commit message
    Files   []FileAssignmentV1 `json:"files"`
}

type FileAssignmentV1 struct {
    File     string             `json:"file"`     // relative path
    Checksum string             `json:"checksum"` // SHA256 of file content
    Hunks    []HunkAssignmentV1 `json:"hunks"`
}

type HunkAssignmentV1 struct {
    Header   string `json:"header"`   // Git @@ header, e.g. "@@ -10,5 +10,7 @@"
    Checksum string `json:"checksum"` // SHA256 of hunk content (+/- lines)
    Group    int    `json:"group"`    // commit group ID
}
```

### JSON Example

commit-plan.json now includes commit_review section:

```json
{
  "version": 1,
  "repo_dir": "/Users/mike/Projects/gomion",
  "commit_scope": "module",
  "module_path": "gommod",
  "filesets": [...],
  "commit_review": {
    "takes": [
    {
      "id": 1,
      "source": "user",
      "label": "My approach",
      "commit_groups": [
        {
          "id": 1,
          "name": "Add feature",
          "message": "feat: add new feature\n\nDetails here",
          "files": [
            {
              "file": "gommod/foo.go",
              "checksum": "abc123...",
              "hunks": [
                {
                  "header": "@@ -10,5 +10,7 @@",
                  "checksum": "def456...",
                  "group": 1
                }
              ]
            }
          ]
        }
      ],
      "created_at": "2025-01-31T10:00:00Z"
    }
    ],
    "active_take_id": 1,
    "view_mode": "file_first"
  }
}
```

### Functions to Implement

No separate load/save functions needed - commit review data loads/saves with CommitPlanV1:
- Use existing `LoadCommitPlanV1()` - will include commit_review if present
- Use existing `CommitPlanV1.Save()` - will persist commit_review if set
- `NewCommitReviewDataV1() CommitReviewDataV1` - Create empty review data (for attaching to plan)

---

## 2. Runtime Layer (Domain Types)

**File**: `gommod/gompkg/commit_review.go`

### Types to Create

```go
type TakeSource int

const (
    TakeSourceUser TakeSource = iota
    TakeSourceAI
    TakeSourceAIWithContext
)

type ReviewViewMode int

const (
    FileFirstView ReviewViewMode = iota
    CommitFirstView
)

type CommitReview struct {
    RepoRoot     dt.DirPath
    ModulePath   dt.RelDirPath
    Takes        []*Take
    ActiveTakeID int
    ViewMode     ReviewViewMode
}

type Take struct {
    ID            int
    Source        TakeSource
    ContextPrompt string
    Label         string
    Groups        []*CommitGroup
    CreatedAt     time.Time
}

type CommitGroup struct {
    ID          int
    Name        string
    Message     string
    Assignments []*FileAssignment
}

type FileAssignment struct {
    FilePath dt.RelFilepath
    Checksum string // SHA256 of file
    Hunks    []*HunkAssignment
}

type HunkAssignment struct {
    Header   string // @@ header
    Checksum string // SHA256 of hunk content
    GroupID  int    // which commit group
}
```

### Conversion Functions

**File**: `gommod/gompkg/commit_review_parse.go`

- `ParseCommitReview(cfg gomcfg.CommitReviewV1) (*CommitReview, error)` - Config → Runtime
- `(cr *CommitReview) ToConfigV1() gomcfg.CommitReviewV1` - Runtime → Config

---

## 3. Unit Tests

**File**: `gommod/gomcfg/commit_review_v1_test.go`

Test cases:
1. Round-trip serialization (create → save → load → compare)
2. Empty review (no takes)
3. Multiple takes with multiple groups
4. Parse/convert between layers

---

## Files to Create/Modify

| File | Action | Purpose |
|------|--------|---------|
| `gommod/gomcfg/commit_plan_v1.go` | MODIFY | Add `CommitReview *CommitReviewDataV1` field |
| `gommod/gomcfg/commit_review_v1.go` | CREATE | CommitReviewDataV1 and related types |
| `gommod/gompkg/commit_review.go` | CREATE | Runtime layer types |
| `gommod/gompkg/commit_review_parse.go` | CREATE | Conversion functions |
| `gommod/gomcfg/commit_review_v1_test.go` | CREATE | Unit tests |

---

## Verification

1. Create a test that builds a `CommitReviewV1`, saves it, loads it back, and verifies equality
2. Verify JSON output matches expected format
3. Run: `cd gommod && go test ./gomcfg/... -v`

---

## Notes for Implementation

- **CRITICAL**: DO NOT create a separate commit-review.json file. Everything goes in commit-plan.json.
- Add `CommitReview *CommitReviewDataV1` field to existing `CommitPlanV1` struct
- Follow existing patterns in `gomcfg/commit_plan_v1.go`
- Storage already handled by existing `InfoStore` usage in CommitPlanV1
- Checksums are SHA256, stored as hex strings without prefix
- Arrays (not maps) for deterministic JSON output
- The `omitempty` tag means commit_review won't appear in JSON if nil (backward compatible)
