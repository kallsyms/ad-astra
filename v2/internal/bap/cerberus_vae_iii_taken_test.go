package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCerberusTakenProjectionAndSelectedCheckpoints(t *testing.T) {
	t.Parallel()
	spec := cerberusTakenSpec()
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
			commands, err := cerberusTakenEffects(game.Command{Type: capability.Type, Objective: name}, nil)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			for _, command := range commands {
				catalog := cerberusTakenCatalog
				if command.Role == 2 {
					catalog = "mars_world"
				}
				if _, err := command.sensorKey(catalog); err != nil {
					t.Fatalf("%s/%s: %v", name, command.Name, err)
				}
				if command.DeviceTargets == nil && command.PlayerTokens == nil {
					if _, err := command.State.record(false); err != nil {
						t.Fatalf("%s/%s: %v", name, command.Name, err)
					}
				}
			}
		}
	}
	for node, level := range map[int16]uint8{76: 42, 296: 36, 324: 41} {
		definition := cerberusVaeIIITakenDefinition(node, level)
		if definition.Catalog == cerberusVaeIIIDefinition().Catalog || definition.MissionLevel != level ||
			definition.Global.PrimaryChecksum != 0x8f6ce4fd {
			t.Fatal("Taken variant aliased the original package", node, definition)
		}
		for name := range definition.Checkpoints.Scenes {
			_, err := definition.Checkpoints.Generate(name)
			if err != nil {
				t.Fatalf("node%d/%s: %v", node, name, err)
			}
			core := &selectedAccountCore{Catalog: cerberusTakenCatalog, Selection: installedStrikeActivities[node].Selection,
				Role: SelectedAccountPrimaryStream, Definition: definition.Global}
			if err := definition.Checkpoints.Reset(core, name); err != nil {
				t.Fatal(err)
			}
			if core.Selection != installedStrikeActivities[node].Selection {
				t.Fatal("checkpoint lost exact selected activity", node, core.Selection)
			}
		}
	}
}

func TestCerberusTakenFixedActorsAndLureGates(t *testing.T) {
	t.Parallel()
	for _, actor := range cerberusTakenFixedActors {
		commands, err := cerberusTakenFixedCommands(actor)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if state, ok := command.State.(SquadSensorState); ok {
				if state.DesiredMemberCounts == nil || (*state.DesiredMemberCounts)[0] != 0 {
					t.Fatal("fixed actor also acquired dynamic population", actor.ID)
				}
			}
		}
	}
	for stage := 1; stage <= 3; stage++ {
		active := 0
		for _, command := range cerberusTakenLures(stage) {
			if state, ok := command.State.(TriggerInitialState); ok && state.Enabled {
				active++
				if command.Name != fmt.Sprintf("pt_lure_gatehouse_arena_%d", stage) {
					t.Fatal("future lure trigger enabled before its stage", command)
				}
			}
		}
		if active != 1 {
			t.Fatal("lure stage must admit exactly one owned trigger", stage, active)
		}
	}
}

func TestCerberusTakenBindingsAgainstVerifiedPackageContracts(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../../testdata/research/ps3/analysis/20261008-cerberus-vae-iii/taken-encounter-contracts.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Scenario    string `json:"scenario"`
		Controllers []struct {
			Name     string `json:"name"`
			Registry string `json:"key"`
			Family   int    `json:"variant"`
			Index    int    `json:"index"`
			AI       *struct {
				Selectors []string `json:"selectors"`
				Policies  []struct {
					Row      int32 `json:"row"`
					Selector int32 `json:"selector"`
				} `json:"policies"`
			} `json:"ai"`
		} `json:"controllers"`
		Identities []struct {
			Squad      string `json:"squad"`
			Index      int    `json:"squad_index"`
			Candidates []struct {
				Member string `json:"name_hash"`
				Tiers  [][]struct {
					Combatant string `json:"name_hash"`
				} `json:"tiers"`
			} `json:"candidate_placements"`
		} `json:"identity_contracts"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Scenario != "80d00228" {
		t.Fatal("fixture selected another installed scenario")
	}
	for _, encounters := range cerberusTakenPopulations() {
		for _, encounter := range encounters {
			for _, group := range encounter.Groups {
				found := false
				for _, controller := range fixture.Controllers {
					if controller.Family != 3 || controller.Registry != fmt.Sprintf("%08x", encounter.Registry) ||
						controller.Name != encounter.Objective || controller.AI == nil {
						continue
					}
					for _, policy := range controller.AI.Policies {
						if policy.Selector == group.Selector && policy.Row == group.Attachment &&
							int(group.Selector) < len(controller.AI.Selectors) {
							found = true
						}
					}
				}
				if !found {
					t.Fatal("squad route has no authored com01 selector/policy join", group.Name)
				}
			}
		}
	}
	for _, actor := range cerberusTakenFixedActors {
		found := false
		for _, identity := range fixture.Identities {
			if identity.Squad != actor.Squad || identity.Index != actor.SquadIndex {
				continue
			}
			for _, candidate := range identity.Candidates {
				if candidate.Member != fmt.Sprintf("%08x", actor.Member) {
					continue
				}
				for _, tier := range candidate.Tiers {
					for _, placement := range tier {
						if placement.Combatant == fmt.Sprintf("%08x", actor.Combatant) {
							found = true
						}
					}
				}
			}
		}
		if !found {
			t.Fatal("fixed actor borrowed an original member/incident identity", actor.ID)
		}
	}
}
