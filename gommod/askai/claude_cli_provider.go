package askai

import (
	"bytes"
	"context"
	"os/exec"

	"github.com/mikeschinkel/go-dt"
)

// ClaudeCLIProvider implements Provider using the Claude Code CLI
type ClaudeCLIProvider struct {
	BaseProvider

	// ClaudeExe is the resolved path to the claude executable
	ClaudeExe dt.Filepath
}

// ClaudeCLIProviderArgs contains configuration for Claude CLI provider
type ClaudeCLIProviderArgs struct {
	BaseProvider BaseProvider
	ClaudeExe    dt.Filepath
}

// NewClaudeCLIProvider creates a new Claude CLI provider with the given configuration.
// If ClaudeExe is not an absolute path, it will attempt to resolve it using LookPath
// and common installation directories.
func NewClaudeCLIProvider(args ClaudeCLIProviderArgs) *ClaudeCLIProvider {
	var claudeExe dt.Filepath

	claudeExe = resolveClaudeExe(args.ClaudeExe)

	return &ClaudeCLIProvider{
		BaseProvider: args.BaseProvider,
		ClaudeExe:    claudeExe,
	}
}

// DefaultClaudeCLIProviderArgs returns reasonable defaults for Claude CLI provider
func DefaultClaudeCLIProviderArgs() ClaudeCLIProviderArgs {
	return ClaudeCLIProviderArgs{
		BaseProvider: DefaultBaseProvider(),
		ClaudeExe:    "claude",
	}
}

// resolveClaudeExe attempts to resolve the claude executable path.
// It tries LookPath first, then falls back to common installation directories.
// Returns the resolved path or the original value if resolution fails.
func resolveClaudeExe(claudeExe dt.Filepath) (resolved dt.Filepath) {
	var exePath string
	var homeDir dt.DirPath
	var err error
	var status dt.EntryStatus

	// If already an absolute path and exists, use it; a Status error leaves
	// status unset, which the check below treats as not found
	if claudeExe.IsAbs() {
		status, _ = claudeExe.Status()
	}
	if status == dt.IsFileEntry {
		resolved = claudeExe
		goto end
	}

	// Try LookPath first (searches PATH)
	exePath, err = exec.LookPath(string(claudeExe))
	if err == nil {
		resolved = dt.Filepath(exePath)
		goto end
	}

	// Get home directory for fallback paths
	homeDir, err = dt.UserHomeDir()
	if err != nil {
		// Can't resolve home dir, return original
		resolved = claudeExe
		goto end
	}

	// Try common installation directories
	// These are checked in order of likelihood for typical installations
	for _, candidate := range []dt.Filepath{
		dt.FilepathJoin4(homeDir, ".local", "bin", "claude"),          // Common user install
		dt.FilepathJoin4(homeDir, ".npm", "bin", "claude"),            // Global npm install
		dt.FilepathJoin5(homeDir, ".nvm", "current", "bin", "claude"), // nvm-based install
		"/usr/local/bin/claude",                                       // System-wide install
	} {
		// A Status error leaves status unset, so the candidate is skipped
		status, _ = candidate.Status()
		if status == dt.IsFileEntry {
			resolved = candidate
			goto end
		}
	}

	// Fallback: return original (will fail at runtime with helpful error)
	resolved = claudeExe

end:
	return resolved
}

// Ask implements the Provider interface for Claude CLI
func (p *ClaudeCLIProvider) Ask(ctx context.Context, prompt string) (response string, err error) {
	var stdout, stderr bytes.Buffer
	var cmd *exec.Cmd

	// Truncate prompt if it exceeds size limit
	if p.MaxInputBytes > 0 && len(prompt) > p.MaxInputBytes {
		prompt = prompt[:p.MaxInputBytes] + "\n\n... (input truncated) ..."
	}

	// Create command with context for timeout
	// Use --permission-mode dontAsk to prevent interactive permission prompts
	// that would cause the process to hang waiting for input
	cmd = exec.CommandContext(ctx, string(p.ClaudeExe),
		"-p", prompt,
		"--permission-mode", "dontAsk",
	)

	// Capture both stdout and stderr for better error messages
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Execute command
	err = cmd.Run()
	if err != nil {
		// Include stderr in error message if available
		stderrMsg := bytes.TrimSpace(stderr.Bytes())
		if len(stderrMsg) > 0 {
			err = NewErr(ErrAskAI,
				"executable", p.ClaudeExe,
				"stderr", string(stderrMsg),
				err)
		} else {
			err = NewErr(ErrAskAI,
				"executable", p.ClaudeExe,
				err)
		}
		goto end
	}

	// Return trimmed response
	response = string(bytes.TrimSpace(stdout.Bytes()))
	if response == "" {
		// Check if there's stderr output that might explain the empty response
		stderrMsg := bytes.TrimSpace(stderr.Bytes())
		if len(stderrMsg) > 0 {
			err = NewErr(ErrAskAI, ErrEmptyResponse,
				"message", "claude returned empty response",
				"stderr", string(stderrMsg))
		} else {
			err = NewErr(ErrAskAI, ErrEmptyResponse,
				"message", "claude returned empty response")
		}
		goto end
	}

end:
	return response, err
}
