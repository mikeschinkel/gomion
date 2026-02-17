package gompkg

import (
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/bubbledep"
)

var _ bubbledep.Node = (*RepoNode)(nil)

// RepoNode represents a repository in the dependency tree
// Used when repo has no root go.mod file
type RepoNode struct {
	*bubbledep.BaseNode
	URL dt.URL // Git remote URL
}

// NewRepoNode creates a new RepoNode
func NewRepoNode(displayName string, url dt.URL, dependencies []bubbledep.Node) *RepoNode {
	return &RepoNode{
		BaseNode: bubbledep.NewBaseNode(
			displayName,
			&bubbledep.BaseNodeArgs{
				Dependencies: dependencies,
			},
		),
		URL: url,
	}
}
