package bap

import (
	"reflect"
	"testing"
)

func TestLifetimeCommandsResetCompleteAuthority(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{0x4786c0e0, 16, 3}
	core := &selectedAccountCore{}
	for _, phase := range []ActivityLifetimePhase{ActivityLifetimeReady, ActivityLifetimePlaying, ActivityLifetimeCinematic, ActivityLifetimeCountdown, ActivityLifetimeResults} {
		prepared := core.prepareMissionCommands()
		next := initialActivityLifetimeState(phase)
		result, err := prepared.apply(key, next, false, 100)
		if err != nil {
			t.Fatal(err)
		}
		record, err := missionCommandRecord(result.Publication, false)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := readActivityLifetimeRecord(record)
		if err != nil || !reflect.DeepEqual(decoded, result.Retained) || bitAt(record.Data, 0) != 1 {
			t.Fatalf("phase%d did not publish a complete reset of retained authority: %+v %v", phase, decoded, err)
		}
		prepared.commit(core)
	}
	// Full sequence authority has the same independently observed reset
	// envelope. Its existing playback start is still part of the typed state.
	record, err := missionCommandRecord(SequenceSensorState{Marker: SequenceStoppedMarker, StartTick: -1}, false)
	if err != nil || bitAt(record.Data, 0) != 1 {
		t.Fatalf("complete sequence authority lost its reset: %v", err)
	}
	// Performance arguments can change while the command/generation is absent.
	// This genuinely sparse publication must not inherit a full-state reset.
	record, err = missionCommandRecord(PerformanceSensorState{Arguments: resourcePointer([]PerformanceArgument{})}, false)
	if err != nil || bitAt(record.Data, 0) != 0 {
		t.Fatalf("sparse controller unexpectedly reset: %v", err)
	}
}
