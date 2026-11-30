package bap

import (
	"fmt"
	"testing"
)

func TestWintersRunTerminalUsesAuthoredInteractionFilter(t *testing.T) {
	t.Parallel()
	for _, variant := range []struct {
		catalog    string
		registry   uint32
		terminal   func(bool) storySensorCommand
		population func(string) ([]storySensorCommand, error)
	}{
		{"winters-run", wintersDock, wintersRunTerminal, func(effect string) ([]storySensorCommand, error) {
			return wintersRunPopulation(effect, nil)
		}},
		{"winters-run-taken", wintersTakenDock, wintersRunTakenTerminal, func(effect string) ([]storySensorCommand, error) {
			return wintersRunTakenPopulation(effect, nil)
		}},
	} {
		t.Run(variant.catalog, func(t *testing.T) {
			scene, err := destinationPackageScene(variant.catalog, 48)
			if err != nil {
				t.Fatal(err)
			}
			filter, err := scene.sensorNamed(fmt.Sprintf("%08x", variant.registry), "pf_door_terminal._object_filter", 33)
			if err != nil {
				t.Fatal(err)
			}
			filterKey, err := filter.sensorKey()
			if err != nil {
				t.Fatal(err)
			}
			commands, err := variant.population("terminal")
			if err != nil {
				t.Fatal(err)
			}
			if len(commands) != 1 || commands[0].Name != "pf_door_terminal._object" {
				t.Fatal("earned terminal gate did not enable its authored object")
			}
			state, ok := commands[0].State.(ObjectInitialState)
			if !ok || !state.Enabled {
				t.Fatal("earned terminal gate lacks enabled object authority")
			}
			filters, ready := 0, false
			for _, argument := range state.Arguments {
				if argument.Filter != nil {
					filters++
					if argument.Filter.Field0 != 1 || argument.Filter.Reference == nil || *argument.Filter.Reference != filterKey {
						t.Fatal("terminal does not bind its native catalog interaction filter")
					}
				}
				if argument.Fields != nil && argument.Fields.Channel0Target == 1 {
					ready = true
				}
			}
			if filters != 1 || !ready {
				t.Fatal("terminal needs one interaction filter and native ready parameters")
			}
			if _, err := state.record(true); err != nil {
				t.Fatal(err)
			}
			disabled := variant.terminal(false).State.(ObjectInitialState)
			if disabled.Enabled || len(disabled.Arguments) != 0 {
				t.Fatal("unearned or consumed terminal retained interaction authority")
			}
		})
	}
}
