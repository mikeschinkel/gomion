// MIT License
//
// Copyright (c) 2025 Mike Schinkel <mike@newclarity.net>
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

package gompkg

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// MessageSource indicates who created a commit message candidate
type MessageSource string

const (
	GeneratedMessageSource MessageSource = "ai"
	UserMessageSource      MessageSource = "user"
	ForkMessageSource      MessageSource = "fork"
)

// String returns the string representation of MessageSource
func (ms MessageSource) String() string {
	return string(ms)
}

// ParseMessageSource parses a string into a MessageSource
func ParseMessageSource(s string) MessageSource {
	switch s {
	case "ai":
		return GeneratedMessageSource
	case "user":
		return UserMessageSource
	case "fork":
		return ForkMessageSource
	default:
		return UserMessageSource
	}
}

// MessageCandidate represents a commit message candidate.
// Multiple candidates can exist for a CommitGroup, allowing users to
// switch between AI suggestions, user edits, and forked versions.
type MessageCandidate struct {
	ID       string        // UUID
	Title    string        // First line (subject) - should be ~50 chars
	Body     string        // Rest of message (detailed description)
	Source   MessageSource // "ai", "user", or "fork"
	ParentID string        // Original ID if forked (empty otherwise)
	AIModel  string        // e.g., "claude-sonnet-4" (empty for user)
	Created  time.Time
	Modified time.Time
}

// NewMessageCandidate creates a new MessageCandidate with the given parameters
func NewMessageCandidate(title, body string, source MessageSource) *MessageCandidate {
	now := time.Now()
	return &MessageCandidate{
		ID:       uuid.New().String(),
		Title:    title,
		Body:     body,
		Source:   source,
		Created:  now,
		Modified: now,
	}
}

// NewAIMessageCandidate creates a new AI-generated MessageCandidate
func NewAIMessageCandidate(title, body, aiModel string) *MessageCandidate {
	mc := NewMessageCandidate(title, body, GeneratedMessageSource)
	mc.AIModel = aiModel
	return mc
}

// FullMessage returns the complete commit message (Title + blank line + Body)
func (mc *MessageCandidate) FullMessage() string {
	if mc.Body == "" {
		return mc.Title
	}
	return mc.Title + "\n\n" + mc.Body
}

// SetMessage sets both title and body from a full message string.
// The first line becomes the title, everything after the first blank line becomes the body.
func (mc *MessageCandidate) SetMessage(fullMessage string) {
	mc.Modified = time.Now()

	// Split on first blank line
	parts := strings.SplitN(fullMessage, "\n\n", 2)
	mc.Title = strings.TrimSpace(parts[0])
	if len(parts) > 1 {
		mc.Body = strings.TrimSpace(parts[1])
	} else {
		mc.Body = ""
	}
}

// IsEmpty returns true if the message has no content
func (mc *MessageCandidate) IsEmpty() bool {
	return mc.Title == "" && mc.Body == ""
}

// IsForked returns true if this candidate was forked from another
func (mc *MessageCandidate) IsForked() bool {
	return mc.ParentID != ""
}

// IsAI returns true if this candidate was AI-generated
func (mc *MessageCandidate) IsAI() bool {
	return mc.Source == GeneratedMessageSource
}

// Clone creates a deep copy of the MessageCandidate
func (mc *MessageCandidate) Clone() *MessageCandidate {
	return &MessageCandidate{
		ID:       mc.ID,
		Title:    mc.Title,
		Body:     mc.Body,
		Source:   mc.Source,
		ParentID: mc.ParentID,
		AIModel:  mc.AIModel,
		Created:  mc.Created,
		Modified: mc.Modified,
	}
}

// MessageCandidateSet manages a collection of message candidates for a CommitGroup.
// It tracks which candidate is currently active/selected.
type MessageCandidateSet struct {
	Candidates []*MessageCandidate
	ActiveID   string // ID of currently selected candidate
}

// NewMessageCandidateSet creates a new empty MessageCandidateSet
func NewMessageCandidateSet() *MessageCandidateSet {
	return &MessageCandidateSet{
		Candidates: make([]*MessageCandidate, 0),
	}
}

// NewMessageCandidateSetWithDefault creates a set with one default user candidate
func NewMessageCandidateSetWithDefault(title, body string) *MessageCandidateSet {
	mc := NewMessageCandidate(title, body, UserMessageSource)
	return &MessageCandidateSet{
		Candidates: []*MessageCandidate{mc},
		ActiveID:   mc.ID,
	}
}

// Active returns the currently active candidate, or nil if none
func (mcs *MessageCandidateSet) Active() *MessageCandidate {
	if mcs == nil || mcs.ActiveID == "" {
		return nil
	}
	for _, mc := range mcs.Candidates {
		if mc.ID == mcs.ActiveID {
			return mc
		}
	}
	// ActiveID not found - return first candidate if available
	if len(mcs.Candidates) > 0 {
		return mcs.Candidates[0]
	}
	return nil
}

// Add adds a new candidate to the set
func (mcs *MessageCandidateSet) Add(mc *MessageCandidate) {
	if mcs == nil || mc == nil {
		return
	}
	mcs.Candidates = append(mcs.Candidates, mc)
	// If this is the first candidate, make it active
	if mcs.ActiveID == "" {
		mcs.ActiveID = mc.ID
	}
}

// Fork creates a copy of the candidate with the given ID, marking it as forked.
// The new candidate becomes active. Returns the forked candidate, or nil if not found.
func (mcs *MessageCandidateSet) Fork(id string) *MessageCandidate {
	if mcs == nil {
		return nil
	}

	var original *MessageCandidate
	for _, mc := range mcs.Candidates {
		if mc.ID == id {
			original = mc
			break
		}
	}
	if original == nil {
		return nil
	}

	// Create fork
	now := time.Now()
	forked := &MessageCandidate{
		ID:       uuid.New().String(),
		Title:    original.Title,
		Body:     original.Body,
		Source:   ForkMessageSource,
		ParentID: original.ID,
		AIModel:  original.AIModel, // Preserve AI model info for provenance
		Created:  now,
		Modified: now,
	}

	mcs.Candidates = append(mcs.Candidates, forked)
	mcs.ActiveID = forked.ID
	return forked
}

// SetActive sets the active candidate by ID. Returns false if ID not found.
func (mcs *MessageCandidateSet) SetActive(id string) bool {
	if mcs == nil {
		return false
	}
	for _, mc := range mcs.Candidates {
		if mc.ID == id {
			mcs.ActiveID = id
			return true
		}
	}
	return false
}

// Delete removes a candidate by ID. If the deleted candidate was active,
// the first remaining candidate becomes active. Returns false if ID not found.
func (mcs *MessageCandidateSet) Delete(id string) bool {
	if mcs == nil {
		return false
	}

	for i, mc := range mcs.Candidates {
		if mc.ID == id {
			// Remove from slice
			mcs.Candidates = append(mcs.Candidates[:i], mcs.Candidates[i+1:]...)

			// If we deleted the active candidate, select new active
			if mcs.ActiveID == id {
				if len(mcs.Candidates) > 0 {
					mcs.ActiveID = mcs.Candidates[0].ID
				} else {
					mcs.ActiveID = ""
				}
			}
			return true
		}
	}
	return false
}

// Get returns the candidate with the given ID, or nil if not found
func (mcs *MessageCandidateSet) Get(id string) *MessageCandidate {
	if mcs == nil {
		return nil
	}
	for _, mc := range mcs.Candidates {
		if mc.ID == id {
			return mc
		}
	}
	return nil
}

// Count returns the number of candidates
func (mcs *MessageCandidateSet) Count() int {
	if mcs == nil {
		return 0
	}
	return len(mcs.Candidates)
}

// IsEmpty returns true if there are no candidates
func (mcs *MessageCandidateSet) IsEmpty() bool {
	return mcs.Count() == 0
}

// HasAI returns true if any candidate is AI-generated
func (mcs *MessageCandidateSet) HasAI() bool {
	if mcs == nil {
		return false
	}
	for _, mc := range mcs.Candidates {
		if mc.IsAI() {
			return true
		}
	}
	return false
}

// AICount returns the number of AI-generated candidates
func (mcs *MessageCandidateSet) AICount() int {
	if mcs == nil {
		return 0
	}
	count := 0
	for _, mc := range mcs.Candidates {
		if mc.IsAI() {
			count++
		}
	}
	return count
}

// Clone creates a deep copy of the MessageCandidateSet
func (mcs *MessageCandidateSet) Clone() *MessageCandidateSet {
	if mcs == nil {
		return NewMessageCandidateSet()
	}
	clone := &MessageCandidateSet{
		Candidates: make([]*MessageCandidate, len(mcs.Candidates)),
		ActiveID:   mcs.ActiveID,
	}
	for i, mc := range mcs.Candidates {
		clone.Candidates[i] = mc.Clone()
	}
	return clone
}
