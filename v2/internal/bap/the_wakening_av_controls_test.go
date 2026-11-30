package bap

import (
	"fmt"

	"testing"
)

type wakeningAVPopulation struct {
	Counts               []int16
	Generation, Seed     uint64
	ActorEnabled         bool
	ActorCommandRevision uint32
}

// Read only successful selected-writer records, including generation/seed and
// all F1 demand. Prepared MissionAuthority is never the publication oracle.
func (trial *wakeningAVTrial) population(t *testing.T) map[StorySensorKey]wakeningAVPopulation {
	t.Helper()
	mark := trial.PopulationMark()
	trial.publish(t)
	out := map[StorySensorKey]wakeningAVPopulation{}
	for _, row := range trial.PopulationObservations()[mark:] {
		if row.Role != 1 || row.Record.Bits <= 2 {
			continue
		}
		state := wakeningAVPopulation{}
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
			decoded, err := readDevilsLairActorAuthority(row.Record)
			if err != nil {
				t.Fatal(err)
			}
			state.ActorCommandRevision = decoded.Field6Revision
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

func (trial *wakeningAVTrial) sequence(t *testing.T, index int) SequenceSensorState {
	t.Helper()
	mark := trial.Mark()
	trial.Refresh(t, 1)
	for _, row := range trial.Observations()[mark:] {
		if row.Role == 1 && row.Key == (StorySensorKey{wakeningNarrative, 5, index}) {
			return row.State
		}
	}
	t.Fatal("successful selected writer omitted sequence", index)
	return SequenceSensorState{}
}

func (trial *wakeningAVTrial) resume(t *testing.T, id string) {
	t.Helper()
	trial.activity.mu.Lock()
	err := trial.activity.policy.Adapter.Resume(trial.ctx, trial.activity, id)
	trial.activity.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
}

func wakeningAVChamber(t *testing.T, phase string) *wakeningAVTrial {
	t.Helper()
	trial := newWakeningAVTrial(t, 0x2000000011f35ec8)
	trial.start(t)
	trial.enter(t, "temple", 24)
	trial.send(t, "strike.trigger", map[string]any{"name": "temple_arrival"})
	trial.enter(t, "grave", 88)
	for i := 1; i <= 3; i++ {
		trial.clear(t, fmt.Sprintf("sq_m7_shrieker%d", i), []int{1})
	}
	trial.enter(t, "chamber", 80)
	if phase == "twist" {
		return trial
	}
	for _, name := range []string{"cave_approach", "hall_approach", "deck_approach"} {
		trial.send(t, "strike.trigger", map[string]any{"name": name})
	}
	if phase == "ogre" {
		return trial
	}
	trial.destroy(t, "ogre")
	if phase == "wakers" {
		return trial
	}
	trial.send(t, "strike.actor.cohort.dead", map[string]any{"id": "wakers", "trusted": true})
	return trial
}
