package bap

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Reach the checkpoint through the production rune/wave state machine, then
// exercise its actual lookup, scene generator, lifecycle and authority reset.
// Trial6 died while Current136 still owned the completed travel interval.
func TestSunlessCellAsylumCheckpointRestoresEarnedTravel(t *testing.T) {
	for _, completed := range []bool{false, true} {
		t.Run(fmt.Sprintf("completed=%t", completed), func(t *testing.T) {
			activity := sunlessCellDefinition()
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.SunlessCellDefinition(), nil)
			if err != nil {
				t.Fatal(err)
			}
			serial := 0
			send := func(kind string, data map[string]any) {
				t.Helper()
				serial++
				if data == nil {
					data = map[string]any{}
				}
				state := runtime.Snapshot().State
				for event, field := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
					if _, present := data[event]; !present {
						data[event] = state[field]
					}
				}
				data["sequence"] = serial
				if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
					t.Fatal(err)
				}
			}
			clear := func(names ...string) {
				t.Helper()
				for _, name := range names {
					send("strike.squad", map[string]any{"name": name, "generation": 2, "authorityGeneration": 2,
						"quota": []int{1}, "consumedByTemplate": []int{1}})
				}
			}
			rune := func(name string) {
				send("strike.object", map[string]any{"name": name, "generation": 3, "authorityGeneration": 3,
					"authorityInteractionRevision": 1, "authorityInteractionActive": false,
					"interactionRevision": 1, "interactionActive": true})
			}
			send("activity.ready", nil)
			send("strike.scene.ready", map[string]any{"id": "founts"})
			clear("sq_wizard1", "sq_wizard2", "sq_anchor_wizard")
			send("strike.scene.ready", map[string]any{"id": "asylum"})
			rune("rune_left")
			if completed {
				rune("rune_right")
				clear("sq_terrace_left", "sq_terrace_right")
				clear("sq_suppress_left", "sq_suppress_right")
				clear("sq_stormers_weak", "sq_stormers_strong")
				clear("sq_door_bouncer", "sq_door_enforcer", "sq_door_guardian")
			}
			before := runtime.Snapshot().State
			kind := sunlessTravelNativeDeath(t)
			send("combat.report", map[string]any{"kind": kind, "solo": true})
			state := runtime.Snapshot().State
			definition, err := checkpointDefinitionFor(activity, state["scene"].(string), state["phase"].(string))
			if err != nil || definition.Scene.Index != 136 {
				t.Fatalf("actual Asylum phase rejected its checkpoint: %+v, %v", state, err)
			}
			body, err := activity.Checkpoints.Generate("asylum")
			if err != nil {
				t.Fatal(err)
			}
			for _, resume := range []bool{false, true} {
				if _, err := definition.lifecycle(body, resume); err != nil {
					t.Fatal(err)
				}
			}
			core := &selectedAccountCore{Catalog: activity.Catalog, Role: SelectedAccountPrimaryStream}
			if err := activity.Checkpoints.Reset(core, "asylum"); err != nil {
				t.Fatal(err)
			}
			// The fresh constructor closes this exact exported exit controller.
			door := StorySensorKey{sunlessAsylum, 22, 83}
			if core.MissionAuthority[door].(DeviceControllerState).Channels[deviceControllerMotionChannel].Target != 0 {
				t.Fatal("fresh checkpoint constructor opened the exit")
			}
			pending := len(runtime.Snapshot().Pending)
			epoch := state["sceneEpoch"].(float64)
			// Match the shared handshake: scene and next epoch, no observation epoch.
			if err := runtime.Dispatch(t.Context(), game.Event{ID: "owned-retry", Type: definition.RetryType,
				Data: map[string]any{"scene": "asylum", "epoch": epoch + 1}}); err != nil {
				t.Fatal(err)
			}
			state = runtime.Snapshot().State
			if state["interrupted"] != false || state["sceneEpoch"] != epoch+1 || state["fountsComplete"] != true ||
				state["stats"].(map[string]any)["deaths"] != float64(1) {
				t.Fatal("retry lost earned opening, death statistics or lifetime identity", state)
			}
			var restored []string
			for _, command := range runtime.Snapshot().Pending[pending:] {
				restored = append(restored, command.Objective)
				commands, err := sunlessCellEffects(command, state)
				if err != nil {
					t.Fatal(err)
				}
				for _, sensor := range commands {
					key, err := sensor.sensorKey(activity.Catalog)
					if err != nil {
						t.Fatal(err)
					}
					if sensor.DeviceTargets != nil {
						sensor.State, err = core.deviceTargetState(key, sensor.DeviceTargets)
						if err != nil {
							t.Fatal(err)
						}
					}
					if _, _, err := core.applyMissionSensorCommand(key, sensor.State, sensor.Restart, uint32(serial)); err != nil {
						t.Fatal(err)
					}
				}
			}
			if !completed {
				if state["phase"] != "runes" || state["wave"] != float64(0) || len(state["runes"].(map[string]any)) != 0 ||
					!slices.Contains(restored, "runes_arm") || slices.Contains(restored, "after_door") {
					t.Fatal("incomplete Asylum retained old rune credit", state, restored)
				}
				return
			}
			if state["phase"] != "travel" || state["asylumComplete"] != true || state["wave"] != before["wave"] ||
				state["runes"].(map[string]any)["rune_left"] != true || state["runes"].(map[string]any)["rune_right"] != true {
				t.Fatal("completed checkpoint replayed earned defense", state)
			}
			if !slices.Equal(restored, []string{"crypts", "runes_complete", "asylum_open", "after_door"}) {
				t.Fatal("completed retry omitted travel restoration or restarted defense", restored)
			}
			if core.MissionAuthority[door].(DeviceControllerState).Channels[deviceControllerMotionChannel].Target != 1 {
				t.Fatal("earned exit remained closed after reset and retry projection")
			}
			for index := range 2 {
				// Independent Rune object indices in sunless-bindings.json.
				key := StorySensorKey{sunlessMission, 4, 6 + index}
				if core.MissionAuthority[key].(ObjectInitialState).Enabled {
					t.Fatal("completed rune was armed again")
				}
			}
			for _, group := range sunlessCellEncounters["after_door"].Groups {
				key, err := primarySensorCommand(sunlessAsylum, group.Name, 1, nil).sensorKey(activity.Catalog)
				if err != nil {
					t.Fatal(err)
				}
				quota := core.MissionAuthority[key].(SquadSensorState).DesiredMemberCounts
				if quota == nil || !slices.Equal(*quota, group.Counts) {
					t.Fatal("optional corridor population was not restored", group.Name)
				}
			}
			send("strike.scene.ready", map[string]any{"id": "crypts"})
			send("combat.report", map[string]any{"kind": "death", "solo": true})
			state = runtime.Snapshot().State
			next, err := checkpointDefinitionFor(activity, state["scene"].(string), state["phase"].(string))
			if err != nil || next.Scene.Index != 24 {
				t.Fatal("actual Crypts admission did not take checkpoint ownership", err)
			}
			send("strike.checkpoint.retry", map[string]any{"scene": "asylum", "epoch": state["sceneEpoch"].(float64) + 1})
			if runtime.Snapshot().State["scene"] != "crypts" || runtime.Snapshot().State["interrupted"] != true {
				t.Fatal("old Asylum retry rewound the owned Crypts encounter")
			}
		})
	}
}

func sunlessTravelNativeDeath(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261009-dreadnaught-trials/sunless-trial6-asylum-travel-recovery-native.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Events []struct {
			Frame struct {
				Payload string `json:"payload_hex"`
			} `json:"frame"`
		} `json:"events"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil || len(fixture.Events) == 0 {
		t.Fatal("missing native travel death", err)
	}
	wire, err := hex.DecodeString(fixture.Events[0].Frame.Payload)
	if err != nil || len(wire) <= 21 {
		t.Fatal("invalid native travel death", err)
	}
	incident, err := DecodeStoryIncident(wire[21:])
	if err != nil {
		t.Fatal(err)
	}
	kind, _, _ := classifyMissionCombat(incident)
	if kind != "death" {
		t.Fatalf("native travel report classified as %q", kind)
	}
	return kind
}
