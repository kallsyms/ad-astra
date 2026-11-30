package bap

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestWarmindAmplifierEitherOrderAndRetry(t *testing.T) {
	t.Parallel()
	for _, first := range []string{"ship", "coast"} {
		t.Run(first, func(t *testing.T) {
			second := "ship"
			if first == second {
				second = "coast"
			}
			progress := map[string]any{}
			for step, terminal := range []string{first, second, first} {
				progress["amplifier_"+terminal] = true
				commands, err := warmindAmplifierCommands(game.Command{Type: "objective.activate", Objective: "warmind_amplifier_" + terminal}, map[string]any{"amplifiers": progress})
				if err != nil {
					t.Fatal(err)
				}
				foundObjective, foundTokens := false, false
				for _, command := range commands {
					if objective, ok := command.State.(PlayerObjectiveState); ok {
						foundObjective = true
						count := int32(2)
						if step == 0 {
							count = 1
						}
						if objective.Completed == nil || *objective.Completed != count {
							t.Fatal("counter does not reflect owned progress")
						}
						if step == 0 {
							target := int16(warmindAmplifierCoastTarget)
							if first == "coast" {
								target = warmindAmplifierShipTarget
							}
							if objective.Waypoints == nil || objective.Waypoints[0].Target.Index != target {
								t.Fatal("remaining marker follows historical order")
							}
						} else if objective.Waypoints == nil || objective.Waypoints[0].MapBubble != -1 {
							t.Fatal("completion or retry restored an unfinished marker")
						}
					}
					if command.PlayerTokens != nil {
						foundTokens = true
						if step != 0 {
							if len(*command.PlayerTokens) != 0 {
								t.Fatal("completed interaction token restored")
							}
							continue
						}
						token := warmindAmplifierCoastToken
						if first == "coast" {
							token = warmindAmplifierShipToken
						}
						if len(*command.PlayerTokens) != 1 || (*command.PlayerTokens)[0] != token {
							t.Fatal("remaining interaction token follows historical order")
						}
					}
				}
				if !foundObjective || !foundTokens {
					t.Fatal("progress did not update marker and interaction state")
				}
			}
		})
	}
	for _, state := range []map[string]any{nil, {"amplifiers": map[string]any{}}, {"amplifiers": map[string]any{"amplifier_ship": "true"}}} {
		if _, err := warmindAmplifierCommands(game.Command{Type: "objective.activate", Objective: "warmind_amplifier_ship"}, state); err == nil {
			t.Fatal("unowned progress accepted")
		}
	}
}
