package bap

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestNexusTraversalUsesIndependentSourceRoutesAndCategories(t *testing.T) {
	blob, err := os.ReadFile("../../../captures/ps3/analysis/20261016-nexus-traversal/source-contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Controllers []struct {
			Key     string `json:"key"`
			Name    string `json:"name"`
			Index   int    `json:"index"`
			Variant int    `json:"variant"`
			Map     int32  `json:"map_bubble"`
			AI      struct {
				Policies []struct {
					Row      int32    `json:"row"`
					Selector int32    `json:"selector"`
					Areas    []string `json:"firing_area_sets"`
				} `json:"policies"`
			} `json:"ai"`
			Members []struct {
				Name  string `json:"name_hash"`
				Tiers [][]struct {
					Placement struct {
						Template string `json:"template"`
					} `json:"placement"`
				} `json:"tiers"`
			} `json:"candidate_members"`
		} `json:"controllers"`
	}
	if err := json.Unmarshal(blob, &source); err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, effect := range []string{"nexus_engineering_clear", "nexus_guards"} {
		commands, err := nexusPopulation(effect)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if command.Family != 1 || command.Registry != nexusUpperRegistry && command.Registry != nexusEntranceRegistry {
				continue
			}
			key, err := command.sensorKey("nexus")
			if err != nil {
				t.Fatal(err)
			}
			state := command.State.(SquadSensorState)
			if !command.Restart || state.MemberSelection == nil || state.MemberSelection.CandidateSet != 0 || state.DesiredMemberCounts == nil {
				t.Fatal("ordinary traversal must have finite tier-zero cohort authority", command)
			}
			found := false
			for _, controller := range source.Controllers {
				if controller.Variant != 1 || controller.Name != command.Name || controller.Index != key.Index {
					continue
				}
				found = true
				scene, err := destinationPackageScene("nexus", controller.Map*8)
				if err != nil {
					t.Fatal(err)
				}
				members, err := missionSquadMembers("nexus", scene, command.Registry, command.Name)
				if err != nil {
					t.Fatal(err)
				}
				if len(members) != len(controller.Members) || len(*state.DesiredMemberCounts) != len(members) {
					t.Fatal("source category width differs", command.Name)
				}
				for index, member := range members {
					var alternatives [3][]string
					for tier, candidates := range controller.Members[index].Tiers {
						for _, candidate := range candidates {
							alternatives[tier] = append(alternatives[tier], candidate.Placement.Template)
						}
					}
					if member.NameHash != controller.Members[index].Name || !reflect.DeepEqual(member.Alternatives, alternatives) {
						t.Fatal("mission candidates differ from independently extracted source", command.Name)
					}
				}
				routed := false
				for _, objective := range source.Controllers {
					if objective.Variant != 3 || objective.Key != controller.Key || state.AIObjective == nil || int(state.AIObjective.Index) != objective.Index {
						continue
					}
					for _, policy := range objective.AI.Policies {
						if *state.Unknown68 == policy.Selector && *state.ObjectiveAttachment == policy.Row && len(policy.Areas) > 0 {
							routed = true
						}
					}
				}
				if !routed {
					t.Fatal("traversal has no authored scoped AI route", command.Name)
				}
			}
			if !found {
				t.Fatal("positive traversal demand has no source controller", command.Name)
			}
			seen++
		}
	}
	if seen != 9 {
		t.Fatalf("source-supported upper/cave controllers: got %d, want 9", seen)
	}
}

func TestNexusTraversalClearSurvivesReloadAndCompletionRetiresCave(t *testing.T) {
	cleared := map[string]any{"optional:sq_floor2_fallen05": true, "optional:sq_ruins_ledge01": true}
	for _, effect := range []string{"nexus_engineering_clear", "nexus_guards"} {
		commands, err := nexusEffects(game.Command{Type: "encounter.activate", Objective: effect}, map[string]any{"clearedApproachGroups": cleared})
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if command.Family != 1 || command.Registry != nexusUpperRegistry && command.Registry != nexusEntranceRegistry {
				continue
			}
			state := command.State.(SquadSensorState)
			for _, count := range *state.DesiredMemberCounts {
				if (cleared["optional:"+command.Name] == true) != (count == 0) {
					t.Fatal("reload resurrected cleared traversal or removed an unfinished cohort", command.Name)
				}
			}
		}
	}
	commands, err := nexusPopulation("nexus_finished")
	if err != nil {
		t.Fatal(err)
	}
	retired := 0
	for _, command := range commands {
		if command.Registry != nexusEntranceRegistry || command.Family != 1 {
			continue
		}
		state := command.State.(SquadSensorState)
		if !command.Restart || state.DesiredMemberCounts == nil || (*state.DesiredMemberCounts)[0] != 0 {
			t.Fatal("completion left optional cave demand alive", command.Name)
		}
		retired++
	}
	if retired != 4 {
		t.Fatal("completion did not retire the source cave cohorts", retired)
	}
}

func TestNexusTraversalRemainsScopedToInstalledNexusAliases(t *testing.T) {
	for selection, definition := range activityDefinitions {
		gameDefinition, exists := definition.gameDefinition()
		if !exists {
			continue
		}
		hasUpper := false
		for _, capability := range gameDefinition.Commands {
			for _, name := range capability.Names {
				if capability.Type == "encounter.activate" && name == "nexus_engineering_clear" {
					hasUpper = true
				}
			}
		}
		if definition.Catalog != "nexus" {
			if hasUpper {
				t.Fatal("foreign or alternate population script gained Nexus traversal", definition.Kind, selection)
			}
			continue
		}
		if !hasUpper || definition.Mission == nil || definition.Mission.inventorySpec == nil {
			t.Fatal("installed Nexus alias lost its traversal adapter", selection)
		}
		node := definition.Global.ActivityIndex
		if node != 306 && node != 85 && node != 315 {
			t.Fatal("unqualified Nexus mode gained traversal policy", node)
		}
		spec := definition.Mission.inventorySpec
		for _, sceneIndex := range []int32{nexusEngineeringScene, nexusRuinsScene} {
			scene, err := destinationPackageScene(definition.Catalog, sceneIndex)
			if err != nil {
				t.Fatal(err)
			}
			annotations, _, err := spec.Initialize(scene)
			if err != nil {
				t.Fatal(err)
			}
			registry := "97438d09"
			if sceneIndex == nexusRuinsScene {
				registry = "9cf47ad5"
			}
			initialized := false
			for _, annotation := range annotations {
				if annotation.Registry == registry && annotation.Family == 3 && annotation.State.AIObjective != nil {
					initialized = true
				}
			}
			if !initialized {
				t.Fatal("cold Nexus scene omitted traversal AI initialization", node, sceneIndex)
			}
		}
	}
}
