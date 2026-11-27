package gomcmds_test

import (
	"testing"

	"github.com/mikeschinkel/go-cliutil"
)

// TestCommitArgumentErrors covers only command lines rejected before the TUI
// starts; E-2682 decides how the TUI itself is tested
func TestCommitArgumentErrors(t *testing.T) {
	for _, words := range [][]string{
		{"commit", "a", "b"},
		{"commit", "--bogus"},
		{"commit", "-x"},
		{"commit", "--verbosity", "9"},
	} {
		r := run(t, nil, words...)
		wantExit(t, r, cliutil.ExitFlagsParseError)
	}
}

func TestCommitUnparseableConfigIsAConfigParseError(t *testing.T) {
	r := run(t, []string{""}, "commit", ".")
	wantExit(t, r, cliutil.ExitConfigParseError)
}
