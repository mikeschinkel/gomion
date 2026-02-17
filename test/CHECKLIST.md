# Gomion Manual Testing Checklist

Use this checklist to verify functionality after changes. Mark items with `[x]` when tested and working.

## How to Use
1. Run `gomion commit` from a repo with uncommitted changes
2. Work through each section below
3. Mark items as tested: `[ ]` → `[x]`
4. Add notes for any issues found
5. Reset checklist for next test cycle by replacing `[x]` with `[ ]`

---

## 1. Commit Target View (Initial Screen)

### Navigation
- [ ] Arrow keys navigate module tree
- [ ] Enter drills down to selected module's File Intent view
- [ ] Breadcrumb shows repo URL

### Display
- [ ] Module tree displays correctly
- [ ] In-flux modules are highlighted
- [ ] Dependency relationships shown

---

## 2. File Intent View

### Navigation
- [ ] `esc` returns to Commit Target view
- [ ] `tab` cycles focus between panes
- [ ] Arrow keys navigate file tree
- [ ] Enter expands/collapses directories

### File Operations
- [ ] Can mark files for commit
- [ ] Can mark files for skip
- [ ] Can mark files for archive
- [ ] Visual indicators show file intent

### Drill Down
- [ ] `r` (or assigned key) opens Batch Assignment view
- [ ] Only works when files are marked for commit
- [ ] Shows error if no files marked

---

## 3. Batch Assignment View

### Navigation
- [ ] `esc` returns to File Intent view
- [ ] `tab` cycles focus between tree and code panes
- [ ] `alt+t` toggles layout (full view ↔ code-only)
- [ ] When toggling to code-only, focus moves to code pane if was on tree

### Layout States
- [ ] **Full view**: Tree + Split diff panes visible
- [ ] **Code-only**: Only split diff panes visible (tree hidden)

### Breadcrumbs
- [ ] Shows active batch label (e.g., "Commit Batch #1")
- [ ] Updates when switching batches
- [ ] Truncates gracefully if too long

### Tree Pane (when focused)
- [ ] `↑`/`k` moves up
- [ ] `↓`/`j` moves down
- [ ] `→`/`l`/`Enter` expands node
- [ ] `←`/`h` collapses node
- [ ] Selecting a file loads it in code panes

### Code Pane (when focused)
- [ ] `↑`/`k` moves cursor up
- [ ] `↓`/`j` moves cursor down
- [ ] `shift+↑` extends selection up
- [ ] `shift+↓` extends selection down
- [ ] `ctrl+a` toggles block selection
- [ ] `pgup`/`ctrl+b`/`ctrl+u` pages up
- [ ] `pgdn`/`ctrl+f`/`ctrl+d` pages down
- [ ] `cmd+↑`/`alt+↑`/`g` goes to top
- [ ] `cmd+↓`/`alt+↓`/`G` goes to bottom

### Horizontal Scrolling (code pane)
- [ ] `←`/`h` scrolls left
- [ ] `→`/`l` scrolls right
- [ ] `home` jumps to column 0
- [ ] `end` jumps to end of longest line

### Line Assignment
- [ ] `ctrl+1` assigns to group 1
- [ ] `ctrl+2` assigns to group 2
- [ ] `ctrl+3` through `ctrl+8` work
- [ ] `ctrl+0` or `u` unassigns
- [ ] Gutter shows group number after assignment
- [ ] Gutter colors match group colors

### Bulk Assignment
- [ ] `ctrl+shift+0` clears all assignments in current file
- [ ] `ctrl+shift+1` assigns all blocks to group 1
- [ ] Both trigger auto-save

### Assignment Behavior
- [ ] No selection + unassigned block: assigns entire block
- [ ] No selection + assigned block: assigns only cursor line
- [ ] With selection (shift+arrow): assigns only selected lines

### View Mode Toggle
- [ ] `t` toggles between file-first and commit-first view
- [ ] Tree rebuilds correctly in each mode

### Batch Management
- [ ] `alt+a` opens batch selector modal
- [ ] Modal shows all batches with [ACTIVE] marker
- [ ] `↑`/`↓` navigates list
- [ ] `Space` preview-selects (switches batch, keeps modal open)
- [ ] `Enter` accepts selection and closes modal
- [ ] `n` creates new batch
- [ ] `e` edits batch label (inline)
- [ ] `d` deletes batch (if not active, if not last)
- [ ] `esc` closes modal without changes
- [ ] Cannot delete active batch (shows error)
- [ ] Cannot delete last batch (shows error)

### AI Integration
- [ ] `A` requests AI grouping suggestions
- [ ] Progress feedback shown during request
- [ ] New batch created with AI suggestions
- [ ] Error shown if AI request fails

### Auto-Save
- [ ] Changes trigger debounced save (3 second delay)
- [ ] Save notification shown (if enabled)
- [ ] Commit plan file updated in `.git/info/gomion/`

---

## 4. Help System

### Help Visor
- [ ] `?` toggles help overlay
- [ ] Shows all keybindings by category
- [ ] Categories are: Navigation, Actions, System
- [ ] `?` or `esc` closes help
- [ ] Help visor doesn't interfere with underlying view

### Status Bar
- [ ] Shows key shortcuts at bottom
- [ ] Updates when changing views
- [ ] Labels are concise

---

## 5. System Keys

### Global
- [ ] `?` toggles help (works everywhere)
- [ ] `ctrl+c` force quits immediately
- [ ] `ctrl+r` refreshes cached data
- [ ] `q` quits at top level only (Commit Target view)

### Alerts
- [ ] Save alerts appear top-right
- [ ] Error alerts show with error styling
- [ ] `esc` dismisses alert
- [ ] Alerts auto-dismiss after timeout

---

## 6. Edge Cases

### Empty States
- [ ] No modules in repo: shows appropriate message
- [ ] No files marked for commit: drill-down shows error
- [ ] No batches: shows appropriate state
- [ ] Empty file: handles gracefully

### Window Resize
- [ ] Panes resize correctly on terminal resize
- [ ] Content reflows appropriately
- [ ] No layout corruption

### Large Files
- [ ] Files with many lines scroll correctly
- [ ] Long lines handle horizontal scroll
- [ ] Performance acceptable

### Special Characters
- [ ] Filenames with spaces work
- [ ] Unicode in file content displays
- [ ] ANSI colors don't corrupt layout

---

## 7. Persistence

### Commit Plan
- [ ] Assignments persist after quit and restart
- [ ] Batch labels persist
- [ ] Active batch ID persists
- [ ] View mode persists

### Archive
- [ ] Deleted batches archived to `.git/info/gomion/archive.jsonl`
- [ ] Committed batches archived with commit hash

---

## Notes

_Add any issues or observations here:_

```
Date:
Tester:
Version/Commit:

Issues found:
-

```

---

## Version History

| Date | Tester | Result | Notes |
|------|--------|--------|-------|
|      |        |        |       |

