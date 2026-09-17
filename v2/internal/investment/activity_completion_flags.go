package investment

import (
	_ "embed"
	"encoding/json"
)

//go:embed activity_completion_flags.json
var activityCompletionJSON []byte

var activityCompletionFlags = func() map[uint32]uint32 {
	var catalog struct {
		Mappings []struct {
			ActivityHash       uint32 `json:"activityHash"`
			CompletionFlagHash uint32 `json:"completionFlagHash"`
		} `json:"mappings"`
	}
	if err := json.Unmarshal(activityCompletionJSON, &catalog); err != nil {
		panic(err)
	}
	out := make(map[uint32]uint32, len(catalog.Mappings))
	for _, m := range catalog.Mappings {
		if _, ok := DefinitionByPublicHash(m.CompletionFlagHash); !ok {
			panic("activity completion flag missing from PS3 source table")
		}
		out[m.ActivityHash] = m.CompletionFlagHash
	}
	return out
}()

// ActivityCompletionFlag maps an explicit provider isCompleted fact to native
// history. Availability, visibility and reward claims do not imply completion.
func ActivityCompletionFlag(activityHash uint32) (UnlockFlagDefinition, bool) {
	hash, ok := activityCompletionFlags[activityHash]
	if !ok {
		return UnlockFlagDefinition{}, false
	}
	return DefinitionByPublicHash(hash)
}

const (
	ActivityTower         uint32 = 2330516073
	ActivityGuardianRises uint32 = 1856964953
)

// ImportedActivityAccessFlag is a deliberately narrow compatibility rule for
// exports that omit the old intro activity. Tower canLead=true is positive
// evidence that the intro access gate was cleared. Native history needs that
// gate even when later campaign missions are already complete. This restores
// access; it must never mint quest turn-ins or retroactive mission rewards.
// See notes/bungie-import-fidelity.md for the isolated live trial.
func ImportedActivityAccessFlag(activityHash uint32, canLead bool) (UnlockFlagDefinition, bool) {
	if activityHash != ActivityTower || !canLead {
		return UnlockFlagDefinition{}, false
	}
	return ActivityCompletionFlag(ActivityGuardianRises)
}
