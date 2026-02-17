# ADR 2026-01-25: UIViewer Interface System

**Status**: Proposed (implementation in progress)

## Context

Need multi-view TUI navigation (CommitTarget → FileIntent → future views). AppModel needed a way to manage multiple views without tight coupling.

## Decision

Create UIViewer interface that all views implement:

```go
type UIViewer interface {
    tea.Model
    OnEnter(state UIState) tea.Cmd
    OnExit() tea.Cmd
    CanDrillDown() bool
    CanDrillUp() bool
    ContentHeight() int
    ContentWidth() int
}
```

**Navigation**:
- ViewStack tracks history (like browser back button)
- DrillDownMsg/DrillUpMsg for navigation
- AppModel delegates to active view
- Each view maintains own state in Views map

## Consequences

**Positive**:
- Unlimited view hierarchy (extensible)
- State preservation when navigating back
- Clean separation of concerns
- Easy to add new views

**Negative**:
- Slightly more complex than single-view TUI
- Views must implement lifecycle hooks

**Future Views**: CommitMessage, Review, Help overlay
