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

// MessageCandidate represents a commit message candidate.
// Multiple candidates can exist for a CommitGroup, allowing users to
// switch between AI suggestions, user edits, and forked versions.
type MessageCandidate struct {
	ID       string        // UUID
	Subject  string        // Subject is the first line of the commit message (~50 chars)
	Body     string        // Rest of message (detailed description)
	Source   MessageSource // "ai", "user", or "fork"
	ParentID string        // Original ID if forked (empty otherwise)
	AIModel  string        // e.g., "claude-sonnet-4" (empty for user)
	Created  time.Time
	Modified time.Time
}

// NewMessageCandidate creates a new MessageCandidate with the given parameters
func NewMessageCandidate(subject, body string, source MessageSource) *MessageCandidate {
	now := time.Now()
	return &MessageCandidate{
		ID:       uuid.New().String(),
		Subject:  subject,
		Body:     body,
		Source:   source,
		Created:  now,
		Modified: now,
	}
}

// NewAIMessageCandidate creates a new AI-generated MessageCandidate
func NewAIMessageCandidate(subject, body, aiModel string) *MessageCandidate {
	mc := NewMessageCandidate(subject, body, GeneratedMessageSource)
	mc.AIModel = aiModel
	return mc
}

// FullMessage returns the complete commit message (Subject + blank line + Body)
func (mc *MessageCandidate) FullMessage() string {
	if mc.Body == "" {
		return mc.Subject
	}
	return mc.Subject + "\n\n" + mc.Body
}

// SetMessage sets both subject and body from a full message string.
// The first line becomes the subject, everything after the first blank line becomes the body.
func (mc *MessageCandidate) SetMessage(fullMessage string) {
	mc.Modified = time.Now()

	// Split on first blank line
	parts := strings.SplitN(fullMessage, "\n\n", 2)
	mc.Subject = strings.TrimSpace(parts[0])
	if len(parts) > 1 {
		mc.Body = strings.TrimSpace(parts[1])
	} else {
		mc.Body = ""
	}
}

// IsEmpty returns true if the message has no content
func (mc *MessageCandidate) IsEmpty() bool {
	return mc.Subject == "" && mc.Body == ""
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
		Subject:  mc.Subject,
		Body:     mc.Body,
		Source:   mc.Source,
		ParentID: mc.ParentID,
		AIModel:  mc.AIModel,
		Created:  mc.Created,
		Modified: mc.Modified,
	}
}
