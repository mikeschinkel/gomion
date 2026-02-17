package gompkg

import (
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
)

type FileData struct {
	FileStatus gitutils.FileStatus
	Hunks      []Hunk
	YOffset    int // Viewport scroll position
}

func (fd FileData) Load(fp dt.Filepath) (err error) {
	panic("not implemented")
	return err
}

func NewFileData(status gitutils.FileStatus) *FileData {
	return &FileData{
		FileStatus: status,
		Hunks:      make([]Hunk, 0),
		YOffset:    0,
	}
}

// Hunk represents a single diff hunk
type Hunk struct {
	Header        HunkHeader
	BaselineLines []string
	ChangeLines   []string
	AssignedToCS  string // ChangeSet ID if assigned
}
