package gompkg

import (
	"time"

	"github.com/google/uuid"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
)

// ParseMessageCandidateSet converts []gomcfg.MessageCandidateV1 to *MessageCandidateSet
func ParseMessageCandidateSet(cfgCandidates []gomcfg.MessageCandidateV1, activeID string) *MessageCandidateSet {
	cs := NewMessageCandidateSet()
	cs.ActiveID = activeID

	for _, cfg := range cfgCandidates {
		mc := &MessageCandidate{
			ID:       cfg.ID,
			Subject:  cfg.Subject,
			Body:     cfg.Body,
			Source:   ParseMessageSource(cfg.Source),
			ParentID: cfg.ParentID,
			AIModel:  cfg.AIModel,
		}
		if cfg.Created != "" {
			mc.Created, _ = time.Parse(time.RFC3339, cfg.Created)
		}
		if cfg.Modified != "" {
			mc.Modified, _ = time.Parse(time.RFC3339, cfg.Modified)
		}
		cs.Candidates = append(cs.Candidates, mc)
	}

	return cs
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

//// NewMessageCandidateSetWithDefault creates a set with one default user candidate
//func NewMessageCandidateSetWithDefault(subject, body string) *MessageCandidateSet {
//	mc := NewMessageCandidate(subject, body, UserMessageSource)
//	return &MessageCandidateSet{
//		Candidates: []*MessageCandidate{mc},
//		ActiveID:   mc.ID,
//	}
//}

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
		Subject:  original.Subject,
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

// messageCandidatesToConfigV1 converts *MessageCandidateSet to []gomcfg.MessageCandidateV1
// TODO: This feels like is should be a METHOD of MessageCandidateSet.
//
//	Is ToConfigV1() for that method the right convention?
//	 - Pros
//			1. Would provide a consistent name
//	 - Cons
//			1. Each result type will be different
func messageCandidatesToConfigV1(cs *MessageCandidateSet) []gomcfg.MessageCandidateV1 {
	if cs == nil || len(cs.Candidates) == 0 {
		return nil
	}

	result := make([]gomcfg.MessageCandidateV1, 0, len(cs.Candidates))
	for _, mc := range cs.Candidates {
		cfg := gomcfg.MessageCandidateV1{
			ID:       mc.ID,
			Subject:  mc.Subject,
			Body:     mc.Body,
			Source:   mc.Source.String(),
			ParentID: mc.ParentID,
			AIModel:  mc.AIModel,
		}
		if !mc.Created.IsZero() {
			cfg.Created = mc.Created.Format(time.RFC3339)
		}
		if !mc.Modified.IsZero() {
			cfg.Modified = mc.Modified.Format(time.RFC3339)
		}
		result = append(result, cfg)
	}

	return result
}
