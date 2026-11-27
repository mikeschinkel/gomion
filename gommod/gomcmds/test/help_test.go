package gomcmds_test

import (
	"testing"

	"github.com/mikeschinkel/go-cliutil"
)

func TestHelp(t *testing.T) {
	tests := []struct {
		name   string
		words  []string
		exit   int
		stdout []string
	}{
		{"no words shows main help", nil, cliutil.ExitSuccess, []string{"COMMANDS:", "repo [setup]", "verify"}},
		{"help shows main help", []string{"help"}, cliutil.ExitSuccess, []string{"COMMANDS:"}},
		{"help help shows main help", []string{"help", "help"}, cliutil.ExitSuccess, []string{"COMMANDS:"}},
		{"help names one command", []string{"help", "verify"}, cliutil.ExitSuccess, []string{" verify [flags] [directory]", "--stream"}},
		{"help names a subcommand", []string{"help", "repo", "setup"}, cliutil.ExitSuccess, []string{" repo setup [--check] [dir...]", "--check"}},
		{"--help after a subcommand", []string{"repo", "workflows", "--help"}, cliutil.ExitSuccess, []string{" repo workflows [--check] [dir...]"}},
		{"repo alone lists its subcommands", []string{"repo"}, cliutil.ExitSuccess, []string{"setup", "workflows"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := run(t, nil, tt.words...)
			wantExit(t, r, tt.exit)
			wantContains(t, "stdout", r.Stdout, tt.stdout...)
		})
	}
}

func TestHelpUnknownCommandFails(t *testing.T) {
	r := run(t, nil, "help", "nosuch")
	wantExit(t, r, cliutil.ExitKnownRuntimeError)
	wantContains(t, "error", r.Err.Error(), "unknown command: nosuch")
}

// TestHelpSucceedsWithUnparseableConfig proves help does not parse config, so
// a bad scan_dirs entry cannot block it
func TestHelpSucceedsWithUnparseableConfig(t *testing.T) {
	r := run(t, []string{""}, "help")
	wantExit(t, r, cliutil.ExitSuccess)
}
