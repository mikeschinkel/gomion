package test_test

import (
	"bytes"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/exp/teatest/v2"
	"github.com/mikeschinkel/gomion/gommod/gomtui"
)

// diffPaneProgram wraps DiffPaneModel into a standalone tea.Model for teatest.
type diffPaneProgram struct {
	model gomtui.DiffPaneModel
}

func newDiffPaneProgram() diffPaneProgram {
	m := gomtui.NewDiffPaneModel(80, 20)
	content := "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"hello\")\n}"
	m = m.SetContent(content, "main.go")
	m = m.Focus()
	return diffPaneProgram{model: m}
}

func (p diffPaneProgram) Init() tea.Cmd { return nil }

func (p diffPaneProgram) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.Code == 'q' {
			return p, tea.Quit
		}
	}

	var cmd tea.Cmd
	p.model, cmd = p.model.Update(msg)
	return p, cmd
}

func (p diffPaneProgram) View() tea.View {
	return p.model.View()
}

func TestDiffPaneModel_TeatestNavigation(t *testing.T) {
	p := newDiffPaneProgram()
	tm := teatest.NewTestModel(t, p, teatest.WithInitialTermSize(80, 20))

	// Wait for initial render to contain code content
	teatest.WaitFor(t, tm.Output(), func(bts []byte) bool {
		return bytes.Contains(bts, []byte("main"))
	}, teatest.WithDuration(3*time.Second))

	// Navigate down twice
	tm.Send(tea.KeyPressMsg{Code: tea.KeyDown})
	tm.Send(tea.KeyPressMsg{Code: tea.KeyDown})

	time.Sleep(200 * time.Millisecond)

	// Quit and verify the program completed
	tm.Send(tea.KeyPressMsg{Code: 'q'})

	fm := tm.FinalModel(t, teatest.WithFinalTimeout(3*time.Second))
	if fm == nil {
		t.Fatal("expected final model to be non-nil")
	}

	// Verify the program wrapper was returned correctly
	result, ok := fm.(diffPaneProgram)
	if !ok {
		t.Fatal("expected final model to be diffPaneProgram")
	}

	// Verify we can still get View output from the final model
	output := result.model.View().Content
	if output == "" {
		t.Error("expected non-empty view output from final model")
	}
}
