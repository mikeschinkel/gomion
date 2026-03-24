package gomcfg

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"time"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
)

const (
	RepoConfigV1Version = 1

	// RepoConfigDir is the directory within the repo root for gomion config
	RepoConfigDir dt.PathSegment = ".gomion"

	// RepoConfigFile is the config filename
	RepoConfigFile dt.Filename = "config.json"
)

// CompanionGroupV1 defines a group of companion modules that commit and tag as a unit
type CompanionGroupV1 struct {
	Paths   []string `json:"paths"`   // Which companions are grouped (e.g., ["/", "cmd/acme/"])
	TagWith string   `json:"tagWith"` // Which path's tag prefix to use ("" or "/" for root-level tags)
}

// RepoConfigV1 represents per-repository configuration stored in .gomion/config.json
// This config is committed to the repo and shared across the team.
type RepoConfigV1 struct {
	Version         int                   `json:"version"`
	Verification    *VerificationConfigV1 `json:"verification,omitempty"`
	CompanionGroups []CompanionGroupV1    `json:"companionGroups,omitempty"`

	// AutoRemoveExternalReplaces skips the confirmation modal for removing
	// external replace directives before verification.
	AutoRemoveExternalReplaces bool `json:"autoRemoveExternalReplaces,omitempty"`

	// AutoPushAfterCommit skips the push confirmation modal and pushes
	// automatically after a successful commit.
	AutoPushAfterCommit bool `json:"autoPushAfterCommit,omitempty"`

	// AutoPushAfterTag skips the push confirmation modal and pushes
	// tags automatically after tag creation.
	AutoPushAfterTag bool `json:"autoPushAfterTag,omitempty"`
}

// VerificationConfigV1 contains verification-specific settings
type VerificationConfigV1 struct {
	// Tools specifies which verification tools to run by default
	// Valid values: "vet", "test", "lint"
	Tools []string `json:"tools,omitempty"`

	// Timeout is the default per-tool timeout (e.g., "5m", "10m")
	Timeout string `json:"timeout,omitempty"`

	// LintVersion specifies the golangci-lint version (e.g., "v2.1.6")
	LintVersion string `json:"lintVersion,omitempty"`

	// SharedTests defines test directories that apply to specific modules
	SharedTests []SharedTestConfigV1 `json:"sharedTests,omitempty"`

	// Modules contains per-module verification overrides
	Modules map[string]*ModuleVerifyConfigV1 `json:"modules,omitempty"`
}

// SharedTestConfigV1 defines a shared test directory
type SharedTestConfigV1 struct {
	// Path is the relative path to the test directory from repo root
	Path string `json:"path"`

	// Description explains what these tests cover
	Description string `json:"description,omitempty"`

	// RunFor lists module paths these tests should run for
	RunFor []string `json:"runFor,omitempty"`
}

// ModuleVerifyConfigV1 contains per-module verification overrides
type ModuleVerifyConfigV1 struct {
	// TestFlags are additional flags to pass to `go test`
	TestFlags []string `json:"testFlags,omitempty"`

	// LintTimeout overrides the default lint timeout for this module
	LintTimeout string `json:"lintTimeout,omitempty"`

	// Skip lists tools to skip for this module
	Skip []string `json:"skip,omitempty"`
}

// NewRepoConfigV1 creates a new repo config with defaults
func NewRepoConfigV1() *RepoConfigV1 {
	return &RepoConfigV1{
		Version: RepoConfigV1Version,
	}
}

// LoadRepoConfigV1 loads repo config from .gomion/config.json
// Returns nil config and nil error if file doesn't exist (not an error condition).
func LoadRepoConfigV1(ctx context.Context, repoDir dt.DirPath) (config *RepoConfigV1, err error) {
	var repoRoot dt.DirPath
	var configPath dt.Filepath
	var data []byte

	repoRoot, err = gitutils.FindRepoRoot(ctx, repoDir)
	if err != nil {
		goto end
	}

	configPath = dt.FilepathJoin3(repoRoot, RepoConfigDir, RepoConfigFile)

	data, err = configPath.ReadFile()
	if errors.Is(err, os.ErrNotExist) {
		// File doesn't exist - return nil config, nil error
		config = nil
		err = nil
		goto end
	}
	if err != nil {
		err = NewErr(ErrFailedToLoadRepoConfig, "path", configPath, err)
		goto end
	}

	config = &RepoConfigV1{}
	err = json.Unmarshal(data, config)
	if err != nil {
		err = NewErr(ErrFailedToParseRepoConfig, "path", configPath, err)
		goto end
	}

end:
	return config, err
}

// SaveRepoConfigV1 saves repo config to .gomion/config.json
func SaveRepoConfigV1(ctx context.Context, repoDir dt.DirPath, config *RepoConfigV1) (err error) {
	var repoRoot dt.DirPath
	var configDir dt.DirPath
	var configPath dt.Filepath
	var data []byte

	repoRoot, err = gitutils.FindRepoRoot(ctx, repoDir)
	if err != nil {
		goto end
	}

	configDir = dt.DirPathJoin(repoRoot, RepoConfigDir)
	err = configDir.MkdirAll(0755)
	if err != nil {
		err = NewErr(ErrFailedToSaveRepoConfig, "path", configDir, err)
		goto end
	}

	configPath = dt.FilepathJoin(configDir, RepoConfigFile)

	data, err = json.MarshalIndent(config, "", "\t")
	if err != nil {
		err = NewErr(ErrFailedToSaveRepoConfig, "path", configPath, err)
		goto end
	}

	data = append(data, '\n')
	err = configPath.WriteFile(data, 0644)
	if err != nil {
		err = NewErr(ErrFailedToSaveRepoConfig, "path", configPath, err)
		goto end
	}

end:
	return err
}

// GetTimeout returns the verification timeout as a duration
func (c *VerificationConfigV1) GetTimeout() time.Duration {
	if c == nil || c.Timeout == "" {
		return 0 // Use default
	}
	d, err := time.ParseDuration(c.Timeout)
	if err != nil {
		return 0
	}
	return d
}

// GetLintTimeout returns the lint timeout for a specific module
func (c *VerificationConfigV1) GetLintTimeout(modulePath string) time.Duration {
	if c == nil {
		return 0
	}

	// Check module-specific override first
	if c.Modules != nil {
		modCfg, ok := c.Modules[modulePath]
		if ok && modCfg.LintTimeout != "" {
			d, err := time.ParseDuration(modCfg.LintTimeout)
			if err == nil {
				return d
			}
		}
	}

	// Fall back to global timeout
	return c.GetTimeout()
}

// GetTestFlags returns test flags for a specific module
func (c *VerificationConfigV1) GetTestFlags(modulePath string) []string {
	if c == nil || c.Modules == nil {
		return nil
	}

	modCfg, ok := c.Modules[modulePath]
	if !ok {
		return nil
	}
	return modCfg.TestFlags
}

// ShouldSkip returns true if the tool should be skipped for the given module
func (c *VerificationConfigV1) ShouldSkip(modulePath, toolName string) bool {
	if c == nil || c.Modules == nil {
		return false
	}

	modCfg, ok := c.Modules[modulePath]
	if !ok {
		return false
	}

	for _, skip := range modCfg.Skip {
		if skip == toolName {
			return true
		}
	}
	return false
}

// GetTools returns the tools to run, respecting module-specific skips
func (c *VerificationConfigV1) GetTools(modulePath string, defaultTools []string) []string {
	tools := defaultTools
	if c != nil && len(c.Tools) > 0 {
		tools = c.Tools
	}

	// Filter out skipped tools for this module
	if c == nil {
		return tools
	}

	result := make([]string, 0, len(tools))
	for _, tool := range tools {
		if !c.ShouldSkip(modulePath, tool) {
			result = append(result, tool)
		}
	}
	return result
}
