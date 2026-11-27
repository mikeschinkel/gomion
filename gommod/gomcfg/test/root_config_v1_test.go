package gomcfg_test

import (
	"slices"
	"testing"

	"github.com/mikeschinkel/gomion/gommod/gomcfg"
)

func rootConfig(scanDirs, moduleSpecs []string) *gomcfg.RootConfigV1 {
	c := gomcfg.NewRootConfigV1()
	c.ScanDirs = scanDirs
	c.ModuleSpecs = moduleSpecs
	return c
}

// TestRootConfigV1Merge covers go-cfgstore's call project.Merge(cli): a project
// value wins only when set
func TestRootConfigV1Merge(t *testing.T) {
	tests := []struct {
		name        string
		cli         *gomcfg.RootConfigV1
		project     *gomcfg.RootConfigV1
		wantScan    []string
		wantModSpec []string
	}{
		{
			name:        "an empty project config keeps the CLI values",
			cli:         rootConfig([]string{"~/Projects"}, []string{"github.com/acme/*"}),
			project:     rootConfig(nil, nil),
			wantScan:    []string{"~/Projects"},
			wantModSpec: []string{"github.com/acme/*"},
		},
		{
			name:        "set project values replace the CLI values",
			cli:         rootConfig([]string{"~/Projects"}, []string{"github.com/acme/*"}),
			project:     rootConfig([]string{"~/work"}, []string{"github.com/other/*"}),
			wantScan:    []string{"~/work"},
			wantModSpec: []string{"github.com/other/*"},
		},
		{
			name:        "each key merges on its own",
			cli:         rootConfig([]string{"~/Projects"}, []string{"github.com/acme/*"}),
			project:     rootConfig(nil, []string{"github.com/other/*"}),
			wantScan:    []string{"~/Projects"},
			wantModSpec: []string{"github.com/other/*"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			merged, ok := tt.project.Merge(tt.cli).(*gomcfg.RootConfigV1)
			if !ok {
				t.Fatalf("Merge returned %T", merged)
			}
			if !slices.Equal(merged.ScanDirs, tt.wantScan) {
				t.Errorf("ScanDirs = %q, want %q", merged.ScanDirs, tt.wantScan)
			}
			if !slices.Equal(merged.ModuleSpecs, tt.wantModSpec) {
				t.Errorf("ModuleSpecs = %q, want %q", merged.ModuleSpecs, tt.wantModSpec)
			}
			if len(tt.cli.ScanDirs) == 0 {
				t.Error("Merge emptied the CLI config it was given")
			}
		})
	}
}
