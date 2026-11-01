package gomtui

import (
	"fmt"
	"log/slog"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/mikeschinkel/go-tealeaves/teatree"
	"github.com/mikeschinkel/go-tealeaves/teautils"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

// TaggingNode is a type alias for clarity
type TaggingNode = teatree.Node[TaggingNodeData]

// companionData holds loaded companion module information for the tagging tree
type companionData struct {
	RelPath   string                    // Relative path from parent module (e.g., "test")
	State     CompanionState            // DIRTY / NOT_RELEASED / RELEASED
	Tag       string                    // Latest tag (if any)
	Commits   []gitutils.CommitLogEntry // Commits since tag (for NOT_RELEASED)
	NextLabel string                    // Version label for NOT_RELEASED companions
}

// TaggingTreeModel wraps teatree.Model for the tagging UI tree.
// A root node (module name) wraps all tag nodes:
//   - "Next Tag" (first child) — eagerly loaded commits with annotation support
//   - Historical tags — lazy-loaded commits on expand
type TaggingTreeModel struct {
	model   teatree.TreeModel[TaggingNodeData]
	palette GomionPalette

	// Data — eagerly loaded
	commits      []gitutils.CommitLogEntry // Commits since baseline (eagerly loaded)
	tags         []string                  // Historical tag names (eagerly loaded)
	nextTagLabel string                    // Label for "Next Tag" node (e.g. "v0.5.1 or v0.6.0")
	moduleLabel  string                    // Module display name for root node

	// Data — lazy loaded
	commitFiles map[string][]string                  // Per-commit file lists, keyed by hash
	tagCommits  map[string][]gitutils.CommitLogEntry // Per-tag commit lists

	// Annotations (Next Tag commits only)
	annotations   map[string]CompatAnnotation // Per-commit, keyed by hash
	hideAnnotated bool                        // Toggle: hide annotated commits

	// Companion data
	companions      []companionData // Companion modules (ordered alphabetically)
	hideNonTaggable bool            // Toggle: hide DIRTY and RELEASED companions

	// Layout
	width  int
	height int
	Logger *slog.Logger
}

// NewTaggingTreeModel creates a new tagging tree model
func NewTaggingTreeModel(height int, moduleLabel string, palette GomionPalette, logger *slog.Logger) (m TaggingTreeModel) {
	m = TaggingTreeModel{
		height:      height,
		moduleLabel: moduleLabel,
		palette:     palette,
		Logger:      logger,
		commitFiles: make(map[string][]string),
		tagCommits:  make(map[string][]gitutils.CommitLogEntry),
		annotations: make(map[string]CompatAnnotation),
	}

	// Build empty tree
	m = m.buildTree()
	m.model = m.model.SetSize(0, height)

	return m
}

// SetData sets the eagerly loaded data and rebuilds the tree
func (m TaggingTreeModel) SetData(commits []gitutils.CommitLogEntry, tags []string, nextTagLabel string) TaggingTreeModel {
	m.commits = commits
	m.tags = tags
	m.nextTagLabel = nextTagLabel
	m = m.buildTree()
	return m
}

// SetNextTagLabel updates the "Next Tag" label and rebuilds the tree
func (m TaggingTreeModel) SetNextTagLabel(label string) TaggingTreeModel {
	m.nextTagLabel = label
	m = m.buildTree()
	return m
}

// SetCompanions sets companion module data and rebuilds the tree
func (m TaggingTreeModel) SetCompanions(companions []companionData) TaggingTreeModel {
	m.companions = companions
	m = m.buildTree()
	return m
}

// ToggleHideNonTaggable toggles visibility of DIRTY and RELEASED companion nodes
func (m TaggingTreeModel) ToggleHideNonTaggable() TaggingTreeModel {
	m.hideNonTaggable = !m.hideNonTaggable
	m = m.buildTree()
	return m
}

// HideNonTaggable returns whether non-taggable companions are hidden
func (m TaggingTreeModel) HideNonTaggable() bool {
	return m.hideNonTaggable
}

// buildTree builds the full tree structure under a root wrapper node.
// Root node (module name) wraps:
//   - "Next Tag" (expanded, eagerly loaded commits)
//   - Historical tags (collapsed, lazy-loaded commits on expand)
//
// A phantom parent node is created above root so that AncestorIsLastChild()
// finds an extra parent level, giving root's children proper indentation.
// The phantom is never passed to the tree, so it is never rendered.
//
// Saves and restores focus + expanded state across rebuilds so the user
// does not lose their position when the tree is reconstructed.
func (m TaggingTreeModel) buildTree() TaggingTreeModel {
	// Save current state (empty on first build — defaults apply)
	var savedFocusID string
	savedExpanded := make(map[string]bool)
	if focused := m.model.FocusedNode(); focused != nil {
		savedFocusID = focused.ID()
	}
	m.collectExpandedNodes(savedExpanded)

	// Phantom parent — never rendered, exists only to give root a parent
	// pointer so AncestorIsLastChild() produces indentation for children.
	phantom := teatree.NewNode("phantom", "", TaggingNodeData{})

	// Root wrapper node — always expanded
	rootLabel := m.moduleLabel
	if rootLabel == "" {
		rootLabel = "Module"
	}
	root := teatree.NewNode("root", rootLabel, TaggingNodeData{
		Kind: TNodeRoot,
	})
	root.SetExpanded(true)
	phantom.AddChild(root) // Sets root.parent = phantom

	// "Next Tag" node — always first child
	// Name stays plain "Next Tag"; version label is composed in Text() with styling
	nextTagNode := teatree.NewNode("next-tag", "Next Tag", TaggingNodeData{
		Kind:      TNodeTag,
		IsNextTag: true,
	})
	nextTagNode.SetExpanded(true)
	m.buildNextTagCommits(nextTagNode)
	root.AddChild(nextTagNode)

	// Companion nodes — above historical tags for visibility
	for _, comp := range m.companions {
		// Skip non-taggable companions when hidden
		if m.hideNonTaggable && (comp.State == CompanionDirty || comp.State == CompanionReleased) {
			continue
		}

		nodeID := "companion-" + comp.RelPath
		label := comp.RelPath + "/"

		compNode := teatree.NewNode(nodeID, label, TaggingNodeData{
			Kind:           TNodeCompanion,
			CompanionState: comp.State,
			CompanionPath:  comp.RelPath,
		})

		switch comp.State {
		case CompanionDirty:
			// Collapsed, show DIRTY indicator via Suffix
			compNode.SetExpanded(false)
		case CompanionReleased:
			// Collapsed, show RELEASED indicator via Suffix
			compNode.SetExpanded(false)
		case CompanionNotReleased:
			// Expanded with "Next Tag" and commits
			compNode.SetExpanded(true)

			compNextTag := teatree.NewNode(
				"companion-next-tag-"+comp.RelPath,
				"Next Tag",
				TaggingNodeData{
					Kind:         TNodeTag,
					IsNextTag:    true,
					VersionLabel: comp.NextLabel,
				},
			)
			compNextTag.SetExpanded(true)

			for _, commit := range comp.Commits {
				shortHash := commit.Hash
				if len(shortHash) > 7 {
					shortHash = shortHash[:7]
				}
				commitNode := teatree.NewNode(
					fmt.Sprintf("companion-commit-%s-%s", comp.RelPath, commit.Hash),
					shortHash+" "+commit.Subject,
					TaggingNodeData{
						Kind:       TNodeCommit,
						CommitHash: commit.Hash,
						Signal:     goutils.ClassifyCommitSubject(commit.Subject),
					},
				)
				compNextTag.AddChild(commitNode)
			}

			compNode.AddChild(compNextTag)

			// Add tag info if companion has a tag
			if comp.Tag != "" {
				tagNode := teatree.NewNode(
					"companion-tag-"+comp.RelPath+"-"+comp.Tag,
					comp.Tag,
					TaggingNodeData{
						Kind:    TNodeTag,
						TagName: comp.Tag,
					},
				)
				compNode.AddChild(tagNode)
			}
		}

		root.AddChild(compNode)
	}

	// Historical tags — descending semver (sorted by handleDataLoaded)
	for _, tag := range m.tags {
		tagNode := teatree.NewNode("tag-"+tag, tag, TaggingNodeData{
			Kind:    TNodeTag,
			TagName: tag,
		})

		// Lazy-loaded commits: check if already loaded
		commits, loaded := m.tagCommits[tag]
		if loaded {
			m.buildTagCommitChildren(tagNode, commits)
		} else {
			placeholder := teatree.NewNode(
				fmt.Sprintf("tag-placeholder-%s", tag),
				"Loading...",
				TaggingNodeData{Kind: TNodePlaceholder},
			)
			tagNode.AddChild(placeholder)
		}

		root.AddChild(tagNode)
	}

	// Restore expanded states on new nodes
	for nodeID := range savedExpanded {
		if node := root.FindByID(nodeID); node != nil {
			node.SetExpanded(true)
		}
	}

	provider := NewTaggingNodeProvider(m.palette)
	provider.nextTagVersionLabel = m.nextTagLabel
	tree := teatree.NewTree([]*TaggingNode{root}, &teatree.TreeArgs[TaggingNodeData]{
		NodeProvider: provider,
	})

	m.model = teatree.NewTreeModel(tree, m.height)

	// Restore focus
	if savedFocusID != "" {
		m.model = m.model.SetFocusedNode(savedFocusID)
	}

	if m.width > 0 {
		m.model = m.model.SetSize(m.width, m.height)
	}

	return m
}

// collectExpandedNodes collects IDs of all expanded nodes in the current tree
func (m TaggingTreeModel) collectExpandedNodes(expanded map[string]bool) {
	tree := m.model.Tree()
	if tree == nil {
		return
	}
	for _, root := range tree.Nodes() {
		m.walkExpanded(root, expanded)
	}
}

// walkExpanded recursively walks nodes and records expanded ones
func (m TaggingTreeModel) walkExpanded(node *TaggingNode, expanded map[string]bool) {
	if node.IsExpanded() {
		expanded[node.ID()] = true
	}
	for _, child := range node.Children() {
		m.walkExpanded(child, expanded)
	}
}

// buildNextTagCommits builds commit nodes under the "Next Tag" node (eagerly loaded)
func (m TaggingTreeModel) buildNextTagCommits(parent *TaggingNode) {
	filteredCommits := m.filteredCommits()

	if len(filteredCommits) == 0 && len(m.commits) > 0 && m.hideAnnotated {
		// All commits annotated and hidden
		allReviewed := teatree.NewNode("commits-all-reviewed", "All commits reviewed", TaggingNodeData{
			Kind: TNodePlaceholder,
		})
		parent.AddChild(allReviewed)
		return
	}

	for _, commit := range filteredCommits {
		shortHash := commit.Hash
		if len(shortHash) > 7 {
			shortHash = shortHash[:7]
		}

		signal := goutils.ClassifyCommitSubject(commit.Subject)
		annotation := m.annotations[commit.Hash]

		nodeID := "commit-" + commit.Hash
		label := shortHash + " " + commit.Subject

		commitNode := teatree.NewNode(nodeID, label, TaggingNodeData{
			Kind:       TNodeCommit,
			CommitHash: commit.Hash,
			Signal:     signal,
			Annotation: annotation,
		})

		// File children: loaded or placeholder
		files, loaded := m.commitFiles[commit.Hash]
		if loaded {
			for _, filePath := range files {
				fileNode := teatree.NewNode(
					fmt.Sprintf("file-%s-%s", commit.Hash, filePath),
					filePath,
					TaggingNodeData{
						Kind:       TNodeFile,
						CommitHash: commit.Hash,
						FilePath:   filePath,
					},
				)
				commitNode.AddChild(fileNode)
			}
		} else {
			placeholder := teatree.NewNode(
				fmt.Sprintf("files-placeholder-%s", commit.Hash),
				"Loading...",
				TaggingNodeData{Kind: TNodePlaceholder, CommitHash: commit.Hash},
			)
			commitNode.AddChild(placeholder)
		}

		parent.AddChild(commitNode)
	}
}

// buildTagCommitChildren builds commit nodes under a historical tag node (after lazy load).
// Uses SetChildren to replace all children at once (supports both initial build and in-place update).
func (m TaggingTreeModel) buildTagCommitChildren(parent *TaggingNode, commits []gitutils.CommitLogEntry) {
	tagName := parent.Data().TagName
	children := make([]*TaggingNode, 0, len(commits))
	for _, commit := range commits {
		shortHash := commit.Hash
		if len(shortHash) > 7 {
			shortHash = shortHash[:7]
		}
		commitNode := teatree.NewNode(
			fmt.Sprintf("tag-commit-%s-%s", tagName, commit.Hash),
			shortHash+" "+commit.Subject,
			TaggingNodeData{
				Kind:       TNodeCommit,
				CommitHash: commit.Hash,
				Signal:     goutils.ClassifyCommitSubject(commit.Subject),
			},
		)
		// Each commit gets a file placeholder for lazy loading
		filePlaceholder := teatree.NewNode(
			fmt.Sprintf("tag-files-placeholder-%s-%s", tagName, commit.Hash),
			"Loading...",
			TaggingNodeData{Kind: TNodePlaceholder, CommitHash: commit.Hash},
		)
		commitNode.AddChild(filePlaceholder)
		children = append(children, commitNode)
	}
	parent.SetChildren(children)
}

// RebuildTree rebuilds the tree after annotation change or toggle
func (m TaggingTreeModel) RebuildTree() TaggingTreeModel {
	m = m.buildTree()
	return m
}

// filteredCommits returns commits respecting the hideAnnotated filter
func (m TaggingTreeModel) filteredCommits() (filtered []gitutils.CommitLogEntry) {
	if !m.hideAnnotated {
		return m.commits
	}
	filtered = make([]gitutils.CommitLogEntry, 0, len(m.commits))
	for _, commit := range m.commits {
		annotation := m.annotations[commit.Hash]
		if annotation == AnnotationUnknown {
			filtered = append(filtered, commit)
		}
	}
	return filtered
}

// SetCommitFiles replaces the placeholder for a commit with real file children.
// Uses in-place modification to preserve focus and expanded state.
func (m TaggingTreeModel) SetCommitFiles(hash string, files []string) TaggingTreeModel {
	m.commitFiles[hash] = files

	// Find the commit node — try "commit-{hash}" first (Next Tag commits)
	tree := m.model.Tree()
	node := tree.FindByID("commit-" + hash)
	if node == nil {
		// Try tag-commit pattern (commits under historical tags)
		for _, tag := range m.tags {
			node = tree.FindByID(fmt.Sprintf("tag-commit-%s-%s", tag, hash))
			if node != nil {
				break
			}
		}
	}
	if node == nil {
		// Fallback: node not found, do full rebuild
		m.Logger.Warn("SetCommitFiles: commit node not found, falling back to buildTree", "hash", hash)
		m = m.buildTree()
		return m
	}

	// Build file children in-place
	if len(files) == 0 {
		emptyNode := teatree.NewNode(
			fmt.Sprintf("files-empty-%s", hash),
			"No files",
			TaggingNodeData{Kind: TNodePlaceholder, CommitHash: hash},
		)
		node.SetChildren([]*TaggingNode{emptyNode})
	} else {
		children := make([]*TaggingNode, 0, len(files))
		for _, filePath := range files {
			fileNode := teatree.NewNode(
				fmt.Sprintf("file-%s-%s", hash, filePath),
				filePath,
				TaggingNodeData{
					Kind:       TNodeFile,
					CommitHash: hash,
					FilePath:   filePath,
				},
			)
			children = append(children, fileNode)
		}
		node.SetChildren(children)
	}

	// Refresh viewport with ensureFocusedVisible (via SetFocusedNode)
	m = m.refocusAfterInPlaceUpdate(node)

	return m
}

// SetTagCommits replaces the placeholder for a tag with real commit children.
// Uses in-place modification to preserve focus and expanded state.
func (m TaggingTreeModel) SetTagCommits(tag string, commits []gitutils.CommitLogEntry) TaggingTreeModel {
	m.tagCommits[tag] = commits

	// Find the tag node in the existing tree
	tree := m.model.Tree()
	tagNode := tree.FindByID("tag-" + tag)
	if tagNode == nil {
		// Fallback: node not found, do full rebuild
		m.Logger.Warn("SetTagCommits: tag node not found, falling back to buildTree", "tag", tag)
		m = m.buildTree()
		return m
	}

	// Build real commit children in-place (or "No commits" placeholder)
	if len(commits) == 0 {
		emptyNode := teatree.NewNode(
			fmt.Sprintf("tag-empty-%s", tag),
			"No commits in range",
			TaggingNodeData{Kind: TNodePlaceholder},
		)
		tagNode.SetChildren([]*TaggingNode{emptyNode})
	} else {
		m.buildTagCommitChildren(tagNode, commits)
	}

	// Refresh viewport with ensureFocusedVisible (via SetFocusedNode)
	m = m.refocusAfterInPlaceUpdate(tagNode)

	return m
}

// SetAnnotation sets the annotation for a commit and returns the updated model
func (m TaggingTreeModel) SetAnnotation(hash string, annotation CompatAnnotation) TaggingTreeModel {
	m.annotations[hash] = annotation
	return m
}

// GetAnnotation returns the annotation for a commit
func (m TaggingTreeModel) GetAnnotation(hash string) CompatAnnotation {
	return m.annotations[hash]
}

// refocusAfterInPlaceUpdate validates focus and refreshes the viewport after
// in-place child replacement. Uses SetFocusedNode which triggers
// ensureFocusedVisible to properly update viewport content and scroll position.
func (m TaggingTreeModel) refocusAfterInPlaceUpdate(fallback *TaggingNode) TaggingTreeModel {
	var focusID string

	focused := m.model.FocusedNode()
	if focused == nil {
		focusID = fallback.ID()
		goto end
	}

	// Check if focused node is still findable in the tree
	if m.model.Tree().FindByID(focused.ID()) != nil {
		focusID = focused.ID()
	} else {
		focusID = fallback.ID()
	}

end:
	// SetFocusedNode calls ensureFocusedVisible which both updates
	// viewport content and adjusts scroll position
	m.model = m.model.SetFocusedNode(focusID)
	return m
}

// ToggleHideAnnotated toggles the hide-annotated filter
func (m TaggingTreeModel) ToggleHideAnnotated() TaggingTreeModel {
	m.hideAnnotated = !m.hideAnnotated
	m = m.buildTree()
	return m
}

// HideAnnotated returns whether annotated commits are hidden
func (m TaggingTreeModel) HideAnnotated() bool {
	return m.hideAnnotated
}

// AnnotatedCount returns the number of annotated commits (breaking + non-breaking)
func (m TaggingTreeModel) AnnotatedCount() (count int) {
	for _, commit := range m.commits {
		annotation := m.annotations[commit.Hash]
		if annotation != AnnotationUnknown {
			count++
		}
	}
	return count
}

// AllCommitsClassified returns true when every commit has been annotated
// (breaking or non-breaking). Returns true for zero commits (vacuous truth).
func (m TaggingTreeModel) AllCommitsClassified() bool {
	for _, commit := range m.commits {
		if m.annotations[commit.Hash] == AnnotationUnknown {
			return false
		}
	}
	return true
}

// HasBreakingAnnotation returns true if any commit has AnnotationBreaking
func (m TaggingTreeModel) HasBreakingAnnotation() bool {
	for _, commit := range m.commits {
		if m.annotations[commit.Hash] == AnnotationBreaking {
			return true
		}
	}
	return false
}

// ComputeUnifiedFinding computes the unified finding from annotations
func (m TaggingTreeModel) ComputeUnifiedFinding(autoFinding goutils.FindingType) goutils.FindingType {
	var hasBreaking bool
	var allAnnotated bool
	var annotatedCount int

	if len(m.commits) == 0 {
		return autoFinding
	}

	allAnnotated = true
	for _, commit := range m.commits {
		annotation := m.annotations[commit.Hash]
		switch annotation {
		case AnnotationBreaking:
			hasBreaking = true
			annotatedCount++
		case AnnotationNonBreaking:
			annotatedCount++
		default:
			allAnnotated = false
		}
	}

	// No manual annotations — use auto finding
	if annotatedCount == 0 {
		return autoFinding
	}

	// Any breaking annotation wins
	if hasBreaking {
		return goutils.FindingBreaking
	}

	// All annotated non-breaking
	if allAnnotated {
		return goutils.FindingUserReviewedNonBreaking
	}

	// Some remain unknown — conservative
	return goutils.FindingUnknown
}

// FocusedNode returns the currently focused node
func (m TaggingTreeModel) FocusedNode() *TaggingNode {
	return m.model.FocusedNode()
}

// FocusedNodeUnderNextTag returns whether the focused node is under the "Next Tag" node
func (m TaggingTreeModel) FocusedNodeUnderNextTag() bool {
	node := m.model.FocusedNode()
	if node == nil {
		return false
	}
	return isUnderNextTag(node)
}

// NeedsFilesLoad checks if the focused node just expanded and needs files loaded
func (m TaggingTreeModel) NeedsFilesLoad() (hash string, needed bool) {
	node := m.model.FocusedNode()
	if node == nil {
		return "", false
	}
	data := node.Data()
	if data.Kind != TNodeCommit {
		return "", false
	}
	if !node.IsExpanded() {
		return "", false
	}

	// Check if children are placeholders
	children := node.Children()
	if len(children) == 1 {
		childData := children[0].Data()
		if childData.Kind == TNodePlaceholder {
			_, alreadyLoaded := m.commitFiles[data.CommitHash]
			if !alreadyLoaded {
				return data.CommitHash, true
			}
		}
	}
	return "", false
}

// NeedsTagCommitsLoad checks if a historical tag node was just expanded and needs commits loaded
func (m TaggingTreeModel) NeedsTagCommitsLoad() (tagName string, needed bool) {
	node := m.model.FocusedNode()
	if node == nil {
		return "", false
	}
	data := node.Data()
	if data.Kind != TNodeTag {
		return "", false
	}
	// "Next Tag" commits are eagerly loaded, skip
	if data.IsNextTag {
		return "", false
	}
	if !node.IsExpanded() {
		return "", false
	}

	children := node.Children()
	if len(children) == 1 {
		childData := children[0].Data()
		if childData.Kind == TNodePlaceholder {
			_, alreadyLoaded := m.tagCommits[data.TagName]
			if !alreadyLoaded {
				return data.TagName, true
			}
		}
	}
	return "", false
}

// SetSize updates the model dimensions
func (m TaggingTreeModel) SetSize(width, height int) TaggingTreeModel {
	m.width = width
	m.height = height
	m.model = m.model.SetSize(width, height)
	return m
}

// Init initializes the model
func (m TaggingTreeModel) Init() tea.Cmd {
	return m.model.Init()
}

// Update handles messages and updates the model
func (m TaggingTreeModel) Update(msg tea.Msg) (TaggingTreeModel, tea.Cmd) {
	var cmd tea.Cmd
	m.model, cmd = m.model.Update(msg)
	return m, cmd
}

// View renders the tree
func (m TaggingTreeModel) View() tea.View {
	return m.model.View()
}

// LayoutWidth returns the actual width needed by the tree content
func (m TaggingTreeModel) LayoutWidth() int {
	return m.model.MaxLineWidth()
}

// TaggingNodeProvider implements teatree.NodeProvider for TaggingNodeData
type TaggingNodeProvider struct {
	teatree.NodeProvider[TaggingNodeData]
	nextTagVersionLabel string                 // Version text for "Next Tag" node (e.g. "v0.6.0 or v0.5.1")
	palette             teautils.SystemPalette // System palette for semantic colors
	appColors           GomionColors           // App-specific domain colors
}

// NewTaggingNodeProvider creates a new tagging node provider
func NewTaggingNodeProvider(palette GomionPalette) *TaggingNodeProvider {
	controls := teatree.TriangleExpanderControls
	return &TaggingNodeProvider{
		NodeProvider: teatree.NewCompactNodeProvider[TaggingNodeData](controls),
		palette:      palette.System,
		appColors:    palette.App,
	}
}

// Text returns the formatted display name for the node
func (p *TaggingNodeProvider) Text(node *TaggingNode) string {
	data := node.Data()

	// "Next Tag" node: compose styled label with embedded ANSI colors
	// Use per-node VersionLabel (companions) falling back to global label (root)
	if data.Kind == TNodeTag && data.IsNextTag {
		versionLabel := data.VersionLabel
		if versionLabel == "" {
			versionLabel = p.nextTagVersionLabel
		}
		return p.styledNextTagLabel(node.Name(), versionLabel)
	}

	// Annotation prefix for commit nodes under "Next Tag"
	if data.Kind == TNodeCommit && isUnderNextTag(node) {
		prefix := annotationPrefix(p.palette, data.Annotation)
		return prefix + " " + node.Name()
	}

	return node.Name()
}

// styledNextTagLabel composes the styled "Next Tag" label with optional version info.
// Uses embedded ANSI so Style() must return unstyled (no foreground) for this node.
func (p *TaggingNodeProvider) styledNextTagLabel(name, versionLabel string) string {
	boldBlue := p.palette.AccentAlt.Foreground().Bold(true)
	grey := p.palette.TextMuted.Foreground()
	versionColor := p.palette.Accent.Foreground()

	styled := boldBlue.Render(name)
	if versionLabel == "" {
		return styled
	}

	// Split on " or " to style each version separately
	parts := strings.SplitN(versionLabel, " or ", 2)
	styled += grey.Render(" — ") + versionColor.Render(parts[0])
	if len(parts) == 2 {
		styled += grey.Render(" or ") + versionColor.Render(parts[1])
	}

	return styled
}

// Suffix returns text to display after the node name
func (p *TaggingNodeProvider) Suffix(node *TaggingNode) string {
	data := node.Data()
	if data.Kind != TNodeCompanion {
		return ""
	}

	switch data.CompanionState {
	case CompanionDirty:
		return p.palette.StatusWarn.Foreground().Bold(true).Render("  DIRTY")
	case CompanionReleased:
		return p.palette.TextMuted.Render("  RELEASED")
	default:
		return ""
	}
}

// Icon returns the leading glyph for the node
func (p *TaggingNodeProvider) Icon(_ *TaggingNode) string {
	return ""
}

// Style returns the lipgloss style based on node type and focus state
func (p *TaggingNodeProvider) Style(node *TaggingNode, tree *teatree.Tree[TaggingNodeData]) lipgloss.Style {
	data := node.Data()
	var style lipgloss.Style

	switch data.Kind {
	case TNodeRoot:
		style = p.palette.TextSecondary.Foreground().Bold(true)
	case TNodeTag:
		if data.IsNextTag {
			// No foreground — Text() embeds styled ANSI for mixed colors
			style = lipgloss.NewStyle()
		} else {
			style = p.palette.Accent.Foreground()
		}
	case TNodeCommit:
		if isUnderNextTag(node) {
			style = annotationStyle(p.palette, data.Annotation, data.Signal)
		} else {
			style = commitSignalStyle(p.palette, data.Signal)
		}
	case TNodeFile:
		style = p.appColors.DirectoryNode.Foreground()
	case TNodePlaceholder:
		style = p.palette.TextMuted.Foreground().Italic(true)
	case TNodeCompanion:
		switch data.CompanionState {
		case CompanionDirty:
			style = p.palette.StatusWarn.Foreground()
		case CompanionNotReleased:
			style = p.palette.AccentAlt.Foreground().Bold(true)
		case CompanionReleased:
			style = p.palette.TextMuted.Foreground()
		default:
			style = lipgloss.NewStyle()
		}
	default:
		style = lipgloss.NewStyle()
	}

	if tree.IsFocusedNode(node) {
		return style.Reverse(true)
	}

	return style
}

// isUnderNextTag checks if a node is under the "Next Tag" top-level node
func isUnderNextTag(node *TaggingNode) bool {
	current := node
	for current != nil {
		data := current.Data()
		if data.Kind == TNodeTag {
			return data.IsNextTag
		}
		current = current.Parent()
	}
	return false
}

// annotationPrefix returns the visual prefix for a commit annotation
func annotationPrefix(sp teautils.SystemPalette, annotation CompatAnnotation) string {
	switch annotation {
	case AnnotationBreaking:
		return sp.StatusError.Foreground().Bold(true).Render("[B]")
	case AnnotationNonBreaking:
		return sp.Accent.Render("[N]")
	default:
		return sp.StatusWarn.Render("[-]")
	}
}

// annotationStyle returns style for annotated commits
func annotationStyle(sp teautils.SystemPalette, annotation CompatAnnotation, signal goutils.CommitSignalType) lipgloss.Style {
	switch annotation {
	case AnnotationBreaking:
		return sp.StatusError.Foreground()
	case AnnotationNonBreaking:
		return sp.Accent.Foreground()
	default:
		return commitSignalStyle(sp, signal)
	}
}

// commitSignalStyle returns style based on commit signal type
func commitSignalStyle(sp teautils.SystemPalette, signal goutils.CommitSignalType) lipgloss.Style {
	switch signal {
	case goutils.CommitSignalBreaking:
		return sp.StatusError.Foreground().Bold(true)
	case goutils.CommitSignalFeat:
		return sp.Accent.Foreground()
	case goutils.CommitSignalFix:
		return sp.AccentAlt.Foreground()
	default:
		return sp.TextSecondary.Foreground()
	}
}

// findPreviousTag finds the tag that comes before the given tag.
// Tags must be sorted descending by semver (newest first), so the "previous"
// (older) tag is the next element in the slice.
func findPreviousTag(tags []string, tag string) string {
	for i, t := range tags {
		if t == tag && i+1 < len(tags) {
			return tags[i+1]
		}
	}
	return ""
}
