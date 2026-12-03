package bap

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestROIRaidStoredMonitorDeadlineFiresAfterActualInputAndFailedPublication(t *testing.T) {
	// Materialize the immutable package catalog before entering the fake clock.
	if _, err := loadPackageScenes(); err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		activity, session := roiRaidInputFixture(t, "nest-boss")
		now := time.Now().UnixMilli()
		deadline := now + 1000
		if err := activity.game.Dispatch(t.Context(), game.Event{ID: "authored-monitor-selection", Type: "roi.vosik.monitor",
			Data: map[string]any{"epoch": 1, "source": "selection", "generation": 1, "sequence": 1,
				"atUnixMilli": now, "monitor": 2, "deadline": deadline}}); err != nil {
			t.Fatal(err)
		}
		key := StorySensorKey{roiRaidVosikRegistry, 2, 10}
		session.selectedCore.MissionAuthority[key] = ActorSensorState{Generation: resourcePointer(uint32(1)), Enabled: true}
		record := StorySenseRecord{Sensor: key, Sequence: 10, NativeFields: map[int]uint64{0: 1, 6: 0, 8: 15, 9: 15, 10: 0, 11: 0}}
		body := aKellRisingNativeActorBatch(t, record)
		writeMSBUintBits(body, 0, 10, 6)
		request := NewSelectedAccountRequest(session.serviceToken, SAKind06, body, 0)
		commitActorInputForTest(t, session.selectedCore, request)
		activity.mu.Lock()
		roiRaidDispatchInput(t, activity, session, request)
		armed := activity.missionTimerID != ""
		activity.mu.Unlock()
		if !armed {
			t.Fatal("failed whole-write publication prevented the durable deadline from arming")
		}
		cancelled, cancel := context.WithCancel(t.Context())
		cancel()
		activity.mu.Lock()
		activity.scheduleROIRaidDeadline(cancelled)
		stillArmed := activity.missionTimerID != ""
		activity.mu.Unlock()
		if !stillArmed {
			t.Fatal("cancelled request erased the activity's stored deadline")
		}
		time.Sleep(1100 * time.Millisecond)
		synctest.Wait()
		activity.mu.Lock()
		activity.cancelMissionDeadline()
		activity.mu.Unlock()
		state := activity.game.Snapshot().State
		vosik := state["vosik"].(map[string]any)
		if vosik["stage"] != "await-density" || vosik["monitorFailed"] != true || vosik["monitorDeadline"] != nil ||
			state["phaseCleared"] == true || state["completed"] == true {
			t.Fatal("actual server wakeup lost expiry or manufactured an encounter completion", vosik)
		}
	})
}

func TestROIRaidDeadlineSelectionPreservesOriginalExpiryAndRetiresInactiveStages(t *testing.T) {
	state := map[string]any{"sceneEpoch": float64(3), "started": true, "phase": "guard-boss",
		"players": map[string]any{"id:first": map[string]any{"voltageDeadline": float64(5000)}},
		"aksis":   map[string]any{"stage": "final-stand", "finalDeadline": float64(4000), "stunDeadline": float64(1000)}}
	first := roiRaidNextDeadline(state)
	if first == nil || first.At != 4000 {
		t.Fatal("inactive stun deadline displaced the actual final stand")
	}
	second := roiRaidNextDeadline(state)
	if second.At != first.At || second.Event.ID != first.Event.ID {
		t.Fatal("reopening reset the original absolute deadline")
	}
	state["interrupted"] = true
	if roiRaidNextDeadline(state) != nil {
		t.Fatal("an interrupted attempt retained a running gameplay deadline")
	}
}

func TestROIRaidRoomQueryDeadlineOnlyRunsDuringDensity(t *testing.T) {
	vosik := map[string]any{"stage": "density", "densityDeadline": float64(5000), "nativeRoomQueryDeadline": float64(2000)}
	state := map[string]any{"sceneEpoch": float64(3), "started": true, "phase": "nest-boss", "vosik": vosik}
	if next := roiRaidNextDeadline(state); next == nil || next.At != 2000 {
		t.Fatal("a source query could stall until the hard density deadline", next)
	}
	vosik["stage"] = "charges"
	if next := roiRaidNextDeadline(state); next != nil {
		t.Fatal("a retired source query kept waking the next combat stage", next)
	}
}

func TestROIRaidHeldObservationDeadlineRunsInBothSourceStages(t *testing.T) {
	foundry := map[string]any{"stage": "voltage", "nativeSivaReceipts": map[string]any{
		"id:pending":  map[string]any{"status": "pending", "deadline": float64(2000)},
		"id:observed": map[string]any{"status": "observed", "deadline": float64(1000)},
	}}
	state := map[string]any{"sceneEpoch": float64(3), "started": true, "phase": "foundry", "foundry": foundry}
	for _, stage := range []string{"voltage", "charges"} {
		foundry["stage"] = stage
		if next := roiRaidNextDeadline(state); next == nil || next.At != 2000 {
			t.Fatal("pending held observation lost its original timeout", stage, next)
		}
	}
	foundry["stage"] = "damage"
	if next := roiRaidNextDeadline(state); next != nil {
		t.Fatal("inactive held-observation stage retained a scheduler wakeup", next)
	}
}
