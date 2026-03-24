package gomcfg

import (
	"slices"

	"github.com/mikeschinkel/go-dt/dtx"
	"github.com/mikeschinkel/gomion/gommod/gomion"
)

// PlanFilesetV1 represents a set of files to commit together, possibly a module, possibly not
type PlanFilesetV1 struct {
	// RelPath is the relative path to the module from repo root
	// Example: "gommod", "cmd/gomion", "test"
	RelPath relFilepath    `json:"path,omitempty"`
	Intents []PlanIntentV1 `json:"intents,omitempty"`
}

func NewPlanFilesetV1(relPath string) PlanFilesetV1 {
	return PlanFilesetV1{
		RelPath: relPath,
		Intents: []PlanIntentV1{},
	}
}

func (fs PlanFilesetV1) AddFiles(files gomion.FilesIntentMap) PlanFilesetV1 {
	capacity := 10 // TODO can we figure out a reasonable initial capacity?
	ifsMap := make(intentFilesMap, capacity)

	// First get all existing files for current intents
	for _, intent := range fs.Intents {
		fi, err := gomion.ParseFileIntent(intent.Intent)
		if err != nil {
			// Ignoring error as user will see be able to see intent not saved if a BUG, but
			// if invalid data it will get corrected when saved so no need to fail.
			fi = gomion.UnspecifiedIntent
		}
		_, ok := ifsMap[fi]
		if !ok {
			ifsMap[fi] = newIntentFiles(fi, len(fs.Intents), capacity)
		}
	}
	// Then add the new files
	for fp, intent := range files {
		ifs, ok := ifsMap[intent]
		switch {
		case !ok:
			ifs := newIntentFiles(intent, len(fs.Intents), capacity)
			ifsMap[intent] = ifs
			//goland:noinspection GoAssignmentToReceiver
			fs.Intents = append(fs.Intents, PlanIntentV1{
				Intent: ifs.intent,
				Files:  dtx.StringKeys(ifs.files),
			})
		default:
			ifs = ifsMap[intent]
		}
		index := ifs.index
		fs.Intents[index].Files = append(fs.Intents[index].Files, string(fp.RelPath()))
	}
	// Now sort and dedup them
	for index := range fs.Intents {
		slices.Sort(fs.Intents[index].Files)
		fs.Intents[index].Files = slices.Compact(fs.Intents[index].Files)
	}
	return fs
}

type intentFiles struct {
	index    int
	filesCap int
	intent   intentSlug
	files    map[string]struct{}
}

func newIntentFiles(fi gomion.FileIntent, index int, filesCap int) intentFiles {
	return intentFiles{
		intent:   fi.Slug(),
		index:    index,
		filesCap: filesCap,
		files:    make(map[string]struct{}, filesCap),
	}
}

type intentFilesMap map[gomion.FileIntent]intentFiles

func (fs PlanFilesetV1) intentFileCountsMap() intentsFileCountsMap {
	vi := gomion.ValidIntents()
	fileCountsMap := make(intentsFileCountsMap, len(vi))
	for _, intent := range fs.Intents {
		fileCountsMap[intent.Intent] = len(intent.Files)
	}
	return fileCountsMap
}

func (fs PlanFilesetV1) numFiles() (num int) {
	for _, intent := range fs.Intents {
		num += len(intent.Files)
	}
	return num
}

func (fs PlanFilesetV1) filesMap() (fm fileIntentsMap) {
	files := make(fileIntentsMap, fs.numFiles())
	for _, intent := range fs.Intents {
		for _, file := range intent.Files {
			files[file] = intent.Intent
		}
	}
	return files
}
