package bap

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// These formerly uncovered intervals use the production scene constructor and
// owned retry handshake. No test seeds a completed gate or a future scene.
func TestStrikeRestrictedTravelRecovery(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"launch-tubes", "engineering", "dig_site", "gatehouse", "route-5", "pits", "wormway", "wisdom", "deck"} {
		t.Run(target, func(t *testing.T) {
			var trial *earnedCheckpointTrial
			var current int32
			var earnedField string
			var expected []string
			switch target {
			case "launch-tubes":
				trial = newEarnedCheckpointTrial(t, shadowThiefDefinition(), shadowThiefSpec())
				current = 24
				expected = []string{"encounter.activate/music/intro-stop", "encounter.activate/launch-tubes", "objective.activate/approach"}
			case "engineering", "dig_site":
				trial = newEarnedCheckpointTrial(t, nexusDefinition(), nexusSpec())
				trial.send("strike.scene.ready", map[string]any{"id": "engineering"})
				trial.clear("servitor_1", "servitor_2", "servitor_3")
				current, earnedField = 56, "engineeringComplete"
				expected = []string{"encounter.activate/nexus_engineering_clear", "objective.activate/nexus_travel"}
				if target == "dig_site" {
					current = 40
					expected[0] = "encounter.activate/nexus_dig_site"
				}
			case "gatehouse", "route-5":
				trial = newEarnedCheckpointTrial(t, summoningPitsDefinition(), summoningPitsSpec())
				trial.send("strike.scene.ready", map[string]any{"id": "gatehouse"})
				trial.send("strike.interaction", map[string]any{"name": "gate-ghost"})
				trial.clear("sq_wave_left01", "sq_wave_left_sustain01")
				trial.clear("sq_wave_right01", "sq_wave_right_sustain01")
				trial.clear("sq_wave_left03", "sq_wave_right03", "sq_wave_rear03", "sq_wave_boss")
				current, earnedField = 96, "gateComplete"
				expected = []string{"encounter.activate/gate-open", "objective.activate/reach-phogoth"}
				if target == "route-5" {
					current = 40
					expected = []string{"objective.activate/reach-pits"}
				}
			case "pits", "wormway", "wisdom":
				trial = newEarnedCheckpointTrial(t, blightedChaliceDefinition(335, 20), blightedChaliceSpec())
				trial.send("strike.scene.ready", map[string]any{"id": "pits"})
				trial.clear("opening-taken-left", "opening-taken-right")
				for wave := 1; wave <= 3; wave++ {
					trial.clear(fmt.Sprintf("hive-thrall-%d", wave), fmt.Sprintf("hive-floor-%d", wave))
					if wave > 1 {
						trial.clear(fmt.Sprintf("hive-upper-%d", wave))
					}
					trial.send("strike.object", map[string]any{"name": fmt.Sprintf("husk-lock-%d", wave),
						"generation": 4, "authorityGeneration": 4, "authorityInteractionRevision": 1,
						"authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
				}
				if target != "pits" {
					trial.send("strike.scene.ready", map[string]any{"id": "wormway"})
				}
				if _, restricted := trial.activity.RespawnRestriction.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); !restricted {
					t.Fatal("geographic Circle subtitle incorrectly cleared its visible restriction skull")
				}
				current, earnedField = 104, "gateComplete"
				expected = []string{"encounter.activate/chalice-wisdom", "objective.activate/chalice-shrine"}
				if target == "pits" {
					current = 112
					expected = []string{"encounter.activate/chalice-unlock-1", "encounter.activate/chalice-unlock-2", "encounter.activate/chalice-unlock-3", "encounter.activate/chalice-pits-open", "objective.activate/chalice-hunt"}
				} else if target == "wormway" {
					current = 40
					expected = []string{"encounter.activate/chalice-wormway", "objective.activate/chalice-hunt"}
				}
			case "deck":
				trial = newEarnedCheckpointTrial(t, shieldBrothersDefinition(), shieldBrothersSpec())
				trial.send("strike.scene.ready", map[string]any{"id": "hold"})
				trial.killFixed(96, "tank")
				current, earnedField = 88, "tankComplete"
				expected = []string{"encounter.activate/music/silent", "objective.activate/arena", "encounter.activate/deck"}
			}
			trial.send("strike.scene.ready", map[string]any{"id": target})
			before := trial.runtime.Snapshot().State
			if earnedField != "" && before[earnedField] != true {
				t.Fatal("travel prerequisite was not earned", before)
			}
			// Undefined historical qualification must not broaden interruption.
			trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
			trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": false})
			if trial.runtime.Snapshot().State["interrupted"] != false {
				t.Fatal("new travel reset accepted an unqualified legacy/ordinary death")
			}
			trial.send("combat.report", map[string]any{"kind": "death", "teamWipe": true, "checkpointWipe": true})
			core, commands := trial.resetRetry(current)
			after := trial.runtime.Snapshot().State
			if after["phase"] != before["phase"] || earnedField != "" && after[earnedField] != true ||
				!reflect.DeepEqual(earnedCheckpointObjectives(commands), expected) {
				t.Fatal("owned travel recovery lost its gate or restarted an earlier fight", after, earnedCheckpointObjectives(commands))
			}
			if target == "engineering" || target == "gatehouse" || target == "pits" {
				registry := uint32(strikeCommonRegistry)
				if target != "engineering" {
					registry = storyCommonRegistry
				}
				key := earnedCheckpointSensor(t, trial.activity.Catalog, registry, "lifetime", 16)
				life := core.MissionAuthority[key].(ActivityLifetimeState)
				want := nexusLifetime(2)
				want.MapBubble = 7
				if target == "gatehouse" {
					want = summoningPitsLifetime(2)
				}
				if target == "pits" {
					want = blightedChaliceLifetime(2)
					want.MapBubble = 14
				}
				if !reflect.DeepEqual(life, want) {
					t.Fatal("earned route lost current restriction or changed authored spawn fields", life, want)
				}
			}
			if target == "dig_site" {
				if _, restricted := trial.activity.RespawnRestriction.Evaluate(restrictionSceneFixture(t, trial.activity, after)); restricted {
					t.Fatal("ordinary Dig Site retained N/GEN restriction")
				}
			}
			if target == "deck" {
				lifeKey := earnedCheckpointSensor(t, trial.activity.Catalog, strikeCommonRegistry, "lifetime", 16)
				want := shieldBrothersLifetime(4)
				want.MapBubble = 11
				if life := core.MissionAuthority[lifeKey].(ActivityLifetimeState); !reflect.DeepEqual(life, want) {
					t.Fatal("earned deck travel lost restriction or changed spawn fields", life, want)
				}
			}
			if target == "wisdom" {
				if after["locksOpened"] != float64(3) {
					t.Fatal("Wisdom reset consumed or discarded a prior Husk", after)
				}
				lifeKey := earnedCheckpointSensor(t, trial.activity.Catalog, storyCommonRegistry, "lifetime", 16)
				life := core.MissionAuthority[lifeKey].(ActivityLifetimeState)
				want := blightedChaliceLifetime(4)
				want.MapBubble = 13
				if !reflect.DeepEqual(life, want) {
					t.Fatal("Hall restriction publication changed phase/hash/spawn state", life, want)
				}
				projected, err := trial.spec.Effects(game.Command{Type: "objective.activate", Objective: "chalice-shrine"}, after)
				if err != nil {
					t.Fatal(err)
				}
				for _, command := range projected {
					if objective, ok := command.State.(PlayerObjectiveState); ok && objective.Phase == 3 && objective.Waypoints[0].MapBubble != 9 {
						t.Fatal("Hall current-map correction moved the Shrine waypoint")
					}
				}
			}
		})
	}
}

func TestWintersRunApproachAndEarnedAshRecovery(t *testing.T) {
	t.Parallel()
	for _, taken := range []bool{false, true} {
		for _, ash := range []bool{false, true} {
			t.Run(fmt.Sprintf("taken=%t/ash=%t", taken, ash), func(t *testing.T) {
				definition, spec := wintersRunDefinition(), wintersRunSpec()
				if taken {
					definition, spec = wintersRunTakenDefinition(337, 36), wintersRunTakenSpec()
				}
				trial := newEarnedCheckpointTrial(t, definition, spec)
				scene, current := "winters_lair", int32(184)
				if ash {
					trial.send("strike.scene.ready", map[string]any{"id": "dock"})
					if !taken {
						trial.clear("dock:sq_fallen01", "dock:sq_fallen02", "dock:sq_vex01", "dock:sq_vex02")
					} else {
						trial.clear("dock:sq_fallen01", "dock:sq_fallen02", "dock:sq_taken01", "dock:sq_taken02", "dock:sq_taken_top", "dock:sq_taken_snipers")
					}
					trial.send("strike.interaction", map[string]any{"name": "ghost_terminal"})
					if !taken {
						trial.clear("dock:sq_wave01_minotaur", "dock:sq_wave01_goblins01", "dock:sq_wave01_goblins02")
						trial.clear("dock:sq_wave02_goblins01", "dock:sq_wave02_goblins02", "dock:sq_wave02_hobgoblins", "dock:sq_wave02_snipers")
						trial.clear("dock:sq_wave03_hydra", "dock:sq_wave03_harpies01", "dock:sq_wave03_harpies02")
					} else {
						trial.clear("dock:sq_wave01_taken_anchor", "dock:sq_wave01_taken_fodder01", "dock:sq_wave01_taken_fodder02")
						trial.clear("dock:sq_wave02_taken_anchor", "dock:sq_wave02_taken_fodder01", "dock:sq_wave02_taken_fodder02", "dock:sq_wave02_taken_snipers")
						trial.clear("dock:sq_wave03_taken_anchor", "dock:sq_wave03_taken_fodder01", "dock:sq_wave03_taken_fodder02")
						trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
						trial.resetRetry(48) // Completed Taken dock now retains its earned exit too.
					}
					if _, restricted := definition.RespawnRestriction.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); restricted {
						t.Fatal("earned dock travel retained a skull absent in ordinary footage")
					}
					scene, current = "ash_coves", 8
				}
				trial.send("strike.scene.ready", map[string]any{"id": scene})
				phase := trial.runtime.Snapshot().State["phase"]
				trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
				trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": false})
				if trial.runtime.Snapshot().State["interrupted"] != false {
					t.Fatal("legacy/ordinary death interrupted newly covered travel")
				}
				trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
				_, commands := trial.resetRetry(current)
				after := trial.runtime.Snapshot().State
				if after["phase"] != phase || ash && after["dockComplete"] != true {
					t.Fatal("current travel retry lost earlier earned progress", after)
				}
				expected := []string{"objective.activate/approach", "encounter.activate/winters_lair"}
				if ash {
					expected = []string{"objective.activate/travel", "encounter.activate/ash_coves"}
				}
				if !taken {
					expected = []string{"encounter.activate/music_stop", expected[0], "encounter.activate/music", expected[1]}
				}
				if !reflect.DeepEqual(earnedCheckpointObjectives(commands), expected) {
					t.Fatal("travel retry admitted an earlier wave", earnedCheckpointObjectives(commands))
				}
			})
		}
	}
}

func TestDustPalaceEarnedDoorTravelRecovery(t *testing.T) {
	t.Parallel()
	for _, taken := range []bool{false, true} {
		for _, target := range []string{"palace", "overwatch"} {
			t.Run(fmt.Sprintf("taken=%t/%s", taken, target), func(t *testing.T) {
				policy, node, level := ordinaryDustPalacePolicy(), int16(301), uint8(20)
				if taken {
					policy, node, level = dustPalaceTakenPolicy(), 295, 36
				}
				trial := newEarnedCheckpointTrial(t, policy.definition(node, level), policy.spec())
				trial.send("strike.scene.ready", map[string]any{"id": "palace"})
				wantedDoors := float64(2)
				if target == "overwatch" {
					wantedDoors = 3
				}
				// Drive admitted native controller cohorts from the production
				// outbox. Earlier tests independently verify their membership;
				// this test checks earned-door restoration across a fresh scene.
				for step := 0; step < 12; step++ {
					state := trial.runtime.Snapshot().State
					if state["scene"] == target && state["phase"] == "travel" && state["doorsOpened"] == wantedDoors {
						break
					}
					if state["phase"] == "travel" && state["doorsOpened"] == float64(2) {
						trial.send("strike.scene.ready", map[string]any{"id": "overwatch"})
					} else if state["phase"] == "deploy-ghost" {
						trial.send("strike.interaction", map[string]any{"name": fmt.Sprintf("console-%d", int(state["gate"].(float64)))})
					} else {
						pending := trial.runtime.Snapshot().Pending
						var groups []missionEncounterGroup
						for i := len(pending) - 1; i >= 0; i-- {
							if pending[i].Type == "encounter.activate" {
								if encounter, ok := policy.Encounters[pending[i].Objective]; ok {
									groups = encounter.Groups
									break
								}
							}
						}
						if len(groups) == 0 {
							t.Fatal("production outbox supplied no current cohort", state)
						}
						for _, group := range groups {
							trial.clear(group.Name)
						}
					}
				}
				state := trial.runtime.Snapshot().State
				if state["phase"] != "travel" || state["doorsOpened"] != wantedDoors || state["scene"] != target {
					t.Fatal("did not earn the selected door travel", state)
				}
				trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
				if trial.runtime.Snapshot().State["interrupted"] != false {
					t.Fatal("historical travel death gained a new wipe")
				}
				trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
				current := int32(0)
				if target == "overwatch" {
					current = 136
				}
				core, _ := trial.resetRetry(current)
				after := trial.runtime.Snapshot().State
				if after["phase"] != "travel" || after["doorsOpened"] != wantedDoors || after["branch"] != state["branch"] {
					t.Fatal("travel reset lost an earned door or rerolled a branch", after)
				}
				for gate := 1; gate <= int(wantedDoors); gate++ {
					console := policy.Consoles[gate-1]
					key := earnedCheckpointSensor(t, policy.Catalog, console.Registry, fmt.Sprintf("o_dummy_door%d", gate), 4)
					if console.MapBubble*8 != current {
						continue
					}
					if value, ok := core.MissionAuthority[key].(ObjectInitialState); !ok || len(value.Arguments) != 1 || value.Arguments[0].Fields == nil || value.Arguments[0].Fields.Channel2Target != 1 {
						t.Fatal("earned door was restored closed", gate, value)
					}
				}
			})
		}
	}
}

func TestCerberusEarnedTrenchworksTravelRecovery(t *testing.T) {
	t.Parallel()
	for _, taken := range []bool{false, true} {
		t.Run(fmt.Sprint(taken), func(t *testing.T) {
			definition, spec := cerberusVaeIIIDefinition(), cerberusSpec()
			if taken {
				definition, spec = cerberusVaeIIITakenDefinition(296, 36), cerberusTakenSpec()
			}
			trial := newEarnedCheckpointTrial(t, definition, spec)
			trial.send("strike.scene.ready", map[string]any{"id": "mesa"})
			trial.send("strike.interaction", map[string]any{"name": "garage"})
			trial.send("strike.scene.ready", map[string]any{"id": "trenchworks"})
			earned := "goliathDead"
			if !taken {
				trial.clear("guard-1")
				trial.killFixed(80, "guard-2")
				trial.killFixed(80, "guard-3")
				trial.killFixed(80, "goliath")
			} else {
				trial.clear("sq_taken_outpost_wave1_platform_major")
				trial.clear("sq_taken_outpost_wave2_behind_major", "sq_taken_outpost_wave2_garage_major", "sq_taken_outpost_wave2_center_major")
				trial.send("strike.interaction", map[string]any{"name": "outpost-console"})
				for stage := 1; stage <= 3; stage++ {
					trial.send("strike.trigger", map[string]any{"name": fmt.Sprintf("arena-lure-%d", stage)})
					for index := 0; index < 4; index++ {
						trial.clear(fmt.Sprintf("sq_taken_gatehouse_arena_stage%d[%d]", stage, index))
					}
				}
				trial.killFixed(80, "gate-lord")
				earned = "gateLordDead"
			}
			state := trial.runtime.Snapshot().State
			if state["phase"] != "travel" || state[earned] != true {
				t.Fatal("outdoor terminal was not genuinely earned", state)
			}
			trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
			trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": false})
			if trial.runtime.Snapshot().State["interrupted"] != false {
				t.Fatal("historical/unrestricted death gained a travel wipe")
			}
			trial.send("combat.report", map[string]any{"kind": "death", "checkpointWipe": true})
			_, commands := trial.resetRetry(80)
			after := trial.runtime.Snapshot().State
			if after[earned] != true || after["phase"] != "travel" ||
				!reflect.DeepEqual(earnedCheckpointObjectives(commands), []string{"objective.activate/land-tank"}) {
				t.Fatal("earned outdoor terminal restarted on travel reset", after, commands)
			}
		})
	}
}
