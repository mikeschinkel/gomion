package gomcmds_test

import (
	"path/filepath"
	"testing"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
)

// twoRepos creates repos alpha and beta, each a single Go 1.27 module with no
// CI workflows, and returns their dirs
func twoRepos(t *testing.T) (alpha, beta dt.DirPath) {
	t.Helper()
	_, dirs := newRepos(t, map[string]map[string]string{
		"alpha": {"go.mod": goMod("github.com/acme/alpha"), "alpha.go": "package alpha\n"},
		"beta":  {"go.mod": goMod("github.com/acme/beta"), "beta.go": "package beta\n"},
	}, "alpha", "beta")
	return dirs[0], dirs[1]
}

func workflowExists(t *testing.T, repo dt.DirPath, name string) bool {
	t.Helper()
	exists, err := dt.FilepathJoin(repo, dt.RelFilepath(filepath.Join(".github", "workflows", name))).Exists()
	if err != nil {
		t.Fatal(err)
	}
	return exists
}

func TestRepoSetupCheckSeveralDirs(t *testing.T) {
	alpha, beta := twoRepos(t)

	r := run(t, nil, "repo", "setup", "--check", string(alpha), string(beta))

	wantExit(t, r, cliutil.ExitKnownRuntimeError)
	wantContains(t, "stdout", r.Stdout,
		"alpha: 2 would change", "beta: 2 would change",
		"[workflows] .github/workflows/test.yml: missing",
	)
	if workflowExists(t, alpha, "test.yml") || workflowExists(t, beta, "test.yml") {
		t.Error("--check wrote a workflow")
	}
}

// TestRepoSetupCheckDotChecksOnlyDot proves the command words and --check are
// not taken as dirs: only the current directory's repo is checked
func TestRepoSetupCheckDotChecksOnlyDot(t *testing.T) {
	alpha, _ := twoRepos(t)
	t.Chdir(string(alpha))

	for _, words := range [][]string{
		{"repo", "setup", "--check", "."},
		{"repo", "setup", "--check"},
	} {
		r := run(t, nil, words...)
		wantExit(t, r, cliutil.ExitKnownRuntimeError)
		wantContains(t, "stdout", r.Stdout, "alpha: 2 would change")
		wantNotContains(t, "stdout", r.Stdout, "beta", "repo:", "setup:")
		wantNotContains(t, "stderr", r.Stderr, "chdir", "no such file")
	}
}

func TestRepoSetupWritesThenChecksClean(t *testing.T) {
	alpha, beta := twoRepos(t)

	r := run(t, nil, "repo", "setup", string(alpha), string(beta))
	wantExit(t, r, cliutil.ExitSuccess)
	wantContains(t, "stdout", r.Stdout, "alpha: 2 changed", "beta: 2 changed")
	for _, repo := range []dt.DirPath{alpha, beta} {
		for _, name := range []string{"test.yml", "release.yml"} {
			if !workflowExists(t, repo, name) {
				t.Errorf("%s: %s not written", repo, name)
			}
		}
	}

	r = run(t, nil, "repo", "setup", "--check", string(alpha), string(beta))
	wantExit(t, r, cliutil.ExitSuccess)
	wantContains(t, "stdout", r.Stdout, "alpha: up to date", "beta: up to date")
}

func TestRepoSetupMissingDirFailsButRunsTheRest(t *testing.T) {
	alpha, _ := twoRepos(t)
	missing := dt.DirPathJoin(alpha, "no-such-dir")

	r := run(t, nil, "repo", "setup", "--check", string(missing), string(alpha))

	wantExit(t, r, cliutil.ExitKnownRuntimeError)
	wantContains(t, "stdout", r.Stdout, "alpha: 2 would change")
}

func TestRepoWorkflows(t *testing.T) {
	alpha, beta := twoRepos(t)

	r := run(t, nil, "repo", "workflows", "--check", string(alpha), string(beta))
	wantExit(t, r, cliutil.ExitKnownRuntimeError)
	wantContains(t, "stdout", r.Stdout, "alpha: 2 would change", "beta: 2 would change")

	r = run(t, nil, "repo", "workflows", string(alpha))
	wantExit(t, r, cliutil.ExitSuccess)
	if !workflowExists(t, alpha, "release.yml") {
		t.Error("release.yml not written")
	}
	if workflowExists(t, beta, "release.yml") {
		t.Error("beta was not named, yet its workflow was written")
	}
}

func TestRepoWorkflowsDefaultsToDot(t *testing.T) {
	alpha, _ := twoRepos(t)
	t.Chdir(string(alpha))

	r := run(t, nil, "repo", "workflows", "--check")

	wantExit(t, r, cliutil.ExitKnownRuntimeError)
	wantContains(t, "stdout", r.Stdout, "alpha: 2 would change")
}

func TestRepoFlagErrors(t *testing.T) {
	for _, words := range [][]string{
		{"repo", "setup", "--bogus"},
		{"repo", "workflows", "--check=maybe"},
		{"--check", "repo", "setup"},
	} {
		r := run(t, nil, words...)
		wantExit(t, r, cliutil.ExitFlagsParseError)
	}
}
