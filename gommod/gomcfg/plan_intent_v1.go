package gomcfg

import (
	"github.com/mikeschinkel/go-dt/dtx"
	"github.com/mikeschinkel/gomion/gommod/gitutils"
	"github.com/mikeschinkel/gomion/gommod/gomion"
)

type PlanIntentV1 struct {
	Intent   intentSlug                     `json:"intent"`
	Files    []string                       `json:"files,omitempty"`
	Statuses map[string]gitutils.FileStatus `json:"-"`
}

func NewPlanIntentV1(intent intentSlug, filesCap int) PlanIntentV1 {
	return PlanIntentV1{
		Intent:   intent,
		Files:    make([]string, 0, filesCap),
		Statuses: make(map[string]gitutils.FileStatus, filesCap),
	}
}

func (i PlanIntentV1) FilesLookupMap() map[string]struct{} {
	return dtx.ToLookupMap(i.Files, func(f string) string {
		return f
	})
}

func newPlanIntentsV1(fileCountsMap intentsFileCountsMap) (intents []PlanIntentV1, indexLookup intentsIndexMap) {
	vi := gomion.ValidIntents()
	intents = make([]PlanIntentV1, 0)
	indexLookup = make(intentsIndexMap, len(vi))
	index := 0
	for _, intent := range vi {
		slug := intent.Slug()
		_, ok := fileCountsMap[slug]
		if !ok {
			// No need to add to list of intents when we have no files for a given intent
			continue
		}
		indexLookup[slug] = index
		intents = append(intents, NewPlanIntentV1(slug, 0))
		index++
	}
	return intents, indexLookup
}
