package investment

import (
	_ "embed"
	"strconv"
	"strings"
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

// The public world's activity completion field names a public unlock hash.
// Only rows present in both installed 56578 registries can set native history.
// Regenerate with tools/ps4/import_items.py.
//
//go:embed orbis56578_activity_completions.csv
var orbisActivityCompletionsCSV string

var orbisActivityCompletions = sync.OnceValue(func() map[uint32]uint32 {
	mapping := make(map[uint32]uint32)
	for row := range strings.Lines(orbisActivityCompletionsCSV) {
		left, right, ok := strings.Cut(strings.TrimSpace(row), ",")
		activity, leftErr := strconv.ParseUint(left, 10, 32)
		flag, rightErr := strconv.ParseUint(right, 10, 32)
		_, activityInstalled := OrbisActivityIndex(uint32(activity))
		_, flagInstalled := OrbisCharacterHistoryIndex(uint32(flag))
		if !ok || leftErr != nil || rightErr != nil || !activityInstalled || !flagInstalled || flag == 0 || mapping[uint32(activity)] != 0 {
			panic("invalid installed activity completion mapping")
		}
		mapping[uint32(activity)] = uint32(flag)
	}
	return mapping
})

func OrbisActivityCompletionFlag(activity uint32) (uint32, bool) {
	public, ok := orbisActivityCompletions()[activity]
	return public, ok
}

const ActivityTower uint32 = 2330516073
const ActivityGuardianRises uint32 = 1856964953

// Some exports omit the intro activity after unlocking Tower. Only an explicit
// ability to lead Tower can restore that shared intro access flag.
func ImportedActivityAccessFlag(activity uint32, canLead bool) (UnlockFlagDefinition, bool) {
	if !canLead || activity != ActivityTower {
		return UnlockFlagDefinition{}, false
	}
	public, ok := OrbisActivityCompletionFlag(ActivityGuardianRises)
	if !ok {
		return UnlockFlagDefinition{}, false
	}
	return DefinitionByPublicHash(public)
}
