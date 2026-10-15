package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

// Mission credit retains the completed objective in its once receipt, retires
// that step, and leaves a fresh incomplete successor as the active quest.
func assertMissionQuestAutomaticSuccessor(t *testing.T, store *db.Store, characterID, completedKey string, successorKind uint16) {
	t.Helper()
	claims, err := store.ListQuestRewardClaims(t.Context(), characterID)
	if err != nil {
		t.Fatal(err)
	}
	var claim *db.QuestRewardClaim
	for i := range claims {
		if claims[i].RuntimeKeyHex == completedKey {
			if claim != nil {
				t.Fatal("mission objective was claimed more than once")
			}
			claim = &claims[i]
		}
	}
	if claim == nil || claim.CompletedProgress.Values != [8]int32{1} || claim.CompletedProgress.Revision != 2 ||
		!claim.CompletedProgress.ObjectivesComplete || claim.SuccessorKey == "" {
		t.Fatalf("mission objective lacks its exact once-only completion receipt: %+v", claim)
	}
	states, err := store.ListQuestProgress(t.Context(), characterID)
	if err != nil || len(states) != 1 || states[0].RuntimeKeyHex != claim.SuccessorKey ||
		states[0].Definition.RawKind != successorKind || states[0].Values != [8]int32{} || states[0].ObjectivesComplete {
		t.Fatalf("automatic successor differs: %+v %v", states, err)
	}
}
