package gogit_test

import (
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gogit"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

func TestModuleGraph_Dependents(t *testing.T) {
	// Build a minimal graph with 3 modules:
	//   modA requires modB v0.1.0
	//   modC requires modB v0.2.0
	//   modB has no requires

	modA := &goutils.Module{
		Path: "example.com/modA",
		Requires: []goutils.Require{
			goutils.NewRequire(goutils.NewPathVersion("example.com/modB", "v0.1.0"), false),
		},
	}
	modB := &goutils.Module{
		Path:     "example.com/modB",
		Requires: []goutils.Require{},
	}
	modC := &goutils.Module{
		Path: "example.com/modC",
		Requires: []goutils.Require{
			goutils.NewRequire(goutils.NewPathVersion("example.com/modB", "v0.2.0"), false),
			goutils.NewRequire(goutils.NewPathVersion("example.com/other", "v1.0.0"), false),
		},
	}

	g := &gogit.ModuleGraph{
		Modules: map[goutils.ModuleKey]*goutils.Module{
			goutils.ModuleKey(modA.Path): modA,
			goutils.ModuleKey(modB.Path): modB,
			goutils.ModuleKey(modC.Path): modC,
		},
	}

	t.Run("finds dependents of modB", func(t *testing.T) {
		deps := g.Dependents("example.com/modB", dt.Version("v0.3.0"))
		if len(deps) != 2 {
			t.Fatalf("expected 2 dependents, got %d", len(deps))
		}

		// Check both modA and modC are present (order not guaranteed)
		found := make(map[goutils.ModulePath]gogit.Dependent)
		for _, d := range deps {
			found[d.Module.Path] = d
		}

		depA, ok := found["example.com/modA"]
		if !ok {
			t.Fatal("expected modA in dependents")
		}
		if depA.CurrentVersion != "v0.1.0" {
			t.Errorf("expected modA current version v0.1.0, got %s", depA.CurrentVersion)
		}
		if depA.NewVersion != "v0.3.0" {
			t.Errorf("expected modA new version v0.3.0, got %s", depA.NewVersion)
		}

		depC, ok := found["example.com/modC"]
		if !ok {
			t.Fatal("expected modC in dependents")
		}
		if depC.CurrentVersion != "v0.2.0" {
			t.Errorf("expected modC current version v0.2.0, got %s", depC.CurrentVersion)
		}
	})

	t.Run("no dependents for unknown module", func(t *testing.T) {
		deps := g.Dependents("example.com/unknown", dt.Version("v1.0.0"))
		if len(deps) != 0 {
			t.Fatalf("expected 0 dependents, got %d", len(deps))
		}
	})

	t.Run("module does not depend on itself", func(t *testing.T) {
		deps := g.Dependents("example.com/modA", dt.Version("v1.0.0"))
		if len(deps) != 0 {
			t.Fatalf("expected 0 dependents for modA, got %d", len(deps))
		}
	})
}
