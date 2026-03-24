package gompkg

// MessageSource indicates who created a commit message candidate
type MessageSource string

const (
	UnspecifiedMessageSource MessageSource = ""
	GeneratedMessageSource   MessageSource = "ai"
	UserMessageSource        MessageSource = "user"
	ForkMessageSource        MessageSource = "fork"
)

// String returns the string representation of MessageSource
func (ms MessageSource) String() string {
	return string(ms)
}

// ParseMessageSource parses a string into a MessageSource
func ParseMessageSource(s string) MessageSource {
	switch MessageSource(s) {
	case GeneratedMessageSource, UserMessageSource, ForkMessageSource, UnspecifiedMessageSource:
		return MessageSource(s)
	default:
		return UserMessageSource
	}
}
