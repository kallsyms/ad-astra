package bap

import (
	"testing"
)

type shrineOryxAVPopulation struct {
	Counts           []int16
	Generation, Seed uint64
	ActorEnabled     bool
}

// Read only successful selected-writer records, including generation/seed and
// all F1 demand. Prepared MissionAuthority is never the publication oracle.
func (trial *shrineOryxAVTrial) population(t *testing.T) map[StorySensorKey]shrineOryxAVPopulation {
	t.Helper()
	mark := trial.PopulationMark()
	trial.publish(t)
	out := map[StorySensorKey]shrineOryxAVPopulation{}
	for _, row := range trial.PopulationObservations()[mark:] {
		if row.Role != 1 || row.Record.Bits <= 2 {
			continue
		}
		state := shrineOryxAVPopulation{}
		r := newBubbleReader(row.Record.Data)
		r.bit()
		if !r.bit() {
			continue
		}
		if row.Key.Variant == 1 {
			fields, err := scanSelectedSchemaState(r, 0x8080071e, -1, 0, true)
			if err != nil {
				t.Fatal(err)
			}
			state.Counts = feedbackSquadCounts(t, row.Record)
			state.Generation, state.Seed = fields[5].Value, fields[6].Value
		} else if row.Key.Variant == 2 {
			if _, err := readDevilsLairActorAuthority(row.Record); err != nil {
				t.Fatal(err)
			}
			if r.bit() {
				state.Generation = r.u(31)
			}
			r.u(2)
			r.u(3)
			state.ActorEnabled = r.bit()
		} else {
			continue
		}
		out[row.Key] = state
	}
	return out
}

func (trial *shrineOryxAVTrial) sequence(t *testing.T, index int) SequenceSensorState {
	t.Helper()
	mark := trial.Mark()
	trial.Refresh(t, 1)
	for _, row := range trial.Observations()[mark:] {
		if row.Role == 1 && row.Key == (StorySensorKey{shrineOryxHelper, 5, index}) {
			return row.State
		}
	}
	t.Fatal("successful selected writer omitted sequence", index)
	return SequenceSensorState{}
}

func shrineOryxAVGhost(t *testing.T, owners ...uint64) *shrineOryxAVTrial {
	t.Helper()
	trial := newShrineOryxAVTrial(t, owners...)
	trial.start(t)
	trial.enter(t, "gatehouse", 96)
	trial.destroy(t, "frigoris")
	trial.enter(t, "shrine", 72)
	trial.send(t, "strike.trigger", map[string]any{"name": "shrine-approach"})
	trial.clear(t, "sq_chamber_trooper_a", []int{1, 1, 1})
	trial.clear(t, "sq_chamber_trooper_b", []int{1, 1, 1})
	if trial.activity.game.Snapshot().State["phase"] != "weaken-shrine" {
		t.Fatal("fixture did not earn Ghost prompt")
	}
	return trial
}
