package goutils

import (
	"context"
	"os/exec"
	"time"

	"github.com/mikeschinkel/go-dt"
)

// RunVet runs `go vet ./...` in the specified module directory
func RunVet(ctx context.Context, moduleDir dt.DirPath, args ToolRunnerArgs) (result ToolResult) {
	var err error
	var cmd *exec.Cmd
	var timeout time.Duration
	var start time.Time

	result.Name = "vet"
	result.Command = "go vet -v ./..."
	result.Status = StatusRunning

	timeout = args.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	start = time.Now()

	cmd = exec.CommandContext(ctx, "go", "vet", "-v", "./...")
	cmd.Dir = string(moduleDir)

	result.Output, err = runCommandWithStreaming(cmd, "vet", args.OnOutputLine)
	result.Duration = time.Since(start)

	if ctx.Err() == context.DeadlineExceeded {
		result.Status = StatusFailed
		result.Error = NewErr(ErrVerification, ErrVet, ErrToolTimeout,
			"module", string(moduleDir),
		)
		goto end
	}

	if err != nil {
		result.Status = StatusFailed
		result.Error = NewErr(ErrVerification, ErrVet,
			"module", string(moduleDir),
			err,
		)
		goto end
	}

	result.Status = StatusPassed

end:
	return result
}
