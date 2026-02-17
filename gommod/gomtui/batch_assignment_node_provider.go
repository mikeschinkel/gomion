package gomtui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mikeschinkel/gomion/gommod/bubbletree"
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

// BatchAssignmentNode is a type alias for clarity
type BatchAssignmentNode = bubbletree.Node[BatchAssignmentNodeData]

// BatchAssignmentNodeProvider implements bubbletree.NodeProvider for BatchAssignmentNodeData
type BatchAssignmentNodeProvider struct {
	bubbletree.NodeProvider[BatchAssignmentNodeData]
	review   *gompkg.CommitReview
	viewMode gompkg.ReviewViewMode
}

// NewBatchAssignmentNodeProvider creates a new batch assignment node provider
func NewBatchAssignmentNodeProvider(review *gompkg.CommitReview, viewMode gompkg.ReviewViewMode) *BatchAssignmentNodeProvider {
	controls := bubbletree.TriangleExpanderControls
	return &BatchAssignmentNodeProvider{
		NodeProvider: bubbletree.NewCompactNodeProvider[BatchAssignmentNodeData](controls),
		review:       review,
		viewMode:     viewMode,
	}
}

// Text returns the formatted display name for the node
func (p *BatchAssignmentNodeProvider) Text(node *BatchAssignmentNode) string {
	return node.Name()
}

// Suffix returns the text to display after the node name.
// For file nodes with divergent assignments, shows " ⟶ N" or " ⟶ N,M" with colored group numbers.
func (p *BatchAssignmentNodeProvider) Suffix(node *BatchAssignmentNode) string {
	data := node.Data()
	if data.Kind != BANodeFile || len(data.DivergentGroups) == 0 {
		return ""
	}

	// Build suffix with colored group numbers: " ⟶ 3" or " ⟶ 1,3"
	var parts []string
	for _, gid := range data.DivergentGroups {
		color := CommitGroupColor(gid)
		styled := lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(fmt.Sprintf("%d", gid))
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
func (p *BatchAssignmentNodeProvider) Style(node *BatchAssignmentNode, tree *bubbletree.Tree[BatchAssignmentNodeData]) lipgloss.Style {
	data := node.Data()
	var style lipgloss.Style

	switch data.Kind {
	case BANodeCommitGroup:
		color := CommitGroupColor(data.GroupID)
		style = styleWithRGBColor(color)
	case BANodeDirectory:
		style = lipgloss.NewStyle().Foreground(lipgloss.Color("#87CEEB"))
	case BANodeFile:
		// Bright green - files are marked for commit (like FileIntentUI)
		style = lipgloss.NewStyle().Foreground(lipgloss.Color("#00FF7F"))
	default:
		style = lipgloss.NewStyle()
	}

	if tree.IsFocusedNode(node) {
		return style.Reverse(true)
	}

	return style
}

// CommitGroupColor returns a color for the given commit group ID
func CommitGroupColor(groupID int) RGBColor {
	colors := []RGBColor{
		"#FF7F50", // Coral
		"#87CEEB", // Sky Blue
		"#90EE90", // Light Green
		"#FFDAB9", // Peach
		"#DDA0DD", // Plum
		"#FFFF66", // Yellow
		"#AFEEEE", // Pale Turquoise
		"#FFB6C1", // Light Pink
	}
	return colors[groupID%len(colors)]
}
