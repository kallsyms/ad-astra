package bap

import (
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func sunlessAsylumGuardState() map[string]any {
	return map[string]any{"scene": "asylum", "phase": "runes", "fountsComplete": true}
}

func TestSunlessAsylumGuardsUseIndependentNormalWizardSource(t *testing.T) {
	blob, err := os.ReadFile("testdata/sunless-asylum-wizard-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Controllers []struct {
			Name       string
			Key        string
			Variant    int
			Index      int
			Categories []struct {
				NameHash string `json:"name_hash"`
				Tiers    [][]struct{ Template string }
			}
			Policies []struct {
				Row      int32
				Selector int32
				NameHash string   `json:"name_hash"`
				Areas    []string `json:"firing_area_sets"`
			}
		}
	}
	if err := json.Unmarshal(blob, &source); err != nil {
		t.Fatal(err)
	}
	commands, err := sunlessCellPopulation("asylum_guards", sunlessAsylumGuardState())
	if err != nil || len(commands) != 2 {
		t.Fatalf("battery guards: %d commands, %v", len(commands), err)
	}
	for _, command := range commands {
		key, err := command.sensorKey("sunless-cell")
		if err != nil {
			t.Fatal(err)
		}
		state := command.State.(SquadSensorState)
		found, routed := false, false
		for _, controller := range source.Controllers {
			if controller.Variant == 3 && state.AIObjective != nil && int(state.AIObjective.Index) == controller.Index {
				for _, policy := range controller.Policies {
					if *state.Unknown68 == policy.Selector && *state.ObjectiveAttachment == policy.Row && len(policy.Areas) != 0 {
						routed = true
					}
				}
			}
			if controller.Variant != 1 || controller.Name != command.Name || controller.Index != key.Index {
				continue
			}
			found = true
			scene, err := destinationPackageScene("sunless-cell", 136)
			if err != nil {
				t.Fatal(err)
			}
			members, err := missionSquadMembers("sunless-cell", scene, sunlessAsylum, command.Name)
			if err != nil || len(members) != len(controller.Categories) {
				t.Fatal("source category width differs", err)
			}
			for index, category := range controller.Categories {
				if members[index].NameHash != category.NameHash {
					t.Fatal("source member category differs", command.Name)
				}
				for tier, candidates := range category.Tiers {
					var templates []string
					for _, candidate := range candidates {
						if candidate.Template != "81284a55" {
							t.Fatal("battery guard selected a non-normal Wizard", candidate.Template)
						}
						templates = append(templates, candidate.Template)
					}
					if !reflect.DeepEqual(members[index].Alternatives[tier], templates) {
						t.Fatal("candidate tiers differ from independent source", command.Name)
					}
				}
			}
		}
		if !found || !routed || !command.Restart || state.MemberSelection == nil || state.MemberSelection.CandidateSet != 0 ||
			state.DesiredMemberCounts == nil || !reflect.DeepEqual(*state.DesiredMemberCounts, []int16{1, 0}) {
			t.Fatal("guard lost its scoped route, normal tier or finite one-Wizard policy", command.Name)
		}
	}
}

func TestSunlessAsylumGuardAdmissionAndSnapshot(t *testing.T) {
	for _, mutation := range []map[string]any{
		{"scene": "founts"}, {"fountsComplete": false}, {"phase": "approach"},
		{"completed": true}, {"interrupted": true},
	} {
		state := sunlessAsylumGuardState()
		maps.Copy(state, mutation)
		commands, err := sunlessCellPopulation("asylum_guards", state)
		if err != nil || len(commands) != 0 {
			t.Fatal("unearned or interrupted stage admitted battery guards", mutation, commands, err)
		}
	}
	for _, sword := range []bool{false, true} {
		spec := sunlessCellVariantSpec(sword)
		scene, err := destinationPackageScene("sunless-cell", 136)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: "sunless-cell", Role: SelectedAccountPrimaryStream}
		if err := spec.adapter().InitializeScene(core, scene); err != nil {
			t.Fatal(err)
		}
		for _, index := range []int{37, 38} {
			state, ok := core.MissionAuthority[StorySensorKey{sunlessAsylum, 1, index}].(SquadSensorState)
			if ok && state.DesiredMemberCounts != nil && (*state.DesiredMemberCounts)[0] > 0 {
				t.Fatal("cold Asylum constructor admitted unearned battery guards", index)
			}
		}
		if _, err := core.destinationSensorSnapshot(136, true); err != nil {
			t.Fatal("actual cold snapshot rejected unallocated battery guard records", err)
		}
		commands, err := spec.Effects(game.Command{Type: "encounter.activate", Objective: "asylum_guards"}, sunlessAsylumGuardState())
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			key, err := command.sensorKey("sunless-cell")
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, 1); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := core.destinationSensorSnapshot(136, true); err != nil {
			t.Fatal("actual cold/current snapshot rejected battery guard authority", err)
		}
		for _, index := range []int{37, 38} {
			state := core.MissionAuthority[StorySensorKey{sunlessAsylum, 1, index}].(SquadSensorState)
			if state.Generation == nil || *state.Generation == 0 || state.DesiredMemberCounts == nil ||
				!reflect.DeepEqual(*state.DesiredMemberCounts, []int16{1, 0}) {
				t.Fatal("admitted guard lost native generation or finite demand", index, state)
			}
		}
		// Reconnect/ordinary refresh can preserve old positive authority.
		// A durable clear must actively zero that state, not rely on a fresh
		// constructor's implicit zero defaults or an earlier outbox receipt.
		left := StorySensorKey{sunlessAsylum, 1, 37}
		generation := *core.MissionAuthority[left].(SquadSensorState).Generation
		if err := spec.adapter().InitializeScene(core, scene); err != nil {
			t.Fatal(err)
		}
		restored := sunlessAsylumGuardState()
		restored["asylumGuardClears"] = map[string]any{"sq_left_wizard": true}
		commands, err = spec.Effects(game.Command{Type: "encounter.activate", Objective: "asylum_guards"}, restored)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			key, err := command.sensorKey("sunless-cell")
			if err != nil {
				t.Fatal(err)
			}
			if key == left && command.Restart {
				t.Fatal("restoring a cleared guard restarted its retired generation")
			}
			if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, 2); err != nil {
				t.Fatal(err)
			}
		}
		cleared := core.MissionAuthority[left].(SquadSensorState)
		if *cleared.Generation != generation || !reflect.DeepEqual(*cleared.DesiredMemberCounts, []int16{0, 0}) {
			t.Fatal("retained positive authority survived a cleared guard restoration", cleared)
		}
	}
}

func TestSunlessAsylumGuardsRemainOptionalAcrossClearReentryAndRetry(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, sunlessCellDefinition(), sunlessCellSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "founts"})
	trial.clear("sq_left_wizard")
	if len(trial.runtime.Snapshot().State["asylumGuardClears"].(map[string]any)) != 0 {
		t.Fatal("future battery guard clear was accepted in Founts")
	}
	trial.clear("sq_wizard1", "sq_wizard2", "sq_anchor_wizard")
	trial.send("strike.scene.ready", map[string]any{"id": "asylum"})
	old := trial.runtime.Snapshot().State
	trial.send("strike.squad", map[string]any{"name": "sq_left_wizard", "generation": 3, "authorityGeneration": 4,
		"quota": []int{1, 0}, "consumedByTemplate": []int{1, 0}})
	if len(trial.runtime.Snapshot().State["asylumGuardClears"].(map[string]any)) != 0 {
		t.Fatal("mismatched native generation cleared a battery guard")
	}
	trial.clear("sq_left_wizard")
	trial.clear("sq_left_wizard")
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "founts"})
	trial.send("strike.scene.ready", map[string]any{"id": "asylum"})
	trial.send("strike.squad", map[string]any{"name": "sq_right_wizard", "epoch": old["sceneEpoch"],
		"observationEpoch": old["observationEpoch"], "generation": 4, "authorityGeneration": 4,
		"quota": []int{1, 0}, "consumedByTemplate": []int{1, 0}})
	state := trial.runtime.Snapshot().State
	commands, err := sunlessCellPopulation("asylum_guards", state)
	if err != nil || len(commands) != 2 || commands[0].Name != "sq_left_wizard" || commands[0].Restart ||
		!reflect.DeepEqual(*commands[0].State.(SquadSensorState).DesiredMemberCounts, []int16{0, 0}) ||
		commands[1].Name != "sq_right_wizard" || state["phase"] != "runes" {
		t.Fatal("reentry recreated a cleared guard or stale feedback cleared the live side", state, commands, err)
	}
	trial.death()
	trial.send("strike.checkpoint.retry", map[string]any{"scene": "asylum", "epoch": state["sceneEpoch"].(float64) + 1})
	state = trial.runtime.Snapshot().State
	commands, err = sunlessCellPopulation("asylum_guards", state)
	if err != nil || len(commands) != 2 || len(state["asylumGuardClears"].(map[string]any)) != 0 {
		t.Fatal("checkpoint retry failed to reset optional battery guards", state, commands, err)
	}
	// Neither guard has to die: both real interactions still admit defense.
	for _, name := range []string{"rune_left", "rune_right"} {
		trial.send("strike.object", map[string]any{"name": name, "generation": 3, "authorityGeneration": 3,
			"authorityInteractionRevision": 1, "authorityInteractionActive": false,
			"interactionRevision": 1, "interactionActive": true})
	}
	if trial.runtime.Snapshot().State["phase"] != "defense" {
		t.Fatal("optional battery guards became a required Rune gate")
	}
	retired, err := sunlessCellPopulation("finished", map[string]any{"completed": true})
	if err != nil {
		t.Fatal(err)
	}
	guardRetirements := 0
	for _, command := range retired {
		if command.Name == "sq_left_wizard" || command.Name == "sq_right_wizard" {
			guardRetirements++
			state := command.State.(SquadSensorState)
			if state.DesiredMemberCounts == nil || !reflect.DeepEqual(*state.DesiredMemberCounts, []int16{0, 0}) {
				t.Fatal("completion retained positive optional guard demand")
			}
		}
	}
	if guardRetirements != 2 {
		t.Fatal("completion did not retire both battery guards")
	}
}
