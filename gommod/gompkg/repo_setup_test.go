package gompkg

import (
	"context"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-dt"
)

var updateGolden = flag.Bool("update", false, "rewrite testdata/repo_setup golden files")

// repoFixture is a repo's committed files, path => content
type repoFixture map[string]string

func goModFile(modPath, goVersion string) string {
	return "module " + modPath + "\n\ngo " + goVersion + "\n"
}

// rootAndNestedFixture has a root, a nested library, an executable, test
// modules for each library and an example
func rootAndNestedFixture() repoFixture {
	return repoFixture{
		"go.mod":                       goModFile("github.com/acme/go-thing", "1.27"),
		"thing.go":                     "package thing\n",
		"test/go.mod":                  goModFile("github.com/acme/go-thing/test", "1.27"),
		"dtx/go.mod":                   goModFile("github.com/acme/go-thing/dtx", "1.27"),
		"dtx/test/go.mod":              goModFile("github.com/acme/go-thing/dtx/test", "1.27"),
		"cmd/tool/go.mod":              goModFile("github.com/acme/go-thing/cmd/tool", "1.27"),
		"examples/basic_usage/go.mod":  goModFile("example", "1.27"),
		"dtx/testdata/x/go.mod":        goModFile("ignored/testdata", "1.27"),
		".endless/worktrees/a/go.mod":  goModFile("ignored/endless", "1.27"),
		".github/workflows/deploy.yml": "name: Deploy\n",
	}
}

// rootOnlyFixture has just a root module, its test module and an example
func rootOnlyFixture() repoFixture {
	return repoFixture{
		"go.mod":                      goModFile("github.com/acme/go-solo", "1.27"),
		"test/go.mod":                 goModFile("github.com/acme/go-solo/test", "1.27"),
		"examples/basic_usage/go.mod": goModFile("example", "1.27"),
	}
}

// noRootFixture is shaped like go-tealeaves: nested modules only, one of
// them declaring a path that does not match its directory
func noRootFixture() repoFixture {
	return repoFixture{
		"teaa/go.mod":          goModFile("github.com/acme/go-leaves/teaa", "1.27"),
		"teab/go.mod":          goModFile("github.com/acme/go-leaves/teab", "1.27"),
		"teab/examples/go.mod": goModFile("github.com/acme/go-leaves/teab/examples", "1.27"),
		"cmd/tlcli/go.mod":     goModFile("github.com/acme/go-leaves/tlcli", "1.27"),
		"site/examples/go.mod": goModFile("github.com/acme/go-leaves/site/examples", "1.27"),
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// newFixtureRepo writes files into a new git repo and commits them all
func newFixtureRepo(t *testing.T, files repoFixture) dt.DirPath {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		writeFixtureFile(t, dir, name, content)
	}
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "add", "-A", "-f")
	runGit(t, dir, "commit", "-q", "-m", "fixture")
	return dt.DirPath(dir)
}

func writeFixtureFile(t *testing.T, dir, name, content string) {
	t.Helper()
	full := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadRepoLayout_ClassifiesModules(t *testing.T) {
	root := newFixtureRepo(t, rootAndNestedFixture())
	// An untracked go.mod is invisible to CI, so it is invisible here too
	writeFixtureFile(t, string(root), "scratch/go.mod", goModFile("untracked", "1.27"))

	layout, err := LoadRepoLayout(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if layout.RepoModulePath != "github.com/acme/go-thing" {
		t.Errorf("RepoModulePath = %q", layout.RepoModulePath)
	}

	want := map[string]struct {
		role  RepoModuleRole
		owner string
	}{
		".":                    {RootRepoModuleRole, ""},
		"cmd/tool":             {ReleasableRepoModuleRole, ""},
		"dtx":                  {ReleasableRepoModuleRole, ""},
		"dtx/test":             {TestRepoModuleRole, "dtx"},
		"examples/basic_usage": {ExampleRepoModuleRole, "."},
		"test":                 {TestRepoModuleRole, "."},
	}
	if len(layout.Modules) != len(want) {
		t.Fatalf("got %d modules, want %d: %+v", len(layout.Modules), len(want), layout.Modules)
	}
	for _, m := range layout.Modules {
		w, ok := want[m.Dir]
		if !ok {
			t.Errorf("unexpected module %q", m.Dir)
			continue
		}
		if m.Role != w.role || m.Owner != w.owner {
			t.Errorf("%s: role %s owner %q, want role %s owner %q", m.Dir, m.Role, m.Owner, w.role, w.owner)
		}
	}
}

func TestLoadRepoLayout_NoRootDerivesRepoModulePath(t *testing.T) {
	layout, err := LoadRepoLayout(context.Background(), newFixtureRepo(t, noRootFixture()))
	if err != nil {
		t.Fatal(err)
	}
	if layout.HasRoot() {
		t.Error("HasRoot() = true for a repo with no root go.mod")
	}
	// cmd/tlcli declares .../tlcli, so it does not vote; teaa and teab do
	if layout.RepoModulePath != "github.com/acme/go-leaves" {
		t.Errorf("RepoModulePath = %q", layout.RepoModulePath)
	}
	for _, m := range layout.Modules {
		if m.Dir == "site/examples" && (m.Role != ExampleRepoModuleRole || m.Owner != "") {
			t.Errorf("site/examples: role %s owner %q, want an unowned example", m.Role, m.Owner)
		}
	}
}

// TestRenderWorkflows_Golden pins the whole of each generated file. Run with
// -update to rewrite the golden files after an intended template change.
func TestRenderWorkflows_Golden(t *testing.T) {
	cases := map[string]repoFixture{
		"root_and_nested": rootAndNestedFixture(),
		"root_only":       rootOnlyFixture(),
		"no_root":         noRootFixture(),
	}
	for name, fixture := range cases {
		t.Run(name, func(t *testing.T) {
			layout, err := LoadRepoLayout(context.Background(), newFixtureRepo(t, fixture))
			if err != nil {
				t.Fatal(err)
			}
			files, err := RenderWorkflows(layout)
			if err != nil {
				t.Fatal(err)
			}
			for _, file := range WorkflowFiles {
				golden := filepath.Join("testdata", "repo_setup", name, file)
				if *updateGolden {
					if err := os.MkdirAll(filepath.Dir(golden), 0755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(golden, files[file], 0644); err != nil {
						t.Fatal(err)
					}
					continue
				}
				want, err := os.ReadFile(golden)
				if err != nil {
					t.Fatalf("%v (run with -update to create it)", err)
				}
				if string(files[file]) != string(want) {
					t.Errorf("%s differs from %s; run with -update if intended", file, golden)
				}
			}
		})
	}
}

func TestRenderWorkflows_Contents(t *testing.T) {
	layout, err := LoadRepoLayout(context.Background(), newFixtureRepo(t, rootAndNestedFixture()))
	if err != nil {
		t.Fatal(err)
	}
	files, err := RenderWorkflows(layout)
	if err != nil {
		t.Fatal(err)
	}
	release := string(files["release.yml"])
	test := string(files["test.yml"])

	for _, s := range []string{
		"          - root\n          - cmd/tool\n          - dtx\n",
		"REPO_MODULE_PATH: 'github.com/acme/go-thing'",
		`TAG="$MODULE/$VERSION"`,
		"contains replace directives",
		"already exists",
		`git tag -l "$MODULE/v*"`,
		"PATHS=(-- . ':(exclude)cmd/tool' ':(exclude)dtx' ':(exclude).endless')",
		"make_latest: ${{ inputs.module == 'root' && 'true' || 'false' }}",
		`TESTS="dtx/test"`,
		`EXAMPLES="examples/basic_usage"`,
	} {
		if !strings.Contains(release, s) {
			t.Errorf("release.yml lacks %q", s)
		}
	}
	for _, s := range []string{
		"dir: [ '.', 'cmd/tool', 'dtx', 'dtx/test', 'test' ]",
		"dir: [ '.', 'cmd/tool', 'dtx' ]",
		"for dir in examples/basic_usage; do",
		"for dir in . cmd/tool dtx dtx/test examples/basic_usage test; do",
	} {
		if !strings.Contains(test, s) {
			t.Errorf("test.yml lacks %q", s)
		}
	}
	for name, content := range files {
		for _, s := range []string{
			"GOWORK: 'off'",
			"GO_VERSION: '1.27'",
			"runs-on: ubuntu-26.04",
			"actions/checkout@v7",
			"actions/setup-go@v7",
			"# Generated by 'gomion repo workflows'; do not edit.",
		} {
			if !strings.Contains(string(content), s) {
				t.Errorf("%s lacks %q", name, s)
			}
		}
		for _, s := range []string{"ubuntu-latest", "GOEXPERIMENT", "@v4", "@v5", "@v2"} {
			if strings.Contains(string(content), s) {
				t.Errorf("%s contains %q", name, s)
			}
		}
		// Every setup-go must turn its own cache off
		if strings.Count(string(content), "actions/setup-go@") != strings.Count(string(content), "cache: false") {
			t.Errorf("%s: a setup-go step leaves its cache on", name)
		}
	}
}

func TestRenderWorkflows_NoRootMarksEveryReleaseLatest(t *testing.T) {
	layout, err := LoadRepoLayout(context.Background(), newFixtureRepo(t, noRootFixture()))
	if err != nil {
		t.Fatal(err)
	}
	files, err := RenderWorkflows(layout)
	if err != nil {
		t.Fatal(err)
	}
	release := string(files["release.yml"])
	if !strings.Contains(release, "make_latest: 'true'") {
		t.Error("release.yml does not mark releases latest in a repo with no root")
	}
	if strings.Contains(release, "- root\n") {
		t.Error("release.yml offers a root choice in a repo with no root module")
	}
}

func TestWorkflowsStep_CheckThenWrite(t *testing.T) {
	ctx := context.Background()
	root := newFixtureRepo(t, rootOnlyFixture())
	steps := []RepoSetupStep{&WorkflowsStep{}}

	result, err := RunRepoSetup(ctx, RepoSetupArgs{Dir: root, Steps: steps, Check: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Changes) != 2 || result.Changes[0].Detail != "missing" {
		t.Fatalf("check on a bare repo: %+v", result.Changes)
	}
	if _, err := os.Stat(filepath.Join(string(root), WorkflowsDir)); !os.IsNotExist(err) {
		t.Fatal("--check wrote the workflows directory")
	}

	result, err = RunRepoSetup(ctx, RepoSetupArgs{Dir: root, Steps: steps})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Changes) != 2 || result.Changes[0].Detail != "written" {
		t.Fatalf("write: %+v", result.Changes)
	}

	result, err = RunRepoSetup(ctx, RepoSetupArgs{Dir: root, Steps: steps, Check: true})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Clean() {
		t.Fatalf("check after write: %+v", result.Changes)
	}

	writeFixtureFile(t, string(root), ".github/workflows/test.yml", "hand edited\n")
	result, err = RunRepoSetup(ctx, RepoSetupArgs{Dir: root, Steps: steps, Check: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Changes) != 1 || result.Changes[0].Detail != "differs from generated" {
		t.Fatalf("check after a hand edit: %+v", result.Changes)
	}
}

func TestGoMinimumStep_RaisesAndTidies(t *testing.T) {
	ctx := context.Background()
	root := newFixtureRepo(t, repoFixture{
		"go.mod":      "module github.com/acme/go-old\n\ngo 1.25.3\n\ntoolchain go1.25.5\n",
		"old.go":      "package old\n",
		"test/go.mod": goModFile("github.com/acme/go-old/test", "1.27"),
	})
	steps := []RepoSetupStep{&GoMinimumStep{Minimum: GoMinimumVersion}}

	result, err := RunRepoSetup(ctx, RepoSetupArgs{Dir: root, Steps: steps, Check: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Changes) != 1 || result.Changes[0].Path != "go.mod" || result.Changes[0].Detail != "go 1.25.3 -> 1.27" {
		t.Fatalf("check: %+v", result.Changes)
	}
	content, _ := os.ReadFile(filepath.Join(string(root), "go.mod"))
	if !strings.Contains(string(content), "go 1.25.3") {
		t.Fatal("--check changed go.mod")
	}

	result, err = RunRepoSetup(ctx, RepoSetupArgs{Dir: root, Steps: steps})
	if err != nil {
		t.Fatal(err)
	}
	if result.Refused() || len(result.Changes) != 1 {
		t.Fatalf("write: %+v", result.Changes)
	}
	content, _ = os.ReadFile(filepath.Join(string(root), "go.mod"))
	if !strings.Contains(string(content), "go 1.27\n") || strings.Contains(string(content), "toolchain") {
		t.Fatalf("go.mod after raise:\n%s", content)
	}
}

func TestGoMinimumStep_RefusesDirtyGoMod(t *testing.T) {
	ctx := context.Background()
	root := newFixtureRepo(t, repoFixture{
		"go.mod": goModFile("github.com/acme/go-old", "1.25.3"),
	})
	// Someone else's work in progress
	before := goModFile("github.com/acme/go-old", "1.25.3") + "\n// in progress\n"
	writeFixtureFile(t, string(root), "go.mod", before)

	result, err := RunRepoSetup(ctx, RepoSetupArgs{
		Dir:   root,
		Steps: []RepoSetupStep{&GoMinimumStep{Minimum: GoMinimumVersion}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Refused() {
		t.Fatalf("a dirty go.mod was not refused: %+v", result.Changes)
	}
	after, _ := os.ReadFile(filepath.Join(string(root), "go.mod"))
	if string(after) != before {
		t.Fatalf("a refused go.mod was changed:\n%s", after)
	}
}

// TestRepoSetup_DryRunGoPkgs runs `gomion repo setup` on a local clone of
// each repo named in GOMION_DRYRUN_REPOS (space separated) under
// GOMION_DRYRUN_GOPKGS. The clones sit side by side under a directory named
// go-pkgs, so the relative replace directives between them still resolve.
// Repos also named in GOMION_DRYRUN_WORKFLOWS_ONLY run only the workflows
// step, for a repo whose committed go.mod files cannot be tidied yet. When
// GOMION_DRYRUN_ACTIONLINT names an actionlint config, every generated
// workflow must pass actionlint, shellcheck included. Skipped unless the first two are set.
func TestRepoSetup_DryRunGoPkgs(t *testing.T) {
	src := os.Getenv("GOMION_DRYRUN_GOPKGS")
	repos := strings.Fields(os.Getenv("GOMION_DRYRUN_REPOS"))
	workflowsOnly := strings.Fields(os.Getenv("GOMION_DRYRUN_WORKFLOWS_ONLY"))
	actionlintConfig := os.Getenv("GOMION_DRYRUN_ACTIONLINT")
	if src == "" || len(repos) == 0 {
		t.Skip("GOMION_DRYRUN_GOPKGS and GOMION_DRYRUN_REPOS not set")
	}
	parent := filepath.Join(t.TempDir(), "go-pkgs")
	if err := os.MkdirAll(parent, 0755); err != nil {
		t.Fatal(err)
	}
	for _, repo := range repos {
		runGit(t, parent, "clone", "-q", "--local", filepath.Join(src, repo), repo)
	}

	var generated []string
	for _, repo := range repos {
		t.Run(repo, func(t *testing.T) {
			var steps []RepoSetupStep
			dir := dt.DirPath(filepath.Join(parent, repo))
			if slices.Contains(workflowsOnly, repo) {
				steps = []RepoSetupStep{&WorkflowsStep{}}
			}
			result, err := RunRepoSetup(context.Background(), RepoSetupArgs{Dir: dir, Steps: steps})
			if err != nil {
				t.Fatal(err)
			}
			if result.Refused() {
				t.Fatalf("refused: %+v", result.Changes)
			}
			result, err = RunRepoSetup(context.Background(), RepoSetupArgs{Dir: dir, Steps: steps, Check: true})
			if err != nil {
				t.Fatal(err)
			}
			if !result.Clean() {
				t.Fatalf("not clean after setup: %+v", result.Changes)
			}
			for _, file := range WorkflowFiles {
				generated = append(generated, filepath.Join(repo, WorkflowsDir, file))
			}
		})
	}

	if actionlintConfig == "" {
		return
	}
	t.Run("actionlint", func(t *testing.T) {
		// actionlint lints the shell in run: blocks only when shellcheck is
		// on PATH, and silently skips it otherwise
		if _, err := exec.LookPath("shellcheck"); err != nil {
			t.Fatal("shellcheck is not on PATH, so actionlint would skip the run: blocks")
		}
		args := append([]string{"run", "github.com/rhysd/actionlint/cmd/actionlint@v1.7.12",
			"-config-file", actionlintConfig}, generated...)
		cmd := exec.Command("go", args...)
		cmd.Dir = parent
		cmd.Env = append(os.Environ(), "GOWORK=off")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("actionlint: %v\n%s", err, out)
		}
	})
}
