package test_test

import (
	"bytes"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/exp/teatest/v2"
	"github.com/mikeschinkel/go-tealeaves/teacrumbs"
	"github.com/mikeschinkel/go-tealeaves/tealayout"
)

// canViewer is a local interface matching the CanView() check in AppModel.View().
// Defined locally to avoid importing gomtui and its heavy dependency tree.
type canViewer interface {
	CanView() bool
}

// mockStackViewer implements tealayout.StackView + canViewer for testing
// the drilldown/drillup navigation cycle.
type mockStackViewer struct {
	name       string
	width      int
	height     int
	enterCount int
	exitCount  int
}

func newMockStackViewer(name string) *mockStackViewer {
	return &mockStackViewer{name: name}
}

func (m *mockStackViewer) Init() tea.Cmd                           { return nil }
func (m *mockStackViewer) Update(msg tea.Msg) (tea.Model, tea.Cmd) { return m, nil }
func (m *mockStackViewer) View() tea.View                          { return tea.NewView(m.name + " content") }
func (m *mockStackViewer) OnEnter() tea.Cmd                        { m.enterCount++; return nil }
func (m *mockStackViewer) OnExit() tea.Cmd                         { m.exitCount++; return nil }
func (m *mockStackViewer) Breadcrumb() teacrumbs.Crumb             { return teacrumbs.Crumb{Text: m.name} }
func (m *mockStackViewer) SetSize(w, h int)                        { m.width = w; m.height = h }
func (m *mockStackViewer) CanView() bool                           { return m.width > 0 && m.height > 0 }

// drillTestProgram wraps a StackLayoutModel and reproduces the
// CanView() gating logic from AppModel.View() (app_model.go:1179).
type drillTestProgram struct {
	viewStack *tealayout.StackLayoutModel
	width     int
	height    int
}

func newDrillTestProgram(root *mockStackViewer) drillTestProgram {
	slm := tealayout.NewStackLayoutModel(root, teacrumbs.DefaultStyles())
	return drillTestProgram{
		viewStack: &slm,
	}
}

func (p drillTestProgram) Init() tea.Cmd { return nil }

func (p drillTestProgram) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		p.width = msg.Width
		p.height = msg.Height
		// Propagate to viewStack — must capture returned model since Update is value receiver
		updated, cmd := p.viewStack.Update(msg)
		if slm, ok := updated.(tealayout.StackLayoutModel); ok {
			*p.viewStack = slm
		}
		return p, cmd

	case tea.KeyPressMsg:
		switch {
		case msg.Code == tea.KeyEnter:
			// Simulate drilldown: push a child view
			child := newMockStackViewer("child")
			cmd := p.viewStack.Push(child, "")
			return p, cmd

		case msg.Code == tea.KeyEscape:
			// Simulate drillup: pop
			if p.viewStack.CanPop() {
				cmd, _ := p.viewStack.Pop()
				// Re-send dimensions (matches AppModel behavior at line 964)
				dimCmd := func() tea.Msg {
					return tea.WindowSizeMsg{Width: p.width, Height: p.height}
				}
				return p, tea.Batch(cmd, dimCmd)
			}
			return p, nil

		case msg.Code == 'q':
			return p, tea.Quit
		}
	}

	// Delegate to current view
	cur := p.viewStack.Current()
	if cur != nil {
		updated, cmd := cur.Update(msg)
		if sv, ok := updated.(tealayout.StackView); ok {
			p.viewStack.UpdateCurrent(sv)
		}
		return p, cmd
	}

	return p, nil
}

func (p drillTestProgram) View() tea.View {
	cur := p.viewStack.Current()

	if cur == nil {
		return tea.NewView("Initializing...")
	}

	// Replicate AppModel.View() line 1179: show "Loading..." when CanView() is false
	if cv, ok := cur.(canViewer); ok && !cv.CanView() {
		return tea.NewView("Loading...")
	}

	return cur.View()
}

// TestDrillDownThenDrillUp_NoLoadingForever verifies that after drilling down
// and then back up, the restored view renders its content rather than showing
// "Loading..." forever. This is a teatest integration test exercising the full
// Bubble Tea message loop.
func TestDrillDownThenDrillUp_NoLoadingForever(t *testing.T) {
	root := newMockStackViewer("root")
	p := newDrillTestProgram(root)
	tm := teatest.NewTestModel(t, p, teatest.WithInitialTermSize(80, 24))

	// 1. Wait for initial render — root view should be showing
	teatest.WaitFor(t, tm.Output(), func(bts []byte) bool {
		return bytes.Contains(bts, []byte("root content"))
	}, teatest.WithDuration(3*time.Second))

	// 2. Drilldown: press Enter to push child view
	tm.Send(tea.KeyPressMsg{Code: tea.KeyEnter})

	// 3. Wait for child view to render
	teatest.WaitFor(t, tm.Output(), func(bts []byte) bool {
		return bytes.Contains(bts, []byte("child content"))
	}, teatest.WithDuration(3*time.Second))

	// 4. Drillup: press Escape to pop back to root
	tm.Send(tea.KeyPressMsg{Code: tea.KeyEscape})

	// 5. Wait for root view to render again — NOT "Loading..."
	teatest.WaitFor(t, tm.Output(), func(bts []byte) bool {
		return bytes.Contains(bts, []byte("root content"))
	}, teatest.WithDuration(3*time.Second))

	// 6. Quit
	tm.Send(tea.KeyPressMsg{Code: 'q'})
	fm := tm.FinalModel(t, teatest.WithFinalTimeout(3*time.Second))

	if fm == nil {
		t.Fatal("expected non-nil final model")
	}
}

// TestDrillUp_RestoredView_CanView directly tests the StackLayoutModel's Pop()
// mechanism without teatest. Verifies that after push then pop, the restored
// view's CanView() returns true (dimensions properly preserved).
func TestDrillUp_RestoredView_CanView(t *testing.T) {
	root := newMockStackViewer("root")
	slm := tealayout.NewStackLayoutModel(root, teacrumbs.DefaultStyles())

	// Set dimensions via Update — must capture returned model (value receiver)
	updated, _ := slm.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	slm = updated.(tealayout.StackLayoutModel)

	// Root should now have dimensions and CanView() == true
	if !root.CanView() {
		t.Fatalf("root CanView() should be true after WindowSizeMsg, width=%d height=%d",
			root.width, root.height)
	}

	// Push child
	child := newMockStackViewer("child")
	slm.Push(child, "")

	// Child should have dimensions from the stack
	if !child.CanView() {
		t.Fatalf("child CanView() should be true after Push, width=%d height=%d",
			child.width, child.height)
	}

	// Verify child is current
	cur := slm.Current()
	if cur != child {
		t.Fatal("expected child to be current after Push")
	}

	// Pop back to root
	slm.Pop()

	// Root should still have dimensions — this is the bug scenario
	if !root.CanView() {
		t.Fatalf("root CanView() should be true after Pop, width=%d height=%d",
			root.width, root.height)
	}

	// Verify root is current again
	cur = slm.Current()
	if cur != root {
		t.Fatal("expected root to be current after Pop")
	}

	// Verify lifecycle hooks were called
	if root.exitCount != 1 {
		t.Errorf("root OnExit should have been called once, got %d", root.exitCount)
	}
	if root.enterCount != 1 {
		t.Errorf("root OnEnter should have been called once (on Pop restore), got %d", root.enterCount)
	}
	if child.enterCount != 1 {
		t.Errorf("child OnEnter should have been called once, got %d", child.enterCount)
	}
	if child.exitCount != 1 {
		t.Errorf("child OnExit should have been called once, got %d", child.exitCount)
	}
}
