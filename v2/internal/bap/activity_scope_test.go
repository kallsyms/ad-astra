package bap

import (
	"testing"
)

func TestLegacyActivityLookupIsAccountScoped(t *testing.T) {
	first := &Session{id: "main-a", role: "main", metricsAccountID: "a", worldMissionSelected: true, moonMissionSelected: true, marsMissionSelected: true, cosmodromePatrolSelected: true}
	activity := &Session{id: "activity-a", role: "activity", metricsAccountID: "a"}
	r := &Registry{sessions: map[string]*Session{first.id: first, activity.id: activity}}
	for _, lookup := range []func(...string) bool{r.hasWorldMissionSelection, r.hasMoonMissionSelection, r.hasMarsMissionSelection, r.hasCosmodromePatrolSelection} {
		if !lookup("a") || lookup("b") {
			t.Fatal("destination selection crossed account boundary")
		}
	}
	if r.hasOtherActiveSession("activity", "new-b", "b") {
		t.Fatal("another account elected secondary activity")
	}
	if !r.hasOtherActiveSession("activity", "new-a", "a") {
		t.Fatal("same-account activity missing")
	}
	if _, ok := r.otherActivityServiceToken("new-b", "b"); ok {
		t.Fatal("service token crossed account boundary")
	}
}
