package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Drive the production script and resolved input/projection helpers. These
// tests check checkpoint policy and restored authority, not native delivery.
type earnedCheckpointTrial struct {
	t        *testing.T
	runtime  *game.Instance
	activity activityDefinition
	spec     authoredStrikeSpec
	scenes   map[int32]resolvedStrikeScene
	serial   int
}

func newEarnedCheckpointTrial(t *testing.T, activity activityDefinition, spec authoredStrikeSpec) *earnedCheckpointTrial {
	t.Helper()
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", spec.Definition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	trial := &earnedCheckpointTrial{t: t, runtime: runtime, activity: activity, spec: spec, scenes: scenes}
	trial.send("activity.created", nil)
	trial.send("activity.ready", nil)
	return trial
}

func (trial *earnedCheckpointTrial) send(kind string, values map[string]any) {
	trial.t.Helper()
	trial.serial++
	data := map[string]any{}
	for key, value := range values {
		data[key] = value
	}
	state := trial.runtime.Snapshot().State
	for event, field := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, present := data[event]; !present {
			data[event] = state[field]
		}
	}
	data["sequence"] = trial.serial
	if err := trial.runtime.Dispatch(trial.t.Context(), game.Event{ID: fmt.Sprint(trial.serial), Type: kind, Data: data}); err != nil {
		trial.t.Fatal(err)
	}
}

func (trial *earnedCheckpointTrial) clear(names ...string) {
	trial.t.Helper()
	for _, name := range names {
		trial.send("strike.squad", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4,
			"quota": []int{1}, "consumedByTemplate": []int{1}})
	}
}

func (trial *earnedCheckpointTrial) killFixed(current int32, name string) {
	trial.t.Helper()
	var binding resolvedStrikeBinding
	found := false
	for _, candidate := range trial.scenes[current].bindings {
		if candidate.ID == name {
			binding, found = candidate, true
			break
		}
	}
	if !found {
		trial.t.Fatalf("Current%d has no fixed actor %s", current, name)
	}
	authority := ActorSensorState{Enabled: true, Generation: resourcePointer(uint32(4))}
	sense := func(body uint64) {
		kind, data, accepted := authoredStrikeSenseData(StorySenseRecord{Sensor: binding.key, Sequence: uint32(trial.serial + 1),
			NativeFields: map[int]uint64{0: 4, 8: body, 9: 0, 10: 0}}, authority)
		if !accepted || kind != "actor" {
			trial.t.Fatal("native actor getter rejected")
		}
		data["name"] = name
		trial.send("strike."+kind, data)
	}
	sense(15)
	combatant, member := binding.CombatantHash, binding.MemberNameHash
	admitted, generation, accepted := authoredStrikeReportedActor(trial.scenes[current],
		map[StorySensorKey]missionSensorState{binding.key: authority},
		CombatActor{Identity: CombatActorIdentity{CombatantNameHash: &combatant}, Unknown10: &member})
	if !accepted || !admitted.RequireDeathWitness {
		trial.t.Fatal("fixed terminal report lacks its resolved native death requirement")
	}
	trial.send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": generation,
		"killed": true, "requiresDeathWitness": admitted.RequireDeathWitness})
	sense(0)
}

func (trial *earnedCheckpointTrial) death() {
	trial.t.Helper()
	// The retained real player-death report independently grounds classification;
	// its NPC identity and Asylum coordinates are irrelevant to mission policy.
	raw, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261009-dreadnaught-trials/sunless-trial6-asylum-travel-recovery-native.json")
	if err != nil {
		trial.t.Fatal(err)
	}
	var fixture struct {
		Events []struct {
			Frame struct {
				Payload string `json:"payload_hex"`
			} `json:"frame"`
		} `json:"events"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil || len(fixture.Events) == 0 {
		trial.t.Fatal("missing independent native death fixture", err)
	}
	wire, err := hex.DecodeString(fixture.Events[0].Frame.Payload)
	if err != nil || len(wire) <= 21 {
		trial.t.Fatal("invalid native incident frame", err)
	}
	incident, err := DecodeStoryIncident(wire[21:])
	if err != nil {
		trial.t.Fatal(err)
	}
	kind, _, _ := classifyMissionCombat(incident)
	if kind != "death" {
		trial.t.Fatalf("native report classified as %q", kind)
	}
	trial.send("combat.report", map[string]any{"kind": kind, "solo": true})
}

func (trial *earnedCheckpointTrial) resetRetry(current int32) (*selectedAccountCore, []game.Command) {
	trial.t.Helper()
	state := trial.runtime.Snapshot().State
	scene, phase := state["scene"].(string), state["phase"].(string)
	definition, err := checkpointDefinitionFor(trial.activity, scene, phase)
	if err != nil || definition.Scene.Index != current {
		trial.t.Fatalf("actual %s/%s rejected owned Current%d: %v", scene, phase, current, err)
	}
	body, err := trial.activity.Checkpoints.Generate(scene)
	if err != nil {
		trial.t.Fatal(err)
	}
	for _, resume := range []bool{false, true} {
		if _, err := definition.lifecycle(body, resume); err != nil {
			trial.t.Fatal(err)
		}
	}
	core := &selectedAccountCore{Catalog: trial.activity.Catalog, Role: SelectedAccountPrimaryStream}
	if err := trial.activity.Checkpoints.Reset(core, scene); err != nil {
		trial.t.Fatal(err)
	}
	pending := len(trial.runtime.Snapshot().Pending)
	epoch := state["sceneEpoch"].(float64)
	for index, data := range []map[string]any{
		{"scene": scene, "epoch": epoch},
		{"scene": scene + "-foreign", "epoch": epoch + 1},
		{"scene": scene, "epoch": epoch + 2},
	} {
		if err := trial.runtime.Dispatch(trial.t.Context(), game.Event{ID: fmt.Sprintf("invalid-retry-%d-%d", trial.serial, index),
			Type: definition.RetryType, Data: data}); err != nil {
			trial.t.Fatal(err)
		}
		if next := trial.runtime.Snapshot(); !reflect.DeepEqual(next.State, state) || len(next.Pending) != pending {
			trial.t.Fatal("foreign or nonconsecutive retry changed the retained checkpoint", data, next.State)
		}
	}
	// The real checkpoint handshake supplies no observation epoch.
	if err := trial.runtime.Dispatch(trial.t.Context(), game.Event{ID: fmt.Sprintf("owned-retry-%d", trial.serial),
		Type: definition.RetryType, Data: map[string]any{"scene": scene, "epoch": epoch + 1}}); err != nil {
		trial.t.Fatal(err)
	}
	state = trial.runtime.Snapshot().State
	if state["interrupted"] != false || state["sceneEpoch"] != epoch+1 {
		trial.t.Fatal("owned retry did not restore the next scene epoch", state)
	}
	commands := trial.runtime.Snapshot().Pending[pending:]
	projector := &activityInstance{sockets: [4]*Session{{selectedCore: core}}}
	for _, command := range commands {
		var sensors []storySensorCommand
		if command.Type != "encounter.activate" || command.Objective != "strike.carry.changed" {
			sensors, err = trial.spec.Effects(command, state)
			if err != nil {
				trial.t.Fatal(err)
			}
		}
		carry, err := projector.authoredStrikeCarryCommands(state, trial.spec.Carries, trial.scenes, sensors)
		if err != nil {
			trial.t.Fatal(err)
		}
		for _, sensor := range append(sensors, carry...) {
			key, err := sensor.sensorKey(trial.activity.Catalog)
			if err != nil {
				trial.t.Fatal(err)
			}
			if sensor.DeviceTargets != nil {
				sensor.State, err = core.deviceTargetState(key, sensor.DeviceTargets)
				if err != nil {
					trial.t.Fatal(err)
				}
			}
			if sensor.ActorArguments != nil {
				sensor.State, err = core.actorNamedArgumentState(key, sensor.ActorArguments)
				if err != nil {
					trial.t.Fatal(err)
				}
			}
			if sensor.PlayerTokens != nil {
				player := core.currentMissionPlayer(key)
				player.ObjectTokens = append([]uint32(nil), (*sensor.PlayerTokens)...)
				sensor.State = missionPlayerState{player}
			}
			if _, _, err := core.applyMissionSensorCommand(key, sensor.State, sensor.Restart, uint32(trial.serial)); err != nil {
				trial.t.Fatal(err)
			}
		}
	}
	return core, commands
}

func earnedCheckpointSensor(t *testing.T, catalog string, registry uint32, name string, family int) StorySensorKey {
	t.Helper()
	key, err := (storySensorCommand{Registry: registry, Name: name, Family: family}).sensorKey(catalog)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func earnedCheckpointObjectives(commands []game.Command) []string {
	var ids []string
	for _, command := range commands {
		if command.Objective != "strike.carry.changed" {
			ids = append(ids, command.Type+"/"+command.Objective)
		}
	}
	return ids
}
