package bap

import "testing"

func TestWintersRunPoliciesResolveAgainstAuthoredResources(t *testing.T) {
	t.Parallel()
	if _, err := wintersRunSpec().resolve(); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"dock_clear", "terminal", "wave_1", "wave_2", "wave_3", "dock_open", "winters_lair", "ash_coves", "arena_clear", "arena_reinforcements", "aksor", "boss_adds_1", "boss_adds_2", "finished"} {
		commands, err := wintersRunPopulation(id, nil)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		for _, command := range commands {
			if _, err := command.sensorKey("winters-run"); err != nil {
				t.Fatalf("%s: %v", id, err)
			}
			if command.State != nil {
				if _, err := command.State.record(false); err != nil {
					t.Fatalf("%s: %v", id, err)
				}
			}
		}
	}
	for _, id := range []string{"approach", "dock_clear", "terminal", "defense", "travel", "arena_clear", "summon", "aksor"} {
		commands, err := wintersRunObjective(id)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if _, err := command.sensorKey("winters-run"); err != nil {
				t.Fatal(err)
			}
		}
	}
}
