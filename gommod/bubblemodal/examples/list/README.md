# BubbleModal List Example

This example demonstrates the `ListModel[T]` generic list modal with full CRUD operations.

## Running the Example

```bash
cd examples/list
go mod tidy
go run main.go
```

## What It Demonstrates

- **Generic ListModel**: Type-safe list modal with `Task` items implementing `ListItem` interface
- **Preview Selection**: Press `Space` to mark a task as active while keeping the dialog open
- **Accept Selection**: Press `Enter` to select and close the dialog
- **New Item**: Press `a` to create a new task
- **Inline Editing**: Press `e` to edit the task directly in the list (no modal switch)
- **Delete Item**: Press `d` to delete with confirmation dialog
- **Active Item Marking**: Shows `[ACTIVE]` badge on the currently active item
- **Scrolling**: Viewport scrolling with scrollbar for long lists
- **Modal Composition**: Shows how to combine `ListModel` with `ModalModel` for confirmations

## Key Patterns

### Implementing ListItem Interface

```go
type Task struct {
    id     string
    label  string
    active bool
}

func (t Task) ID() string     { return t.id }
func (t Task) Label() string  { return t.label }
func (t Task) IsActive() bool { return t.active }
```

### Creating a List Modal

```go
listModal := bubblemodal.NewListModel(tasks, &bubblemodal.ListModelArgs{
    Title:      "Select Task",
    MaxVisible: 8,
})
```

### Handling List Messages

```go
case bubblemodal.ItemSelectedMsg[Task]:
    // User pressed Space to preview-select (dialog stays open)
    selectedTask := msg.Item

case bubblemodal.ListAcceptedMsg[Task]:
    // User pressed Enter to accept and close
    acceptedTask := msg.Item

case bubblemodal.NewItemRequestedMsg:
    // User pressed 'a' to create new item

case bubblemodal.EditCompletedMsg[Task]:
    // User completed inline editing
    editedItem := msg.Item
    newLabel := msg.NewLabel

case bubblemodal.DeleteItemRequestedMsg[Task]:
    // User pressed 'd' to delete item
    taskToDelete := msg.Item

case bubblemodal.ListCancelledMsg:
    // User pressed Esc to cancel
```

## Keyboard Controls

When list is open:
- `j` / `k` or Arrow keys - Navigate up/down
- `Space` - Preview select (mark active, keep browsing)
- `Enter` - Accept selection and close
- `a` - Create new item
- `e` / `F2` - Edit item inline (switches to edit mode)
- `d` - Delete item at cursor (shows confirmation)
- `?` - Toggle help visor (shows all keyboard shortcuts)
- `Esc` - Cancel and close (or close help visor if open)

When editing inline:
- Type to replace text (first keystroke overwrites)
- `←` / `→` - Move cursor (also switches to insert mode)
- `Backspace` - Delete character before cursor
- `Delete` - Delete character at cursor
- `Enter` - Accept changes
- `Esc` - Cancel edit (restores original)

When confirmation is open:
- `Tab` - Switch between Yes/No
- `Enter` - Confirm selection
- `Esc` - Cancel

Main screen:
- `l` - Open task list
- `q` - Quit application
