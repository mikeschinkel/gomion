package gomcmds_test

import (
	"testing"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
)

// alphaRequiresBeta creates repos alpha and beta under one scan dir, alpha
// requiring beta's module, and returns the scan dir and alpha's dir
func alphaRequiresBeta(t *testing.T) (root, alpha dt.DirPath) {
	t.Helper()
	root, dirs := newRepos(t, map[string]map[string]string{
		"alpha": {"go.mod": goMod("github.com/acme/alpha") + "\nrequire github.com/acme/beta v0.1.0\n"},
		"beta":  {"go.mod": goMod("github.com/acme/beta")},
	}, "alpha", "beta")
	return root, dirs[0]
}

// TestPlanScansConfiguredDirs proves plan finds the repo alpha requires under
// the configured scan_dirs
func TestPlanScansConfiguredDirs(t *testing.T) {
	root, alpha := alphaRequiresBeta(t)

	r := run(t, []string{string(root)}, "plan", string(alpha))

	wantExit(t, r, cliutil.ExitSuccess)
	wantContains(t, "stdout", r.Stdout, "Repo: ", "beta", "Module: ", "Summary:", "Initialized:")
}

func TestPlanDefaultsToDot(t *testing.T) {
	root, alpha := alphaRequiresBeta(t)
	t.Chdir(string(alpha))

	r := run(t, []string{string(root)}, "plan")

	wantExit(t, r, cliutil.ExitSuccess)
	wantContains(t, "stdout", r.Stdout, "Repo: ", "beta", "Summary:")
}

// TestPlanUnparseableConfigIsAConfigParseError proves plan parses config in
// ApplyConfig, so a bad scan_dirs entry maps to ExitConfigParseError
func TestPlanUnparseableConfigIsAConfigParseError(t *testing.T) {
	r := run(t, []string{""}, "plan", ".")
	wantExit(t, r, cliutil.ExitConfigParseError)
}

func TestPlanArgumentErrors(t *testing.T) {
	for _, words := range [][]string{
		{"plan", "a", "b"},
		{"plan", "--bogus"},
	} {
		r := run(t, nil, words...)
		wantExit(t, r, cliutil.ExitFlagsParseError)
	}
}
