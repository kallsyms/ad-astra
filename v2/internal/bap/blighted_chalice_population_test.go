package bap

import "testing"

func TestBlightedChalicePopulationUsesInstalledCategoriesAndPolicies(t *testing.T) {
	for name, encounter := range blightedChaliceEncounters {
		t.Run(name, func(t *testing.T) {
			commands, err := missionEncounterCommands("blighted-chalice", encounter, false)
			if err != nil {
				t.Fatal(err)
			}
			for _, command := range commands {
				if _, err := command.sensorKey("blighted-chalice"); err != nil {
					t.Fatal(err)
				}
				if command.State != nil {
					if _, err := command.State.record(false); err != nil {
						t.Fatal(err)
					}
				}
			}
		})
	}
	for _, phase := range []malokAttackPhase{malokInitialPhase, malokFireBreathPhase, malokFinalPhase} {
		for _, encounter := range blightedChaliceMiasmaEncounters(phase) {
			if _, err := missionEncounterCommands("blighted-chalice", encounter, false); err != nil {
				t.Fatalf("Malok phase %d: %v", phase, err)
			}
		}
	}
	// Both encounters use a fixed Malok actor. Nonzero dynamic demand would
	// allocate a second boss independently of that actor's death/phase evidence.
	for _, introduction := range []bool{true, false} {
		commands, err := blightedChaliceBossPopulation(introduction, false)
		if err != nil {
			t.Fatal(err)
		}
		actors := 0
		for _, command := range commands {
			switch state := command.State.(type) {
			case ActorSensorState:
				if state.Enabled {
					actors++
				}
			case SquadSensorState:
				if state.DesiredMemberCounts == nil || (*state.DesiredMemberCounts)[0] != 0 {
					t.Fatal("Malok also requested as a dynamic squad member")
				}
			}
		}
		if actors != 1 {
			t.Fatalf("expected one enabled fixed Malok, got %d", actors)
		}
	}
}
