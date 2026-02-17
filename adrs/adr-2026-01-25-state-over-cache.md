# ADR 2026-01-25: State Over Cache Architecture

**Status**: Accepted

## Context

Early designs had multiple caches duplicating data from CommitPlan (filesIntentMap, dirMetaLoaded, separate ChangeSet storage). This created consistency problems and maintenance burden.

## Decision

Minimize caches. Use CommitPlan as single source of truth for all persistable state.

**State** (source of truth):
- Lives in `gompkg.CommitPlan` (runtime) and `gomcfg.CommitPlanV1` (persisted)
- Query directly, don't duplicate

**Cache** (derived data):
- Only for ephemeral runtime lookups (SafeMaps)
- Rebuilt on load, never persisted

## Consequences

**Positive**:
- No synchronization bugs between duplicate data
- Clear ownership of data
- Easier to reason about persistence

**Negative**:
- Must query CommitPlan directly (no convenience caches)
- SafeMaps must be rebuilt on every load

**Rule**: All state MUST be in CommitPlan unless explicit exception granted.
