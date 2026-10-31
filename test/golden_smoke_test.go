package test_test

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/exp/golden"
	"github.com/mikeschinkel/gomion/gommod/gomtui"
)

func TestDiffPaneModel_GoldenEmpty(t *testing.T) {
	model := gomtui.NewDiffPaneModel(80, 20)
	output := ansi.Strip(model.View().Content)
	golden.RequireEqual(t, []byte(output))
}

func TestDiffPaneModel_GoldenWithContent(t *testing.T) {
	model := gomtui.NewDiffPaneModel(80, 20)
	content := "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"hello\")\n}"
	model = model.SetContent(content, "main.go")
	model = model.Focus()
	output := ansi.Strip(model.View().Content)
	golden.RequireEqual(t, []byte(output))
}
