package gomtui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/mikeschinkel/go-tealeaves/teacrumbs"
)

// ViewStack manages a stack of StackViewer instances for drill-down navigation.
type ViewStack struct {
	stack []StackViewer
	model teacrumbs.BreadcrumbsModel // Holds styles/separator/position
}

// NewViewStack creates a new view stack with an initial view and breadcrumb styles.
func NewViewStack(initial StackViewer, styles teacrumbs.Styles) (vs *ViewStack) {
	vs = &ViewStack{
		stack: []StackViewer{initial},
		model: teacrumbs.NewBreadcrumbsModel().WithStyles(styles),
	}
	return vs
}

// Current returns the currently active view
func (vs *ViewStack) Current() StackViewer {
	if len(vs.stack) == 0 {
		return nil
	}
	return vs.stack[len(vs.stack)-1]
}

// Depth returns the current stack depth
func (vs *ViewStack) Depth() int {
	return len(vs.stack)
}

// CanDrillUp returns whether there are views to pop
func (vs *ViewStack) CanDrillUp() bool {
	return len(vs.stack) > 1
}

// Push adds a new view to the stack and calls lifecycle methods.
// The view's Breadcrumb() method provides the crumb at render time.
func (vs *ViewStack) Push(viewer StackViewer) (cmd tea.Cmd, err error) {
	var exitCmd tea.Cmd
	var enterCmd tea.Cmd

	if len(vs.stack) == 0 {
		err = NewErr(ErrViewStackEmpty)
		goto end
	}

	// Call OnExit on current view
	exitCmd = vs.Current().OnExit()

	// Push new view
	vs.stack = append(vs.stack, viewer)

	// Call OnEnter on new view
	enterCmd = viewer.OnEnter()

	// Combine commands
	cmd = tea.Batch(exitCmd, enterCmd)

end:
	return cmd, err
}

// Pop removes the top view from the stack and calls lifecycle methods
func (vs *ViewStack) Pop() (cmd tea.Cmd, err error) {
	var exitCmd tea.Cmd
	var enterCmd tea.Cmd

	if !vs.CanDrillUp() {
		err = NewErr(ErrViewStackUnderflow)
		goto end
	}

	// Call OnExit on current view
	exitCmd = vs.Current().OnExit()

	// Pop view
	vs.stack = vs.stack[:len(vs.stack)-1]

	// Call OnEnter on now-current view
	enterCmd = vs.Current().OnEnter()

	// Combine commands
	cmd = tea.Batch(exitCmd, enterCmd)

end:
	return cmd, err
}

// PopTo pops views until the stack reaches the given depth.
// Calls OnExit/OnEnter lifecycle methods for each transition.
func (vs *ViewStack) PopTo(depth int) (tea.Cmd, error) {
	var cmds []tea.Cmd
	for vs.Depth() > depth+1 && vs.CanDrillUp() {
		cmd, err := vs.Pop()
		if err != nil {
			return tea.Batch(cmds...), err
		}
		cmds = append(cmds, cmd)
	}
	return tea.Batch(cmds...), nil
}

// UpdateCurrent replaces the current view with an updated version
// Used to persist state changes from BubbleTea Update() calls
func (vs *ViewStack) UpdateCurrent(updated StackViewer) {
	if len(vs.stack) == 0 {
		return
	}
	vs.stack[len(vs.stack)-1] = updated
}

// BreadcrumbsView collects breadcrumbs from all views and renders them.
func (vs *ViewStack) BreadcrumbsView(width int) tea.View {
	crumbs := make([]teacrumbs.Crumb, len(vs.stack))
	for i, view := range vs.stack {
		crumbs[i] = view.Breadcrumb()
	}
	return vs.model.SetCrumbs(crumbs).SetSize(width).SetPosition(0, 0).View()
}
