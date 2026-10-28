package gompkg

import (
	"context"
	"path"
	"sort"
	"strings"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// RepoModuleRole is the part a module plays in a repo's CI and releases
type RepoModuleRole int

const (
	UnspecifiedRepoModuleRole RepoModuleRole = iota

	// RootRepoModuleRole is the module at the repo root, tagged vX.Y.Z
	RootRepoModuleRole

	// ReleasableRepoModuleRole is a nested module tagged <dir>/vX.Y.Z,
	// including executables under cmd/
	ReleasableRepoModuleRole

	// TestRepoModuleRole is a test/ or tests/ module: tested, never released
	TestRepoModuleRole

	// ExampleRepoModuleRole is a module under examples/ or example/: built,
	// never tested, linted or released
	ExampleRepoModuleRole
)

// String returns the string representation of RepoModuleRole
func (r RepoModuleRole) String() string {
	switch r {
	case RootRepoModuleRole:
		return "root"
	case ReleasableRepoModuleRole:
		return "releasable"
	case TestRepoModuleRole:
		return "test"
	case ExampleRepoModuleRole:
		return "example"
	default:
		return "unspecified"
	}
}

// RepoModule is one go.mod tracked in a repo
type RepoModule struct {
	// Dir is the module's directory relative to the repo root, "." for root
	Dir string

	// Path is the module path its go.mod declares
	Path string

	Role RepoModuleRole

	// Owner is the Dir of the root or releasable module a test or example
	// module belongs to, "" when none contains it
	Owner string
}

// RepoLayout is every module a repo tracks, classified for CI and releases
type RepoLayout struct {
	Root dt.DirPath

	// RepoModulePath is the module path the repo root has or would have,
	// e.g. github.com/mikeschinkel/go-dt
	RepoModulePath string

	Modules []RepoModule
}

// HasRoot reports whether the repo has a module at its root
func (l *RepoLayout) HasRoot() bool {
	return len(l.ModulesWithRole(RootRepoModuleRole)) > 0
}

// ModulesWithRole returns the modules with any of the given roles, in Dir order
func (l *RepoLayout) ModulesWithRole(roles ...RepoModuleRole) (modules []RepoModule) {
	for _, m := range l.Modules {
		for _, r := range roles {
			if m.Role == r {
				modules = append(modules, m)
			}
		}
	}
	return modules
}

// OwnedBy returns the test and example modules owned by the module at dir
func (l *RepoLayout) OwnedBy(dir string, role RepoModuleRole) (modules []RepoModule) {
	for _, m := range l.ModulesWithRole(role) {
		if m.Owner == dir {
			modules = append(modules, m)
		}
	}
	return modules
}

// LoadRepoLayout reads every go.mod git tracks in the repo at root, skipping
// Endless's own files under .endless/ and testdata/, and classifies each
func LoadRepoLayout(ctx context.Context, root dt.DirPath) (layout *RepoLayout, err error) {
	var files []string
	var module *goutils.Module
	var dirs []string

	files, err = gitutils.LsFilesRaw(ctx, root, []string{"--", "go.mod", "*/go.mod"})
	if err != nil {
		goto end
	}

	layout = &RepoLayout{Root: root}
	for _, file := range files {
		if !isRepoModuleFile(file) {
			continue
		}
		module = goutils.NewModule(dt.FilepathJoin(root, file))
		err = module.Load()
		if err != nil {
			err = NewErr(ErrParsing, "go_mod", file, err)
			goto end
		}
		layout.Modules = append(layout.Modules, RepoModule{
			Dir:  path.Dir(file),
			Path: string(module.Path),
			Role: repoModuleRole(path.Dir(file)),
		})
	}
	sort.Slice(layout.Modules, func(i, j int) bool {
		return layout.Modules[i].Dir < layout.Modules[j].Dir
	})

	for _, m := range layout.ModulesWithRole(RootRepoModuleRole, ReleasableRepoModuleRole) {
		dirs = append(dirs, m.Dir)
	}
	for i := range layout.Modules {
		if layout.Modules[i].Role == TestRepoModuleRole || layout.Modules[i].Role == ExampleRepoModuleRole {
			layout.Modules[i].Owner = owningDir(layout.Modules[i].Dir, dirs)
		}
	}

	layout.RepoModulePath = repoModulePath(layout.Modules)
	if layout.RepoModulePath == "" {
		err = NewErr(ErrCannotExtractModulePath, "reason", "no module path ends in its directory")
	}

end:
	if err != nil {
		err = WithErr(err, root.ErrKV())
	}
	return layout, err
}

// isRepoModuleFile reports whether a tracked file is a go.mod CI should see
func isRepoModuleFile(file string) bool {
	if path.Base(file) != "go.mod" {
		return false
	}
	for _, seg := range strings.Split(path.Dir(file), "/") {
		if seg == ".endless" || seg == "testdata" {
			return false
		}
	}
	return true
}

// repoModuleRole classifies a module by its repo-relative directory
func repoModuleRole(dir string) RepoModuleRole {
	var segs []string

	if dir == "." {
		return RootRepoModuleRole
	}
	segs = strings.Split(dir, "/")
	switch segs[len(segs)-1] {
	case "test", "tests":
		return TestRepoModuleRole
	}
	for _, seg := range segs {
		if seg == "examples" || seg == "example" {
			return ExampleRepoModuleRole
		}
	}
	return ReleasableRepoModuleRole
}

// owningDir returns the deepest of dirs that contains dir, "" when none does
func owningDir(dir string, dirs []string) (owner string) {
	var found bool

	for _, d := range dirs {
		if d != "." && !strings.HasPrefix(dir, d+"/") {
			continue
		}
		if !found || len(d) > len(owner) {
			owner = d
			found = true
		}
	}
	return owner
}

// repoModulePath returns the root module's path, or for a repo without one
// the prefix most nested modules share once their directory is removed
func repoModulePath(modules []RepoModule) (modPath string) {
	var counts = make(map[string]int)
	var best int

	for _, m := range modules {
		if m.Role == RootRepoModuleRole {
			return m.Path
		}
	}
	for _, m := range modules {
		if m.Role != ReleasableRepoModuleRole || !strings.HasSuffix(m.Path, "/"+m.Dir) {
			continue
		}
		counts[strings.TrimSuffix(m.Path, "/"+m.Dir)]++
	}
	for prefix, n := range counts {
		if n > best || (n == best && prefix < modPath) {
			modPath = prefix
			best = n
		}
	}
	return modPath
}
