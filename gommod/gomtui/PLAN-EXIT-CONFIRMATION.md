# Plan: Exit Confirmation for Divergent Assignments

## Overview

When the user presses Esc to exit the Batch Assignment UI while there are divergent assignments (files reassigned but not reorganized), show a confirmation dialog asking how to proceed.

**Depends on:** `bubblemodal.ChoiceModel` (see `gommod/bubblemodal/PLAN-CHOICE-MODEL.md`)

## Bug Fixes (Part 1)

### Fix 1: Add save after reorganize

**File:** `batch_assignment_model.go`
**Location:** Lines 521-525

**Current code:**
```go
case key.Matches(msg, m.Keys.Reorganize):
    // Reorganize tree based on current assignments
    if m.hasDivergentAssignments() {
        m = m.reorganizeTree()
    }
```

**Fixed code:**
```go
case key.Matches(msg, m.Keys.Reorganize):
    // Reorganize tree based on current assignments
    if m.hasDivergentAssignments() {
        m = m.reorganizeTree()
        cmd = m.requestSaveCmd()
        cmds = appendCmd(cmds, cmd)
    }
```

## New Feature (Part 2)

### Add exit confirmation modal

**Files to modify:** `batch_assignment_model.go`

#### Step 1: Add modal field to BatchAssignmentModel struct

```go
type BatchAssignmentModel struct {
    // ... existing fields ...

    // Exit confirmation modal (shown when exiting with divergent assignments)
    exitConfirmModal bubblemodal.ChoiceModel
}
```

#### Step 2: Initialize modal in constructor (NewBatchAssignmentModel or similar)

```go
m.exitConfirmModal = bubblemodal.NewChoiceModal(&bubblemodal.ChoiceModelArgs{
    Title:   "Exit with Pending Changes",
    Message: "Some files have been reassigned but not reorganized.\nHow would you like to proceed?",
    Options: []bubblemodal.ChoiceOption{
        {Label: "Reorganize & Exit", Hotkey: 'r', ID: "reorganize"},
        {Label: "Save & Exit", Hotkey: 's', ID: "save"},
        {Label: "Cancel", Hotkey: 0, ID: "cancel"},
    },
    DefaultIndex: 2, // Cancel is default
})
```

#### Step 3: Modify Exit key handling

**Current code (lines 509-513):**
```go
case key.Matches(msg, m.Keys.Exit):
    cmd = func() tea.Msg {
        return DrillUpMsg{}
    }
    cmds = appendCmd(cmds, cmd)
```

**New code:**
```go
case key.Matches(msg, m.Keys.Exit):
    if m.hasDivergentAssignments() {
        // Show confirmation modal
        m.exitConfirmModal = m.exitConfirmModal.SetSize(m.terminalWidth, m.terminalHeight)
        m.exitConfirmModal, _ = m.exitConfirmModal.Open()
        // Don't append exit command - wait for modal response
    } else {
        // No divergent assignments - exit immediately
        cmd = func() tea.Msg {
            return DrillUpMsg{}
        }
        cmds = appendCmd(cmds, cmd)
    }
```

#### Step 4: Handle modal messages in Update()

Add to the message type switch in Update():

```go
case bubblemodal.ChoiceSelectedMsg:
    switch msg.OptionID {
    case "reorganize":
        // Reorganize tree, save, then exit
        m = m.reorganizeTree()
        saveCmd := m.requestSaveCmd()
        exitCmd := func() tea.Msg { return DrillUpMsg{} }
        cmd = tea.Batch(saveCmd, exitCmd)
        cmds = appendCmd(cmds, cmd)
    case "save":
        // Save current state (preserving divergent indicators), then exit
        saveCmd := m.requestSaveCmd()
        exitCmd := func() tea.Msg { return DrillUpMsg{} }
        cmd = tea.Batch(saveCmd, exitCmd)
        cmds = appendCmd(cmds, cmd)
    case "cancel":
        // Stay in UI - do nothing
    }

case bubblemodal.ChoiceCancelledMsg:
    // Esc on modal - same as cancel, stay in UI
```

#### Step 5: Route messages to modal when open

In the Update() function, before processing other messages, check if modal is open:

```go
// Handle exit confirmation modal if open
if m.exitConfirmModal.IsOpen() {
    var modalModel tea.Model
    modalModel, cmd = m.exitConfirmModal.Update(msg)
    m.exitConfirmModal = modalModel.(bubblemodal.ChoiceModel)
    cmds = appendCmd(cmds, cmd)
    // Don't process other keys while modal is open
    goto end
}
```

#### Step 6: Render modal in View()

In the View() function, overlay the modal if open:

```go
// At the end of View(), before return:
if m.exitConfirmModal.IsOpen() {
    view = m.exitConfirmModal.OverlayModal(view)
}
```

#### Step 7: Handle window resize for modal

In the WindowSizeMsg handling:

```go
case tea.WindowSizeMsg:
    m.terminalWidth = msg.Width
    m.terminalHeight = msg.Height
    // ... existing resize handling ...

    // Update modal size if it exists
    m.exitConfirmModal = m.exitConfirmModal.SetSize(msg.Width, msg.Height)
```

## Testing Checklist

- [ ] Pressing Esc with NO divergent assignments exits immediately
- [ ] Pressing Esc WITH divergent assignments shows confirmation modal
- [ ] Pressing 'r' in modal reorganizes, saves, and exits
- [ ] Pressing 's' in modal saves current state and exits
- [ ] Pressing Esc in modal (or selecting Cancel) stays in UI
- [ ] Tab navigation works in modal
- [ ] After "Save & Exit", reloading shows divergent indicators (⟶ N) correctly
- [ ] After "Reorganize & Exit", reloading shows files in correct groups
- [ ] Pressing 'r' to reorganize (outside modal) now saves automatically

## Summary of Changes

1. **Bug fix:** Add `m.requestSaveCmd()` after `reorganizeTree()` in the Reorganize key handler
2. **New field:** Add `exitConfirmModal bubblemodal.ChoiceModel` to BatchAssignmentModel
3. **Exit handling:** Check for divergent assignments before exiting, show modal if present
4. **Message handling:** Handle `ChoiceSelectedMsg` and `ChoiceCancelledMsg`
5. **View rendering:** Overlay modal when open
6. **Resize handling:** Update modal size on window resize
