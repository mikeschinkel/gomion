package goutils

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/mikeschinkel/go-dt"
)

// Verify runs verification tools on the specified modules in parallel.
// Returns VerifyResult for the first module (current implementation supports one module).
// The API accepts []dt.DirPath for future extension to multiple modules.
func Verify(args VerifyArgs) (result VerifyResult, err error) {
	var tools []string
	var moduleDir dt.DirPath
	var ctx context.Context

	if len(args.Modules) == 0 {
		err = NewErr(ErrVerification, ErrModuleNotFound, "reason", "no modules specified")
		goto end
	}

	// Currently we only support verifying one module
	moduleDir = args.Modules[0]

	// Determine which tools to run
	tools = args.Tools
	if len(tools) == 0 {
		tools = AllTools()
	}

	ctx = args.Ctx
	if ctx == nil {
		ctx = context.Background()
	}

	result = verifyModule(ctx, moduleDir, tools, args)

end:
	return result, err
}

// verifyModule runs verification tools on a single module.
// "tidy" runs first (sequentially) since other tools depend on valid go.mod/go.sum.
// Remaining tools run in parallel after tidy completes.
func verifyModule(ctx context.Context, moduleDir dt.DirPath, tools []string, args VerifyArgs) (result VerifyResult) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var cancelOnce sync.Once
	var failFastCtx context.Context
	var failFastCancel context.CancelFunc
	var tidyResult ToolResult
	var parallelTools []string
	var runTidy bool
	var toolchainErr error

	result.Module = dt.RelDirPath(moduleDir)
	result.StartedAt = time.Now()
	result.Tools = make([]ToolResult, 0, len(tools))
	result.AllPassed = true

	// Pre-flight 1: Check toolchain version consistency (GOROOT mismatch)
	_, toolchainErr = checkToolchainVersion(args.OnOutputLine)
	if toolchainErr != nil {
		// Unfixable toolchain mismatch — short-circuit, don't run any tools
		result.AllPassed = false
		result.Tools = append(result.Tools, ToolResult{
			Name:   "pre-flight",
			Status: StatusFailed,
			Error:  toolchainErr,
			Output: toolchainErr.Error(),
		})
		result.FinishedAt = time.Now()
		result.Duration = result.FinishedAt.Sub(result.StartedAt)
		return result
	}

	// Pre-flight 2: Check for stale build cache (canary build)
	_, toolchainErr = checkBuildCacheCanary(args.CanaryDir, args.OnOutputLine)
	if toolchainErr != nil {
		result.AllPassed = false
		result.Tools = append(result.Tools, ToolResult{
			Name:   "pre-flight",
			Status: StatusFailed,
			Error:  toolchainErr,
			Output: toolchainErr.Error(),
		})
		result.FinishedAt = time.Now()
		result.Duration = result.FinishedAt.Sub(result.StartedAt)
		return result
	}

	// Create a cancellable context for fail-fast behavior
	failFastCtx, failFastCancel = context.WithCancel(ctx)
	defer failFastCancel()

	// Separate tidy from parallel tools
	for _, toolName := range tools {
		if toolName == "tidy" {
			runTidy = true
		} else {
			parallelTools = append(parallelTools, toolName)
		}
	}

	// Run tidy FIRST (sequentially) - other tools depend on valid go.mod/go.sum
	if runTidy {
		runnerArgs := ToolRunnerArgs{
			Timeout:      args.Timeout,
			OnOutputLine: args.OnOutputLine,
		}

		tidyResult = runTool(failFastCtx, "tidy", moduleDir, runnerArgs)
		result.Tools = append(result.Tools, tidyResult)

		// Send progress update if callback provided
		if args.OnProgress != nil {
			args.OnProgress(tidyResult)
		}

		if tidyResult.Status == StatusFailed {
			result.AllPassed = false
			// If fail-fast, skip remaining tools
			if args.FailFast {
				result.FinishedAt = time.Now()
				result.Duration = result.FinishedAt.Sub(result.StartedAt)
				return result
			}
		}
	}

	// No parallel tools to run
	if len(parallelTools) == 0 {
		result.FinishedAt = time.Now()
		result.Duration = result.FinishedAt.Sub(result.StartedAt)
		return result
	}

	// Channel to collect results from parallel tools
	resultsChan := make(chan ToolResult, len(parallelTools))

	// Launch remaining tools in parallel
	for _, toolName := range parallelTools {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()

			var toolResult ToolResult
			var runnerArgs ToolRunnerArgs

			runnerArgs = ToolRunnerArgs{
				TestFlags:    args.TestFlags,
				Timeout:      args.Timeout,
				LintVersion:  args.LintVersion,
				OnOutputLine: args.OnOutputLine,
			}

			// Use lint-specific timeout if provided
			if name == "lint" && args.LintTimeout > 0 {
				runnerArgs.Timeout = args.LintTimeout
			}

			toolResult = runTool(failFastCtx, name, moduleDir, runnerArgs)

			// Send progress update if callback provided
			if args.OnProgress != nil {
				args.OnProgress(toolResult)
			}

			// If fail-fast and this tool failed, cancel remaining tools
			if args.FailFast && toolResult.Status == StatusFailed {
				cancelOnce.Do(failFastCancel)
			}

			resultsChan <- toolResult
		}(toolName)
	}

	// Wait for all parallel tools to complete
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	// Collect results from parallel tools
	for toolResult := range resultsChan {
		mu.Lock()
		result.Tools = append(result.Tools, toolResult)
		if toolResult.Status == StatusFailed {
			result.AllPassed = false
		}
		mu.Unlock()
	}

	result.FinishedAt = time.Now()
	result.Duration = result.FinishedAt.Sub(result.StartedAt)

	return result
}

// runTool dispatches to the appropriate tool runner
func runTool(ctx context.Context, name string, moduleDir dt.DirPath, args ToolRunnerArgs) (result ToolResult) {
	switch name {
	case "tidy":
		result = RunTidy(ctx, moduleDir, args)
	case "vet":
		result = RunVet(ctx, moduleDir, args)
	case "test":
		result = RunGoTest(ctx, moduleDir, args)
	case "lint":
		result = RunLint(ctx, moduleDir, args)
	case "gopls":
		result = RunGopls(ctx, moduleDir, args)
	default:
		result = ToolResult{
			Name:   name,
			Status: StatusSkipped,
			Error:  NewErr(ErrVerification, ErrToolNotFound, "tool", name),
			Output: "unknown tool: " + name,
		}
	}
	return result
}

// VerifyModule is a convenience function to verify a single module with default options
func VerifyModule(ctx context.Context, moduleDir dt.DirPath) (result VerifyResult, err error) {
	return Verify(VerifyArgs{
		Modules: []dt.DirPath{moduleDir},
		Ctx:     ctx,
	})
}

// VerifyModuleWithTools verifies a single module with specific tools
func VerifyModuleWithTools(ctx context.Context, moduleDir dt.DirPath, tools []string) (result VerifyResult, err error) {
	return Verify(VerifyArgs{
		Modules: []dt.DirPath{moduleDir},
		Tools:   tools,
		Ctx:     ctx,
	})
}

// runCommandWithStreaming runs a command, streaming output line-by-line via callback.
// Returns the combined output string and any error from cmd.Wait().
func runCommandWithStreaming(cmd *exec.Cmd, toolName string, onOutputLine func(string, string)) (output string, err error) {
	var stdoutPipe io.ReadCloser
	var stderrPipe io.ReadCloser
	var wg sync.WaitGroup
	var mu sync.Mutex
	var sb strings.Builder

	stdoutPipe, err = cmd.StdoutPipe()
	if err != nil {
		goto end
	}

	stderrPipe, err = cmd.StderrPipe()
	if err != nil {
		goto end
	}

	err = cmd.Start()
	if err != nil {
		goto end
	}

	// Read stdout and stderr concurrently
	wg.Add(2)
	go scanPipe(&wg, &mu, &sb, stdoutPipe, toolName, onOutputLine)
	go scanPipe(&wg, &mu, &sb, stderrPipe, toolName, onOutputLine)

	// Wait for scanners to finish before calling cmd.Wait()
	wg.Wait()

	err = cmd.Wait()
	output = sb.String()

end:
	return output, err
}

// scanPipe reads lines from a pipe and appends them to the builder, calling the callback for each line
func scanPipe(wg *sync.WaitGroup, mu *sync.Mutex, sb *strings.Builder, pipe io.ReadCloser, toolName string, onOutputLine func(string, string)) {
	defer wg.Done()
	scanner := bufio.NewScanner(pipe)
	for scanner.Scan() {
		line := scanner.Text()
		mu.Lock()
		sb.WriteString(line)
		sb.WriteString("\n")
		mu.Unlock()
		if onOutputLine != nil {
			onOutputLine(toolName, line)
		}
	}
}

const (
	canaryGoMod = "module canary\n\ngo 1.21\n"
	canaryMain  = "package main\n\nimport \"fmt\"\n\nfunc main() { fmt.Println() }\n"
)

// parseCompileVersion extracts the Go version from `go tool compile -V` output.
// Input: "compile version go1.25.7 X:jsonv2" => "go1.25.7"
func parseCompileVersion(output string) string {
	for _, field := range strings.Fields(output) {
		if strings.HasPrefix(field, "go") {
			return field
		}
	}
	return ""
}

// hasToolchainVersionMismatch checks if output contains the Go toolchain
// version mismatch error that occurs when the build cache is stale after
// a Go version upgrade or a GOROOT mismatch (e.g. IDE set to wrong SDK).
func hasToolchainVersionMismatch(output string) bool {
	return strings.Contains(output, "does not match go tool version")
}

// checkToolchainVersion compares `go env GOVERSION` (the go binary's version)
// with `go tool compile -V` (the compiler's version from GOROOT). If they
// differ, checks whether the GOROOT env var is the cause (common when an IDE
// like GoLand sets GOROOT to an old SDK). If so, unsets GOROOT for this process.
//
// Returns fixed=true if GOROOT was unset to resolve the mismatch.
// Returns a non-nil error if the mismatch cannot be resolved.
func checkToolchainVersion(onOutputLine func(string, string)) (fixed bool, err error) {
	var goVersionOut []byte
	var compileOut []byte
	var goVersion string
	var compileVersion string
	var gorootEnv string

	goVersionOut, err = exec.Command("go", "env", "GOVERSION").Output()
	if err != nil {
		goto end
	}
	goVersion = strings.TrimSpace(string(goVersionOut))

	compileOut, err = exec.Command("go", "tool", "compile", "-V").Output()
	if err != nil {
		goto end
	}
	compileVersion = parseCompileVersion(strings.TrimSpace(string(compileOut)))

	if goVersion == compileVersion {
		// Versions match — no problem
		err = nil
		goto end
	}

	// Mismatch detected. Check if GOROOT env var is the cause.
	gorootEnv = os.Getenv("GOROOT")
	if gorootEnv != "" {
		if onOutputLine != nil {
			onOutputLine("pre-flight",
				"Go toolchain mismatch: `go` is "+goVersion+
					" but GOROOT compiler is "+compileVersion+
					" (GOROOT="+gorootEnv+")")
			onOutputLine("pre-flight",
				"Unsetting GOROOT to use the correct toolchain...")
		}
		err = os.Unsetenv("GOROOT")
		if err != nil {
			goto end
		}

		// Verify fix worked
		compileOut, err = exec.Command("go", "tool", "compile", "-V").Output()
		if err != nil {
			goto end
		}
		compileVersion = parseCompileVersion(strings.TrimSpace(string(compileOut)))
		if goVersion == compileVersion {
			fixed = true
			if onOutputLine != nil {
				onOutputLine("pre-flight",
					"Fixed: GOROOT was pointing to wrong Go version ("+gorootEnv+"). Unset for this session.")
			}
			goto end
		}
	}

	// Mismatch could not be resolved
	err = NewErr(ErrVerification, ErrToolchainMismatch,
		"go_version", goVersion,
		"compile_version", compileVersion,
	)
	if onOutputLine != nil {
		onOutputLine("pre-flight",
			"Go toolchain version mismatch: `go` is "+goVersion+
				" but compiler is "+compileVersion+
				". Check your Go installation.")
	}

end:
	return fixed, err
}

// checkBuildCacheCanary compiles a trivial Go program to detect stale
// build cache from a Go version upgrade. If a version mismatch is found,
// runs `go clean -cache` to fix it.
//
// This is a secondary check after checkToolchainVersion. It catches cases
// where the toolchain is consistent but the build cache has stale artifacts.
//
// If canaryDir is empty, uses a temporary directory (cleaned up on return).
// Returns true if cache was cleaned.
func checkBuildCacheCanary(canaryDir dt.DirPath, onOutputLine func(string, string)) (cleaned bool, err error) {
	var cmd *exec.Cmd
	var output []byte

	if canaryDir == "" {
		var tmpDir string
		tmpDir, err = os.MkdirTemp("", "gomion-canary-*")
		if err != nil {
			goto end
		}
		defer func() {
			err = CombineErrs([]error{err, os.RemoveAll(tmpDir)})
		}()
		canaryDir = dt.DirPath(tmpDir)
	}

	err = canaryDir.MkdirAll(0755)
	if err != nil {
		goto end
	}

	err = dt.FilepathJoin(canaryDir, "go.mod").WriteFile([]byte(canaryGoMod), 0644)
	if err != nil {
		goto end
	}

	err = dt.FilepathJoin(canaryDir, "main.go").WriteFile([]byte(canaryMain), 0644)
	if err != nil {
		goto end
	}

	cmd = exec.Command("go", "build", "-o", os.DevNull, ".")
	cmd.Dir = string(canaryDir)
	output, err = cmd.CombinedOutput()

	if err == nil {
		goto end
	}
	if !hasToolchainVersionMismatch(string(output)) {
		goto end
	}

	if onOutputLine != nil {
		onOutputLine("pre-flight",
			"Stale build cache detected. Running `go clean -cache`...")
	}

	err = exec.Command("go", "clean", "-cache", "-testcache").Run()
	if err != nil {
		err = NewErr(ErrVerification, ErrCacheClean, err)
		goto end
	}

	// Verify canary builds after cache clean
	cmd = exec.Command("go", "build", "-o", os.DevNull, ".")
	cmd.Dir = string(canaryDir)
	output, err = cmd.CombinedOutput()
	if err == nil {
		cleaned = true
		if onOutputLine != nil {
			onOutputLine("pre-flight", "Fixed: stale build cache cleared.")
		}
		goto end
	}

	err = NewErr(ErrVerification, ErrCacheClean, err)
	if onOutputLine != nil {
		onOutputLine("pre-flight",
			"Could not resolve stale build cache. "+strings.TrimSpace(string(output)))
	}

end:
	return cleaned, err
}
