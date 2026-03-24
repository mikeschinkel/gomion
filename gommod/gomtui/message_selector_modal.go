package gomtui

import "github.com/mikeschinkel/gomion/gommod/gompkg"

// Source prefix constants for list item labels.
// All padded to equal width so item text aligns.
const (
	sourcePrefixAuto  = "[Auto] " // 7 chars
	sourcePrefixUser  = "[User] " // 7 chars
	sourcePrefixFork  = "[Fork] " // 7 chars
	unknownPrefixFork = "[?]    " // 7 chars
)

// MessageListItem adapts MessageCandidate for use with teamodal.ListModel
type MessageListItem struct {
	candidate *gompkg.MessageCandidate
	isActive  bool
}

// ID implements teamodal.ListItem
func (m MessageListItem) ID() string {
	return m.candidate.ID
}

// Label implements teamodal.ListItem
// Shows source prefix: [Auto], [User], or [Fork]
func (m MessageListItem) Label() string {
	var prefix string

	switch m.candidate.Source {
	case gompkg.GeneratedMessageSource:
		prefix = sourcePrefixAuto
	case gompkg.UserMessageSource:
		prefix = sourcePrefixUser
	case gompkg.ForkMessageSource:
		prefix = sourcePrefixFork
	default:
		prefix = unknownPrefixFork
	}

	subject := m.candidate.Subject
	if subject == "" {
		subject = "(no subject)"
	}
	return prefix + subject
}

// IsActive implements teamodal.ListItem
func (m MessageListItem) IsActive() bool {
	return m.isActive
}

// buildMessageListItems converts MessageCandidateSet to ListModel items
func buildMessageListItems(candidates *gompkg.MessageCandidateSet) []MessageListItem {
	if candidates == nil {
		return nil
	}

	items := make([]MessageListItem, len(candidates.Candidates))
	for i, mc := range candidates.Candidates {
		items[i] = MessageListItem{
			candidate: mc,
			isActive:  mc.ID == candidates.ActiveID,
		}
	}
	return items
}
