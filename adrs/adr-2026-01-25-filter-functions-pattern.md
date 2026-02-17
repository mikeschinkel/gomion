# ADR 2026-01-25: Filter Functions for Language-Agnostic gitutils

**Status**: Accepted

## Context

gitutils package needed to filter files to module scope, but shouldn't have Go-specific knowledge. Choice: make gitutils Go-aware or pass filter logic from caller?

## Decision

gitutils accepts filter functions/iterators from caller. Module-specific logic lives in gompkg.

**Pattern**:
```go
// gitutils provides infrastructure
func (r *Repo) GetChangedFiles(filter FilterFunc) ([]*File, error)

// gompkg provides Go-specific filter
filter := gitutils.CreateDirPathFilter(modulePath)
files, err := repo.GetChangedFiles(filter)
```

## Consequences

**Positive**:
- gitutils remains language-agnostic and reusable
- Future-proof for other languages (Python, Rust, etc.)
- Clear separation: gitutils = git operations, gompkg = Go semantics
- Filter logic can be tested independently

**Negative**:
- Slightly more verbose (must create filter)
- Caller responsible for correct filter logic

**Reusability**: gitutils can be extracted as independent package without Go dependencies.
