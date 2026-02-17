package gomtui

import (
	"fmt"

	"github.com/mikeschinkel/gomion/gommod/gitutils"
)

// buildSplitPaneDiff builds split pane diff rows from FileChanges
// Pre-allocates exact row count and fills array by index for simplicity and predictability
func (m SplitDiffPaneModel) buildSplitPaneDiff(changes *gitutils.FileChanges) []SplitPaneRow {
	// Validate ChangeBlocks against file content before processing
	if err := validateChangeBlocks(changes); err != nil {
		panic(fmt.Sprintf("Invalid ChangeBlock data: %v", err))
	}

	// Debug: log ChangeBlocks to understand what we're processing
	if len(changes.ChangeBlocks) > 0 {
		m.Logger.Info("Processing ChangeBlocks",
			"count", len(changes.ChangeBlocks),
			"path", changes.Path)
		for i, block := range changes.ChangeBlocks {
			m.Logger.Info("ChangeBlock",
				"index", i,
				"type", block.Type,
				"commitStart", block.CommitRange.Start,
				"commitCount", block.CommitRange.Count,
				"actualStart", block.ActualRange.Start,
				"actualCount", block.ActualRange.Count)
		}
	}

	// Calculate total rows needed for split pane
	// We need enough rows to show:
	// - All lines from ActualLines
	// - PLUS additional rows for deleted blocks (shown on commit side with marker on actual side)
	deletedLinesCount := 0
	for _, block := range changes.ChangeBlocks {
		if block.Type == gitutils.LinesDeleted {
			deletedLinesCount += block.CommitRange.Count
		}
	}
	maxLines := len(changes.ActualLines) + deletedLinesCount
	rows := make([]SplitPaneRow, maxLines)

	m.Logger.Info("Row calculation",
		"commitLines", len(changes.CommitLines),
		"actualLines", len(changes.ActualLines),
		"deletedCount", deletedLinesCount,
		"totalRows", maxLines)

	commitIdx := 0 // 0-based index into CommitLines
	actualIdx := 0 // 0-based index into ActualLines
	blockIdx := 0  // Current ChangeBlock being processed

	// Fill each row position exactly once
	for rowIdx := 0; rowIdx < maxLines; rowIdx++ {
		// Debug check: If one side exhausted but not the other, show current block info
		if (actualIdx >= len(changes.ActualLines) && commitIdx < len(changes.CommitLines)) ||
			(commitIdx >= len(changes.CommitLines) && actualIdx < len(changes.ActualLines)) {
			if blockIdx < len(changes.ChangeBlocks) {
				b := changes.ChangeBlocks[blockIdx]
				m.Logger.Info("One side exhausted",
					"rowIdx", rowIdx,
					"actualIdx", actualIdx,
					"actualLen", len(changes.ActualLines),
					"commitIdx", commitIdx,
					"commitLen", len(changes.CommitLines),
					"blockIdx", blockIdx,
					"blockType", b.Type,
					"commitRangeStart", b.CommitRange.Start,
					"commitRangeCount", b.CommitRange.Count,
					"actualRangeStart", b.ActualRange.Start,
					"actualRangeCount", b.ActualRange.Count)
			} else {
				m.Logger.Info("One side exhausted (no active block)",
					"rowIdx", rowIdx,
					"actualIdx", actualIdx,
					"actualLen", len(changes.ActualLines),
					"commitIdx", commitIdx,
					"commitLen", len(changes.CommitLines),
					"blockIdx", blockIdx)
			}
			// Don't panic yet - let it proceed to exhausted handling
		}

		// Check if we're at the start of a change block
		if blockIdx < len(changes.ChangeBlocks) {
			block := changes.ChangeBlocks[blockIdx]
			commitBlockStart := block.CommitRange.Start - 1
			actualBlockStart := block.ActualRange.Start - 1

			// Handle added lines block
			if block.Type == gitutils.LinesAdded && actualIdx == actualBlockStart {
				m.Logger.Info("Processing LinesAdded block",
					"blockIdx", blockIdx,
					"actualIdx", actualIdx,
					"actualBlockStart", actualBlockStart,
					"count", block.ActualRange.Count,
					"rowIdx", rowIdx,
					"arrayLen", len(changes.ActualLines))

				// Safety check: ensure source array indices are valid
				if actualIdx >= len(changes.ActualLines) {
					panic(fmt.Sprintf("LinesAdded block %d: actualIdx already out of bounds: actualIdx=%d, arrayLen=%d, path=%s",
						blockIdx, actualIdx, len(changes.ActualLines), changes.Path))
				}
				if actualIdx+block.ActualRange.Count > len(changes.ActualLines) {
					panic(fmt.Sprintf("LinesAdded block %d would exceed source array bounds: actualIdx=%d, count=%d, arrayLen=%d, would access up to index %d, path=%s",
						blockIdx, actualIdx, block.ActualRange.Count, len(changes.ActualLines), actualIdx+block.ActualRange.Count-1, changes.Path))
				}
				// Safety check: ensure destination array has enough space
				if rowIdx+block.ActualRange.Count > maxLines {
					panic(fmt.Sprintf("LinesAdded block %d would exceed rows array: rowIdx=%d, count=%d, maxLines=%d, would write to index %d, path=%s",
						blockIdx, rowIdx, block.ActualRange.Count, maxLines, rowIdx+block.ActualRange.Count-1, changes.Path))
				}
				// Fill rows for this entire added block
				markerLine := commitIdx + 1
				for i := 0; i < block.ActualRange.Count; i++ {
					var ref PaneLine
					if i == 0 {
						ref = NewBlockMarker(markerLine, block.ActualRange.Count)
					} else {
						ref = NewPlaceholderLine(markerLine, i)
					}
					rows[rowIdx+i] = SplitPaneRow{
						CommitLine: ref,
						ActualLine: NewTextLine(actualIdx+1, changes.ActualLines[actualIdx]),
						BlockIndex: blockIdx + 1,
						LineOffset: i, // 0-based offset within the block
					}
					actualIdx++
				}
				blockIdx++
				rowIdx += block.ActualRange.Count - 1 // Advance by count-1 (loop will do +1)
				continue
			}

			// Handle deleted lines block
			if block.Type == gitutils.LinesDeleted && commitIdx == commitBlockStart {
				m.Logger.Info("Processing LinesDeleted block",
					"blockIdx", blockIdx,
					"commitIdx", commitIdx,
					"commitBlockStart", commitBlockStart,
					"count", block.CommitRange.Count,
					"arrayLen", len(changes.CommitLines))

				// Safety check: ensure indices are valid
				if commitIdx >= len(changes.CommitLines) {
					panic(fmt.Sprintf("LinesDeleted block %d: commitIdx already out of bounds: commitIdx=%d, arrayLen=%d, path=%s",
						blockIdx, commitIdx, len(changes.CommitLines), changes.Path))
				}
				if commitIdx+block.CommitRange.Count > len(changes.CommitLines) {
					panic(fmt.Sprintf("LinesDeleted block %d would exceed array bounds: commitIdx=%d, count=%d, arrayLen=%d, would access up to index %d, path=%s",
						blockIdx, commitIdx, block.CommitRange.Count, len(changes.CommitLines), commitIdx+block.CommitRange.Count-1, changes.Path))
				}
				// Fill rows for this entire deleted block
				markerLine := actualIdx + 1
				for i := 0; i < block.CommitRange.Count; i++ {
					var ref PaneLine
					if i == 0 {
						ref = NewBlockMarker(markerLine, block.CommitRange.Count)
					} else {
						ref = NewPlaceholderLine(markerLine, i)
					}
					rows[rowIdx+i] = SplitPaneRow{
						CommitLine: NewTextLine(commitIdx+1, changes.CommitLines[commitIdx]),
						ActualLine: ref,
						BlockIndex: blockIdx + 1,
						LineOffset: i, // 0-based offset within the block
					}
					commitIdx++
				}
				blockIdx++
				rowIdx += block.CommitRange.Count - 1 // Advance by count-1 (loop will do +1)
				continue
			}
		}

		// Unchanged line - both sides advance together
		if commitIdx < len(changes.CommitLines) && actualIdx < len(changes.ActualLines) {
			// This should always be safe due to the if condition
			rows[rowIdx] = SplitPaneRow{
				CommitLine: NewTextLine(commitIdx+1, changes.CommitLines[commitIdx]),
				ActualLine: NewTextLine(actualIdx+1, changes.ActualLines[actualIdx]),
				BlockIndex: 0,
			}
			commitIdx++
			actualIdx++
			continue
		}

		// One side exhausted - fill remaining with blanks
		if commitIdx < len(changes.CommitLines) {
			// This should always be safe due to the if condition
			rows[rowIdx] = SplitPaneRow{
				CommitLine: NewTextLine(commitIdx+1, changes.CommitLines[commitIdx]),
				ActualLine: NewTextLine(-1, ""),
				BlockIndex: 0,
			}
			commitIdx++
			continue
		}

		if actualIdx < len(changes.ActualLines) {
			// This should always be safe due to the if condition
			rows[rowIdx] = SplitPaneRow{
				CommitLine: NewTextLine(-1, ""),
				ActualLine: NewTextLine(actualIdx+1, changes.ActualLines[actualIdx]),
				BlockIndex: 0,
			}
			actualIdx++
			continue
		}

		// If we reach here, both sides exhausted but still in loop
		// This indicates maxLines calculation was wrong
		if rowIdx < maxLines-1 {
			panic(fmt.Sprintf("Both indices exhausted but still have %d rows to fill (rowIdx=%d, maxLines=%d, commitIdx=%d, actualIdx=%d, path=%s)",
				maxLines-rowIdx, rowIdx, maxLines, commitIdx, actualIdx, changes.Path))
		}

		// Both exhausted - shouldn't reach here but handle gracefully
		rows[rowIdx] = SplitPaneRow{
			CommitLine: NewTextLine(-1, ""),
			ActualLine: NewTextLine(-1, ""),
			BlockIndex: 0,
		}
	}

	return rows
}

// validateChangeBlocks ensures all ChangeBlocks reference valid indices in the file content
func validateChangeBlocks(changes *gitutils.FileChanges) error {
	for i, block := range changes.ChangeBlocks {
		// Validate commit range
		if block.CommitRange.Count > 0 {
			lastIdx := block.CommitRange.Start - 1 + block.CommitRange.Count - 1
			if lastIdx >= len(changes.CommitLines) {
				return fmt.Errorf("block %d: CommitRange extends beyond file (start=%d, count=%d, fileLen=%d)",
					i, block.CommitRange.Start, block.CommitRange.Count, len(changes.CommitLines))
			}
		}

		// Validate actual range
		if block.ActualRange.Count > 0 {
			lastIdx := block.ActualRange.Start - 1 + block.ActualRange.Count - 1
			if lastIdx >= len(changes.ActualLines) {
				return fmt.Errorf("block %d: ActualRange extends beyond file (start=%d, count=%d, fileLen=%d, path=%s)",
					i, block.ActualRange.Start, block.ActualRange.Count, len(changes.ActualLines), changes.Path)
			}
		}
	}
	return nil
}

// safeGetLine returns a line from a slice or empty string if out of bounds
func safeGetLine(lines []string, index int) string {
	if index < 0 || index >= len(lines) {
		return ""
	}
	return lines[index]
}
