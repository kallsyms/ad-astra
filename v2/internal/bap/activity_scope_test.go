package bap

import (
	"testing"
)

func TestLegacyActivityLookupIsAccountScoped(t *testing.T) {
	first := &Session{id: "main-a", role: "main", metricsAccountID: "a", worldMissionSelected: true, moonMissionSelected: true, marsMissionSelected: true, cosmodromePatrolSelected: true}
	activity := &Session{id: "activity-a", role: "activity", metricsAccountID: "a"}
	r := &Registry{sessions: map[string]*Session{first.id: first, activity.id: activity}}
	for _, lookup := range []func(...string) bool{r.hasWorldMissionSelection, r.hasCosmodromePatrolSelection} {
		if !lookup("a") || lookup("b") {
			t.Fatal("destination selection crossed account boundary")
		}
	}
}
