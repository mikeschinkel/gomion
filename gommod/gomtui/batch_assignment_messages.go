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
