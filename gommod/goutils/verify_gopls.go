package goutils

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"time"

	"github.com/mikeschinkel/go-dt"
)

// GoplsModulePath is the Go module path for gopls
const GoplsModulePath = "golang.org/x/tools/gopls@latest"

// goplsCheckCommand is the shell command to find all .go files and run gopls check on them.
// gopls check requires file paths, not package patterns like ./...
const goplsCheckCommand = `find . -name "*.go" -not -path "./vendor/*" -print0 | xargs -0 go run ` + GoplsModulePath + ` check`

// RunGopls runs `gopls check` on all .go files in the specified module directory.
// Uses find + xargs since gopls check requires file paths, not Go package patterns.
func RunGopls(ctx context.Context, moduleDir dt.DirPath, args ToolRunnerArgs) (result ToolResult) {
	var err error
	var cmd *exec.Cmd
	var timeout time.Duration
	var start time.Time

	result.Name = "gopls"
	result.Command = goplsCheckCommand
	result.Status = StatusRunning

	timeout = args.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start = time.Now()

	cmd = exec.CommandContext(ctx, "sh", "-c", goplsCheckCommand)
	cmd.Dir = string(moduleDir)

	result.Output, err = runCommandWithStreaming(cmd, "gopls", args.OnOutputLine)
	result.Duration = time.Since(start)

	if ctx.Err() == context.DeadlineExceeded {
		result.Status = StatusFailed
		result.Error = NewErr(ErrVerification, ErrGopls, ErrToolTimeout,
			"module", string(moduleDir),
		)
		goto end
	}

	// gopls only produces output when there are errors.
	// The shell pipeline exit status may not reflect gopls' exit code properly
	// (xargs returns 123 when invoked command fails, but sh pipeline returns
	// last command's status). Check for non-empty output as the reliable indicator.
	if len(strings.TrimSpace(result.Output)) > 0 {
		result.Status = StatusFailed
		result.Error = NewErr(ErrVerification, ErrGopls,
			"module", string(moduleDir),
			errors.New("gopls found issues"),
		)
		goto end
	}

	if err != nil {
		result.Status = StatusFailed
		result.Error = NewErr(ErrVerification, ErrGopls,
			"module", string(moduleDir),
			err,
		)
		goto end
	}

	result.Status = StatusPassed

end:
	return result
}
