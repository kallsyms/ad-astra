package bap

import (
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Only the admitted Warmind primary may call this after decoding the complete
// C06 batch. The script additionally gates phase, wave and increasing sequence.
// These indices bind the normal-difficulty squads in package object80cb8952;
// tier2 alternatives34/36 and unused wave03c44 are not completion prerequisites.
func warmindDefenseEvent(r StorySenseRecord) (game.Event, bool) {
	return warmindDefenseEventForGeneration(r, 1) // Original capture/offline inventory lifetime.
}

func warmindDefenseEventForGeneration(r StorySenseRecord, objectGeneration int32) (game.Event, bool) {
	if r.Sensor.Key != 0x85639451 || r.Sequence == 0 {
		return game.Event{}, false
	}
	if r.Sensor.Variant == 1 {
		switch r.Sensor.Index {
		case 30, 31, 32, 33, 35, 37, 38, 39, 40, 42:
		default:
			return game.Event{}, false
		}
		state, present := r.NativeFields[7]
		if !present || state > 7 {
			return game.Event{}, false
		}
		// Nonaction states still advance the script's observation sequence;
		// otherwise an older clear can pass after a newer state was discarded.
		return game.Event{ID: fmt.Sprintf("warmind/squad/%d/%d", r.Sensor.Index, r.Sequence), Type: "warmind.squad.state", Data: map[string]any{"index": r.Sensor.Index, "state": state, "sequence": r.Sequence}}, true
	}
	// Native60744 reports the destroyed array before the server acknowledges it.
	// Native60752's state2 is the subsequent acknowledgment, not a new completion.
	if r.Sensor == (StorySensorKey{0x85639451, 4, 48}) && objectGeneration > 0 && r.State == objectGeneration && !r.Enabled && r.Counter == 0 && r.Words == [2]uint32{1, 0} && len(r.Values) == 0 {
		return game.Event{ID: fmt.Sprintf("warmind/array/%d", r.Sequence), Type: "warmind.array.destroyed"}, true
	}
	return game.Event{}, false
}

// Encounter commands serialize current owned authority.
// Wave2 overlapped wave1 in retail; waiting for all wave1 squads to clear is a
// conservative preservation policy until that overlap condition is recovered.
