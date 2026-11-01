package gomtui

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"

	tea "charm.land/bubbletea/v2"
)

// RecordedFrame captures one View() output and the message that triggered it.
type RecordedFrame struct {
	Seq     int    `json:"seq"`
	MsgType string `json:"msg_type"`
	Content string `json:"content"`
}

// RecordingModel wraps a tea.Model and records every View().Content to a JSON file.
// Enable by setting GOMION_TUI_RECORD to a file path.
type RecordingModel struct {
	inner   tea.Model
	frames  []RecordedFrame
	seq     int
	mu      sync.Mutex
	path    string
	lastMsg string
}

// NewRecordingModel wraps inner and will write frames to path on Close().
func NewRecordingModel(inner tea.Model, path string) *RecordingModel {
	return &RecordingModel{
		inner:   inner,
		path:    path,
		lastMsg: "init",
	}
}

func (m *RecordingModel) Init() tea.Cmd {
	return m.inner.Init()
}

func (m *RecordingModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	m.mu.Lock()
	m.lastMsg = fmt.Sprintf("%T", msg)
	m.mu.Unlock()

	updated, cmd := m.inner.Update(msg)
	m.inner = updated
	return m, cmd
}

func (m *RecordingModel) View() tea.View {
	v := m.inner.View()

	m.mu.Lock()
	m.frames = append(m.frames, RecordedFrame{
		Seq:     m.seq,
		MsgType: m.lastMsg,
		Content: v.Content,
	})
	m.seq++
	m.mu.Unlock()

	return v
}

// Close writes all recorded frames to the JSON file. Call this after program.Run().
func (m *RecordingModel) Close() error {
	data, err := json.MarshalIndent(m.frames, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal frames: %w", err)
	}
	return os.WriteFile(m.path, data, 0644)
}
