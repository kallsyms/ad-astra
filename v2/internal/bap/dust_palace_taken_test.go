package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestDustPalaceTakenUsesOwnProjectionAndCheckpointSelection(t *testing.T) {
	t.Parallel()
	policy := dustPalaceTakenPolicy()
	spec := policy.spec()
	if _, err := spec.resolve(); err != nil {
		t.Fatal(err)
	}
	for _, capability := range spec.Definition().Commands {
		if capability.Type != "objective.activate" && capability.Type != "encounter.activate" {
			continue
		}
		for _, name := range capability.Names {
			if projectAuthoredStrikeCommonCapability(t, spec, capability.Type, name) {
				continue
			}
			commands, err := policy.effects(game.Command{Type: capability.Type, Objective: name}, nil)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			for _, command := range commands {
				if _, err := command.sensorKey(policy.Catalog); err != nil {
					t.Fatalf("%s/%s: %v", name, command.Name, err)
				}
				if command.PlayerTokens == nil && command.DeviceTargets == nil {
					if _, err := command.State.record(false); err != nil {
						t.Fatalf("%s/%s: %v", name, command.Name, err)
					}
				}
			}
		}
	}
	for node, level := range map[int16]uint8{75: 42, 295: 36, 323: 41} {
		definition := dustPalaceTakenDefinition(node, level)
		if definition.Catalog != "dust-palace-taken" || definition.MissionLevel != level ||
			definition.Global.PrimaryChecksum != 0xe268b60d {
			t.Fatal("com01 borrowed the original definition", node, definition)
		}
		for name := range definition.Checkpoints.Scenes {
			if _, err := definition.Checkpoints.Generate(name); err != nil {
				t.Fatalf("node %d/%s: %v", node, name, err)
			}
			core := &selectedAccountCore{Catalog: policy.Catalog,
				Selection: installedStrikeActivities[node].Selection,
				Role:      SelectedAccountPrimaryStream, Definition: definition.Global}
			if err := definition.Checkpoints.Reset(core, name); err != nil {
				t.Fatal(err)
			}
			if core.Selection != installedStrikeActivities[node].Selection {
				t.Fatal("checkpoint lost exact com01 node", node, core.Selection)
			}
		}
	}
}

func TestDustPalaceTakenBindingsMatchIndependentInstalledContract(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261008-dust-palace/taken-encounter-contracts.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Scenario    string `json:"scenario"`
		Controllers []struct {
			Name, Key   string
			Variant     int
			Index       int
			ObjectToken string `json:"object_token"`
			AI          *struct {
				Policies []struct{ Row, Selector int32 }
			}
		}
		Squads []struct {
			Key, Name string
			Members   []struct {
				NameHash string `json:"name_hash"`
			}
		}
		Identities []struct {
			Squad      string
			SquadIndex int `json:"squad_index"`
			Identities []struct {
				Member     string
				Combatants []string
			}
		} `json:"fixed_identities"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Scenario != "80d0020a" {
		t.Fatal("fixture selected another scenario")
	}
	policy := dustPalaceTakenPolicy()
	for _, encounter := range policy.Encounters {
		for _, group := range encounter.Groups {
			matchedRoute, matchedCategories := false, false
			for _, controller := range fixture.Controllers {
				if controller.Key != fmt.Sprintf("%08x", encounter.Registry) || controller.Name != encounter.Objective || controller.AI == nil {
					continue
				}
				for _, route := range controller.AI.Policies {
					matchedRoute = matchedRoute || route.Row == group.Attachment && route.Selector == group.Selector
				}
			}
			for _, squad := range fixture.Squads {
				if squad.Key == fmt.Sprintf("%08x", encounter.Registry) && squad.Name == group.Name {
					matchedCategories = len(squad.Members) == len(group.Counts)
				}
			}
			if !matchedRoute || !matchedCategories {
				t.Fatal("population borrowed a route or category layout", group.Name, matchedRoute, matchedCategories)
			}
		}
	}
	for _, console := range policy.Consoles {
		filter, token := false, false
		for _, controller := range fixture.Controllers {
			if controller.Key != fmt.Sprintf("%08x", console.Registry) {
				continue
			}
			filter = filter || controller.Name == console.Filter && controller.Variant == 33 && controller.Index == console.FilterIndex
			token = token || controller.Name == console.Object && controller.Variant == 4 && controller.ObjectToken == fmt.Sprintf("%08x", console.Token)
		}
		if !filter || !token {
			t.Fatal("console borrowed an original filter or token", console.Object, filter, token)
		}
	}
	for _, boss := range policy.Flayers {
		matched := false
		for _, row := range fixture.Identities {
			if row.Squad != boss.Squad || row.SquadIndex != boss.SquadIndex {
				continue
			}
			for _, identity := range row.Identities {
				for _, combatant := range identity.Combatants {
					matched = matched || identity.Member == fmt.Sprintf("%08x", boss.Member) && combatant == fmt.Sprintf("%08x", boss.Combatant)
				}
			}
		}
		if !matched {
			t.Fatal("fixed Flayer has no installed identity join", boss.ID)
		}
	}
}

func TestDustPalaceTakenBossesDoNotCreateDynamicDuplicates(t *testing.T) {
	t.Parallel()
	commands, err := dustPalaceTakenPolicy().bosses()
	if err != nil {
		t.Fatal(err)
	}
	actors, squads := 0, 0
	for _, command := range commands {
		if command.Registry != dustTakenCortex {
			t.Fatal("boss borrowed the original registry", command)
		}
		switch state := command.State.(type) {
		case ActorSensorState:
			actors++
			if !state.Enabled {
				t.Fatal("fixed Flayer was disabled", command)
			}
		case SquadSensorState:
			squads++
			if state.DesiredMemberCounts == nil || len(*state.DesiredMemberCounts) != 1 ||
				(*state.DesiredMemberCounts)[0] != 0 {
				t.Fatal("fixed Flayer requested dynamic duplicates", command)
			}
		}
	}
	if actors != 3 || squads != 3 {
		t.Fatal("three distinct Flayer authorities required", actors, squads)
	}
}
