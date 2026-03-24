# Design Brief: Adding a tmux‑Like Command Layer to Gomion TUI

## Objective

Introduce a modal `:` command prompt to the Gomion TUI (similar to tmux
or Vim) to provide a powerful, scriptable, and extensible command
surface without increasing keybinding complexity.

The command layer should: - Enable semantic command execution (`:open`,
`:quit`, `:filter`, etc.) - Decouple UI key events from application
actions - Support future automation and scripting - Integrate cleanly
with Gomion's existing Bubble Tea architecture

------------------------------------------------------------------------

## Rationale

### Current State

Gomion currently relies on: - Keybindings for interaction - Bubble Tea
message dispatch for state updates

As feature surface grows, keybinding expansion can: - Become cognitively
heavy - Reduce discoverability - Increase binding conflicts - Complicate
testing

### Proposed Improvement

Add a modal command prompt triggered by `:` which: - Enters Command
Mode - Captures input in a bottom status bar - Parses command on
`Enter` - Dispatches a structured message into the Bubble Tea update
loop

This introduces a semantic command layer above raw key handling.

------------------------------------------------------------------------

## Functional Requirements

### 1. Mode System

Add two modes:

-   **Normal Mode**
-   **Command Mode**

Transition:

-   `:` → enter Command Mode
-   `Enter` → execute command
-   `Esc` → cancel and return to Normal Mode

------------------------------------------------------------------------

### 2. Command Parsing

Input example:

    :open feature-branch

Execution pipeline:

1.  Strip leading `:`
2.  Tokenize input
3.  Lookup command in registry
4.  Convert to structured message
5.  Dispatch to `Update()`

------------------------------------------------------------------------

### 3. Command Registry

Proposed abstraction:

``` go
type Command func(args []string) tea.Msg
```

Registry example:

``` go
var registry = map[string]Command{
    "open":  cmdOpen,
    "quit":  cmdQuit,
    "sync":  cmdSync,
}
```

This separates command semantics from UI input mechanics.

------------------------------------------------------------------------

### 4. Rendering

In `View()`:

If in Command Mode, render:

    : <user input>

Otherwise render normal Gomion UI.

The command prompt should: - Appear in status line area - Use distinct
styling - Not interfere with existing layout

------------------------------------------------------------------------

## Architectural Considerations

### Separation of Concerns

Input Layer: - Detects `:` - Buffers keystrokes - Emits
`ExecuteCommandMsg`

Command Layer: - Parses text - Validates arguments - Emits semantic
`tea.Msg`

Application Layer: - Handles semantic messages normally in `Update()`

This prevents command logic from contaminating UI logic.

------------------------------------------------------------------------

## Future Extensions

The command layer enables:

-   Config files that execute commands at startup
-   Reusable CLI + TUI command surface
-   Remote control (pipe commands via stdin)
-   Testable command execution independent of UI
-   Macro recording
-   Custom keybinding → command mapping
-   Help system (`:help`)

------------------------------------------------------------------------

## Non-Goals (For Initial Implementation)

-   Full scripting language
-   Nested command tables
-   Complex argument parsing (keep minimal initially)

------------------------------------------------------------------------

## Implementation Phases

### Phase 1: Minimal Viable Layer

-   Command Mode toggle
-   Basic registry
-   Simple tokenizer
-   3--5 core commands

### Phase 2: Refinement

-   Auto-completion
-   Command history
-   Inline validation feedback
-   Structured error rendering

### Phase 3: Advanced Features

-   Namespaced commands
-   Pluggable command modules
-   Macro support
-   Command introspection (`:commands`)

------------------------------------------------------------------------

## Risks

-   Over-engineering too early
-   Command duplication with keybindings
-   UX complexity for non-power users

Mitigation: - Keep command surface minimal initially - Make it additive,
not mandatory - Avoid breaking current workflows

------------------------------------------------------------------------

## Summary

Adding a tmux-like `:` command layer to Gomion introduces a powerful,
extensible control surface that:

-   Reduces keybinding overload
-   Encourages clean architectural separation
-   Enables automation and scripting
-   Aligns Gomion with mature terminal tool design patterns

This feature should be implemented incrementally, beginning with a
minimal command registry and simple mode toggle.
