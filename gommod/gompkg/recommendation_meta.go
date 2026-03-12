package gompkg

// RecommendationMeta stores AI recommendation metadata at runtime.
// This preserves the AI's analysis even after the batch is edited.
type RecommendationMeta struct {
	RecommendationNumber int // Sequential number for this recommendation (1, 2, 3...)
	IsOneCommit          bool
	TotalFiles           int
	TotalLines           int
}
