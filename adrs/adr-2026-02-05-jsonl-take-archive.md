# ADR 2026-02-05: JSONL Archive Format for Takes

**Status**: Accepted

## Context

When users commit changes or delete takes, we need to archive them for potential recovery. The question is: what file format should we use for archiving takes?

### Requirements

1. **Archive after commit**: Preserve the take used for each commit (with commit hash/message)
2. **Archive after deletion**: Save deleted takes as safety net (user might delete accidentally)
3. **Searchability**: Ability to find "what did I do in commit abc123?"
4. **Recovery**: Potential future UI to browse/restore archived takes
5. **Disk efficiency**: Don't waste space on redundant data
6. **Simplicity**: Easy to implement, test, and maintain

### Constraints

- Only one `commit-plan.json` file (all takes stored inside, not separate files)
- Archive is safety net, not primary feature (optimize for unlikely recovery case)
- Git already excludes `.git/` from tracking (no gitignore needed)

## Decision

Use **append-only JSONL format** with **per-take records** (not full commit-plan.json).

### File Structure

```
.git/info/gomion/
├── commit-plan.json    # Current working state (all active takes)
└── archive.jsonl       # Append-only archive (one take per line)
```

### Archive Record Schema

```go
type ArchivedTakeV1 struct {
    Version      int       `json:"version"`         // Schema version (1)
    ArchivedAt   time.Time `json:"archived_at"`     // When archived
    CommitHash   string    `json:"commit_hash"`     // Git commit hash (if committed)
    CommitMsg    string    `json:"commit_message"`  // For context
    Take         *TakeV1   `json:"take"`            // The actual take data
    Reason       string    `json:"reason"`          // "commit" or "deleted"
}
```

### Example Archive Content

```jsonl
{"version":1,"archived_at":"2025-02-04T14:30:22Z","commit_hash":"abc123d","commit_message":"Add feature X","take":{...},"reason":"commit"}
{"version":1,"archived_at":"2025-02-04T14:35:10Z","commit_hash":"","commit_message":"","take":{...},"reason":"deleted"}
```

### Implementation

**Append operation:**
```go
func archiveTake(take *Take, commitHash, commitMsg, reason string) error {
    record := ArchivedTakeV1{...}
    line, _ := json.Marshal(record)  // Compact, no pretty print

    // Append single line to archive.jsonl
    f, _ := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
    defer f.Close()
    f.Write(append(line, '\n'))
}
```

## Alternatives Considered

### Alternative 1: Archive Entire `commit-plan.json`

**Approach**: Copy full commit-plan.json to `archive/commit-plan-{timestamp}-{hash}.json`

**Pros**:
- Simple: just file copy
- Complete context: all takes preserved
- No transformation needed

**Cons**:
- Disk usage: Stores all takes even if only one committed (redundancy)
- File proliferation: One file per commit
- Not atomic: Can't tell which take was used for commit
- Hard to search: Must load entire file to find specific commit

**Rejected because**: Redundancy and searchability issues outweigh simplicity.

---

### Alternative 2: Just Extract Take (per-file)

**Approach**: Save individual take as `archive/take-{timestamp}-{hash}.json`

**Pros**:
- Atomic: One file = one commit's take
- Compact: Only stores committed take

**Cons**:
- File proliferation: One file per commit (100 commits = 100 files)
- Directory management: Need to list/sort files
- Harder to search: Must scan multiple files

**Rejected because**: File proliferation and search complexity. JSONL gives same atomicity with single file.

---

### Alternative 3: Bespoke Archive Format

**Approach**: Custom schema with rich metadata (commit details, diff summary, etc.)

**Pros**:
- Optimized for browsing/recovery

**Cons**:
- Over-engineering: Don't know what we need yet
- Maintenance burden: Another schema to version
- Premature: Archive is safety net, not primary feature

**Rejected because**: YAGNI - build recovery UI when needed, not now.

## Consequences

### Positive

✅ **Single file**: No directory management, easy to backup
✅ **Append-only**: Simple, fast, no read-modify-write
✅ **Atomic records**: One line = one commit's take
✅ **Searchable**: `grep abc123 archive.jsonl` finds commit instantly
✅ **Standard format**: Any JSONL tool works (jq, etc.)
✅ **Compact**: Only stores committed/deleted takes, not all takes repeatedly
✅ **Natural rotation**: Truncate old lines (future feature)

### Negative

⚠️ **Growing file**: Eventually needs rotation (mitigated: disk is cheap, add rotation later if needed)
⚠️ **JSONL parsing**: Slightly different from JSON (mitigated: standard format, easy with bufio.Scanner)
⚠️ **Can't delete individual entries**: Archive is append-only (acceptable: archive is permanent by design)

### Trade-offs Accepted

- **Simplicity over features**: Start with basic JSONL, add recovery UI only if needed
- **Disk space over complexity**: Keep archives indefinitely (disk is cheap), add rotation to ROADMAP as "maybe"
- **Atomicity over context**: Store only the committed take, not all takes that existed

### Migration Path

If we later need more sophisticated archive:
1. JSONL is easy to transform to other formats
2. Can add metadata fields to `ArchivedTakeV1` without breaking existing records
3. Can write migration script to extract from JSONL to new format

### Related Decisions

- **ADR 2026-01-25: Single Persistence File** - All active takes in `commit-plan.json`
- This ADR covers: Historical takes in `archive.jsonl`

### Future Work (ROADMAP.md)

- **Archive rotation**: Auto-delete after 30 days (marked as "maybe")
- **Recovery UI**: Browse/restore archived takes (build if needed)
- **Take merging**: Merge assignments from multiple takes (stretch goal)
