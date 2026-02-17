# Basic Dropdown Example

The simplest possible full-screen TUI dropdown implementation - just the essentials.

This example demonstrates bubbledd in a bordered full-screen terminal UI using `tea.WithAltScreen()`.

## What It Shows

- Creating a dropdown with `NewModel()`
- Full-screen TUI with border
- Opening/closing with space bar
- Handling `OptionSelectedMsg` when user selects an option
- Using `OverlayDropdown()` to composite the dropdown on your view

## Running

```bash
cd examples/basic
go run main.go
```

## Code Highlights

**Create the dropdown**:
```go
dropdown := bubbledd.NewModel(items, 3, 5, nil)
// Screen dimensions will be set automatically from tea.WindowSizeMsg
```

**Let dropdown handle messages first** (modal behavior):
```go
dropdown, cmd := m.dropdown.Update(msg)
if cmd != nil {
    m.dropdown = dropdown.(bubbledd.DropdownModel)
    return m, cmd  // Dropdown consumed it
}
// Now handle parent messages...
```

**Handle selection**:
```go
case bubbledd.OptionSelectedMsg:
    m.selected = msg.Text
    m.dropdown, _ = m.dropdown.Close()
```

**Overlay when open**:
```go
if m.dropdown.IsOpen {
    dropdownView := m.dropdown.View()
    return bubbledd.OverlayDropdown(view, dropdownView, m.dropdown.Row, m.dropdown.Col)
}
```

That's it! ~90 lines total including imports and blank lines.
