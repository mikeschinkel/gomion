package gomcfg

import "time"

// ArchivedBatchV1 represents an archived commit batch.
// Stored in .git/info/gomion/archive.jsonl as newline-delimited JSON.
type ArchivedBatchV1 struct {
	// Version is the schema version (always 1 for this struct)
	Version int `json:"version"`

	// ArchivedAt is when this record was archived
	ArchivedAt time.Time `json:"archived_at"`

	// CommitHash is the SHA of the commit (if archived after successful commit)
	CommitHash string `json:"commit_hash,omitempty"`

	// CommitMsg is the commit message (if archived after successful commit)
	CommitMsg string `json:"commit_message,omitempty"`

	// Batch is the full batch data at time of archival
	Batch BatchV1 `json:"batch"`

	// Reason is why this was archived: "commit" or "deleted"
	Reason string `json:"reason"`
}
