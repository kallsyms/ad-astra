package investment

import (
	_ "embed"
	"sync"
)

//go:embed activity_completion_flags.json.gz
var activityCompletionGzip []byte

var loadActivityCompletionFlags = sync.OnceValue(func() map[uint32]uint32 {
	catalog := decodeEmbeddedGzipJSON[struct {
		Mappings []struct {
			ActivityHash       uint32 `json:"activityHash"`
			CompletionFlagHash uint32 `json:"completionFlagHash"`
		} `json:"mappings"`
	}](activityCompletionGzip)
	out := make(map[uint32]uint32, len(catalog.Mappings))
	for _, m := range catalog.Mappings {
		if _, ok := DefinitionByPublicHash(m.CompletionFlagHash); !ok {
			panic("activity completion flag missing from PS3 source table")
		}
		out[m.ActivityHash] = m.CompletionFlagHash
	}
	return out
})

// ActivityCompletionFlag maps an explicit provider isCompleted fact to native
// history. Availability, visibility and reward claims do not imply completion.
func ActivityCompletionFlag(activityHash uint32) (UnlockFlagDefinition, bool) {
	hash, ok := loadActivityCompletionFlags()[activityHash]
	if !ok {
		return UnlockFlagDefinition{}, false
	}
	return DefinitionByPublicHash(hash)
}
