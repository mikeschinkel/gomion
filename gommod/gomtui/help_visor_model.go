package gomtui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/mikeschinkel/gomion/gommod/bubblemodal"
	"github.com/mikeschinkel/gomion/gommod/bubblestatus"
	"github.com/mikeschinkel/gomion/gommod/bubbleutils"
)

// helpPage holds pre-rendered content lines for a single page (no border, no footer).
type helpPage struct {
	lines []string
}

// helpItem is a single content line with metadata for pagination context.
type helpItem struct {
	line    string // rendered line text
	catLine string // category header line this item belongs to (for context on page 2+)
	isCat   bool   // is this a category header?
	isBlank bool   // is this a blank separator?
}

// HelpVisorModel is a stateful model for the keyboard shortcuts help overlay.
// Supports paging with left/right navigation and colorized footer.
type HelpVisorModel struct {
	keysByCategory  map[string][]bubbleutils.KeyMeta
	style           bubbleutils.HelpVisorStyle
	page            int
	totalPages      int
	width           int
	height          int
	maxContentWidth int // widest content line (for centering footer)
	isOpen          bool
	pages           []helpPage
}

// NewHelpVisorModel creates a new, closed HelpVisorModel.
func NewHelpVisorModel() HelpVisorModel {
	return HelpVisorModel{
		style: bubbleutils.DefaultHelpVisorStyle(),
	}
}

// Open opens the help visor with the given keys and builds pages.
func (m HelpVisorModel) Open(keysByCategory map[string][]bubbleutils.KeyMeta) HelpVisorModel {
	m.keysByCategory = keysByCategory
	m.isOpen = true
	m.page = 0
	m = m.buildPages()
	return m
}

// Close closes the help visor.
func (m HelpVisorModel) Close() HelpVisorModel {
	m.isOpen = false
	m.page = 0
	m.pages = nil
	m.keysByCategory = nil
	return m
}

// IsOpen returns whether the help visor is currently displayed.
func (m HelpVisorModel) IsOpen() bool {
	return m.isOpen
}

// SetSize updates the available terminal dimensions and rebuilds pages if open.
func (m HelpVisorModel) SetSize(width, height int) HelpVisorModel {
	m.width = width
	m.height = height
	if m.isOpen && m.keysByCategory != nil {
		m = m.buildPages()
	}
	return m
}

// Update handles key events when the visor is open.
// All keys are consumed (not passed through).
func (m HelpVisorModel) Update(msg tea.KeyMsg) (HelpVisorModel, tea.Cmd) {
	switch msg.String() {
	case "esc", "?":
		m = m.Close()
	case "left":
		if m.page > 0 {
			m.page--
		}
	case "right":
		if m.page < m.totalPages-1 {
			m.page++
		}
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		n := int(msg.String()[0] - '0')
		if n >= 1 && n <= m.totalPages {
			m.page = n - 1
		}
	}
	// All keys consumed
	return m, nil
}

// View renders the help visor with open-bottom border.
// The last rendered line is a blank line with left/right vertical borders continuing.
func (m HelpVisorModel) View() string {
	if !m.isOpen || len(m.pages) == 0 {
		return ""
	}

	// Get current page lines
	pg := m.pages[m.page]

	// Build inner content: page lines + optional paging footer
	var inner strings.Builder
	inner.WriteString(strings.Join(pg.lines, "\n"))

	// Append paging line with blank separator above
	footer := m.renderFooter()
	if footer != "" {
		inner.WriteString("\n\n")
		inner.WriteString(footer)
	}

	// Open-bottom border: no bottom line, PaddingBottom(1) adds a blank row
	// with left/right vertical borders continuing (the "visor-up" look).
	// PaddingLeft(0): content handles its own indentation (1/3/5 spaces).
	// PaddingRight(3): matches the 3-space category indent on the left.
	borderStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("99")).
		BorderBottom(false).
		PaddingTop(0).
		PaddingRight(3).
		PaddingBottom(1).
		PaddingLeft(0).
		Width(m.maxContentWidth + 3) // consistent width across all pages; +3 accounts for PaddingRight

	return borderStyle.Render(inner.String())
}

// OverlayOnView overlays the help visor on the main view.
// Anchors to bottom-left, growing upward from the status bar.
func (m HelpVisorModel) OverlayOnView(mainView string) string {
	var helpView string
	var helpLines []string
	var mainLines []string
	var helpHeight int
	var mainHeight int
	var row int
	var col int

	helpView = m.View()
	helpLines = strings.Split(helpView, "\n")
	mainLines = strings.Split(mainView, "\n")

	helpHeight = len(helpLines)
	mainHeight = len(mainLines)

	// Calculate row position: anchor to bottom (grow upward from status bar)
	row = mainHeight - helpHeight - 1
	if row < 0 {
		row = 0
	}

	// Column position: align left border above the "?" in "[?]" in the menu
	col = 2

	return bubblemodal.OverlayModal(mainView, helpView, row, col)
}

// buildPages pre-renders content items and splits them into pages.
// Every page gets the title. Pages that continue mid-category get category context.
//
//goland:noinspection GoAssignmentToReceiver
func (m HelpVisorModel) buildPages() HelpVisorModel {
	var categories []string
	var gap int
	var maxKeyWidth int
	var currentCatLine string

	gap = m.style.KeyColumnGap
	if gap <= 0 {
		gap = 4
	}

	// Compute max key display width across all categories
	for _, keys := range m.keysByCategory {
		for _, k := range keys {
			w := ansi.StringWidth(bubbleutils.FormatKeyDisplay(k))
			if w > maxKeyWidth {
				maxKeyWidth = w
			}
		}
	}

	keyStyle := m.style.KeyStyle.Width(maxKeyWidth + gap)

	// Title line (shown on every page)
	titleLine := " " + m.style.TitleStyle.Render("Keyboard Shortcuts")

	// Build content items (categories + keys, without title)
	var items []helpItem

	categories = bubbleutils.GetSortedCategories(m.keysByCategory, m.style.CategoryOrder)

	for _, category := range categories {
		keys := m.keysByCategory[category]
		if len(keys) == 0 {
			continue
		}

		// Blank line before category
		items = append(items, helpItem{isBlank: true, catLine: currentCatLine})

		// Category header (3-space indent)
		catLine := "   " + m.style.CategoryStyle.Render(category)
		currentCatLine = catLine
		items = append(items, helpItem{line: catLine, catLine: currentCatLine, isCat: true})

		// Key lines (5-space indent)
		for _, k := range keys {
			keyDisplay := bubbleutils.FormatKeyDisplay(k)
			desc := k.HelpText
			if desc == "" {
				desc = k.Binding.Help().Desc
			}
			keyPart := keyStyle.Render(keyDisplay)
			descPart := m.style.DescStyle.Render(desc)
			items = append(items, helpItem{
				line:    "     " + keyPart + descPart,
				catLine: currentCatLine,
			})
		}
	}

	// Compute max content width for footer centering (title + all items)
	m.maxContentWidth = ansi.StringWidth(titleLine)
	for _, item := range items {
		w := ansi.StringWidth(item.line)
		if w > m.maxContentWidth {
			m.maxContentWidth = w
		}
	}

	// Calculate max lines per page
	// Overhead: 1 top border + 1 bottom padding + 1 status bar = 3
	// Multi-page adds: 1 blank + 1 footer = 2 more → 5 total
	capacity := m.height - 5
	if capacity < 5 {
		capacity = 5
	}

	// Build pages incrementally
	m.pages = nil
	m.page = 0
	idx := 0
	pageNum := 0

	for idx < len(items) {
		var pageLines []string

		// Every page starts with title
		pageLines = append(pageLines, titleLine)

		// Page 2+: add category context if needed
		if pageNum > 0 && idx < len(items) {
			item := items[idx]
			switch {
			case item.isBlank:
				// Natural category break — blank line is already in items
			case item.isCat:
				// Category header — just add a blank separator after title
				pageLines = append(pageLines, "")
			default:
				// Continuing mid-category — add blank + category context
				if item.catLine != "" {
					pageLines = append(pageLines, "")
					pageLines = append(pageLines, item.catLine)
				}
			}
		}

		// Fill page up to capacity
		for idx < len(items) && len(pageLines) < capacity {
			// Category header bump: don't put category as last line on page
			if len(pageLines) == capacity-1 && items[idx].isCat {
				break
			}
			pageLines = append(pageLines, items[idx].line)
			idx++
		}

		m.pages = append(m.pages, helpPage{lines: pageLines})
		pageNum++
	}

	// Ensure at least one page
	if len(m.pages) == 0 {
		m.pages = []helpPage{{lines: []string{titleLine}}}
	}

	m.totalPages = len(m.pages)
	if m.page >= m.totalPages {
		m.page = m.totalPages - 1
	}

	return m
}

// renderFooter builds a centered paging line for multi-page visor.
// Returns empty string for single-page (no footer needed).
func (m HelpVisorModel) renderFooter() string {
	var items []bubblestatus.MenuItem
	var menuStr string
	var pageIndicator string
	var combined string
	var contentWidth int
	var combinedWidth int
	var pad int

	if m.totalPages <= 1 {
		return ""
	}

	styles := bubblestatus.DefaultStyles()

	// Prev (if not first page)
	if m.page > 0 {
		items = append(items, bubblestatus.MenuItem{Key: "\u2190", Label: "Prev"})
	}
	// Next (if not last page)
	if m.page < m.totalPages-1 {
		items = append(items, bubblestatus.MenuItem{Key: "\u2192", Label: "Next"})
	}

	// Page indicator
	pageIndicator = styles.MenuLabelStyle.Render(fmt.Sprintf("Page %d/%d", m.page+1, m.totalPages))

	// Build combined string
	if len(items) > 0 {
		menuStr = bubblestatus.RenderMenuLine(items, styles)
		combined = menuStr + "  " + pageIndicator
	} else {
		combined = pageIndicator
	}

	// Center within the actual content width of the visor
	contentWidth = m.maxContentWidth
	if contentWidth < 20 {
		contentWidth = 20
	}
	combinedWidth = ansi.StringWidth(combined)
	pad = (contentWidth - combinedWidth) / 2
	if pad < 0 {
		pad = 0
	}

	return strings.Repeat(" ", pad) + combined
}
