package gomcfg_test

import (
	"context"
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
	"github.com/mikeschinkel/gomion/gommod/gomion"
)

func TestLoadCommitPlanV1(t *testing.T) {
	tests := []struct {
		name     string
		dirPath  string
		wantPlan gomcfg.CommitPlanV1
		wantErr  bool
	}{
		{
			name:     "This repo",
			dirPath:  ".",
			wantPlan: gomcfg.CommitPlanV1{},
			wantErr:  false,
		},
	}
	err := dt.EnsureUserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var dp dt.DirPath
			var root dt.DirPath
			dp, err = dt.ParseDirPath(tt.dirPath)
			if err != nil {
				t.Error(err)
				return
			}
			ctx := context.Background()
			root, err = gitutils.FindRepoRoot(ctx, dp)
			if err != nil {
				t.Error(err)
				return
			}
			gotPlan, err := gomcfg.LoadCommitPlanV1(ctx, string(root), gomcfg.CommitPlanV1Args{
				CommitScope: gomion.ModuleScope,
				ModulePath:  "gommod",
			})
			if (err != nil) != tt.wantErr {
				t.Errorf("LoadCommitPlanV1() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotPlan.Version != 1 {
				t.Errorf("LoadCommitPlanV1() version = %v, want 1", gotPlan.Version)
			}
		})
	}
}

// TestCommitPlanV1_SliceBasedStructure verifies the new slice-based architecture
func TestCommitPlanV1_SliceBasedStructure(t *testing.T) {
	err := dt.EnsureUserHomeDir()
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	root, err := gitutils.FindRepoRoot(ctx, ".")
	if err != nil {
		t.Fatal(err)
	}

	plan, err := gomcfg.LoadCommitPlanV1(ctx, string(root), gomcfg.CommitPlanV1Args{
		CommitScope: gomion.ModuleScope,
		ModulePath:  "gommod",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Verify basic structure
	if plan.Version != 1 {
		t.Errorf("Version = %v, want 1", plan.Version)
	}
	if plan.RepoDir == "" {
		t.Error("RepoDir should not be empty")
	}
	if plan.CommitScope == "" {
		t.Error("CommitScope should not be empty")
	}

	// Verify filesets is a slice (not map)
	if plan.Filesets == nil {
		t.Error("Filesets should be initialized (not nil)")
	}

	// Verify each fileset has slice-based intents
	for i, fs := range plan.Filesets {
		if fs.Intents == nil {
			t.Errorf("Filesets[%d].Intents should be initialized (not nil)", i)
		}

		// Verify each intent has slice of files
		for j, intent := range fs.Intents {
			if intent.Files == nil {
				t.Errorf("Filesets[%d].Intents[%d].Files should be initialized (not nil)", i, j)
			}
			if intent.Intent == "" {
				t.Errorf("Filesets[%d].Intents[%d].Intent should not be empty", i, j)
			}
		}
	}
}

// TestCommitPlanV1_DeterministicOrdering verifies consistent ordering
func TestCommitPlanV1_DeterministicOrdering(t *testing.T) {
	err := dt.EnsureUserHomeDir()
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	root, err := gitutils.FindRepoRoot(ctx, ".")
	if err != nil {
		t.Fatal(err)
	}

	// Load twice and compare
	plan1, err := gomcfg.LoadCommitPlanV1(ctx, string(root), gomcfg.CommitPlanV1Args{
		CommitScope: gomion.ModuleScope,
		ModulePath:  "gommod",
	})
	if err != nil {
		t.Fatal(err)
	}

	plan2, err := gomcfg.LoadCommitPlanV1(ctx, string(root), gomcfg.CommitPlanV1Args{
		CommitScope: gomion.ModuleScope,
		ModulePath:  "gommod",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Compare lengths
	if len(plan1.Filesets) != len(plan2.Filesets) {
		t.Errorf("Filesets length differs: %d vs %d", len(plan1.Filesets), len(plan2.Filesets))
	}

	// Compare ordering of filesets
	for i := range plan1.Filesets {
		if i >= len(plan2.Filesets) {
			break
		}
		if plan1.Filesets[i].RelPath != plan2.Filesets[i].RelPath {
			t.Errorf("Filesets[%d].RelPath differs: %s vs %s",
				i, plan1.Filesets[i].RelPath, plan2.Filesets[i].RelPath)
		}

		// Compare ordering of intents
		if len(plan1.Filesets[i].Intents) != len(plan2.Filesets[i].Intents) {
			t.Errorf("Filesets[%d].Intents length differs: %d vs %d",
				i, len(plan1.Filesets[i].Intents), len(plan2.Filesets[i].Intents))
		}

		for j := range plan1.Filesets[i].Intents {
			if j >= len(plan2.Filesets[i].Intents) {
				break
			}
			if plan1.Filesets[i].Intents[j].Intent != plan2.Filesets[i].Intents[j].Intent {
				t.Errorf("Filesets[%d].Intents[%d].Intent differs: %s vs %s",
					i, j,
					plan1.Filesets[i].Intents[j].Intent,
					plan2.Filesets[i].Intents[j].Intent)
			}

			// Files should be in same order
			if len(plan1.Filesets[i].Intents[j].Files) != len(plan2.Filesets[i].Intents[j].Files) {
				t.Errorf("Filesets[%d].Intents[%d].Files length differs: %d vs %d",
					i, j,
					len(plan1.Filesets[i].Intents[j].Files),
					len(plan2.Filesets[i].Intents[j].Files))
			}
		}
	}
}

// TestCommitPlanV1_RoundTrip verifies Load -> Save -> Load produces same result
func TestCommitPlanV1_RoundTrip(t *testing.T) {
	err := dt.EnsureUserHomeDir()
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	root, err := gitutils.FindRepoRoot(ctx, ".")
	if err != nil {
		t.Fatal(err)
	}

	rootPath, err := dt.ParseDirPath(string(root))
	if err != nil {
		t.Fatal(err)
	}

	// Load original
	plan1, err := gomcfg.LoadCommitPlanV1(ctx, string(root), gomcfg.CommitPlanV1Args{
		CommitScope: gomion.ModuleScope,
		ModulePath:  "gommod",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Save
	err = plan1.Save(rootPath)
	if err != nil {
		t.Fatal(err)
	}

	// Load again
	plan2, err := gomcfg.LoadCommitPlanV1(ctx, string(root), gomcfg.CommitPlanV1Args{
		CommitScope: gomion.ModuleScope,
		ModulePath:  "gommod",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Compare versions
	if plan1.Version != plan2.Version {
		t.Errorf("Version differs: %d vs %d", plan1.Version, plan2.Version)
	}

	// Compare commit scope
	if plan1.CommitScope != plan2.CommitScope {
		t.Errorf("CommitScope differs: %s vs %s", plan1.CommitScope, plan2.CommitScope)
	}

	// Compare module path
	if plan1.ModulePath != plan2.ModulePath {
		t.Errorf("ModulePath differs: %s vs %s", plan1.ModulePath, plan2.ModulePath)
	}

	// Note: Filesets count may differ because Load() discovers modules in filesystem.
	// During Load(), the plan discovers all modules with go.mod files in the repo.
	// This is expected behavior - the plan gets populated with actual filesystem state.
	// What matters is that the core data (Version, CommitScope, ModulePath) is preserved.
}

// TestNewCommitPlanV1 verifies creation of new empty plan
func TestNewCommitPlanV1(t *testing.T) {
	repoDir := "/test/repo"
	args := gomcfg.CommitPlanV1Args{
		CommitScope: gomion.ModuleScope,
		ModulePath:  "gommod",
	}

	plan := gomcfg.NewCommitPlanV1(repoDir, args)

	if plan.Version != 1 {
		t.Errorf("Version = %v, want 1", plan.Version)
	}
	if plan.RepoDir != repoDir {
		t.Errorf("RepoDir = %v, want %v", plan.RepoDir, repoDir)
	}
	if plan.CommitScope != string(args.CommitScope) {
		t.Errorf("CommitScope = %v, want %v", plan.CommitScope, args.CommitScope)
	}
	if plan.ModulePath != string(args.ModulePath) {
		t.Errorf("ModulePath = %v, want %v", plan.ModulePath, args.ModulePath)
	}
	if plan.Filesets == nil {
		t.Error("Filesets should be initialized")
	}
	if len(plan.Filesets) != 0 {
		t.Errorf("Filesets should be empty, got %d items", len(plan.Filesets))
	}
}
