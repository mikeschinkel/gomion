package gomtui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// ViewStack manages a stack of UIViewer instances for drill-down navigation
type ViewStack struct {
	stack       []UIViewer
	breadcrumbs []Breadcrumb
}

// NewViewStack creates a new view stack with an initial view
func NewViewStack(initial UIViewer, breadcrumb Breadcrumb) (vs *ViewStack) {
	vs = &ViewStack{
		stack:       []UIViewer{initial},
		breadcrumbs: []Breadcrumb{breadcrumb},
	}
	return vs
}

// Current returns the currently active view
func (vs *ViewStack) Current() UIViewer {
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

// Push adds a new view to the stack and calls lifecycle methods
func (vs *ViewStack) Push(viewer UIViewer, breadcrumb Breadcrumb) (cmd tea.Cmd, err error) {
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
	vs.breadcrumbs = append(vs.breadcrumbs, breadcrumb)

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
	vs.breadcrumbs = vs.breadcrumbs[:len(vs.breadcrumbs)-1]

	// Call OnEnter on now-current view
	enterCmd = vs.Current().OnEnter()

	// Combine commands
	cmd = tea.Batch(exitCmd, enterCmd)

end:
	return cmd, err
}

// UpdateCurrent replaces the current view with an updated version
// Used to persist state changes from BubbleTea Update() calls
func (vs *ViewStack) UpdateCurrent(updated UIViewer) {
	if len(vs.stack) == 0 {
		return
	}
	vs.stack[len(vs.stack)-1] = updated
}

// Breadcrumbs returns the breadcrumb trail for display.
// For views that implement DynamicBreadcrumb, the current breadcrumb text
// is dynamically updated from the view.
func (vs *ViewStack) Breadcrumbs() []Breadcrumb {
	var result []Breadcrumb
	var dynamicView DynamicBreadcrumb
	var ok bool

	result = make([]Breadcrumb, len(vs.breadcrumbs))
	copy(result, vs.breadcrumbs)

	// Check if any views implement DynamicBreadcrumb and update their text
	for i, view := range vs.stack {
		dynamicView, ok = view.(DynamicBreadcrumb)
		if !ok {
			continue
		}
		result[i].Text = dynamicView.CurrentBreadcrumb()
	}

	return result
}
