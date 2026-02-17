package goutils

import (
	"context"
	"os/exec"
	"time"

	"github.com/mikeschinkel/go-dt"
)

// DefaultLintVersion is the default golangci-lint version to use
const DefaultLintVersion = "v2.1.6"

// LintModulePath is the Go module path for golangci-lint
const LintModulePath = "github.com/golangci/golangci-lint/v2/cmd/golangci-lint"

// RunLint runs golangci-lint via `go run` in the specified module directory
func RunLint(ctx context.Context, moduleDir dt.DirPath, args ToolRunnerArgs) (result ToolResult) {
	var err error
	var cmd *exec.Cmd
	var timeout time.Duration
	var start time.Time
	var cancel context.CancelFunc
	var lintVersion string
	var lintModule string

	result.Name = "lint"
	result.Status = StatusRunning

	timeout = args.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}

	// Use configured version or default
	lintVersion = args.LintVersion
	if lintVersion == "" {
		lintVersion = DefaultLintVersion
	}

	lintModule = LintModulePath + "@" + lintVersion
	result.Command = "go run " + lintModule + " run ./..."

	ctx, cancel = context.WithTimeout(ctx, timeout)
	defer cancel()

	start = time.Now()

	cmd = exec.CommandContext(ctx, "go", "run", lintModule, "run", "./...")
	cmd.Dir = string(moduleDir)

	result.Output, err = runCommandWithStreaming(cmd, "lint", args.OnOutputLine)
	result.Duration = time.Since(start)

	if ctx.Err() == context.DeadlineExceeded {
		result.Status = StatusFailed
		result.Error = NewErr(ErrVerification, ErrLint, ErrToolTimeout,
			"module", string(moduleDir),
		)
		goto end
	}

	if err != nil {
		result.Status = StatusFailed
		result.Error = NewErr(ErrVerification, ErrLint,
			"module", string(moduleDir),
			err,
		)
		goto end
	}

	result.Status = StatusPassed

end:
	return result
}
