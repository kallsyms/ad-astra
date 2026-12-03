package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

func TestROIRaidMixedActorBatchPreservesEveryPublishedOriginalReceipt(t *testing.T) {
	activity, session := roiRaidInputFixture(t, "foundry")
	keys := []StorySensorKey{{roiRaidFoundryRegistry, 2, 50}, {roiRaidFoundryRegistry, 2, 56}}
	var records []StorySenseRecord
	for _, key := range keys {
		session.selectedCore.MissionAuthority[key] = ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(1))}
		records = append(records, StorySenseRecord{Sensor: key, Sequence: 10,
			NativeFields: map[int]uint64{0: 1, 6: 0, 8: 14, 9: 15, 10: 0, 11: 0}})
	}
	body := aKellRisingNativeActorBatch(t, records...)
	writeMSBUintBits(body, 0, 10, 6)
	request := NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0)
	commitActorInputForTest(t, session.selectedCore, request)
	update, err := decodeStorySenseForBuild(body, bapwire.ClientBuildOrbis56578)
	if err != nil {
		t.Fatal(err)
	}
	activity.roiRaidCollectActorSenses(session, update)
	defer clearActivityExtension[roiRaidActorInputBatch](&activity.extensions)
	batch := activity.roiRaidActorSenses(session)
	if batch == nil || len(batch.Committed) != 2 || len(batch.Authority) != 2 {
		t.Fatal("shared collector lost one source actor before handlers")
	}
	_, phase, _ := roiRaidPhase("foundry")
	if err := activity.roiRaidBossSenseInput(t.Context(), session, update, activity.game.Snapshot().State, phase); err != nil {
		t.Fatal(err)
	}
	for index, key := range keys {
		if _, exists := batch.Committed[committedActorSenseKey{key, 10, index}]; !exists {
			t.Fatal("one actor's handler consumed another original-index receipt", key, index)
		}
	}
	// A replacement admission cannot borrow a still-retained input bundle.
	session.resourceJoinGeneration++
	if activity.roiRaidActorSenses(session) != nil {
		t.Fatal("old batch survived replacement C03 admission")
	}
}
