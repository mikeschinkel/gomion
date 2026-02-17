# bubbledd Example

Interactive demonstration of the bubbledd dropdown component with comprehensive scenario testing.

## Overview

This example demonstrates the bubbledd component through an interactive configuration interface. Instead of auto-rotating through scenarios, you configure the test parameters using progressive disclosure selectors, then interact with the configured dropdown.

## Running the Example

```bash
cd demo
go mod tidy  # First time only
go run main.go
```

## How It Works

### Configuration Mode

When you start the example, you'll see four selectors using progressive disclosure:

1. **Location** - Where the field appears on screen:
   - Top Left, Top Middle, Top Right
   - Middle Left, Middle, Middle Right
   - Bottom Left, Bottom Middle, Bottom Right

2. **Number of Items** - How many items in the dropdown:
   - 3 items (fits without scrolling)
   - 7 items (max visible without scrolling)
   - 25 items (requires scrolling)

3. **Item Width** - How wide the items are:
   - Short (~10 chars)
   - Medium (~70% screen width)
   - Long (125% screen width, demonstrates truncation)

4. **Start Open** - Initial dropdown state:
   - No (closed)
   - Yes (open)

### Navigation

**In Configuration Mode**:
- `↑/↓` - Navigate within current selector
- `Enter` - Confirm selection and move to next field
- `Esc` - Go back to previous field
- `q` - Quit

**In Demo Mode**:
- `Space` - Toggle dropdown open/closed
- `↑/↓` or `k/j` - Navigate items (when open)
- `Enter` - Select item (when open)
- `Esc` - Close dropdown without selecting (when open)
- `r` - Return to configuration mode
- `q` - Quit

## What It Demonstrates

### Positioning Scenarios

The 9 field positions test:
- **Top positions**: Dropdown should appear below (unless no space)
- **Middle positions**: Dropdown should appear below or above (whichever has more space)
- **Bottom positions**: Dropdown should appear above (unless no space)

### Item Width Scenarios

- **Short items**: Dropdown is compact, minimal width
- **Medium items**: Dropdown uses ~70% of screen width
- **Long items**: Dropdown truncates with ellipsis (…)

### Item Count Scenarios

- **3 items**: All items visible, no scrolling
- **7 items**: All items visible (max before scrolling kicks in)
- **25 items**: Scrolling enabled, only 5 items visible at once

### Combined Testing

By configuring different combinations, you can test:
- Dropdown at bottom-right with long items (tests horizontal overflow)
- Dropdown at bottom-middle with 25 items (tests vertical overflow + scrolling)
- Dropdown at top-left starting open (tests initial open state)
- Any of 9 × 3 × 3 × 2 = 162 possible configurations

## Implementation Details

### Progressive Disclosure Pattern

The configuration UI demonstrates progressive disclosure:
- All fields visible at once (context)
- Only one field active at a time (focus)
- Completed fields show checkmark (✓)
- Current field shows arrow (→)
- Pending fields show circle (○)

### Modal Message Consumption

The example demonstrates the clean message consumption pattern:

```go
func (m exampleModel) updateDemonstrating(msg tea.Msg) (tea.Model, tea.Cmd) {
    var cmd tea.Cmd
    var dropdown tea.Model

    // Let dropdown handle first
    dropdown, cmd = m.dropdown.Update(msg)
    if cmd != nil {
        m.dropdown = dropdown.(bubbledd.DropdownModel)
        return m, cmd
    }

    // Dropdown didn't handle - parent processes
    switch msg := msg.(tea.KeyMsg).(type) {
    case tea.KeyMsg:
        // Parent-specific keys
    }
    return m, nil
}
```

No state checking (`if m.dropdown.IsOpen`) needed - the dropdown tells us via the returned command whether it handled the message.

### String Compositing

The View() method demonstrates overlaying the dropdown:

```go
func (m exampleModel) viewDemonstrating() string {
    // Build base view with field
    baseView := buildBaseView(m)

    // Composite dropdown if open
    if m.dropdown.IsOpen {
        dropdownView := m.dropdown.View()
        return bubbledd.OverlayDropdown(baseView, dropdownView, m.dropdown.Row, m.dropdown.Col)
    }

    return baseView
}
```

## Code Structure

- `exampleModel` - Main model with two modes (configuring, demonstrating)
- `updateConfiguring()` - Handles selector navigation
- `updateDemonstrating()` - Handles dropdown interaction
- `viewConfiguring()` - Renders progressive disclosure selectors
- `viewDemonstrating()` - Renders field and dropdown
- `setupDemo()` - Configures dropdown based on selections
- `generateItems()` - Creates items with configured width
- `calculateFieldPosition()` - Positions field based on selected location

## Dependencies

- [bubbletea](https://github.com/charmbracelet/bubbletea) - Terminal UI framework
- [lipgloss](https://github.com/charmbracelet/lipgloss) - Styling
- [promptkit](https://github.com/erikgeiser/promptkit) - Selection UI components
- bubbledd - The dropdown component being demonstrated

## Tips

- Try resizing your terminal while the dropdown is open
- Test extreme positions (corners) with long items
- Test middle positions to see above/below logic
- Try 25 items to see scrolling behavior
- Configure "Start Open: Yes" to see initial rendering

## Troubleshooting

**If the example doesn't run**:
```bash
cd demo
go mod tidy
go run main.go
```

**If you see layout issues**:
- Ensure terminal is at least 40x20 (larger recommended)
- Some terminals may not support box drawing characters

**If dropdown doesn't appear**:
- Make sure you're in demo mode (completed all 4 configuration steps)
- Press Space to open the dropdown
