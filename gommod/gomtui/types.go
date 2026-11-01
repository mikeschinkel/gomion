package gomtui

import (
	"os"
	"time"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
)

// FileMeta contains cached metadata about a file for display in directory tables.
type FileMeta struct {
	Size           int64                     // File size in bytes
	ModTime        time.Time                 // Modification time
	Permissions    os.FileMode               // Full permissions
	StagedChange   gitutils.StatusChangeType // M, A, D, R, C (from git status position 0)
	UnstagedChange gitutils.StatusChangeType // M, D (from git status position 1)
	Staging        gitutils.Staging          // Index, Worktree, Both
	EntryStatus    dt.EntryStatus            // File, Dir, Symlink, etc.
}
