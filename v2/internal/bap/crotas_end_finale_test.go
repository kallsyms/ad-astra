package bap

import "testing"

func TestCrotasRetargetPreservesLiveBossPopulation(t *testing.T) {
	t.Parallel()
	// An AI destination update must preserve the native boss's vitality and
	// cooldown state. Restarting or rewriting quota recreates the actor.
	for _, name := range []string{"finale-position-0", "finale-position-1", "finale-position-2", "finale-enraged"} {
		commands, ok := crotasEndFinalePopulation(name)
		if !ok || len(commands) != 1 {
			t.Fatalf("missing destination %s", name)
		}
		command := commands[0]
		state, ok := command.State.(SquadSensorState)
		if !ok || command.Restart || state.DesiredMemberCounts != nil || state.AIObjective == nil || state.ObjectiveAttachment == nil {
			t.Fatalf("movement resets boss: %+v", command)
		}
		key, err := command.sensorKey("crotas-end")
		if err != nil {
			t.Fatal(err)
		}
		if key != (StorySensorKey{Key: 0xcbf226c5, Variant: 1, Index: 9}) {
			t.Fatal("movement addressed wrong native squad", key)
		}
	}
}

func TestCrotasFinaleCompletionRetiresAddsAndPresence(t *testing.T) {
	t.Parallel()
	a := &activityInstance{sockets: [4]*Session{{selectedCore: &selectedAccountCore{}}}}
	commands, ok, err := a.crotasEndFinaleCommands("finale-clear")
	if err != nil || !ok {
		t.Fatal("completion projection", ok, err)
	}
	remaining := map[int]bool{9: true, 11: true, 12: true, 13: true, 15: true, 17: true, 18: true, 19: true, 20: true, 22: true, 23: true, 27: true, 29: true, 31: true, 32: true, 37: true}
	presenceCleared := false
	for _, command := range commands {
		key, err := command.sensorKey("crotas-end")
		if err != nil {
			t.Fatal(err)
		}
		switch state := command.State.(type) {
		case SquadSensorState:
			if key.Key != 0xcbf226c5 {
				continue
			}
			if !command.Restart || state.Unknown74 != 0 || state.DesiredMemberCounts == nil {
				t.Fatal("completion did not retire retained demand", key)
			}
			for _, count := range *state.DesiredMemberCounts {
				if count != 0 {
					t.Fatal("completion replenished enemies", key)
				}
			}
			delete(remaining, key.Index)
		case HolderSensorState:
			if key.Key == 0xcbf226c5 && key.Index == 39 {
				presenceCleared = state.Targets == nil
			}
		}
	}
	if len(remaining) != 0 || !presenceCleared {
		t.Fatal("completion left combat authority active", remaining, presenceCleared)
	}
}
