package goutils

import (
	"path/filepath"

	"github.com/mikeschinkel/go-dt"
)

// ModuleInfo contains information about a Go module for verification and display purposes
type ModuleInfo struct {
	Dir      dt.DirPath    // Absolute path to module directory
	RelPath  dt.RelDirPath // Relative path from repo root (empty for root modules)
	RepoRoot dt.DirPath    // Repository root directory
	Name     string        // Display name (e.g., "go-dt")
}

// NewModuleInfo creates a ModuleInfo, deriving the display name from the directory if not provided
func NewModuleInfo(dir dt.DirPath, relPath dt.RelDirPath, repoRoot dt.DirPath, name string) *ModuleInfo {
	if name == "" {
		if relPath != "" {
			name = string(relPath)
		} else {
			// For root modules, use the directory name
			name = filepath.Base(string(dir))
		}
	}
	return &ModuleInfo{
		Dir:      dir,
		RelPath:  relPath,
		RepoRoot: repoRoot,
		Name:     name,
	}
}
