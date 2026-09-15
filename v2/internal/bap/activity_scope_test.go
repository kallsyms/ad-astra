package bap

import (
	"testing"
	"time"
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

func TestLegacyPeerRecordsAndLaunchLatchesAreIsolated(t *testing.T) {
	r := NewRegistry()
	record := make([]byte, selectedAccountPeerRecordLen)
	record[0] = 42
	r.noteCharacterSelected(time.Now(), "a")
	r.noteWorldMissionClientPeerRecord(record, "a")
	r.noteWorldMissionHandoff("a")
	if r.hasWorldMissionHandoff("b") || len(r.worldMissionClientPeerRecordSnapshot("b")) != 0 {
		t.Fatal("peer state crossed accounts")
	}
	if _, ok := r.claimWorldMissionPeerDial("b"); ok {
		t.Fatal("foreign dial")
	}
	if got, ok := r.claimWorldMissionPeerDial("a"); !ok || got[0] != 42 {
		t.Fatal("own dial missing")
	}
	if !r.consumeWorldMissionLatePrelude("a") || !r.consumeWorldMissionLatePrelude("b") {
		t.Fatal("shared prelude latch")
	}
	r.noteCharacterSelected(time.Now(), "a")
	if r.hasWorldMissionHandoff("a") || len(r.worldMissionClientPeerRecordSnapshot("a")) != 0 || !r.consumeWorldMissionLatePrelude("a") {
		t.Fatal("new selection retained old launch")
	}
}
