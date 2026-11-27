package gomcmds_test

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-cliutil/cliutiltest"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-fsfix"
	"github.com/mikeschinkel/gomion/gommod"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
	"github.com/mikeschinkel/gomion/gommod/gomion"
)

// run runs a gomion command line in-process on the real registry, with
// gomion's global flags and a root config holding scanDirs
func run(t *testing.T, scanDirs []string, words ...string) cliutiltest.Result {
	t.Helper()
	return cliutiltest.Run(t, cliutiltest.Args{
		CommandLine: words,
		AppInfo:     gommod.AppInfo(),
		Options:     gomion.NewOptions,
		Config: func(cliutil.ConfigArgs) (cliutil.Config, error) {
			cfg := gomcfg.NewRootConfigV1()
			cfg.ScanDirs = scanDirs
			return cfg, nil
		},
	})
}

// goMod returns a go.mod declaring modPath at Go 1.27
func goMod(modPath string) string {
	return "module " + modPath + "\n\ngo 1.27\n"
}

// newRepos creates one git repo per entry of repos under a new temp dir,
// each holding the files given (path => content) committed, and returns the
// temp dir and each repo's dir in the order named
func newRepos(t *testing.T, repos map[string]map[string]string, order ...string) (root dt.DirPath, dirs []dt.DirPath) {
	t.Helper()
	rf := fsfix.NewRootFixture("gomcmds-test")
	for _, name := range order {
		df := rf.AddDirFixture(t, dt.PathSegments(name), nil)
		for path, content := range repos[name] {
			df.AddFileFixture(t, dt.RelFilepath(path), &fsfix.FileFixtureArgs{Content: content})
		}
	}
	rf.Create(t)
	t.Cleanup(rf.Cleanup)
	root = rf.Dir()
	for _, name := range order {
		dir := dt.DirPathJoin(root, name)
		git(t, dir, "init", "-q")
		git(t, dir, "add", "-A")
		git(t, dir, "commit", "-q", "-m", "fixture")
		dirs = append(dirs, dir)
	}
	return root, dirs
}

func git(t *testing.T, dir dt.DirPath, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = string(dir)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com",
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// wantExit fails the test when the run's exit code is not want
func wantExit(t *testing.T, r cliutiltest.Result, want int) {
	t.Helper()
	if r.ExitCode != want {
		t.Fatalf("exit code = %d, want %d\nerr: %v\nstdout:\n%s\nstderr:\n%s", r.ExitCode, want, r.Err, r.Stdout, r.Stderr)
	}
}

// wantContains fails the test when s does not hold each of subs
func wantContains(t *testing.T, label, s string, subs ...string) {
	t.Helper()
	for _, sub := range subs {
		if !strings.Contains(s, sub) {
			t.Errorf("%s does not contain %q:\n%s", label, sub, s)
		}
	}
}

// wantNotContains fails the test when s holds any of subs
func wantNotContains(t *testing.T, label, s string, subs ...string) {
	t.Helper()
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			t.Errorf("%s contains %q:\n%s", label, sub, s)
		}
	}
}
