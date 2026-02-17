package gompkg_test

import (
	"context"
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
	"github.com/mikeschinkel/gomion/gommod/gomion"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

// TestParseCommitPlan verifies conversion from config layer (CommitPlanV1) to runtime layer (CommitPlan)
func TestParseCommitPlan(t *testing.T) {
	tests := []struct {
		name    string
		input   gomcfg.CommitPlanV1
		wantErr bool
		verify  func(t *testing.T, plan *gompkg.CommitPlan)
	}{
		{
			name: "empty plan",
			input: gomcfg.CommitPlanV1{
				Version:     1,
				RepoDir:     "/test/repo",
				CommitScope: string(gomion.RepoScope),
				ModulePath:  "",
				Filesets:    []gomcfg.PlanFilesetV1{},
			},
			wantErr: false,
			verify: func(t *testing.T, plan *gompkg.CommitPlan) {
				if plan.NumFiles() != 0 {
					t.Errorf("expected 0 files, got %d", plan.NumFiles())
				}
				if len(plan.Filesets) != 0 {
					t.Errorf("expected 0 filesets, got %d", len(plan.Filesets))
				}
			},
		},
		{
			name: "single fileset with files",
			input: gomcfg.CommitPlanV1{
				Version:     1,
				RepoDir:     "/test/repo",
				CommitScope: string(gomion.ModuleScope),
				ModulePath:  "gommod",
				Filesets: []gomcfg.PlanFilesetV1{
					{
						RelPath: "gommod",
						Intents: []gomcfg.PlanIntentV1{
							{
								Intent: "commit",
								Files:  []string{"gommod/run.go", "gommod/config.go"},
							},
							{
								Intent: "exclude",
								Files:  []string{"gommod/test.go"},
							},
						},
					},
				},
			},
			wantErr: false,
			verify: func(t *testing.T, plan *gompkg.CommitPlan) {
				if len(plan.Filesets) != 1 {
					t.Fatalf("expected 1 fileset, got %d", len(plan.Filesets))
				}

				fs := plan.Filesets[0]
				if string(fs.RelPath) != "gommod" {
					t.Errorf("fileset RelPath = %v, want gommod", fs.RelPath)
				}

				// Verify NumFiles
				expectedCount := 3 // 2 commit + 1 exclude
				if plan.NumFiles() != expectedCount {
					t.Errorf("NumFiles() = %d, want %d", plan.NumFiles(), expectedCount)
				}

				// Check individual files and their intents
				commitFile1 := dt.RelFilepath("gommod/run.go")
				if intent := plan.GetFileIntent(commitFile1); intent != gomion.CommitIntent {
					t.Errorf("GetFileIntent(%s) = %v, want %v", commitFile1, intent, gomion.CommitIntent)
				}

				commitFile2 := dt.RelFilepath("gommod/config.go")
				if intent := plan.GetFileIntent(commitFile2); intent != gomion.CommitIntent {
					t.Errorf("GetFileIntent(%s) = %v, want %v", commitFile2, intent, gomion.CommitIntent)
				}

				excludeFile := dt.RelFilepath("gommod/test.go")
				if intent := plan.GetFileIntent(excludeFile); intent != gomion.GitExcludeIntent {
					t.Errorf("GetFileIntent(%s) = %v, want %v", excludeFile, intent, gomion.GitExcludeIntent)
				}
			},
		},
		{
			name: "multiple filesets",
			input: gomcfg.CommitPlanV1{
				Version:     1,
				RepoDir:     "/test/repo",
				CommitScope: string(gomion.RepoScope),
				ModulePath:  "",
				Filesets: []gomcfg.PlanFilesetV1{
					{
						RelPath: "",
						Intents: []gomcfg.PlanIntentV1{
							{
								Intent: "commit",
								Files:  []string{"README.md", "PLAN.md"},
							},
						},
					},
					{
						RelPath: "gommod",
						Intents: []gomcfg.PlanIntentV1{
							{
								Intent: "commit",
								Files:  []string{"gommod/run.go"},
							},
						},
					},
				},
			},
			wantErr: false,
			verify: func(t *testing.T, plan *gompkg.CommitPlan) {
				if len(plan.Filesets) != 2 {
					t.Fatalf("expected 2 filesets, got %d", len(plan.Filesets))
				}

				// Check non-module fileset
				if plan.Filesets[0].RelPath != "" {
					t.Errorf("Filesets[0].RelPath = %v, want empty string", plan.Filesets[0].RelPath)
				}
				if plan.Filesets[0].NumFiles() != 2 {
					t.Errorf("Filesets[0] NumFiles = %d, want 2", plan.Filesets[0].NumFiles())
				}

				// Check gommod fileset
				if string(plan.Filesets[1].RelPath) != "gommod" {
					t.Errorf("Filesets[1].RelPath = %v, want gommod", plan.Filesets[1].RelPath)
				}
				if plan.Filesets[1].NumFiles() != 1 {
					t.Errorf("Filesets[1] NumFiles = %d, want 1", plan.Filesets[1].NumFiles())
				}
			},
		},
		{
			name: "invalid version",
			input: gomcfg.CommitPlanV1{
				Version:  99,
				RepoDir:  "/test/repo",
				Filesets: []gomcfg.PlanFilesetV1{},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan, err := gompkg.ParseCommitPlan(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.verify != nil {
				tt.verify(t, plan)
			}
		})
	}
}

// TestToConfigV1 verifies conversion from runtime layer (CommitPlan) to config layer (CommitPlanV1)
func TestToConfigV1(t *testing.T) {
	tests := []struct {
		name   string
		setup  func() *gompkg.CommitPlan
		verify func(t *testing.T, cfg *gomcfg.CommitPlanV1)
	}{
		{
			name: "empty plan",
			setup: func() *gompkg.CommitPlan {
				return gompkg.NewCommitPlan("/test/repo", 0)
			},
			verify: func(t *testing.T, cfg *gomcfg.CommitPlanV1) {
				if cfg.Version != 1 {
					t.Errorf("Version = %v, want 1", cfg.Version)
				}
				if cfg.RepoDir != "/test/repo" {
					t.Errorf("RepoDir = %v, want /test/repo", cfg.RepoDir)
				}
				// ToConfigV1 always creates at least 1 fileset (non-module fileset)
				if len(cfg.Filesets) != 1 {
					t.Errorf("expected 1 fileset (non-module), got %d", len(cfg.Filesets))
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan := tt.setup()
			cfg := plan.ToConfigV1()

			if tt.verify != nil {
				tt.verify(t, cfg)
			}
		})
	}
}

// TestCommitPlan_ToConfigV1 tests the full round-trip conversion
func TestCommitPlan_ToConfigV1(t *testing.T) {
	type fields struct {
		RepoRoot    dt.DirPath
		CommitScope gomion.CommitScope
		ModulePath  dt.RelDirPath
	}
	tests := []struct {
		name   string
		fields fields
		want   gomcfg.CommitPlanV1
	}{
		{
			name: "example",
			fields: fields{
				RepoRoot:    ".",
				CommitScope: "module",
				ModulePath:  "gommod",
			},
		},
	}
	err := dt.EnsureUserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			cfgPlan, err := gomcfg.LoadCommitPlanV1(ctx, string(tt.fields.RepoRoot), gomcfg.CommitPlanV1Args{
				CommitScope: tt.fields.CommitScope,
				ModulePath:  tt.fields.ModulePath,
			})
			if err != nil {
				t.Fatal(err.Error())
				return
			}

			// Debug: log what we got
			t.Logf("Loaded plan: RepoDir=%s, Filesets=%d", cfgPlan.RepoDir, len(cfgPlan.Filesets))
			hasFiles := false
			for i, fs := range cfgPlan.Filesets {
				fileCount := 0
				for _, intent := range fs.Intents {
					fileCount += len(intent.Files)
				}
				t.Logf("  Fileset[%d]: RelPath=%s, Intents=%d, Files=%d", i, fs.RelPath, len(fs.Intents), fileCount)
				if fileCount > 0 {
					hasFiles = true
				}
			}

			if !hasFiles {
				t.Skip("No dirty files in working directory - test requires uncommitted changes to run")
			}

			plan, err := gompkg.ParseCommitPlan(cfgPlan)
			if err != nil {
				t.Fatal(err.Error())
				return
			}
			got := plan.ToConfigV1()
			if got.Version != 1 {
				t.Errorf("ToConfigV1().Version = %v, want %v", got.Version, 1)
			}
		})
	}
}

// TestCommitPlan_GetFile verifies GetFile and HasFile methods
func TestCommitPlan_GetFile(t *testing.T) {
	// Create a plan with some files
	cfg := gomcfg.CommitPlanV1{
		Version:     1,
		RepoDir:     "/test/repo",
		CommitScope: string(gomion.ModuleScope),
		ModulePath:  "gommod",
		Filesets: []gomcfg.PlanFilesetV1{
			{
				RelPath: "gommod",
				Intents: []gomcfg.PlanIntentV1{
					{
						Intent: "commit",
						Files:  []string{"gommod/run.go"},
					},
				},
			},
		},
	}

	plan, err := gompkg.ParseCommitPlan(cfg)
	if err != nil {
		t.Fatal(err)
	}

	// Test HasFile for existing file
	fp := dt.RelFilepath("gommod/run.go")
	if !plan.HasFile(fp) {
		t.Error("HasFile() = false, want true for gommod/run.go")
	}

	// Test GetFile for existing file
	file, found := plan.GetFile(fp)
	if !found {
		t.Error("GetFile() found = false, want true")
	}
	if file == nil {
		t.Error("GetFile() returned nil file")
	}

	// Test for non-existent file
	nonExistent := dt.RelFilepath("nonexistent.go")
	if plan.HasFile(nonExistent) {
		t.Error("HasFile() = true for non-existent file, want false")
	}

	_, found = plan.GetFile(nonExistent)
	if found {
		t.Error("GetFile() found = true for non-existent file, want false")
	}
}

// TestCommitPlan_Files verifies Files method returns all files
func TestCommitPlan_Files(t *testing.T) {
	cfg := gomcfg.CommitPlanV1{
		Version:     1,
		RepoDir:     "/test/repo",
		CommitScope: string(gomion.ModuleScope),
		ModulePath:  "gommod",
		Filesets: []gomcfg.PlanFilesetV1{
			{
				RelPath: "gommod",
				Intents: []gomcfg.PlanIntentV1{
					{
						Intent: "commit",
						Files:  []string{"gommod/run.go", "gommod/config.go"},
					},
					{
						Intent: "exclude",
						Files:  []string{"gommod/test.go"},
					},
				},
			},
		},
	}

	plan, err := gompkg.ParseCommitPlan(cfg)
	if err != nil {
		t.Fatal(err)
	}

	files := plan.FilesSlice()
	if len(files) != 3 {
		t.Errorf("FilesSlice() returned %d files, want 3", len(files))
	}

	// Verify all files are present
	fileMap := make(map[string]bool)
	for _, f := range files {
		fileMap[string(f.Path)] = true
	}

	expectedFiles := []string{"gommod/run.go", "gommod/config.go", "gommod/test.go"}
	for _, expected := range expectedFiles {
		if !fileMap[expected] {
			t.Errorf("FilesSlice() missing %s", expected)
		}
	}
}

// TestCommitPlan_GetSetFileIntent verifies intent management
func TestCommitPlan_GetSetFileIntent(t *testing.T) {
	cfg := gomcfg.CommitPlanV1{
		Version:     1,
		RepoDir:     "/test/repo",
		CommitScope: string(gomion.ModuleScope),
		ModulePath:  "gommod",
		Filesets: []gomcfg.PlanFilesetV1{
			{
				RelPath: "gommod",
				Intents: []gomcfg.PlanIntentV1{
					{
						Intent: "commit",
						Files:  []string{"gommod/run.go"},
					},
				},
			},
		},
	}

	plan, err := gompkg.ParseCommitPlan(cfg)
	if err != nil {
		t.Fatal(err)
	}

	fp := dt.RelFilepath("gommod/run.go")

	// Test GetFileIntent
	intent := plan.GetFileIntent(fp)
	if intent != gomion.CommitIntent {
		t.Errorf("GetFileIntent() = %v, want %v", intent, gomion.CommitIntent)
	}

	// Test SetFileIntent
	plan.SetFileIntent(fp, gomion.OmitIntent)
	intent = plan.GetFileIntent(fp)
	if intent != gomion.OmitIntent {
		t.Errorf("After SetFileIntent, got %v, want %v", intent, gomion.OmitIntent)
	}
}

// TestCommitPlan_FindPlanFileset verifies finding filesets by path
func TestCommitPlan_FindPlanFileset(t *testing.T) {
	cfg := gomcfg.CommitPlanV1{
		Version:     1,
		RepoDir:     "/test/repo",
		CommitScope: string(gomion.RepoScope),
		ModulePath:  "",
		Filesets: []gomcfg.PlanFilesetV1{
			{
				RelPath: "gommod",
				Intents: []gomcfg.PlanIntentV1{
					{
						Intent: "commit",
						Files:  []string{"gommod/run.go"},
					},
				},
			},
		},
	}

	plan, err := gompkg.ParseCommitPlan(cfg)
	if err != nil {
		t.Fatal(err)
	}

	// Test finding existing fileset
	fs, err := plan.FindPlanFileset(dt.RelDirPath("gommod"))
	if err != nil {
		t.Errorf("FindPlanFileset(gommod) error = %v, want nil", err)
	}
	if fs == nil {
		t.Fatal("FindPlanFileset() returned nil fileset")
	}
	if string(fs.RelPath) != "gommod" {
		t.Errorf("fileset RelPath = %v, want gommod", fs.RelPath)
	}

	// Test finding non-existent fileset
	_, err = plan.FindPlanFileset(dt.RelDirPath("nonexistent"))
	if err == nil {
		t.Error("FindPlanFileset(nonexistent) error = nil, want error")
	}
}

// TestCommitPlan_HasFiles verifies HasFiles method
func TestCommitPlan_HasFiles(t *testing.T) {
	// Empty plan
	emptyPlan := gompkg.NewCommitPlan("/test/repo", 0)
	if emptyPlan.HasFiles() {
		t.Error("empty plan HasFiles() = true, want false")
	}

	// Plan with files
	cfg := gomcfg.CommitPlanV1{
		Version:     1,
		RepoDir:     "/test/repo",
		CommitScope: string(gomion.ModuleScope),
		ModulePath:  "gommod",
		Filesets: []gomcfg.PlanFilesetV1{
			{
				RelPath: "gommod",
				Intents: []gomcfg.PlanIntentV1{
					{
						Intent: "commit",
						Files:  []string{"gommod/run.go"},
					},
				},
			},
		},
	}

	plan, err := gompkg.ParseCommitPlan(cfg)
	if err != nil {
		t.Fatal(err)
	}

	if !plan.HasFiles() {
		t.Error("plan with files HasFiles() = false, want true")
	}
}
