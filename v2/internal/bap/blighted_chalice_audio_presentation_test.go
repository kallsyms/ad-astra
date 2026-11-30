package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestBlightedChaliceAudioScopeAndProductionProjection(t *testing.T) {
	for _, node := range []int16{87, 327, 335, 336} {
		definition := activityDefinitions[installedStrikeActivities[node].Selection]
		grants := map[string]bool{}
		for _, capability := range definition.Adapter.Definition().Commands {
			if capability.Type == "encounter.activate" {
				for _, name := range capability.Names {
					grants[name] = true
				}
			}
		}
		for _, cue := range []string{"hunt", "blight-warning"} {
			if grants["presentation/"+cue] != (node == 335) {
				t.Fatalf("node%d borrowed or lost the ordinary335 %s producer", node, cue)
			}
		}
	}
	for cue, want := range map[string]StorySensorKey{
		"hunt":           {0x0234f6c3, 5, 7},
		"blight-warning": {0x0234f6c3, 5, 6},
	} {
		// These fields are independently retained in the package-derived shared
		// source fixture. Exercise the serving effect producer and wire encoder.
		commands, err := blightedChaliceEffects(game.Command{
			Type: "encounter.activate", Objective: "presentation/" + cue,
		}, nil)
		if err != nil || len(commands) != 1 {
			t.Fatal(cue, commands, err)
		}
		key, err := commands[0].sensorKey("blighted-chalice")
		if err != nil || key != want {
			t.Fatal(cue, key, err)
		}
		state, ok := commands[0].State.(SequenceSensorState)
		if !ok || state.Marker != 0 || len(state.Arguments) != 0 {
			t.Fatal("authored native speech graph must start without an invented mask", cue, state)
		}
		if _, err := state.record(false); err != nil {
			t.Fatal(cue, err)
		}
	}
}
