# BubbleModal Example

This example demonstrates the basic usage of bubblemodal with both confirmation (Yes/No) and alert (OK) dialogs.

## Running the Example

```bash
cd example
go mod download
go run main.go
```

## What It Demonstrates

- **Confirmation Dialog**: Press `c` to open a Yes/No confirmation dialog
- **Alert Dialog**: Press `a` to open an OK alert dialog
- **Modal Message Consumption**: Shows how the modal consumes keyboard input when open
- **Centered Positioning**: Modals are automatically centered on the screen
- **Clean Parent Code**: Parent Update() doesn't need to check modal state

## Key Patterns

### Opening a Modal

```go
case "c":
	m.currentModal = "confirm"
	m.confirmDialog, cmd = m.confirmDialog.Open()
	return m, cmd
```

### Handling Responses

```go
case bubblemodal.AnsweredYesMsg:
	// User confirmed
	m.confirmed = true
	m.currentModal = ""
	return m, nil

case bubblemodal.AnsweredNoMsg:
	// User cancelled
	m.cancelled = true
	m.currentModal = ""
	return m, nil
```

### Compositing in View

```go
if m.confirmDialog.IsOpen {
	modalView := m.confirmDialog.View()
	row := (m.height - 8) / 2  // Center vertically
	col := (m.width - 50) / 2  // Center horizontally
	return bubblemodal.OverlayModal(baseView, modalView, row, col)
}
```

## Keyboard Controls

When modal is open:
- `Tab` - Switch focus between buttons (Yes/No dialogs only)
- `Enter` - Confirm selection
- `Esc` - Cancel/close

When modal is closed:
- `c` - Open confirmation dialog
- `a` - Open alert dialog
- `q` - Quit application
