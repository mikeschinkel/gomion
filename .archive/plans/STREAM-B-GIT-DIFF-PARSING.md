# Stream B: Git Diff Parsing

**Status**: Independent - can start immediately
**Dependencies**: None

## Overview

Create utilities to parse Git's unified diff output into structured hunk data. This enables the UI to display and manipulate individual hunks.

---

## Context

This is part of a larger CommitReviewModel UI. See `COMMIT_REVIEW_PLAN.md` for full context.

Git's unified diff format:
```diff
@@ -10,5 +10,7 @@
 context line
-removed line
+added line
 context line
```

The `@@` header means:
- `-10,5` → old file: starts at line 10, spans 5 lines
- `+10,7` → new file: starts at line 10, spans 7 lines

---

## 1. Diff Parser

**File**: `gommod/gitutils/diff_parser.go`

### Types to Create

```go
// FileDiff represents all hunks for a single file
type FileDiff struct {
    OldPath string      // Path in old version (may differ for renames)
    NewPath string      // Path in new version
    Hunks   []*DiffHunk
}

// DiffHunk represents a single @@ hunk
type DiffHunk struct {
    Header    string     // Raw @@ line, e.g. "@@ -10,5 +10,7 @@"
    OldStart  int        // Line number in old file
    OldCount  int        // Number of lines in old version
    NewStart  int        // Line number in new file
    NewCount  int        // Number of lines in new version
    Lines     []DiffLine // The actual diff lines
}

// DiffLine represents a single line in a hunk
type DiffLine struct {
    Type    DiffLineType
    Content string // Line content (without +/- prefix)
    OldLine int    // Line number in old file (0 if added)
    NewLine int    // Line number in new file (0 if removed)
}

type DiffLineType int

const (
    DiffContext DiffLineType = iota // " " prefix - unchanged
    DiffAdded                       // "+" prefix - new line
    DiffRemoved                     // "-" prefix - deleted line
)
```

### Functions to Implement

```go
// ParseUnifiedDiff parses `git diff` output into structured FileDiff objects
func ParseUnifiedDiff(diffOutput string) ([]*FileDiff, error)

// ParseHunkHeader extracts values from @@ header
// Input: "@@ -10,5 +10,7 @@" or "@@ -10,5 +10,7 @@ func name"
// Returns: oldStart=10, oldCount=5, newStart=10, newCount=7
func ParseHunkHeader(header string) (oldStart, oldCount, newStart, newCount int, err error)

// ComputeHunkChecksum returns SHA256 of the hunk's changed content (+/- lines only)
func ComputeHunkChecksum(hunk *DiffHunk) string

// ComputeFileChecksum returns SHA256 of file content
func ComputeFileChecksum(content []byte) string
```

### Parsing Logic

1. Split diff output by file boundaries (`diff --git a/... b/...`)
2. For each file, extract old/new paths from `--- a/...` and `+++ b/...` lines
3. Find `@@` headers and parse them
4. Collect lines until next `@@` or end of file section
5. Track line numbers for both old and new files

---

## 2. Git Diff Retrieval

**File**: `gommod/gitutils/diff.go` (may already partially exist)

### Functions to Add/Verify

```go
// GetFileDiff returns unified diff for a specific file
func (r *Repo) GetFileDiff(ctx context.Context, path dt.RelFilepath) (string, error)

// GetAllDiffs returns unified diff for all changed files
func (r *Repo) GetAllDiffs(ctx context.Context) (string, error)
```

These should use `git diff` command.

---

## 3. Higher-Level Hunk Handling

**File**: `gommod/gompkg/file_hunk_info.go`

### Types

```go
// FileHunkInfo provides parsed hunk data for a file with validation state
type FileHunkInfo struct {
    FilePath     dt.RelFilepath
    FileChecksum string
    Hunks        []*HunkInfo
}

type HunkInfo struct {
    Header       string
    Checksum     string
    OldStart     int
    OldCount     int
    NewStart     int
    NewCount     int
    Lines        []gitutils.DiffLine
    IsValid      bool   // Checksum matches saved state
    SavedGroupID int    // From saved assignment (0 if new)
}
```

### Functions

```go
// LoadFileHunkInfo parses diff and validates against saved assignments
func LoadFileHunkInfo(
    ctx context.Context,
    repo *gitutils.Repo,
    path dt.RelFilepath,
    savedAssignment *FileAssignment, // from loaded CommitReview
) (*FileHunkInfo, error)
```

---

## 4. Unit Tests

**File**: `gommod/gitutils/diff_parser_test.go`

Test cases:
1. Parse simple single-file diff
2. Parse multi-file diff
3. Parse hunk with context lines
4. Parse header with optional function name: `@@ -10,5 +10,7 @@ func foo()`
5. Handle edge cases: new file, deleted file, rename
6. Checksum computation consistency

### Sample Test Diff

```go
const sampleDiff = `diff --git a/foo.go b/foo.go
index abc123..def456 100644
--- a/foo.go
+++ b/foo.go
@@ -10,5 +10,7 @@ package main
 func foo() {
-    old line
+    new line 1
+    new line 2
     unchanged
 }
`
```

---

## Files to Create

| File | Purpose |
|------|---------|
| `gommod/gitutils/diff_parser.go` | Parse unified diff format |
| `gommod/gitutils/diff_parser_test.go` | Unit tests |
| `gommod/gompkg/file_hunk_info.go` | Higher-level hunk handling |

---

## Verification

1. Write a test that parses sample diff and verifies extracted values
2. Test checksum computation is consistent
3. Run: `cd gommod && go test ./gitutils/... -v`

---

## Notes for Implementation

- The `@@` header regex: `^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`
- Count defaults to 1 if omitted (e.g., `@@ -10 +10 @@` means 1 line each)
- Context lines increment both old and new line counters
- Added lines (`+`) only increment new line counter
- Removed lines (`-`) only increment old line counter
