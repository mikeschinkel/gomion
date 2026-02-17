package gomtui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// BreadcrumbParentStyle defines the styling for parent breadcrumbs
var BreadcrumbParentStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("34")). // Dim green
	Bold(false)

// BreadcrumbCurrentStyle defines the styling for the current (active) breadcrumb
var BreadcrumbCurrentStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("46")). // Bright green
	Bold(true)

// BreadcrumbSeparatorStyle defines the styling for breadcrumb separators
var BreadcrumbSeparatorStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("51")) // Bright cyan

// RenderBreadcrumbs renders a breadcrumb trail for the view stack
// Returns a single-line string with " > " separators
func RenderBreadcrumbs(trail []Breadcrumb, width int) (rendered string) {
	var parts []string
	var texts []string
	var separator string
	var plain string
	var truncated string

	if len(trail) == 0 {
		goto end
	}

	// Extract text from breadcrumbs
	for _, crumb := range trail {
		texts = append(texts, crumb.Text)
	}

	// Build styled breadcrumb parts
	// Parent breadcrumbs use dim green, current (last) uses bright green
	separator = BreadcrumbSeparatorStyle.Render(" > ")
	for i, text := range texts {
		if i == len(texts)-1 {
			// Current breadcrumb - bright green
			parts = append(parts, BreadcrumbCurrentStyle.Render(text))
		} else {
			// Parent breadcrumb - dim green
			parts = append(parts, BreadcrumbParentStyle.Render(text))
		}
	}

	// Join with separator
	rendered = strings.Join(parts, separator)

	// Check if we need to truncate
	plain = lipgloss.NewStyle().Render(strings.Join(texts, " > "))
	if len(plain) > width {
		// Truncate: keep first and last, replace middle with "..."
		truncated = truncateBreadcrumbs(texts, width)
		rendered = truncated
	}

end:
	return rendered
}

// truncateBreadcrumbs shortens the breadcrumb trail to fit within width
// Keeps first and last items, replaces middle with "..."
func truncateBreadcrumbs(trail []string, width int) (truncated string) {
	var first string
	var last string
	var separator string
	var ellipsis string
	var result string
	var plain string

	if len(trail) <= 2 {
		// Can't truncate further - just join
		separator = BreadcrumbSeparatorStyle.Render(" > ")
		if len(trail) == 1 {
			// Single breadcrumb - it's current, so bright green
			result = BreadcrumbCurrentStyle.Render(trail[0])
		} else {
			// Two breadcrumbs - first is parent (dim), second is current (bright)
			result = BreadcrumbParentStyle.Render(trail[0]) + separator + BreadcrumbCurrentStyle.Render(trail[1])
		}
		truncated = result
		goto end
	}

	// Build: first > ... > last
	// First is parent (dim green), last is current (bright green)
	first = BreadcrumbParentStyle.Render(trail[0])
	last = BreadcrumbCurrentStyle.Render(trail[len(trail)-1])
	separator = BreadcrumbSeparatorStyle.Render(" > ")
	ellipsis = BreadcrumbSeparatorStyle.Render("...")

	result = first + separator + ellipsis + separator + last

	// Check if even this is too long
	plain = trail[0] + " > ... > " + trail[len(trail)-1]
	if len(plain) > width {
		// Truncate the last item (current breadcrumb - bright green)
		available := width - len(trail[0]) - len(" > ... > ")
		if available > 3 {
			last = BreadcrumbCurrentStyle.Render(trail[len(trail)-1][:available-3] + "...")
			result = first + separator + ellipsis + separator + last
		} else {
			// Not enough space - just show first item truncated (parent style)
			if width > 3 {
				result = BreadcrumbParentStyle.Render(trail[0][:width-3] + "...")
			} else {
				result = BreadcrumbParentStyle.Render("...")
			}
		}
	}

	truncated = result

end:
	return truncated
}
