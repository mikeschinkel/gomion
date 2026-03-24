package gompkg

import (
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
)

// ParseCommitGroup converts gomcfg.GroupV1 to *CommitGroup.
// File assignments are parsed separately at the batch level.
func ParseCommitGroup(cfg gomcfg.GroupV1) *CommitGroup {
	group := &CommitGroup{
		ID:   cfg.ID,
		Name: cfg.Name,
	}

	// Parse message candidates
	group.Candidates = ParseMessageCandidateSet(cfg.MessageCandidates, cfg.ActiveMessageID)

	return group
}

// CommitGroup represents a commit group within a take.
// Group membership is derived from FileAssignment.LineGroupIDs — groups do NOT own files.
type CommitGroup struct {
	ID         int
	Name       string
	Candidates *MessageCandidateSet // All message candidates for this group
}

// ActiveMessage returns the currently active commit message.
func (cg *CommitGroup) ActiveMessage() string {
	if cg.Candidates == nil {
		return ""
	}
	if active := cg.Candidates.Active(); active != nil {
		return active.FullMessage()
	}
	return ""
}

// SetMessage sets the commit message, creating a user candidate if needed.
func (cg *CommitGroup) SetMessage(message string) {
	if cg.Candidates == nil {
		cg.Candidates = NewMessageCandidateSet()
	}

	// If we have an active candidate, update it (fork if AI)
	if active := cg.Candidates.Active(); active != nil {
		if active.IsAI() {
			// Fork AI candidate to preserve original
			forked := cg.Candidates.Fork(active.ID)
			if forked != nil {
				forked.SetMessage(message)
			}
		} else {
			// Update existing user/fork candidate
			active.SetMessage(message)
		}
		return
	}

	// No active candidate - create new user candidate
	mc := NewMessageCandidate("", "", UserMessageSource)
	mc.SetMessage(message)
	cg.Candidates.Add(mc)
}

// EnsureCandidates initializes the Candidates field if nil.
func (cg *CommitGroup) EnsureCandidates() {
	if cg.Candidates == nil {
		cg.Candidates = NewMessageCandidateSet()
	}
}

// HasNonEmptyMessage returns true if the group has at least one non-empty message candidate.
func (cg *CommitGroup) HasNonEmptyMessage() bool {
	if cg.Candidates == nil {
		return false
	}
	for _, mc := range cg.Candidates.Candidates {
		if !mc.IsEmpty() {
			return true
		}
	}
	return false
}

// groupToConfigV1 converts *CommitGroup to gomcfg.GroupV1
// TODO: This feels like is should be a METHOD of CommitGroup.
//
//	Is ToConfigV1() for that method the right convention?
//	 - Pros
//			1. Would provide a consistent name
//	 - Cons
//			1. Each result type will be different
func groupToConfigV1(group *CommitGroup) gomcfg.GroupV1 {
	cfg := gomcfg.GroupV1{
		ID:   group.ID,
		Name: group.Name,
	}

	// Convert message candidates
	if group.Candidates != nil {
		cfg.MessageCandidates = messageCandidatesToConfigV1(group.Candidates)
		cfg.ActiveMessageID = group.Candidates.ActiveID
	}

	return cfg
}
