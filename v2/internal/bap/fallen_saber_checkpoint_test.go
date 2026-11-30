package bap

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestFallenSaberCheckpointsRestoreEarnedTravel(t *testing.T) {
	t.Parallel()
	for _, quest := range []bool{false, true} {
		for _, checkpoint := range []string{"warsat_partial", "warsat_completed", "shore_completed", "bunker_partial", "bunker_completed"} {
			t.Run(fmt.Sprintf("quest=%t/%s", quest, checkpoint), func(t *testing.T) {
				activity, spec := fallenSaberDefinition(), fallenSaberSpec()
				if quest {
					activity = fallenSaberSleeperQuestDefinition()
					spec.Definition = game.FallenSaberSleeperQuestDefinition
				}
				trial := newEarnedCheckpointTrial(t, activity, spec)
				trial.send("strike.scene.ready", map[string]any{"id": "warsat"})
				trial.send("strike.object", map[string]any{"name": "warsat_ghost", "atUnixMilli": 1000, "generation": 4, "authorityGeneration": 4,
					"authorityInteractionRevision": 1, "authorityInteractionActive": false,
					"interactionRevision": 1, "interactionActive": true})
				trial.send("strike.monitor", map[string]any{"name": "warsat_ring", "count": 1, "atUnixMilli": 1000})
				if checkpoint == "warsat_partial" {
					trial.send("strike.download.elapsed", map[string]any{"deadline": 2000, "atUnixMilli": 21000})
				} else {
					earnSaberCheckpointCapture(trial)
				}
				if checkpoint == "shore_completed" || checkpoint == "bunker_partial" || checkpoint == "bunker_completed" {
					trial.send("strike.ghost-link", map[string]any{"name": "shore_ghost",
						"restartRevision": 1, "authorityRevision": 1, "scanning": false, "normalizedProgress": 1.05})
				}
				current := int32(120)
				if checkpoint == "bunker_partial" || checkpoint == "bunker_completed" {
					current = 128
					trial.send("strike.scene.ready", map[string]any{"id": "bunker"})
					trial.clear("sq_mind_a_fodder", "sq_mind_a_fallen", "sq_mind_a_fallen_1", "sq_mind_a_fallen_anchor")
					trial.send("strike.object", map[string]any{"name": "coolant", "generation": 4, "authorityGeneration": 4,
						"hasLiveEntity": false, "boundDead": true})
					if checkpoint == "bunker_completed" {
						trial.send("strike.object", map[string]any{"name": "deposit", "generation": 4, "authorityGeneration": 4,
							"authorityInteractionRevision": 1, "authorityInteractionActive": false,
							"interactionRevision": 1, "interactionActive": true})
					}
				}
				assertEarnedBunkerRestriction := func() {
					t.Helper()
					state := trial.runtime.Snapshot().State
					effects, err := fallenSaberObjective("arena", state)
					if err != nil {
						t.Fatal(err)
					}
					foundLife, foundTarget := false, false
					for _, effect := range effects {
						if life, ok := effect.State.(ActivityLifetimeState); ok {
							want := fallenSaberLifetime(4)
							want.MapBubble = 16
							if !reflect.DeepEqual(life, want) {
								t.Fatal("post-discharge travel changed authored fields or prepared map5 too early", life, want)
							}
							foundLife = true
						}
						if objective, ok := effect.State.(PlayerObjectiveState); ok && objective.Phase == 3 && objective.Waypoints != nil {
							foundTarget = objective.Waypoints[0].MapBubble == 5
						}
					}
					index, restricted := activity.RespawnRestriction.Evaluate(missionRespawnRestrictionContext{State: state, SceneIndex: 128})
					if !foundLife || !foundTarget || !restricted || index != 128 {
						t.Fatal("post-discharge actual adapter lost current restriction or crypt target")
					}
				}
				if checkpoint == "bunker_completed" {
					assertEarnedBunkerRestriction()
				}
				trial.death()
				core, commands := trial.resetRetry(current)
				state := trial.runtime.Snapshot().State
				if state["stats"].(map[string]any)["deaths"] != float64(1) || state["downloadDeadline"] != nil {
					t.Fatal("retry lost death statistics or resumed an unobserved download", state)
				}
				switch checkpoint {
				case "warsat_partial":
					if state["warsatComplete"] != false || state["phase"] != "warsat_await_ghost" ||
						state["downloadMilliseconds"] != float64(0) || state["warsatRevision"] != float64(2) ||
						!slices.Equal(earnedCheckpointObjectives(commands), []string{"objective.activate/warsat_deploy"}) {
						t.Fatal("incomplete download did not retain its fresh Ghost reset", state)
					}
					return
				case "warsat_completed":
					if state["warsatComplete"] != true || state["phase"] != "shore_scan" ||
						state["downloadMilliseconds"] != float64(180000) || state["warsatWave"] != float64(3) ||
						state["warsatRevision"] != float64(1) || state["shoreScanRevision"] != float64(2) ||
						!slices.Equal(earnedCheckpointObjectives(commands), []string{"objective.complete/warsat", "objective.activate/shore_scan"}) {
						t.Fatal("completed download was replayed", state)
					}
					key := earnedCheckpointSensor(t, activity.Catalog, saberWarsat, "device_hive_shore_door", 22)
					if core.MissionAuthority[key].(DeviceControllerState).Channels[0].Revision != 0 {
						t.Fatal("unproved shore motion was forced")
					}
					key = earnedCheckpointSensor(t, activity.Catalog, saberScenario, "goto_hiveshore_phase_reliquary.gl_hive_door_r", 63)
					if core.MissionAuthority[key] != (GhostLinkState{RestartRevision: 2, Enabled: true}) {
						t.Fatal("unfinished scan did not restart in its fresh revision", core.MissionAuthority[key])
					}
					return
				case "shore_completed":
					if state["shoreScanComplete"] != true || state["phase"] != "reach_bunker" ||
						state["shoreScanRevision"] != float64(1) ||
						!slices.Equal(earnedCheckpointObjectives(commands), []string{"objective.complete/warsat", "objective.complete/shore_scan", "objective.activate/reach_bunker"}) {
						t.Fatal("earned scan was forgotten or replayed", state)
					}
					key := earnedCheckpointSensor(t, activity.Catalog, saberScenario, "goto_hiveshore_phase_reliquary.gl_hive_door_r", 63)
					if core.MissionAuthority[key] != (GhostLinkState{RestartRevision: 1}) {
						t.Fatal("earned scan unnecessarily rearmed", core.MissionAuthority[key])
					}
					key = earnedCheckpointSensor(t, activity.Catalog, saberWarsat, "device_hive_shore_door", 22)
					if core.MissionAuthority[key] != (DeviceControllerState{Channels: [3]DeviceControllerChannel{{Target: 0, Revision: 1}}}) {
						t.Fatal("earned retry did not restore its exact hatch motion", core.MissionAuthority[key])
					}
				case "bunker_partial":
					if state["warsatComplete"] != true || state["bunkerComplete"] != false || state["phase"] != "bunker_defense" ||
						!slices.Equal(earnedCheckpointObjectives(commands), []string{"objective.activate/bunker", "encounter.activate/bunker_defense"}) {
						t.Fatal("incomplete bunker bypassed its defense reset", state)
					}
					return
				case "bunker_completed":
					assertEarnedBunkerRestriction()
					if state["warsatComplete"] != true || state["bunkerComplete"] != true || state["phase"] != "reach_arena" ||
						!slices.Equal(earnedCheckpointObjectives(commands), []string{"objective.complete/coolant", "objective.complete/carry", "objective.activate/arena"}) {
						t.Fatal("completed carry checkpoint replayed the bunker", state)
					}
					for _, name := range []string{"device_mind_a_jeffriestubes_door", "device_mind_a_strike_door", "device_mind_a_exit_1", "device_mind_a_exit_2"} {
						key := earnedCheckpointSensor(t, activity.Catalog, saberBunker, name, 22)
						if core.MissionAuthority[key].(DeviceControllerState).Channels[0].Target != 1 {
							t.Fatal("earned bunker route was closed", name)
						}
					}
					for _, name := range []string{"destructible_placement_mind_a._object", "specops_carry_seraph.carry_object", "specops_carry_seraph.interact_object"} {
						key := earnedCheckpointSensor(t, activity.Catalog, saberBunker, name, 4)
						if core.MissionAuthority[key].(ObjectInitialState).Enabled {
							t.Fatal("completed bunker rearmed its coolant or carry", name)
						}
					}
					key := earnedCheckpointSensor(t, activity.Catalog, saberBunker, "specops_carry_seraph.carry_holder_filter", 33)
					if len(core.MissionAuthority[key].(ObjectFilterState).Predicates) != 0 {
						t.Fatal("completed carry retained holder authorization")
					}
				}
				// The actual next scene owns the following checkpoint. An old
				// source retry must not replay the completed download or charge.
				oldScene := state["scene"].(string)
				nextScene, nextCurrent := "bunker", int32(128)
				if checkpoint == "bunker_completed" {
					nextScene, nextCurrent = "arena", 40
				}
				trial.send("strike.scene.ready", map[string]any{"id": nextScene})
				trial.death()
				state = trial.runtime.Snapshot().State
				definition, err := checkpointDefinitionFor(activity, state["scene"].(string), state["phase"].(string))
				if err != nil || definition.Scene.Index != nextCurrent {
					t.Fatal("next scene failed to take checkpoint ownership", nextScene, err)
				}
				trial.send("strike.checkpoint.retry", map[string]any{"scene": oldScene, "epoch": state["sceneEpoch"].(float64) + 1})
				if next := trial.runtime.Snapshot().State; next["scene"] != nextScene || next["interrupted"] != true {
					t.Fatal("old source retry rewound the current encounter", next)
				}
			})
		}
	}
}
