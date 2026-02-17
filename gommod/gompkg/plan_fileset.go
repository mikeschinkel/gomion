package gompkg

import (
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/bubbletree"
	"github.com/mikeschinkel/gomion/gommod/gomion"
)

type PlanFileset struct {
	RelPath    dt.RelDirPath
	CommitPlan *CommitPlan
}

func (fs *PlanFileset) GetFileIntent(fp dt.RelFilepath) gomion.FileIntent {
	return fs.CommitPlan.GetFileIntent(fp)
}

func (fs *PlanFileset) SetFileIntent(fp dt.RelFilepath, fi gomion.FileIntent) {
	fs.CommitPlan.SetFileIntent(fp, fi)
}

func (fs *PlanFileset) NumFiles() (num int) {
	for _, entry := range fs.CommitPlan.Files {
		if entry.Fileset == fs {
			num++
		}
	}
	return num
}

func NewPlanFileset(cp *CommitPlan, relPath dt.RelDirPath) *PlanFileset {
	return &PlanFileset{
		CommitPlan: cp,
		RelPath:    relPath,
	}
}

// FilesSlice returns all files that belong to this fileset
func (fs *PlanFileset) FilesSlice() []*bubbletree.File {
	files := make([]*bubbletree.File, 0)
	for _, entry := range fs.CommitPlan.Files {
		if entry.Fileset == fs {
			files = append(files, entry.File)
		}
	}
	return files
}
