package bap

import (
	"testing"
)

func TestLastArrayFinishTriggerArmsOnlyAfterDefenseAndDisarmsOnCompletion(t *testing.T) {
	t.Parallel()
	scene, err := destinationPackageScene("last-array", 72)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "last-array", Selection: lastArraySelection,
		Role: SelectedAccountPrimaryStream, Definition: lastArrayDefinition().Global}
	if err := lastArraySpec().adapter().InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{lastArrayMission, 29, 23}
	if state, ok := core.MissionAuthority[key].(TriggerInitialState); !ok || state.Enabled {
		t.Fatal("cold Array consumed return approach before defense", state)
	}
	for _, phase := range []string{"station", "terminal", "wave_1", "wave_2", "wave_3", "finish", "finished"} {
		commands, err := lastArrayPopulation(phase)
		if err != nil {
			t.Fatal(err)
		}
		for range 2 {
			records := missionPolicyRecords(t, core, commands)
			state, ok := core.MissionAuthority[key].(TriggerInitialState)
			if !ok || state.Enabled != (phase == "finish") || records[key].Bits != 35 {
				t.Fatal("phase did not publish the typed return-trigger gate", phase, state, records[key])
			}
			if phase != "finish" {
				continue
			}
			for _, command := range commands {
				if tokens := command.PlayerTokens; tokens != nil && len(*tokens) != 0 {
					t.Fatal("return approach requires an invented second interaction token", command)
				}
				if object, ok := command.State.(ObjectInitialState); ok && object.Enabled {
					t.Fatal("return phase enabled another Ghost deployment", command)
				}
			}
		}
	}
}
