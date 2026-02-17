package goutils

import (
	"context"
	"os/exec"
	"strings"
	"time"

	"github.com/mikeschinkel/go-dt"
)

// RunGoTest runs `go test ./...` in the specified module directory
func RunGoTest(ctx context.Context, moduleDir dt.DirPath, args ToolRunnerArgs) (result ToolResult) {
	var err error
	var cmd *exec.Cmd
	var timeout time.Duration
	var start time.Time
	var cmdArgs []string

	result.Name = "test"
	result.Status = StatusRunning

	timeout = args.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start = time.Now()

	// Build command args: go test -v [flags] ./...
	// Always include -v for verbose output (shows each test as it runs)
	cmdArgs = []string{"test", "-v"}
	cmdArgs = append(cmdArgs, args.TestFlags...)
	cmdArgs = append(cmdArgs, "./...")

	// Build command string for display
	result.Command = "go " + strings.Join(cmdArgs, " ")

	cmd = exec.CommandContext(ctx, "go", cmdArgs...)
	cmd.Dir = string(moduleDir)

	result.Output, err = runCommandWithStreaming(cmd, "test", args.OnOutputLine)
	result.Duration = time.Since(start)

	if ctx.Err() == context.DeadlineExceeded {
		result.Status = StatusFailed
		result.Error = NewErr(ErrVerification, ErrTest, ErrToolTimeout,
			"module", string(moduleDir),
		)
		goto end
	}

	if err != nil {
		result.Status = StatusFailed
		result.Error = NewErr(ErrVerification, ErrTest,
			"module", string(moduleDir),
			err,
		)
		goto end
	}

	result.Status = StatusPassed

end:
	return result
}
