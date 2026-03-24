package gompkg

// BatchSource indicates who created a commit batch
type BatchSource string

const (
	UnspecifiedBatchSource BatchSource = ""
	UserSource             BatchSource = "user"
	ClaudeSource           BatchSource = "claude"
	CodexSource            BatchSource = "codex"
)

// String returns the string representation of BatchSource
func (bs BatchSource) String() string {
	return string(bs)
}

// ParseBatchSource parses a string into a BatchSource
func ParseBatchSource(s string) BatchSource {
	switch s {
	case "user":
		return UserSource
	case "claude":
		return ClaudeSource
	case "codex":
		return CodexSource
	default:
		return UnspecifiedBatchSource
	}
}
