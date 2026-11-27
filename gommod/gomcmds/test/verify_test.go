package gomcmds_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gomcmds"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// TestVerifyArgumentErrors covers only command lines rejected before any tool
// runs
func TestVerifyArgumentErrors(t *testing.T) {
	for _, words := range [][]string{
		{"verify", "a", "b"},
		{"verify", "--bogus"},
		{"verify", "--verbose"},
		{"verify", "--tool-timeout", "soon"},
		{"verify", "--tool-timeout"},
		{"verify", "--json=perhaps"},
		{"--stream", "verify"},
	} {
		r := run(t, nil, words...)
		wantExit(t, r, cliutil.ExitFlagsParseError)
	}
}

// TestVerifyStreamPrintsEachLineOnce proves that with --stream a tool's output
// prints live and the after-tool report leaves it out, and that without it the
// output prints once, in the report
func TestVerifyStreamPrintsEachLineOnce(t *testing.T) {
	lines := []string{"first line", "second line"}
	result := goutils.ToolResult{Name: "vet", Command: "go vet ./...", Output: strings.Join(lines, "\n")}

	for _, stream := range []bool{true, false} {
		var stdout, stderr bytes.Buffer
		w := cliutil.NewWriter(&cliutil.WriterArgs{
			IO:        dt.NewStdIO(&stdout, &stderr, strings.NewReader("")),
			Verbosity: cliutil.LowVerbosity,
		})
		onProgress, onOutputLine := gomcmds.VerifyCallbacks(w, false, stream)
		for _, line := range lines {
			onOutputLine("vet", line)
		}
		onProgress(result)

		for _, line := range lines {
			if n := strings.Count(stdout.String(), line); n != 1 {
				t.Errorf("stream=%v: %q printed %d times:\n%s", stream, line, n, stdout.String())
			}
		}
		wantContains(t, "stdout", stdout.String(), "$ go vet ./...")
	}
}

func TestVerifyJSONPrintsNoProgress(t *testing.T) {
	var stdout, stderr bytes.Buffer
	w := cliutil.NewWriter(&cliutil.WriterArgs{
		IO:        dt.NewStdIO(&stdout, &stderr, strings.NewReader("")),
		Verbosity: cliutil.LowVerbosity,
	})
	onProgress, onOutputLine := gomcmds.VerifyCallbacks(w, true, false)
	onOutputLine("vet", "a line")
	onProgress(goutils.ToolResult{Name: "vet", Command: "go vet ./...", Output: "a line"})
	if stdout.Len() != 0 {
		t.Errorf("JSON mode printed progress:\n%s", stdout.String())
	}
}
