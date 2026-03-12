package gomtui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/mikeschinkel/go-tealeaves/teatree"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

// BatchAssignmentNode is a type alias for clarity
type BatchAssignmentNode = teatree.Node[BatchAssignmentNodeData]

// BatchAssignmentNodeProvider implements teatree.NodeProvider for BatchAssignmentNodeData
type BatchAssignmentNodeProvider struct {
	teatree.NodeProvider[BatchAssignmentNodeData]
	review *gompkg.CommitReview
	colors GomionColors
}

// NewBatchAssignmentNodeProvider creates a new batch assignment node provider
func NewBatchAssignmentNodeProvider(review *gompkg.CommitReview, colors GomionColors) *BatchAssignmentNodeProvider {
	controls := teatree.TriangleExpanderControls
	return &BatchAssignmentNodeProvider{
		NodeProvider: teatree.NewCompactNodeProvider[BatchAssignmentNodeData](controls),
		review:       review,
		colors:       colors,
	}
}

// Text returns the formatted display name for the node
func (p *BatchAssignmentNodeProvider) Text(node *BatchAssignmentNode) string {
	return node.Name()
}

// Suffix returns the text to display after the node name.
// For file nodes with divergent assignments, shows " ⟶ N" or " ⟶ N,M" with
// colored group numbers indicating where the file should be after reorg.
// The node's own group is filtered out since it's not a "move" target.
func (p *BatchAssignmentNodeProvider) Suffix(node *BatchAssignmentNode) string {
	data := node.Data()
	if data.Kind != BANodeFile || len(data.DivergentGroups) == 0 {
		return ""
	}

	// Filter out the node's own group — those are "stay" groups, not "move" targets
	var otherGroups []int
	for _, gid := range data.DivergentGroups {
		if gid != data.GroupID {
			otherGroups = append(otherGroups, gid)
		}
	}

	if len(otherGroups) == 0 {
		return ""
	}

	// Build suffix with colored group numbers: " ⟶ 3" or " ⟶ 1,3"
	var parts []string
	for _, gid := range otherGroups {
		c := p.colors.CommitGroupColor(gid)
		styled := c.Foreground().Render(fmt.Sprintf("%d", gid))
		parts = append(parts, styled)
	}

	return " ⟶ " + strings.Join(parts, ",")
}

// Icon returns the leading glyph for the node
func (p *BatchAssignmentNodeProvider) Icon(node *BatchAssignmentNode) string {
	// No icons - they add visual noise without providing value
	return ""
}

// Style returns the lipgloss style based on node type and focus state
func (p *BatchAssignmentNodeProvider) Style(node *BatchAssignmentNode, tree *teatree.Tree[BatchAssignmentNodeData]) lipgloss.Style {
	data := node.Data()
	var style lipgloss.Style

	switch data.Kind {
	case BANodeCommitGroup:
		style = p.colors.CommitGroupColor(data.GroupID).Foreground()
	case BANodeDirectory:
		style = p.colors.DirectoryNode.Foreground()
	case BANodeFile:
		// Bright green - files are marked for commit (like FileIntentUI)
		style = p.colors.FileNode.Foreground()
	default:
		style = lipgloss.NewStyle()
	}

	if tree.IsFocusedNode(node) {
		return style.Reverse(true)
	}

	return style
}
