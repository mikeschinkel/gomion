package gomtui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/mikeschinkel/go-tealeaves/teacrumbs"
)

// ViewStack manages a stack of StackViewer instances for drill-down navigation.
type ViewStack struct {
	stack     []StackViewer
	cacheKeys []string                   // parallel to stack, tracks cache key per entry
	cache     map[string]StackViewer     // viewer cache keyed by "UISelector:contextKey"
	model     teacrumbs.BreadcrumbsModel // Holds styles/separator/position
}

// NewViewStack creates a new view stack with an initial view and breadcrumb styles.
func NewViewStack(initial StackViewer, styles teacrumbs.Styles) (vs *ViewStack) {
	vs = &ViewStack{
		stack:     []StackViewer{initial},
		cacheKeys: []string{""}, // initial viewer is not cached
		cache:     make(map[string]StackViewer),
		model:     teacrumbs.NewBreadcrumbsModel().WithStyles(styles),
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

// GetCached retrieves a cached viewer by key.
func (vs *ViewStack) GetCached(key string) (StackViewer, bool) {
	v, ok := vs.cache[key]
	return v, ok
}

// DeleteCached removes a cached viewer by key.
func (vs *ViewStack) DeleteCached(key string) {
	delete(vs.cache, key)
}

// Push adds a new view to the stack and calls lifecycle methods.
// The cacheKey associates this entry with a cache slot; pass "" for no caching.
func (vs *ViewStack) Push(viewer StackViewer, cacheKey string) (cmd tea.Cmd, err error) {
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
	vs.cacheKeys = append(vs.cacheKeys, cacheKey)

	// Store in cache
	if cacheKey != "" {
		vs.cache[cacheKey] = viewer
	}

	// Call OnEnter on new view
	enterCmd = viewer.OnEnter()

	// Combine commands
	cmd = tea.Batch(exitCmd, enterCmd)

end:
	return cmd, err
}

// Pop removes the top view from the stack and calls lifecycle methods.
// Before popping, updates the cache with the current top-of-stack viewer.
func (vs *ViewStack) Pop() (cmd tea.Cmd, err error) {
	var exitCmd tea.Cmd
	var enterCmd tea.Cmd
	var top int

	if !vs.CanDrillUp() {
		err = NewErr(ErrViewStackUnderflow)
		goto end
	}

	top = len(vs.stack) - 1

	// Update cache with latest state before popping
	if vs.cacheKeys[top] != "" {
		vs.cache[vs.cacheKeys[top]] = vs.stack[top]
	}

	// Call OnExit on current view
	exitCmd = vs.Current().OnExit()

	// Pop view and its cache key
	vs.stack = vs.stack[:top]
	vs.cacheKeys = vs.cacheKeys[:top]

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

// UpdateCurrent replaces the current view with an updated version.
// Also updates the cache if this entry has a cache key.
func (vs *ViewStack) UpdateCurrent(updated StackViewer) {
	if len(vs.stack) == 0 {
		return
	}
	top := len(vs.stack) - 1
	vs.stack[top] = updated
	if vs.cacheKeys[top] != "" {
		vs.cache[vs.cacheKeys[top]] = updated
	}
}

// BreadcrumbsView collects breadcrumbs from all views and renders them.
func (vs *ViewStack) BreadcrumbsView(width int) tea.View {
	crumbs := make([]teacrumbs.Crumb, len(vs.stack))
	for i, view := range vs.stack {
		crumbs[i] = view.Breadcrumb()
	}
	return vs.model.SetCrumbs(crumbs).SetSize(width).SetPosition(0, 0).View()
}
