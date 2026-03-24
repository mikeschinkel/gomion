package gompkg

import (
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
)

// ParseFileAssignment converts gomcfg.FileAssignmentV1 to *FileAssignment
func ParseFileAssignment(cfg gomcfg.FileAssignmentV1) *FileAssignment {
	assignment := &FileAssignment{
		FilePath: dt.RelFilepath(cfg.File),
		Checksum: cfg.Checksum,
	}

	assignment.Blocks = make([]*BlockAssignment, 0, len(cfg.Blocks))
	for _, cfgBlock := range cfg.Blocks {
		block := &BlockAssignment{
			Index:        cfgBlock.Index,
			Type:         cfgBlock.Type,
			Checksum:     cfgBlock.Checksum,
			GroupID:      cfgBlock.GroupID,
			LineGroupIDs: cfgBlock.LineGroupIDs,
		}
		assignment.Blocks = append(assignment.Blocks, block)
	}

	return assignment
}

// FileAssignment represents a file's assignment to commit groups.
// Uses block-level assignments (not Git hunk-level) for proper UI alignment.
type FileAssignment struct {
	FilePath dt.RelFilepath
	Checksum string // SHA256 of file content (hex string)
	Blocks   []*BlockAssignment
	Version  int // Session-local counter; incremented on assignment changes (not persisted)
}

// fileAssignmentToConfigV1 converts *FileAssignment to gomcfg.FileAssignmentV1
// TODO: This feels like is should be a METHOD of FileAssignment.
//   Is ToConfigV1() for that method the right convention?
//    - Pros
//   		1. Would provide a consistent name
//    - Cons
//   		1. Each result type will be different

func fileAssignmentToConfigV1(assignment *FileAssignment) gomcfg.FileAssignmentV1 {
	cfg := gomcfg.FileAssignmentV1{
		File:     string(assignment.FilePath),
		Checksum: assignment.Checksum,
	}

	cfg.Blocks = make([]gomcfg.BlockAssignmentV1, 0, len(assignment.Blocks))
	for _, block := range assignment.Blocks {
		cfgBlock := gomcfg.BlockAssignmentV1{
			Index:        block.Index,
			Type:         block.Type,
			Checksum:     block.Checksum,
			GroupID:      block.GroupID,
			LineGroupIDs: block.LineGroupIDs,
		}
		cfg.Blocks = append(cfg.Blocks, cfgBlock)
	}

	return cfg
}
