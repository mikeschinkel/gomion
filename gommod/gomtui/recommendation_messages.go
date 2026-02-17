package gomtui

// RecommendationAcceptedMsg is sent when user accepts the AI recommendation
type RecommendationAcceptedMsg struct {
	SaveFirst bool // True if user checked "Save current assignments as new batch"
}

// RecommendationRejectedMsg is sent when user rejects the AI recommendation
type RecommendationRejectedMsg struct {
	WasMultiple bool // True if AI recommended multiple commits (used to assign all to group 1)
}

// RecommendationCancelledMsg is sent when user cancels/closes the recommendation modal
type RecommendationCancelledMsg struct{}

// RecommendationRegenerateMsg is sent when user requests to regenerate the recommendation
type RecommendationRegenerateMsg struct{}
