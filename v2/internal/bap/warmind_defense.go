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
	if r.Sensor == (StorySensorKey{0x85639451, 4, 48}) && r.State == 1 && !r.Enabled && r.Counter == 0 && r.Words == [2]uint32{1, 0} && len(r.Values) == 0 {
		return game.Event{ID: fmt.Sprintf("warmind/array/%d", r.Sequence), Type: "warmind.array.destroyed"}, true
	}
	return game.Event{}, false
}

// Serializers remain capture-backed while control flow follows live evidence.
// Wave2 overlapped wave1 in retail; waiting for all wave1 squads to clear is a
// conservative preservation policy until that overlap condition is recovered.
func warmindDefenseProjectionRows() map[string][]storyProjectionRow {
	return map[string][]storyProjectionRow{
		"encounter.activate/warmind_wave_1":        {{1, 59206, 44}, {1, 59212, 68}, {1, 59228, 402}},
		"encounter.activate/warmind_wave_2":        {{1, 59594, 46}, {1, 59621, 44}, {1, 59648, 44}, {1, 59677, 44}, {1, 59700, 44}},
		"encounter.activate/warmind_wave_3":        {{1, 60277, 62}, {1, 60294, 62}},
		"objective.activate/warmind_destroy_array": {{1, 60627, 49}, {1, 60632, 350}, {1, 60638, 143}, {1, 60654, 114}, {1, 60661, 100}, {1, 60664, 1166}},
		"objective.complete/warmind_array":         {{1, 60748, 94}, {1, 60751, 1037}},
		"results.prepare/warmind":                  {{1, 60774, 147}, {1, 60774, 68}, {1, 60774, 42}, {1, 60778, 63}, {1, 60792, 372}, {1, 60822, 29}, {1, 60833, 29}},
		"results.present/warmind":                  {{1, 60901, 107}},
	}
}
