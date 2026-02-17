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
