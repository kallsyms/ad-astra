package bap

import "testing"

func TestWintersRunTakenPoliciesResolveAgainstDistinctAuthoredResources(t *testing.T) {
	if _, err := wintersRunTakenSpec().resolve(); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"dock_clear", "dock_resume", "terminal", "wave_1", "wave_2", "wave_3", "dock_open", "winters_lair", "ash_coves", "arena_clear", "arena_resume", "arena_reinforcements", "summon", "nixis", "nixis_resume", "boss_adds_1", "boss_adds_2", "finished"} {
		commands, err := wintersRunTakenPopulation(id, nil)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		for _, command := range commands {
			if _, err := command.sensorKey("winters-run-taken"); err != nil {
				t.Fatalf("%s: %v", id, err)
			}
			if command.State != nil {
				if _, err := command.State.record(false); err != nil {
					t.Fatalf("%s: %v", id, err)
				}
			}
			if command.Family == 2 && command.Name == "sq_boss__ultra_captain" {
				t.Fatal("Taken encounter admitted the original Aksor actor")
			}
		}
	}
	for _, id := range []string{"approach", "dock_clear", "terminal", "defense", "travel", "arena_clear", "arena_taken", "summon", "nixis"} {
		commands, err := wintersRunTakenObjective(id)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if _, err := command.sensorKey("winters-run-taken"); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestWintersRunTakenNixisUsesFixedActorAndRetainsGenerationOnReentry(t *testing.T) {
	for _, id := range []string{"nixis", "nixis_resume"} {
		commands, err := wintersRunTakenPopulation(id, nil)
		if err != nil {
			t.Fatal(err)
		}
		actors := 0
		for _, command := range commands {
			if command.Family == 1 {
				state := command.State.(SquadSensorState)
				if len(*state.DesiredMemberCounts) != 1 || (*state.DesiredMemberCounts)[0] != 0 {
					t.Fatal("fixed Nixis acquired dynamic squad demand")
				}
			}
			if command.Family != 2 {
				continue
			}
			key, err := command.sensorKey("winters-run-taken")
			if err != nil || key != (StorySensorKey{wintersTakenArena, 2, 64}) {
				t.Fatalf("wrong fixed Nixis binding: %+v, %v", key, err)
			}
			if command.Restart != (id == "nixis") {
				t.Fatal("normal reentry restarted Nixis")
			}
			actors++
		}
		if actors != 1 {
			t.Fatal("Nixis admission did not contain exactly one actor")
		}
	}
	commands, err := wintersRunTakenPopulation("arena_resume", map[string]any{
		"earnedSquads": map[string]any{"arena:sq_fallen_init": true},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Family == 1 && command.Name == "sq_fallen_init" {
			t.Fatal("normal reentry recreated an earned Fallen clear")
		}
	}
}

func TestWintersRunTakenAliasesRetainExactLaunchAndCheckpointMetadata(t *testing.T) {
	for _, trial := range []struct {
		node  int16
		level uint8
	}{{88, 42}, {328, 41}, {337, 36}} {
		node := trial.node
		installed := installedStrikeActivities[node]
		definitions := map[DirectorSelection]activityDefinition{}
		if err := registerInstalledStrike(definitions, node, wintersRunTakenDefinition(node, trial.level)); err != nil {
			t.Fatal(err)
		}
		definition := definitions[installed.Selection]
		previous, existed := activityDefinitions[installed.Selection]
		activityDefinitions[installed.Selection] = definition
		t.Cleanup(func() {
			if existed {
				activityDefinitions[installed.Selection] = previous
			} else {
				delete(activityDefinitions, installed.Selection)
			}
		})
		session := &Session{id: "taken-winter-variant"}
		if err := session.selectMissionInstance(t.Context(), true, 1, installed.Selection); err != nil {
			t.Fatal(err)
		}
		instance := session.missionInstance()
		completion, ok := instance.completionPolicy()
		if !ok || completion.activity != uint16(node) || completion.statusValue != uint32(trial.level) || instance.game.Snapshot().ActivityHash != installed.Selection.ActivityHash {
			t.Fatalf("node %d lost exact launch identity", node)
		}
		core := &selectedAccountCore{Catalog: definition.Catalog, Selection: installed.Selection,
			Role: SelectedAccountPrimaryStream, Definition: definition.Global}
		if err := definition.Checkpoints.Reset(core, "arena"); err != nil {
			t.Fatalf("node %d retry: %v", node, err)
		}
		if core.Selection != installed.Selection || core.Definition.ActivityIndex != node {
			t.Fatalf("node %d retry changed launch identity", node)
		}
		if _, err := definition.Checkpoints.Generate("arena"); err != nil {
			t.Fatalf("node %d generated retry: %v", node, err)
		}
	}
}
