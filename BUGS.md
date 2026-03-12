# Known Bugs

## Trailing blank line not included in change block

**Status:** Low priority - cosmetic issue

**Description:**
When viewing a diff where blank lines are added at the end of a file, the final line may appear outside the cyan change block background, even though it should be part of the addition.

**Example:**
- Left pane: ends at line 36, has blank cyan line (correct)
- Right pane: lines 37-49 have cyan background (added blank lines) (correct)
- Right pane: line 50 appears without cyan background (incorrect - should be part of change block OR not exist)

**Likely causes:**
1. Git's "no newline at end of file" handling - Git treats the final line specially when there's no trailing newline
2. Diff hunk range off-by-one - The hunk might report the range ending before the actual last line
3. Empty line handling in diff parser - Final blank line might be treated differently

**Investigation needed:**
1. Check raw `git diff` output for affected files
2. Review how `gitutils` diff parser handles "no newline at EOF" marker
3. Verify hunk ranges in `FileChanges` are correct

**Workaround:**
None needed - purely cosmetic issue that doesn't affect functionality.

**Related files:**
- `gommod/gitutils/diff_parser.go` - Parses git diff hunks
- `gommod/gomtui/diff_builder.go` - Builds SplitPaneRow from FileChanges

## Duplicate modules in CommitTarget tree due to test-only dependencies

**Status:** Known cosmetic issue - leave as-is for now

**Description:**
In the CommitTarget UI (screen 1), a module like `go-logutil` can appear twice: once as a top-level in-flux commit target, and again as a dependency of another module (e.g., `go-dt`) via its dropdown/sibling list. This happens because `go-dt/appinfo`'s *test code* imports `go-logutil`, creating an apparent dependency path `go-logutil -> go-cliutil -> go-dt/appinfo -> go-logutil`. This is not a real import cycle — the last link is test-only — but `go.mod` doesn't distinguish test vs non-test requires, so the dependency tree treats them identically.

**Why not fix now:**
1. **Pruning test-only deps is fragile** — requires AST-level import analysis per-file to distinguish test vs non-test imports; `go.mod` doesn't provide this distinction.
2. **Pruning could hide modules** — if a module is *only* reachable via test imports, pruning it from the tree would make it unreachable in the UI, preventing commits.
3. **Deduplication changes tree semantics** — showing each module only once (regardless of dependency paths) would turn the dependency *tree* into a dependency *set*, which has its own UX implications.

**Possible future approaches:**
- Revisit when test-dependency awareness lands (go-nextver / AST analysis work)
- Consider deduplication in the dropdown specifically (not the tree)
- Consider visual indicator for "also appears elsewhere in tree"

**Related files:**
- `gommod/gompkg/build_dependency_tree.go` - Builds the dependency tree, filters in-flux modules
- `go-tealeaves/teatree/drilldown_path.go` - `alternatives()` returns sibling nodes for dropdown
