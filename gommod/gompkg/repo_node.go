package gompkg

import (
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-tealeaves/teatree"
)

// RepoNodeData holds data for a repository root node.
// Used when the repo has no root go.mod file.
type RepoNodeData struct {
	URL dt.URL // Git remote URL
}

func (*RepoNodeData) gomionNodeData() {}

// NewRepoNode creates a new dependency tree node for a repository root.
func NewRepoNode(displayName string, url dt.URL) *teatree.Node[GomionNodeData] {
	return teatree.NewNode[GomionNodeData](string(url), displayName, &RepoNodeData{
		URL: url,
	})
}
