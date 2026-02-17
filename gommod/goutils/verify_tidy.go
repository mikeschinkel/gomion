package goutils

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/mikeschinkel/go-dt"
)

// TidyChangeInfo tracks which files were modified by go mod tidy
type TidyChangeInfo struct {
	GoModChanged bool
	GoSumChanged bool
}

// RunTidy runs `go mod tidy` in the specified module directory.
// It tracks whether go.mod or go.sum were modified and includes that info in the output.
func RunTidy(ctx context.Context, moduleDir dt.DirPath, args ToolRunnerArgs) (result ToolResult) {
	var err error
	var cmd *exec.Cmd
	var timeout time.Duration
	var start time.Time
	var goModPath, goSumPath string
	var goModHashBefore, goSumHashBefore string
	var goModHashAfter, goSumHashAfter string
	var changes TidyChangeInfo
	var changeMessages []string

	result.Name = "tidy"
	result.Command = "go mod tidy"
	result.Status = StatusRunning

	timeout = args.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Compute checksums before tidy
	goModPath = filepath.Join(string(moduleDir), "go.mod")
	goSumPath = filepath.Join(string(moduleDir), "go.sum")

	goModHashBefore, err = fileChecksum(goModPath)
	if err != nil {
		// go.mod must exist
		result.Status = StatusFailed
		result.Error = NewErr(ErrVerification, ErrTidy,
			"module", string(moduleDir),
			"reason", "go.mod not found",
			err,
		)
		goto end
	}

	// go.sum might not exist yet (new module)
	goSumHashBefore, _ = fileChecksum(goSumPath)

	start = time.Now()

	cmd = exec.CommandContext(ctx, "go", "mod", "tidy")
	cmd.Dir = string(moduleDir)

	result.Output, err = runCommandWithStreaming(cmd, "tidy", args.OnOutputLine)
	result.Duration = time.Since(start)

	if ctx.Err() == context.DeadlineExceeded {
		result.Status = StatusFailed
		result.Error = NewErr(ErrVerification, ErrTidy, ErrToolTimeout,
			"module", string(moduleDir),
		)
		goto end
	}

	if err != nil {
		result.Status = StatusFailed
		result.Error = NewErr(ErrVerification, ErrTidy,
			"module", string(moduleDir),
			err,
		)
		goto end
	}

	// Compute checksums after tidy
	goModHashAfter, _ = fileChecksum(goModPath)
	goSumHashAfter, _ = fileChecksum(goSumPath)

	changes.GoModChanged = goModHashBefore != goModHashAfter
	changes.GoSumChanged = goSumHashBefore != goSumHashAfter

	// Build output message indicating what changed
	if changes.GoModChanged {
		changeMessages = append(changeMessages, "go.mod updated")
	}
	if changes.GoSumChanged {
		changeMessages = append(changeMessages, "go.sum updated")
	}

	if len(changeMessages) > 0 {
		if result.Output != "" {
			result.Output += "\n"
		}
		result.Output += "[tidy] " + strings.Join(changeMessages, ", ")
	}

	result.Status = StatusPassed

end:
	return result
}

// fileChecksum computes SHA256 checksum of a file.
// Returns empty string and error if file doesn't exist or can't be read.
func fileChecksum(path string) (checksum string, err error) {
	var f *os.File
	var h = sha256.New()

	f, err = os.Open(path)
	if err != nil {
		goto end
	}
	defer func() { _ = f.Close() }()

	_, err = io.Copy(h, f)
	if err != nil {
		goto end
	}

	checksum = fmt.Sprintf("%x", h.Sum(nil))

end:
	return checksum, err
}

// TidyOutputPrefix is the prefix used in tidy output to indicate file changes
const TidyOutputPrefix = "[tidy] "

// ParseTidyChanges extracts file change information from tidy tool output.
// Returns which files were modified by go mod tidy.
func ParseTidyChanges(output string) TidyChangeInfo {
	return TidyChangeInfo{
		GoModChanged: strings.Contains(output, "go.mod updated"),
		GoSumChanged: strings.Contains(output, "go.sum updated"),
	}
}

// FilesChangedByTidy returns a list of relative file paths that were modified by tidy.
// Useful for auto-including these files in a commit.
func (t TidyChangeInfo) FilesChanged() []string {
	var files []string
	if t.GoModChanged {
		files = append(files, "go.mod")
	}
	if t.GoSumChanged {
		files = append(files, "go.sum")
	}
	return files
}
