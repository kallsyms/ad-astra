package bap

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func dreadPatrolBeaconCommand(t *testing.T, state map[string]any, retry bool) storySensorCommand {
	t.Helper()
	commands, err := dreadPatrolPopulation(state, retry)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Name == dreadPatrolBeacons[1].Name {
			return command
		}
	}
	t.Fatal("Mausoleum beacon command missing")
	return storySensorCommand{}
}

func TestDreadPatrolBeaconInteractionUsesBoundedObjectLifetime(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{dreadPatrolMission, 4, 11}
	old := initialIntrinsicInteraction(false)
	old.Generation = 1
	core := &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{key: old}}
	state := map[string]any{"scene": "mausoleum", "phase": "plant1"}
	command := dreadPatrolBeaconCommand(t, state, true)
	prepare := func() storySensorCommand {
		t.Helper()
		commands, err := dreadPatrolInteractionCommands(core, []storySensorCommand{command})
		if err != nil || len(commands) != 1 {
			t.Fatal("rearm preparation", err)
		}
		return commands[0]
	}
	first, retry := prepare(), prepare()
	if !reflect.DeepEqual(first, retry) || core.MissionAuthority[key].(ObjectInitialState).Arguments[0].Filter.Field2 != 1 {
		t.Fatal("preparing/retrying a publication advanced retained authority")
	}
	_, applied, err := core.applyMissionSensorCommand(key, first.State, first.Restart, 1)
	if err != nil {
		t.Fatal(err)
	}
	armed := applied.Retained.(ObjectInitialState)
	if armed.Generation != 2 || armed.Arguments[0].Filter.Field2 != 2 || armed.Arguments[0].Filter.Field3 {
		t.Fatal("replacement did not withdraw the old native acknowledgement", armed)
	}
	state["phase"] = "race"
	command = dreadPatrolBeaconCommand(t, state, false)
	retained := prepare().State.(ObjectInitialState)
	if retained.Generation != 2 || retained.Arguments[0].Filter.Field2 != 2 || retained.Enabled {
		t.Fatal("ordinary phase effect changed the interaction lifetime", retained)
	}
	for _, generation := range []int32{-1, math.MaxInt32} {
		old.Generation = generation
		core.MissionAuthority[key] = old
		command.Restart = true
		before := core.MissionAuthority[key]
		if _, err := dreadPatrolInteractionCommands(core, []storySensorCommand{command}); err == nil {
			t.Fatal("invalid/exhausted generation wrapped", generation)
		}
		if !reflect.DeepEqual(before, core.MissionAuthority[key]) {
			t.Fatal("failed preparation mutated the published lifetime")
		}
	}
}

func TestDreadPatrolNativeRearmRejectsRetainedSquareAndAcceptsNewSquare(t *testing.T) {
	t.Parallel()
	var fixture struct {
		Event game.Event `json:"event"`
	}
	data, err := os.ReadFile("testdata/dread-patrol-native-rearm.json")
	if err != nil || json.Unmarshal(data, &fixture) != nil {
		t.Fatal("actual native rearm fixture", err)
	}
	sample := fixture.Event.Data
	if sample["generation"] != float64(2) || sample["interactionRevision"] != float64(1) || sample["interactionActive"] != true {
		t.Fatal("native stale acknowledgement fixture changed", sample)
	}
	trial := newEarnedCheckpointTrial(t, dreadPatrolDefinition(), dreadPatrolSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "hull"})
	trial.send("strike.object", map[string]any{"name": "beacon0", "generation": 1, "authorityGeneration": 1,
		"hasLiveEntity": true, "authorityInteractionRevision": 1, "authorityInteractionActive": false,
		"interactionRevision": 1, "interactionActive": true})
	trial.send("dread-patrol.scout", map[string]any{"name": "scout", "count": 1,
		"revision": trial.runtime.Snapshot().State["scoutRevision"], "atUnixMilli": int64(100000)})
	state := trial.runtime.Snapshot().State
	trial.send("dread-patrol.timer.elapsed", map[string]any{"revision": state["timerRevision"],
		"deadline": state["scoutDeadline"], "atUnixMilli": int64(100000 + game.DreadPatrolScoutDurationMillis)})
	trial.send("strike.scene.ready", map[string]any{"id": "mausoleum"})
	if trial.runtime.Snapshot().State["phase"] != "plant1" {
		t.Fatal("fixture did not reach the genuine awaiting-beacon phase")
	}
	trial.send("strike.object", map[string]any{"name": "beacon1", "generation": 1, "authorityGeneration": 1,
		"hasLiveEntity": true, "authorityInteractionRevision": 1, "authorityInteractionActive": false,
		"interactionRevision": 1, "interactionActive": true})
	trial.send("strike.trigger", map[string]any{"name": "race-normal-16", "atUnixMilli": int64(200000)})
	state = trial.runtime.Snapshot().State
	if state["phase"] != "race" || state["raceCharge"] != float64(30) {
		t.Fatal("the genuine beacon and retail blue pickup were not accepted", state)
	}
	// Independent retail policy is blue30 and decay2.25/s: after14s this
	// attempt must expire. Preserve the actual gen2/revision1 report below.
	trial.send("dread-patrol.timer.elapsed", map[string]any{"revision": state["timerRevision"],
		"deadline": state["raceDeadline"], "atUnixMilli": int64(214000)})
	if state = trial.runtime.Snapshot().State; state["phase"] != "plant1" || state["raceArmed"] != false {
		t.Fatal("expired charge did not require another beacon interaction", state)
	}
	key := StorySensorKey{dreadPatrolMission, 4, 11}
	old := initialIntrinsicInteraction(false)
	old.Generation = 1
	core := &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{key: old}}
	command := dreadPatrolBeaconCommand(t, trial.runtime.Snapshot().State, true)
	commands, err := dreadPatrolInteractionCommands(core, []storySensorCommand{command})
	if err != nil {
		t.Fatal(err)
	}
	_, applied, err := core.applyMissionSensorCommand(key, commands[0].State, true, 1)
	if err != nil {
		t.Fatal(err)
	}
	demand := applied.Retained.(ObjectInitialState)
	record := StorySenseRecord{Sensor: key, Sequence: uint32(sample["sequence"].(float64)),
		State: int32(sample["generation"].(float64)), Enabled: sample["hasLiveEntity"] == true,
		Values: []StoryValue{{Schema: 0x80802021, Bool: sample["interactionActive"] == true,
			Integers: []int32{int32(sample["interactionRevision"].(float64))}}}}
	deliver := func(id string) {
		t.Helper()
		_, event, accepted := authoredStrikeSenseData(record, demand)
		if !accepted {
			t.Fatal("current-generation native observation was discarded")
		}
		current := trial.runtime.Snapshot().State
		event["name"], event["scene"] = "beacon1", current["scene"]
		event["epoch"], event["observationEpoch"] = current["sceneEpoch"], current["observationEpoch"]
		if err := trial.runtime.Dispatch(t.Context(), game.Event{ID: id, Type: "strike.object", Data: event}); err != nil {
			t.Fatal(err)
		}
	}
	deliver("actual-native-retained-square")
	if trial.runtime.Snapshot().State["phase"] != "plant1" {
		t.Fatal("generation2 reused the previous accepted Square revision1")
	}
	record.Sequence++
	record.Values[0].Integers[0], record.Values[0].Bool = 2, false
	deliver("fresh-inactive-acknowledgement")
	if trial.runtime.Snapshot().State["phase"] != "plant1" {
		t.Fatal("inactive acknowledgement armed the race")
	}
	record.Sequence++
	record.Values[0].Bool = true
	deliver("genuine-new-square")
	if state := trial.runtime.Snapshot().State; state["phase"] != "race" || state["raceArmed"] != true {
		t.Fatal("new native Square at the current revision could not arm the race", state)
	}
}
