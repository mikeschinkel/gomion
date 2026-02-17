package gomion

import (
	"errors"
	"fmt"
	"strings"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-dt/dtx"
	"github.com/mikeschinkel/gomion/gommod/bubbletree"
)

const (
	UnspecifiedIntent FileIntent = 0
	CommitIntent      FileIntent = 'c'
	OmitIntent        FileIntent = 'o' // Special ChangeSet - skip for takes
	GitIgnoreIntent   FileIntent = 'i' // Add to .gitignore
	GitExcludeIntent  FileIntent = 'x' // Add to .git/info/exclude
	MixedIntent       FileIntent = '-' // Display-only, for directories with mixed children
)

func ValidIntents() []FileIntent {
	return []FileIntent{
		UnspecifiedIntent,
		CommitIntent,
		OmitIntent,
		GitIgnoreIntent,
		GitExcludeIntent,
	}
}

var ErrInvalidFileIntent = errors.New("invalid file intent")

type SafeFilesObjectMap = dtx.SafeMap[dt.RelFilepath, *bubbletree.File]

func NewSafeFilesObjectMap(cap int) *SafeFilesObjectMap {
	return dtx.NewSafeMap[dt.RelFilepath, *bubbletree.File](cap)
}

type SafeFilesIntentMap = dtx.SafeMap[dt.RelFilepath, FileIntent]
type FilesIntentMap = map[dt.RelFilepath]FileIntent
type IntentFilesMap map[FileIntent][]dt.RelFilepath

func ToIntentFilesMap(in *SafeFilesIntentMap) (out IntentFilesMap) {
	out = make(IntentFilesMap, in.Len())
	for fp, intent := range in.Iter() {
		_, ok := out[intent]
		if !ok {
			out[intent] = make([]dt.RelFilepath, 0)
		}
		out[intent] = append(out[intent], fp)
	}
	return out
}

func NewSafeFilesIntentMap(cap int) *SafeFilesIntentMap {
	return dtx.NewSafeMap[dt.RelFilepath, FileIntent](cap)
}

// FileIntent represents how a file should be handled in commit workflow
type FileIntent byte

func (fi FileIntent) ErrKV() ErrKV {
	return kv{k: "file_intention", v: fi.Slug()}
}

func (fi FileIntent) IsValid() bool {
	return fi.Key() == string(fi)
}

func (fi FileIntent) String() string {
	switch fi {
	case CommitIntent:
		return "Commit"
	case OmitIntent:
		return "Omit"
	case GitIgnoreIntent:
		return ".gitignore"
	case GitExcludeIntent:
		return ".git/info/exclude"
	case MixedIntent:
		return "Mixed"
	default:
		return "Unknown"
	}
}

func (fi FileIntent) Slug() (s string) {
	s = strings.ToLower(fi.Label())
	if s[0] == '-' {
		s = "unspecified"
	}
	return s
}

func (fi FileIntent) Label() string {
	switch fi {
	case CommitIntent:
		return "Commit"
	case OmitIntent:
		return "Omit"
	case GitIgnoreIntent:
		return "Ignore"
	case GitExcludeIntent:
		return "Exclude"
	case MixedIntent:
		return "Mixed"
	default:
		return "----"
	}
}

// Suffix returns the intent marker as a suffix (appears after filename)
func (fi FileIntent) Suffix() string {
	return fmt.Sprintf("[%s]", fi.Key())
}

// Key returns the intent key
func (fi FileIntent) Key() (key string) {
	if fi == 0 {
		return "?"
	}
	switch fi {
	case CommitIntent, OmitIntent, GitIgnoreIntent, GitExcludeIntent, MixedIntent:
		return string(fi)
	}
	return "?"
}

// ParseFileIntent parses a string to FileIntent.
// Accepts (case-insensitive):
// - Single char: "c", "o", "i", "x"
// - String() values: "Commit", ".gitignore", ".git/info/exclude"
// - Label() values: "Commit", "Omit", "Ignore", "Exclude"
func ParseFileIntent(s string) (fi FileIntent, err error) {
	s = strings.TrimSpace(s)
	switch {
	case s == "":
		fi = UnspecifiedIntent

	case len(s) == 1:
		switch s[0] {
		case 'c', 'C':
			fi = CommitIntent
		case 'o', 'O':
			fi = OmitIntent
		case 'i', 'I':
			fi = GitIgnoreIntent
		case 'x', 'X':
			fi = GitExcludeIntent
		case '-':
			fi = MixedIntent
		default:
			err = NewErr(ErrInvalidFileIntent, StringKV("value", s))
		}

	default:
		// Label() or String() matching
		switch strings.ToLower(s) {
		case "commit":
			fi = CommitIntent
		case "omit":
			fi = OmitIntent
		case "ignore", ".gitignore":
			fi = GitIgnoreIntent
		case "exclude", ".git/info/exclude":
			fi = GitExcludeIntent
		case "mixed":
			fi = MixedIntent
		case "unspecified":
			fi = UnspecifiedIntent
		default:
			err = NewErr(ErrInvalidFileIntent, StringKV("value", s))
		}
	}
	return fi, err
}
