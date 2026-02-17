# ADR: Gutter Rendering at Row Level & Per-Line Block GroupIDs

**Date:** 2026-02-07
**Status:** Accepted

## Context

The Commit Review UI (now BatchAssignment) uses a split-pane diff viewer with a colored gutter column showing commit group assignments (1-8). Two key design decisions were made during implementation.

## Decision 1: Gutter Indexed by Row

The split pane uses an `m.rows` array where each row contains both `CommitLine` and `ActualLine`. The gutter is indexed by row position rather than by source line number.

**Rationale:**
- Keeps left and right panes synchronized
- Simplifies rendering (one gutter array, one index)
- Aligns with cursor position (`cursorIndex` is a row index)

## Decision 2: Blocks Track Per-Line GroupIDs

The implementation uses `ChangeBlockInfo.LineGroupIDs` — a slice of group IDs, one per line within a change block.

**Rationale:**
- Enables fine-grained assignment within a single change block
- Gutter can show different colors for different lines in the same block
- Supports both block-level assignment (all lines same group) and line-level assignment (individual lines in different groups)

## Consequences

- Per-line tracking adds memory overhead (one int per changed line) but this is negligible for typical diffs
- Assignment logic must handle both "assign whole block" and "assign single line" operations
- Sync to batch persistence must serialize per-line arrays
