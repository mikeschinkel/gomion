package gomtui

import "github.com/charmbracelet/lipgloss"

// CommitGroupColors defines colors for commit group gutter indicators
// Used with reverse background for visual distinction
var CommitGroupColors = []lipgloss.Color{
	lipgloss.Color("#4CAF50"), // Group 1: Green
	lipgloss.Color("#2196F3"), // Group 2: Blue
	lipgloss.Color("#FF9800"), // Group 3: Orange
	lipgloss.Color("#9C27B0"), // Group 4: Purple
	lipgloss.Color("#00BCD4"), // Group 5: Cyan
	lipgloss.Color("#F44336"), // Group 6: Red
	lipgloss.Color("#FFEB3B"), // Group 7: Yellow
	lipgloss.Color("#795548"), // Group 8: Brown
}

// SingleCommitColor is used for 'c' gutter indicator
var SingleCommitColor = lipgloss.Color("#4CAF50") // Green

// SelectionBgColor is the background color for selected rows (256-palette)
const SelectionBgColor = "7" // Light gray

// ChangeBlockBgColor is the background color for change block rows (256-palette)
const ChangeBlockBgColor = "24" // Dim cyan

// ANSI escape sequences for background colors (used in string replacements)
var (
	SelectionBgANSI    = "\x1b[48;5;" + SelectionBgColor + "m"
	ChangeBlockBgANSI  = "\x1b[48;5;" + ChangeBlockBgColor + "m"
	ANSIReset          = "\x1b[0m"
)
