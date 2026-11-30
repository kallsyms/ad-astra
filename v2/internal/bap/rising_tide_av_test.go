package bap

import (
	"fmt"

	"slices"
	"testing"

	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Source-owned semantic events drive the registered VM/projector/selected
// writer. This is not a retail199 input replay or video-clock registration.
type risingTideAVTrial struct {
	t      *testing.T
	trial  *retailPresentationTrial
	serial int
}

func newRisingTideAVTrial(t *testing.T) *risingTideAVTrial {
	t.Helper()
	trial := newRetailPresentationTrial(t, retailPresentationOptions{Kind: "rising-tide", Selection: marsRisingTideActivity,
		Scenes: map[int]int32{1: 144, 2: 8}, OwnerCharacterKey: 0x200000000ef35ec8})
	a := &risingTideAVTrial{t: t, trial: trial}
	a.send("activity.ready", nil)
	a.admit()
	a.send("strike.scene.ready", map[string]any{"id": "barrens"})
	return a
}
func (a *risingTideAVTrial) admit() {
	a.t.Helper()
	s := a.trial.sessions[1]
	clock := s.restorationWire().sensorClock()
	admitStrikePresentationSceneForTest(a.t, s)
	s.restorationWire().restoreSensorClock(clock)
}
func (a *risingTideAVTrial) send(kind string, values map[string]any) {
	a.t.Helper()
	a.serial++
	time.Sleep(200 * time.Millisecond)
	data := map[string]any{}
	for k, v := range values {
		data[k] = v
	}
	activity := a.trial.activity
	state := activity.game.Snapshot().State
	for k, f := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, ok := data[k]; !ok {
			data[k] = state[f]
		}
	}
	if _, ok := data["sequence"]; !ok {
		data["sequence"] = a.serial
	}
	activity.mu.Lock()
	defer activity.mu.Unlock()
	if err := activity.game.Dispatch(a.trial.ctx, game.Event{ID: fmt.Sprintf("rising-av/%d", a.serial), Type: kind, Data: data}); err != nil {
		a.t.Fatal(err)
	}
	state = activity.game.Snapshot().State
	if err := activity.game.Drain(a.trial.ctx, func(c game.Command) error {
		if c.Type == "activity.complete" || c.Type == "activity.results" || c.Type == "activity.stats" {
			return nil
		}
		return activity.policy.Adapter.Project(a.trial.ctx, activity, c, state)
	}); err != nil {
		a.t.Fatal("registered projector", err)
	}
}
func (a *risingTideAVTrial) scene(name string, index int32) {
	a.t.Helper()
	s := a.trial.sessions[1]
	s.mu.Lock()
	s.restorationWire().current = &bubbleReference{Index: index, Ordinal: index / 8, Kind: 1}
	s.selectedCore.PhaseScenes.observeCurrent(*s.restorationWire().current)
	_, err := s.selectedCore.buildDestinationSensorSnapshot(index, true, true)
	s.mu.Unlock()
	if err != nil {
		a.t.Fatal(err)
	}
	a.admit()
	a.send("strike.scene.ready", map[string]any{"id": name})
}
func (a *risingTideAVTrial) trigger(name string) {
	a.t.Helper()
	a.send("strike.trigger", map[string]any{"name": name})
}

func (a *risingTideAVTrial) sequence(index int, marker uint8, args []uint32) retailPresentationObservation {
	a.t.Helper()
	mark := a.trial.Mark()
	a.trial.Refresh(a.t, 1)
	a.admit()
	for _, r := range a.trial.Observations()[mark:] {
		if r.Key == (StorySensorKey{risingTideNarrative, 5, index}) && r.State.Marker == marker && slices.Equal(r.State.Arguments, args) {
			return r
		}
	}
	a.t.Fatalf("actual writer missing sequence%d marker%d args%v", index, marker, args)
	return retailPresentationObservation{}
}
func (a *risingTideAVTrial) population(registry uint32, name string, counts []int16) SquadSensorState {
	a.t.Helper()
	key, err := (storySensorCommand{Registry: registry, Name: name, Family: 1}).sensorKey("rising-tide")
	if err != nil {
		a.t.Fatal(err)
	}
	mark := a.trial.PopulationMark()
	a.trial.Refresh(a.t, 1)
	a.admit()
	for _, r := range a.trial.PopulationObservations()[mark:] {
		if r.Key == key {
			if got := feedbackSquadCounts(a.t, r.Record); !slices.Equal(got, counts) {
				a.t.Fatal("written cohort demand", name, got, counts)
			}
			return a.trial.sessions[1].selectedCore.MissionAuthority[key].(SquadSensorState)
		}
	}
	a.t.Fatal("no actual population write", name)
	return SquadSensorState{}
}
func (a *risingTideAVTrial) clear(cohort string) {
	a.t.Helper()
	for _, g := range risingTideCohorts[cohort].Groups {
		a.send("strike.squad", map[string]any{"name": g.Name, "generation": 4, "authorityGeneration": 4, "quota": g.Counts, "consumedByTemplate": g.Counts})
	}
}
func (a *risingTideAVTrial) lobby() {
	a.scene("battleground", 8)
	a.trigger("battleground")
	a.clear("guards")
	a.send("strike.interaction", map[string]any{"name": "scan"})
	a.scene("lobby", 96)
	a.trigger("lobby")
	a.trigger("south")
}
func (a *risingTideAVTrial) north() {
	a.lobby()
	for _, id := range []string{"south-cloud", "south-mid", "south-back", "north-platform", "north-entered", "north-pit", "north-mid"} {
		a.trigger(id)
	}
	a.trigger("north")
}
func (a *risingTideAVTrial) killCyclops() {
	a.send("strike.actor", map[string]any{"name": "cyclops", "generation": 4, "authorityGeneration": 4, "bodyVitality": 14, "retired": false})
	live := a.serial
	a.send("strike.actor.killed", map[string]any{"name": "cyclops", "authorityGeneration": 4, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true, "terminalSerial": 1000 + live, "currentLifetimeSequence": live})
	a.send("strike.actor", map[string]any{"name": "cyclops", "generation": 4, "authorityGeneration": 4, "bodyVitality": 0, "retired": true})
}
func (a *risingTideAVTrial) subway() {
	a.north()
	a.clear("north")
	a.killCyclops()
	a.scene("subway", 176)
}
func (a *risingTideAVTrial) finalHall() {
	a.subway()
	for _, id := range []string{"platform", "subway", "tracks", "gate-two", "gate-resident", "gate-final"} {
		a.trigger(id)
	}
}
