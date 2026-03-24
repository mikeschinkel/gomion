package gomtui

import (
	"github.com/mikeschinkel/gomion/gommod/gompkg"
)

// requestGroupingMsg triggers a grouping request
type requestGroupingMsg struct {
	contextPrompt string
}

// groupingCompleteMsg indicates grouping completed successfully
type groupingCompleteMsg struct {
	batch *gompkg.CommitBatch
}

// groupingErrorMsg indicates grouping failed
type groupingErrorMsg struct {
	err error
}

// groupingProgressMsg provides progress updates during processing
type groupingProgressMsg struct {
	status string
}

// recommendationCompleteMsg indicates recommendation analysis completed
type recommendationCompleteMsg struct {
	recommendation *gompkg.CommitRecommendation
}

// recommendationErrorMsg indicates recommendation failed
type recommendationErrorMsg struct {
	err error
}

// statusNotificationMsg displays a temporary status message to the user
type statusNotificationMsg struct {
	message string
}

// generateMessageStartMsg indicates message generation started for a group
type generateMessageStartMsg struct {
	groupID int
}

// generateMessageCompleteMsg indicates message generation completed successfully
type generateMessageCompleteMsg struct {
	groupID   int
	candidate *gompkg.MessageCandidate
}

// generateMessageErrorMsg indicates message generation failed
type generateMessageErrorMsg struct {
	groupID int
	err     error
}

// GenerateMessageRequestMsg is emitted by message selector modal to request generation
// This message is sent when user presses 'g' in the message selector
type GenerateMessageRequestMsg struct {
	GroupID int
}

// commitCompleteMsg indicates a git commit completed successfully
type commitCompleteMsg struct {
	groupID    int
	commitHash string
	fileCount  int
	subject    string
	output     string // raw git output
}

// commitErrorMsg indicates a git commit failed
type commitErrorMsg struct {
	groupID int
	err     error
	output  string // raw stderr/error output
}

// commitResultClosedMsg indicates the commit result modal was dismissed
type commitResultClosedMsg struct{}
