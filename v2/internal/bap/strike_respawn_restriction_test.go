package bap

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestStrikeRestrictionPoliciesCoverRegisteredOrdinaryAndVariantFactories(t *testing.T) {
	t.Parallel()
	catalogs := map[string]bool{
		"devils-lair": false, "will-of-crota": false, "fallen-saber": false,
		"shadow-thief": false, "blighted-chalice": false, "nexus": false,
		"summoning-pits": false, "winters-run": false, "winters-run-taken": false,
		"echo-chamber": false, "dust-palace": false, "dust-palace-taken": false,
		"cerberus-vae-iii": false, "cerberus-vae-iii-taken": false,
		"undying-mind": false, "undying-mind-taken": false,
		"sunless-cell": false, "shield-brothers": false,
	}
	for selection, definition := range activityDefinitions {
		if _, strike := catalogs[definition.Catalog]; !strike {
			continue
		}
		catalogs[definition.Catalog] = true
		if definition.RespawnRestriction == nil || definition.RespawnRestriction.Evaluate == nil {
			t.Fatalf("registered node%d/%08x has unmanaged strike restriction", definition.Global.ActivityIndex, selection.ActivityHash)
		}
		for _, state := range []map[string]any{
			nil,
			{"scene": "foreign-scene", "phase": "boss"},
			{"scene": "arena", "phase": "loading"},
			{"scene": "arena", "phase": "boss", "completed": true},
			{"scene": "pits", "phase": "mission_complete"},
			{"scene": "ketch", "phase": "postgame"},
		} {
			if _, restricted := definition.RespawnRestriction.Evaluate(missionRespawnRestrictionContext{State: state, SceneIndex: -1}); restricted {
				t.Fatalf("node%d restricts loading/foreign/completed state%v", definition.Global.ActivityIndex, state)
			}
		}
	}
	for catalog, checked := range catalogs {
		if !checked {
			t.Errorf("no registered strike policy checked for%s", catalog)
		}
	}
}

func TestStrikeRestrictionPublicTravelDoesNotBorrowRetainedCombatPhase(t *testing.T) {
	t.Parallel()
	// These are exact adapter routes and source-public slices from the verified
	// installed catalogs. Retaining an earlier combat phase does not restrict
	// them. Native Current/authority guards are tested by the shared runtime.
	for _, trial := range []struct {
		definition activityDefinition
		scene      string
		current    int32
		phase      string
	}{
		{willOfCrotaDefinition(), "route-6", 48, "indoor"},
		{fallenSaberDefinition(), "route-11", 88, "warsat"},
		{nexusDefinition(), "commons", 120, "servitors"},
		{wintersRunDefinition(), "ember_caves", 72, "defense"},
		{echoChamberDefinition(), "approach", 224, "southern_charge"},
		{cerberusVaeIIIDefinition(), "mesa", 112, "guards"},
		{sunlessCellDefinition(), "mausoleum", 152, "darkblade"},
		{shieldBrothersDefinition(), "mausoleum", 152, "joint"},
	} {
		scene, err := destinationPackageScene(trial.definition.Catalog, trial.current)
		if err != nil || scene.Public == nil || !*scene.Public {
			t.Fatalf("independent public source control is not public:%s/%d:%v", trial.definition.Catalog, trial.current, err)
		}
		if _, restricted := trial.definition.RespawnRestriction.Evaluate(missionRespawnRestrictionContext{State: map[string]any{"scene": trial.scene, "phase": trial.phase}, SceneIndex: trial.current}); restricted {
			t.Errorf("public%s/%d borrowed retained%s restriction", trial.definition.Catalog, trial.current, trial.phase)
		}
	}
}

func TestStrikeRetailOrdinaryTravelAndGhostBoundaries(t *testing.T) {
	t.Parallel()
	for _, trial := range []struct {
		name    string
		policy  *missionRespawnRestrictionPolicy
		scene   string
		current int32
		phase   string
		want    bool
	}{
		{"refinery_defense", devilsLairRespawnRestrictionPolicy(), "refinery", 152, "refinery_wave_3", true},
		{"blast_travel", devilsLairRespawnRestrictionPolicy(), "refinery", 152, "reach_blast", false},
		{"walker_yard", devilsLairRespawnRestrictionPolicy(), "blast", 16, "walker", true},
		{"sepiks_travel", devilsLairRespawnRestrictionPolicy(), "blast", 16, "reach_lair", false},
		{"sepiks_arena", devilsLairRespawnRestrictionPolicy(), "lair", 168, "sepiks_guards", true},
		{"before_ghost", summoningPitsRespawnRestrictionPolicy(), "gatehouse", 96, "deploy-ghost", false},
		{"terrestrial_return", willOfCrotaRespawnRestrictionPolicy(), "terrestrial", 72, "reach_jovian", false},
		{"ghost_defense", summoningPitsRespawnRestrictionPolicy(), "gatehouse", 96, "gate-defense", true},
	} {
		t.Run(trial.name, func(t *testing.T) {
			_, restricted := trial.policy.Evaluate(missionRespawnRestrictionContext{State: map[string]any{"scene": trial.scene, "phase": trial.phase}, SceneIndex: trial.current})
			if restricted != trial.want {
				t.Fatal("retail boundary policy", restricted, trial.want)
			}
		})
	}
}

func TestUndyingRestrictionEarnedOculatorExitAndFinalReadmission(t *testing.T) {
	t.Parallel()
	for _, policy := range []undyingMindPolicy{ordinaryUndyingMindPolicy(), takenUndyingMindPolicy(false), takenUndyingMindPolicy(true)} {
		t.Run(policy.catalog+map[bool]string{true: "-quest", false: ""}[policy.requireMorgath], func(t *testing.T) {
			node := int16(303)
			if policy.taken {
				node = 298
			}
			if policy.requireMorgath {
				node = 297
			}
			definition := policy.definition(node, 20)
			trial := newEarnedCheckpointTrial(t, definition, policy.spec())
			assertRestriction := func(current int32, want bool) {
				t.Helper()
				index, restricted := definition.RespawnRestriction.Evaluate(missionRespawnRestrictionContext{State: trial.runtime.Snapshot().State, SceneIndex: current})
				if restricted != want || want && index != current {
					t.Fatal("restriction does not follow earned boundary", index, restricted, trial.runtime.Snapshot().State)
				}
			}
			trial.send("strike.scene.ready", map[string]any{"id": "boss-room"})
			assertRestriction(88, false) // Future-room entry cannot earn the prerequisite.
			trial.send("strike.scene.ready", map[string]any{"id": "lower"})
			assertRestriction(104, true)
			if !policy.taken {
				trial.clear("sq_harpy_right", "sq_harpy_left", "sq_sniper_right", "sq_sniper_left")
				trial.clear("wave_1_back._squad[0]", "wave_1_front._squad[0]", "wave_1_front_1._squad[0]")
				trial.clear("wave_2_front._squad[0]", "wave_2_top._squad[0]", "wave_2_top_1._squad[0]", "wave_2_harpy1._squad[0]", "wave_2_harpy2._squad[0]")
				trial.clear("wave_3_back._squad[0]", "wave_boss._squad[0]", "wave_3_harpy1._squad[0]", "wave_3_harpy2._squad[0]")
			} else {
				trial.clear("sq_initial_vex_left_1", "sq_initial_vex_left_2", "sq_initial_vex_right_1", "sq_initial_vex_right_2", "sq_initial_vex_sniper",
					"sq_initial_taken_base", "sq_initial_taken_center", "sq_initial_taken_left", "sq_initial_taken_right")
				for _, name := range []string{"lower-polyp-a", "lower-polyp-b1", "lower-polyp-b2", "lower-polyp-b3"} {
					trial.send("strike.object", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4, "boundDead": true})
				}
				trial.clear("sq_taken_blight_boss_1", "sq_taken_blight_boss_2")
			}
			state := trial.runtime.Snapshot().State
			if state["phase"] != "travel" || state["lowerCleared"] != true || state["upperCleared"] != false {
				t.Fatal("lower gate was not genuinely earned", state)
			}
			assertRestriction(104, true)
			// This newly managed travel recovery requires an explicit runtime
			// qualification. Historical solo journals did not interrupt here.
			trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
			if trial.runtime.Snapshot().State["interrupted"] != false {
				t.Fatal("legacy lower-travel death gained a new interruption")
			}
			trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": false})
			if trial.runtime.Snapshot().State["interrupted"] != false {
				t.Fatal("normal lower-travel respawn interrupted the route")
			}
			trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
			core, restored := trial.resetRetry(104)
			state = trial.runtime.Snapshot().State
			expectedRestored := []string{"encounter.activate/lower-finished", "objective.activate/upper"}
			if !policy.taken {
				expectedRestored = append([]string{"encounter.activate/music-stop"}, expectedRestored...)
			}
			if state["phase"] != "travel" || state["lowerCleared"] != true || state["upperCleared"] != false ||
				!reflect.DeepEqual(earnedCheckpointObjectives(restored), expectedRestored) {
				t.Fatal("lower travel retry replayed waves or borrowed the upper encounter", state, restored)
			}
			door := earnedCheckpointSensor(t, policy.catalog, policy.mission, "o_lowergarden_door", 4)
			opened := core.MissionAuthority[door].(ObjectInitialState)
			if !opened.Enabled || len(opened.Arguments) != 1 || opened.Arguments[0].Fields == nil || opened.Arguments[0].Fields.Channel2Target != 1 {
				t.Fatal("earned lower door remained closed after cold reset", opened)
			}
			for key, authority := range core.MissionAuthority {
				if key.Key != policy.lower || key.Variant != 1 {
					continue
				}
				if squad, ok := authority.(SquadSensorState); ok && squad.DesiredMemberCounts != nil {
					for _, demand := range *squad.DesiredMemberCounts {
						if demand != 0 {
							t.Fatal("earned lower retry requested a completed squad", key, squad)
						}
					}
				}
			}
			assertRestriction(104, true)
			commands, err := trial.activity.Adapter.inventorySpec.Effects(game.Command{Type: "objective.activate", Objective: "upper"}, state)
			if err != nil {
				t.Fatal(err)
			}
			foundLifetime, foundUpperWaypoint := false, false
			for _, command := range commands {
				if life, ok := command.State.(ActivityLifetimeState); ok {
					foundLifetime = true
					want := policy.lifetime(2)
					want.MapBubble = 13
					if !reflect.DeepEqual(life, want) {
						t.Fatal("lower travel changed phase/hash/spawn fields or prepared map25 too early", life, want)
					}
				}
				if objective, ok := command.State.(PlayerObjectiveState); ok && objective.Phase == 3 && objective.Waypoints != nil {
					foundUpperWaypoint = objective.Waypoints[0].MapBubble == 25
				}
			}
			if !foundLifetime || !foundUpperWaypoint {
				t.Fatal("actual adapter lost the current restriction map or upper HUD target")
			}
			trial.send("strike.scene.ready", map[string]any{"id": "upper"})
			clearUpper := func() {
				if !policy.taken {
					trial.clear("sq_bottom", "sq_bottom_1", "sq_stair_a", "sq_stair_b", "sq_stair_c", "sq_stair_d", "sq_stair_upper")
				} else {
					trial.clear("sq_initial_taken_1", "sq_initial_taken_2", "sq_initial_vex_1", "sq_initial_vex_2")
					for _, name := range []string{"upper-polyp-1", "upper-polyp-2"} {
						trial.send("strike.object", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4, "boundDead": true})
					}
					trial.killFixed(200, "necromancer")
				}
			}
			clearUpper()
			assertRestriction(200, true)
			trial.send("strike.actor", map[string]any{"name": "cyclops", "generation": 4, "authorityGeneration": 4, "bodyVitality": 0, "retired": false})
			assertRestriction(200, true) // A bare zero getter is not the earned exit.
			trial.death()
			trial.resetRetry(200)
			if trial.runtime.Snapshot().State["phase"] != "upper-residents" {
				t.Fatal("retry failed to reset the active upper encounter")
			}
			clearUpper()
			trial.killFixed(200, "cyclops")
			assertRestriction(200, false)
			state = trial.runtime.Snapshot().State
			if _, err := checkpointDefinitionFor(definition, "upper", state["phase"].(string)); err == nil {
				t.Fatal("earned Oculator travel still selects an upper combat reset")
			}
			trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": false})
			if trial.runtime.Snapshot().State["interrupted"] != false {
				t.Fatal("unrestricted travel death froze the earned route")
			}
			trial.send("strike.observation.restarted", nil)
			assertRestriction(200, false)
			trial.send("strike.scene.ready", map[string]any{"id": "boss-room"})
			assertRestriction(88, true)
			if trial.runtime.Snapshot().State["phase"] != "boss-entry" {
				t.Fatal("restriction was delayed until after preboss Vex")
			}
		})
	}
}

func TestWintersRunRetailCaveEntryPreservesWaypointAndSpawnFields(t *testing.T) {
	t.Parallel()
	for _, taken := range []bool{false, true} {
		t.Run(fmt.Sprint(taken), func(t *testing.T) {
			definition, spec := wintersRunDefinition(), wintersRunSpec()
			want := wintersRunLifetime(0)
			waypointMap := int32(3)
			if taken {
				definition, spec = wintersRunTakenDefinition(337, 36), wintersRunTakenSpec()
				want = wintersRunTakenLifetime(0)
				waypointMap = 23
			}
			trial := newEarnedCheckpointTrial(t, definition, spec)
			trial.send("strike.scene.ready", map[string]any{"id": "lair_approach"})
			if _, restricted := definition.RespawnRestriction.Evaluate(restrictionSceneFixture(t, definition, trial.runtime.Snapshot().State)); restricted {
				t.Fatal("incoming tunnel's plain retail shield bar acquired restriction")
			}
			trial.send("strike.scene.ready", map[string]any{"id": "winters_lair"})
			state := trial.runtime.Snapshot().State
			if index, restricted := definition.RespawnRestriction.Evaluate(restrictionSceneFixture(t, definition, state)); !restricted || index != 184 {
				t.Fatal("first cave fight did not acquire its own restriction", state)
			}
			commands, err := spec.Effects(game.Command{Type: "objective.activate", Objective: "approach"}, state)
			if err != nil {
				t.Fatal(err)
			}
			foundLifetime, foundWaypoint := false, false
			want.MapBubble = 23
			for _, command := range commands {
				if life, ok := command.State.(ActivityLifetimeState); ok {
					foundLifetime = true
					if !reflect.DeepEqual(life, want) {
						t.Fatal("cave current-map fix changed phase/hash/spawn fields", life, want)
					}
				}
				if objective, ok := command.State.(PlayerObjectiveState); ok && objective.Phase == 3 {
					foundWaypoint = objective.Waypoints != nil && objective.Waypoints[0].MapBubble == waypointMap
				}
			}
			if !foundLifetime || !foundWaypoint {
				t.Fatal("actual cave adapter lost lifetime or original normal/Taken waypoint")
			}
			trial.send("strike.scene.ready", map[string]any{"id": "lair_approach"})
			if _, restricted := definition.RespawnRestriction.Evaluate(restrictionSceneFixture(t, definition, trial.runtime.Snapshot().State)); restricted {
				t.Fatal("departure inherited the cave's retained approach phase")
			}
		})
	}
}
