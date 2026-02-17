package gompkg

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
)

// ArchiveBatch appends a batch to the JSONL archive.
// Used when a batch is deleted or after a successful commit.
//
// Parameters:
//   - repoRoot: the repository root directory
//   - batch: the batch to archive
//   - commitHash: the commit SHA (empty if deleted, not committed)
//   - commitMsg: the commit message (empty if deleted, not committed)
//   - reason: "commit" or "deleted"
func ArchiveBatch(
	repoRoot dt.DirPath,
	batch *CommitBatch,
	commitHash string,
	commitMsg string,
	reason string,
) (err error) {
	var archivePath string
	var archiveDir string
	var record gomcfg.ArchivedBatchV1
	var line []byte
	var f *os.File

	archiveDir = filepath.Join(string(repoRoot), ".git", "info", "gomion")
	archivePath = filepath.Join(archiveDir, "archive.jsonl")

	// Ensure directory exists
	err = os.MkdirAll(archiveDir, 0755)
	if err != nil {
		err = NewErr(ErrFileOperation, "creating archive dir", err)
		goto end
	}

	// Build archive record
	record = gomcfg.ArchivedBatchV1{
		Version:    1,
		ArchivedAt: time.Now(),
		CommitHash: commitHash,
		CommitMsg:  commitMsg,
		Batch:      batchToConfigV1(batch),
		Reason:     reason,
	}

	// Marshal to JSON
	line, err = json.Marshal(record)
	if err != nil {
		err = NewErr(ErrSerialization, "marshaling archive record", err)
		goto end
	}

	// Append to file
	f, err = os.OpenFile(archivePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		err = NewErr(ErrFileOperation, "opening archive file", err)
		goto end
	}
	defer func() {
		_ = f.Close()
	}()

	_, err = f.Write(append(line, '\n'))
	if err != nil {
		err = NewErr(ErrFileOperation, "writing archive record", err)
		goto end
	}

end:
	return err
}

// LoadArchivedBatches reads all archived batches from the JSONL file.
// Returns an empty slice if the file doesn't exist.
func LoadArchivedBatches(repoRoot dt.DirPath) (records []*gomcfg.ArchivedBatchV1, err error) {
	var archivePath string
	var f *os.File
	var scanner *bufio.Scanner
	var record gomcfg.ArchivedBatchV1

	archivePath = filepath.Join(string(repoRoot), ".git", "info", "gomion", "archive.jsonl")

	f, err = os.Open(archivePath)
	if err != nil {
		if os.IsNotExist(err) {
			// No archive file yet - return empty slice
			records = make([]*gomcfg.ArchivedBatchV1, 0)
			err = nil
			goto end
		}
		err = NewErr(ErrFileOperation, "opening archive file", err)
		goto end
	}
	defer func() {
		_ = f.Close()
	}()

	records = make([]*gomcfg.ArchivedBatchV1, 0)
	scanner = bufio.NewScanner(f)
	for scanner.Scan() {
		record = gomcfg.ArchivedBatchV1{}
		err = json.Unmarshal(scanner.Bytes(), &record)
		if err != nil {
			// Skip malformed lines
			continue
		}
		records = append(records, &record)
	}

	err = scanner.Err()
	if err != nil {
		err = NewErr(ErrFileOperation, "reading archive file", err)
		goto end
	}

end:
	return records, err
}
