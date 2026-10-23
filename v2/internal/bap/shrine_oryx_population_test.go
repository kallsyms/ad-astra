package bap

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func shrineOryxPositiveMinions(commands []storySensorCommand) []string {
	var names []string
	for _, command := range commands {
		state, ok := command.State.(SquadSensorState)
		if !ok || state.DesiredMemberCounts == nil {
			continue
		}
		for _, count := range *state.DesiredMemberCounts {
			if count > 0 {
				names = append(names, command.Name)
				break
			}
		}
	}
	return names
}

func TestShrineOryxOrdinaryMinionStagesDoNotPublishFutureReinforcements(t *testing.T) {
	for _, test := range []struct {
		stage float64
		want  []string
	}{
		{0, []string{"sq_minions_a_trooper_a", "sq_minions_a_thrall_a"}},
		{1, []string{"sq_minions_a_trooper_a", "sq_minions_a_thrall_a", "sq_minions_b_trooper_a", "sq_minions_b_wizard_a"}},
		{2, []string{"sq_minions_a_trooper_a", "sq_minions_a_thrall_a", "sq_minions_b_trooper_a", "sq_minions_b_wizard_a", "sq_minions_c_trooper_a", "sq_minions_c_knight_a"}},
	} {
		state := map[string]any{"scene": "shrine", "phase": "kill-sardok", "ghostDeployed": true,
			"reinforcements": test.stage}
		commands, err := shrineOryxEffects(game.Command{Type: "encounter.activate", Objective: "sardok"}, state)
		if err != nil || !reflect.DeepEqual(shrineOryxPositiveMinions(commands), test.want) {
			t.Fatal("boss restoration published the wrong earned stage", test.stage, commands, err)
		}
	}
	for _, changes := range []map[string]any{
		{"scene": "gatehouse"}, {"phase": "weaken-shrine"}, {"ghostDeployed": false},
		{"sardokDefeated": true}, {"reinforcements": float64(0)},
	} {
		state := map[string]any{"scene": "shrine", "phase": "kill-sardok", "ghostDeployed": true,
			"reinforcements": float64(1)}
		for key, value := range changes {
			state[key] = value
		}
		commands, err := shrineOryxEffects(game.Command{Type: "encounter.activate", Objective: "reinforcements-1"}, state)
		if err != nil || len(shrineOryxPositiveMinions(commands)) != 0 {
			t.Fatal("unearned reinforcement projection", changes, commands, err)
		}
	}
}

func TestShrineOryxMinionRestorePreservesClearsAndRetiresAtCore(t *testing.T) {
	state := map[string]any{"reinforcements": float64(2),
		"clearedGroups": map[string]any{"sq_minions_b_trooper_a": true}}
	commands, err := shrineOryxEffects(game.Command{Type: "encounter.activate", Objective: "sardok"}, state)
	if err != nil || !reflect.DeepEqual(shrineOryxPositiveMinions(commands),
		[]string{"sq_minions_a_trooper_a", "sq_minions_a_thrall_a", "sq_minions_b_wizard_a", "sq_minions_c_trooper_a", "sq_minions_c_knight_a"}) {
		t.Fatal("cleared optional troops were replenished", commands, err)
	}
	for _, legacy := range []bool{false, true} {
		state["legacyMinionsUnobserved"] = legacy
		id := "core"
		if legacy {
			id = "sardok"
		}
		commands, err := shrineOryxEffects(game.Command{Type: "encounter.activate", Objective: id}, state)
		if err != nil || len(shrineOryxPositiveMinions(commands)) != 0 {
			t.Fatal("terminal/unknown legacy minions were recreated", legacy, commands, err)
		}
	}
	resolved, err := shrineOryxSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"sq_minions_a_trooper_a", "sq_minions_a_thrall_a", "sq_minions_b_trooper_a", "sq_minions_b_wizard_a", "sq_minions_c_trooper_a", "sq_minions_c_knight_a"} {
		found := false
		for _, binding := range resolved[72].bindings {
			found = found || binding.ID == name && binding.Family == 1
		}
		if !found {
			t.Fatal("actual optional clear input lacks its source-bound adapter route", name)
		}
	}
}
