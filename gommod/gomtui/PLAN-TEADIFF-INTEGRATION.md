# Plan: Integrate teadiff into gomtui

## Goal

Replace the monolithic condensed diff rendering in `context_info_pane_model.go` with calls to the `teadiff` package from go-tealeaves. This completes the three-layer architecture: gitutils (data) → teadiff (rendering) → gomtui (integration).

## Prerequisites

Both of these must be complete first:
1. **gitutils condensed diff extraction** — `CondensedBlock`, `FileCondensedDiff`, `FileStatus`, `BuildCondensedDiff()` live in `gitutils`
2. **teadiff package** — `DiffRenderer` interface, `TUIRenderer`, `RenderFileDiffs()` exist in `go-tealeaves/teadiff`

## Current State (after prerequisites)

After Layer 1 extraction, `context_info_pane_model.go` will:
- Import `gitutils.FileCondensedDiff`, `gitutils.CondensedBlock`, etc.
- Still contain the rendering loop in `viewDirectory()` that manually builds styled lines

## Changes

### 1. Add teadiff dependency

In `gommod/go.mod`, add:
```
require github.com/mikeschinkel/go-tealeaves/teadiff <version>
```

During development, use replace directive:
```
replace github.com/mikeschinkel/go-tealeaves => ../../go-pkgs/go-tealeaves
```

(This replace may already exist for other tea* packages.)

### 2. Add conversion helper

In `context_info_pane_model.go` (or a new `diff_rendering.go`), add a helper to convert gitutils types to teadiff types:

```go
func convertToTeadiffFiles(files []gitutils.FileCondensedDiff) []teadiff.FileDiff {
    result := make([]teadiff.FileDiff, 0, len(files))
    for _, f := range files {
        td := teadiff.FileDiff{
            Path:   string(f.Path),
            Status: teadiff.FileStatus(f.Status), // enum values align
            Blocks: make([]teadiff.CondensedBlock, 0, len(f.Blocks)),
        }
        for _, b := range f.Blocks {
            td.Blocks = append(td.Blocks, teadiff.CondensedBlock{
                Type:          b.Type,
                LineCount:     b.LineCount,
                ContextBefore: b.ContextBefore,
                ChangedLines:  b.ChangedLines,
                ContextAfter:  b.ContextAfter,
                IsTruncated:   b.IsTruncated,
            })
        }
        result = append(result, td)
    }
    return result
}
```

If teadiff uses `dt.RelFilepath` directly, this conversion is simpler (no string cast needed).

### 3. Update `viewDirectory()`

Replace the file-rendering loop (the `for _, fileDiff := range ctx.Files` block) with:

```go
// Convert and render file diffs
teadiffFiles := convertToTeadiffFiles(ctx.Files)
renderer := teadiff.TUIRenderer{} // use defaults, or customize colors
fileLines := teadiff.RenderFileDiffs(teadiffFiles, &renderer, contentWidth)
lines = append(lines, fileLines...)
```

Keep the surrounding code (title, summary, scroll hint, scroll management, padding) in gomtui — that's gomion-specific integration logic.

### 4. Remove dead rendering code

After the integration, remove from `context_info_pane_model.go`:
- The entire file-rendering loop body (file headers, block headers, context lines, changed lines, truncation, status tags)
- Any helper functions that were only used by that loop

The `truncateLine()` method stays if used elsewhere; otherwise remove it too (teadiff handles its own truncation).

## What Stays in gomtui

| Concern | Location |
|---|---|
| Scroll management (offset, clamp, visible lines) | `viewDirectory()`, existing scroll methods |
| View routing (which content type to show) | `View()` switch |
| Title and summary rendering | Top of `viewDirectory()` |
| Padding to full size | `padLinesToSize()` |
| Context data loading | `loadDirectoryContext()` in `batch_assignment_model.go` |
| `BuildCondensedDiff()` call | `loadDirectoryContext()` (calls `gitutils.BuildCondensedDiff()`) |

## What Moves to teadiff

| Concern | New Location |
|---|---|
| File header rendering (with status tag) | `TUIRenderer.RenderFileHeader()` |
| Block header rendering (@@ lines) | `TUIRenderer.RenderBlockHeader()` |
| Context line styling (with bg tint) | `TUIRenderer.RenderContextLine()` |
| Changed line styling (with bg tint) | `TUIRenderer.RenderAddedLine()` / `RenderDeletedLine()` |
| Truncation indicator | `TUIRenderer.RenderTruncation()` |
| Line truncation to width | Internal to TUIRenderer |

## Verification

1. `go build -o /dev/null ./gommod/...`
2. `go test ./gommod/gomtui/...`
3. Run `gomion commit` on a repo with:
   - Modified files → verify normal rendering (no background tint)
   - New/untracked files → verify green tint + "NEW" tag
   - Deleted files → verify red tint + "DELETED" tag
   - Directory nodes → verify condensed diffs for all child files
4. Verify scrolling still works in the context pane
5. Verify module root directory nodes still display correctly
