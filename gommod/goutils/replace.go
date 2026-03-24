package goutils

import (
	"path/filepath"

	"github.com/mikeschinkel/go-dt"
)

type Replace struct {
	Old PathVersion
	New PathVersion
}

func NewReplace(old, new PathVersion) Replace {
	return Replace{
		Old: old,
		New: new,
	}
}

// ReplaceKind classifies a replace directive as intra-repo or external.
type ReplaceKind int

const (
	// ExternalReplace targets a directory outside the git repo.
	ExternalReplace ReplaceKind = iota
	// IntraRepoReplace targets a directory within the same git repo.
	IntraRepoReplace
)

func (rk ReplaceKind) String() string {
	switch rk {
	case IntraRepoReplace:
		return "intra-repo"
	case ExternalReplace:
		return "external"
	default:
		return "unknown"
	}
}

// ClassifyReplace determines whether a replace directive is intra-repo or external.
// A replace is intra-repo if its New.Path resolves to a directory within repoRoot.
// modDir is the directory containing the go.mod that has this replace.
func ClassifyReplace(repoRoot dt.DirPath, modDir dt.DirPath, rep Replace) (kind ReplaceKind) {
	var resolved string

	newPath := string(rep.New.Path)
	if newPath == "" {
		kind = ExternalReplace
		goto end
	}

	// Only classify local-path replaces (relative or absolute paths).
	// Version-only replaces (e.g., replace mod v1 => mod v2) are not local.
	if !isLocalPath(newPath) {
		kind = ExternalReplace
		goto end
	}

	// Resolve relative to modDir
	if filepath.IsAbs(newPath) {
		resolved = filepath.Clean(newPath)
	} else {
		resolved = filepath.Clean(filepath.Join(string(modDir), newPath))
	}

	// Check if resolved path is under repoRoot
	if isUnderDir(resolved, string(repoRoot)) {
		kind = IntraRepoReplace
	} else {
		kind = ExternalReplace
	}

end:
	return kind
}

// ClassifyReplaces partitions replaces into intra-repo and external groups.
func ClassifyReplaces(repoRoot dt.DirPath, modDir dt.DirPath, replaces []Replace) (intraRepo, external []Replace) {
	for _, rep := range replaces {
		switch ClassifyReplace(repoRoot, modDir, rep) {
		case IntraRepoReplace:
			intraRepo = append(intraRepo, rep)
		default:
			external = append(external, rep)
		}
	}
	return intraRepo, external
}

// ExternalReplaces returns only the external replace directives for a loaded module.
func (m *Module) ExternalReplaces(repoRoot dt.DirPath) []Replace {
	m.chkLoaded("ExternalReplaces")
	_, external := ClassifyReplaces(repoRoot, m.Dir(), m.Replaces)
	return external
}

// IntraRepoReplaces returns only the intra-repo replace directives for a loaded module.
func (m *Module) IntraRepoReplaces(repoRoot dt.DirPath) []Replace {
	m.chkLoaded("IntraRepoReplaces")
	intraRepo, _ := ClassifyReplaces(repoRoot, m.Dir(), m.Replaces)
	return intraRepo
}

// isLocalPath returns true if the path looks like a local filesystem path
// (starts with ./, ../, /, or ~) as opposed to a module path.
func isLocalPath(p string) bool {
	switch {
	case len(p) == 0:
		return false
	case p[0] == '/':
		return true
	case p[0] == '~':
		return true
	case len(p) >= 2 && p[:2] == "./":
		return true
	case len(p) >= 3 && p[:3] == "../":
		return true
	case p == ".":
		return true
	case p == "..":
		return true
	default:
		return false
	}
}

// isUnderDir checks if child is under (or equal to) parent directory.
func isUnderDir(child, parent string) bool {
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	// "." means child IS parent — that counts as under
	// ".." or "../*" means child is outside parent
	return rel == "." || (len(rel) >= 1 && rel[0] != '.')
}
