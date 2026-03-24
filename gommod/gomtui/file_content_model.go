package gomtui

import (
	"log/slog"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/mikeschinkel/go-tealeaves/teatree"
)

// FileContentModel wraps viewport for displaying file content
type FileContentModel struct {
	viewport viewport.Model
	content  string
	width    int
	height   int
	Logger   *slog.Logger
}

// NewFileContentModel creates a new file content model
func NewFileContentModel(width, height int, lgr *slog.Logger) FileContentModel {
	vp := viewport.New(viewport.WithWidth(width), viewport.WithHeight(height))
	return FileContentModel{
		viewport: vp,
		width:    width,
		height:   height,
		Logger:   lgr,
	}
}

// Init initializes the model
func (m FileContentModel) Init() tea.Cmd {
	return nil
}

// Update handles messages and updates the model
func (m FileContentModel) Update(msg tea.Msg) (FileContentModel, tea.Cmd) {
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

// View renders the content
func (m FileContentModel) View() tea.View {
	return tea.NewView(m.viewport.View())
}

// SetContent updates the displayed content and sets scroll position
func (m FileContentModel) SetContent(content string, yOffset int) FileContentModel {
	m.content = content
	m.viewport.SetContent(content)
	m.viewport.SetYOffset(yOffset)
	return m
}

// SetFile updates the displayed content and sets scroll position from a teatree.File
func (m FileContentModel) SetFile(file *teatree.File) FileContentModel {
	m.content = file.Content()
	m.viewport.SetContent(m.content)
	m.viewport.SetYOffset(file.YOffset)
	return m
}

// YOffset returns the current scroll position
func (m FileContentModel) YOffset() int {
	return m.viewport.YOffset()
}

// SetYOffset sets the scroll position
func (m FileContentModel) SetYOffset(yOffset int) FileContentModel {
	m.viewport.SetYOffset(yOffset)
	return m
}

// SetSize updates the model dimensions
func (m FileContentModel) SetSize(width, height int) FileContentModel {
	m.width = width
	m.height = height
	m.viewport.SetWidth(width)
	m.viewport.SetHeight(height)
	return m
}
