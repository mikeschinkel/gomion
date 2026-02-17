# ADR 2026-01-25: Single Persistence File

**Status**: Accepted

## Context

Early designs scattered persistence across multiple files:
- `~/.cache/gomion/analysis/{key}-takes.json`
- `.git/info/changesets/<id>/meta.json`
- `.git/info/commit-files.json`

This created file management complexity and made state restoration fragile.

## Decision

All persistable state in single file: `.git/info/gomion/commit-plan.json`

**Contains**:
- Filesets with file intents
- CommitScope, ModulePath
- Future: Takes, ChangeSets, UI state (when persistence needed)

**Does NOT contain**:
- Ephemeral runtime state (SafeMaps, UI dimensions)

## Consequences

**Positive**:
- Single source of truth for persistence
- Atomic saves (no partial state corruption)
- Simpler file management
- Easier backup/restore

**Negative**:
- Larger JSON file (acceptable: ~100KB for typical use)
- Must load entire state (acceptable: 1-5ms)

**Deprecated Paths**:
- `~/.cache/gomion/analysis/*-takes.json`
- `.git/info/changesets/*/meta.json`
- `.git/info/commit-files.json`
