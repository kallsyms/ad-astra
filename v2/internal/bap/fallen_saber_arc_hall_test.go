package bap

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestFallenSaberArcHallUsesExploderSourceAndColdAdmission(t *testing.T) {
	t.Parallel()
	var source struct {
		Scenario string `json:"scenario"`
		Groups   []struct {
			Controller struct {
				Name  string
				Index int
			} `json:"controller"`
			Candidates publicSquadDefinition `json:"candidates"`
		} `json:"groups"`
		Objective struct {
			Index int
			AI    struct {
				Policies []struct{ Row, Selector int32 } `json:"policies"`
			} `json:"ai"`
		} `json:"objective"`
		Comparison publicSquadDefinition `json:"comparison_stage2"`
	}
	raw, err := os.ReadFile("testdata/fallen_saber_arc_hall_source.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	if source.Scenario != "80cb8512" || len(source.Groups) != 2 || len(source.Comparison.Members) != 1 {
		t.Fatal("independent arc-hall source lost its ordinary scope")
	}
	for _, group := range source.Groups {
		if len(group.Candidates.Members) != 1 || !slices.Equal(group.Candidates.Members[0].Alternatives[0], source.Comparison.Members[0].Alternatives[0]) {
			t.Fatal("arc-hall template differs from the independently authored Exploder population", group.Controller.Name)
		}
	}
	aliases := 0
	for node, installed := range installedStrikeActivities {
		if installed.Scenario != 0x80cb8512 {
			continue
		}
		definition, registered := activityDefinitions[installed.Selection]
		if !registered || definition.Catalog != "fallen-saber" {
			t.Fatal("missing installed alias", node)
		}
		aliases++
		scene, err := destinationPackageScene(definition.Catalog, 128)
		if err != nil {
			t.Fatal(err)
		}
		layout, err := destinationAdmissionLayout(scene)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: definition.Catalog, Selection: installed.Selection, Role: SelectedAccountPrimaryStream, Definition: definition.Global, Admission: &layout}
		if err := definition.Adapter.InitializeScene(core, scene); err != nil {
			t.Fatal(err)
		}
		if _, err := core.buildDestinationSensorSnapshot(128, true, true); err != nil {
			t.Fatal("cold bunker snapshot", err)
		}
		commands, err := fallenSaberEffects(game.Command{Type: "encounter.activate", Objective: "arc_hall"}, nil)
		if err != nil || len(commands) != len(source.Groups) {
			t.Fatal("arc-hall projection", err)
		}
		for _, group := range source.Groups {
			key := StorySensorKey{saberBunker, 1, group.Controller.Index}
			initial, present := core.MissionAuthority[key].(SquadSensorState)
			if present && initial.DesiredMemberCounts != nil && slices.ContainsFunc(*initial.DesiredMemberCounts, func(n int16) bool { return n > 0 }) {
				t.Fatal("cold constructor spawned pickup Exploders", node, key)
			}
			found := false
			for _, command := range commands {
				if command.Name != group.Controller.Name {
					continue
				}
				found = true
				actual, err := command.sensorKey(definition.Catalog)
				state := command.State.(SquadSensorState)
				validPolicy := false
				for _, policy := range source.Objective.AI.Policies {
					validPolicy = validPolicy || state.Unknown68 != nil && state.ObjectiveAttachment != nil && *state.Unknown68 == policy.Selector && *state.ObjectiveAttachment == policy.Row
				}
				if err != nil || actual != key || command.Restart || !command.ResumeAllocation || !validPolicy || state.MemberSelection.CandidateSet != 0 ||
					*state.AIObjective != (SensorReference{saberBunker, 3, int16(source.Objective.Index)}) || !slices.Equal(*state.DesiredMemberCounts, []int16{4}) {
					t.Fatal("pickup population lost its exact source or finite reconstruction", node, command)
				}
				if _, _, err := core.applyMissionSensorCommand(key, state, command.Restart, 1); err != nil {
					t.Fatal(err)
				}
			}
			if !found {
				t.Fatal("source cohort omitted", group.Controller.Name)
			}
		}
		if _, err := core.buildDestinationSensorSnapshot(128, false, false); err != nil {
			t.Fatal("active bunker snapshot", err)
		}
	}
	if aliases != 6 {
		t.Fatal("alias coverage incomplete", aliases)
	}
}

func TestFallenSaberArcHallRetainedClearAndDepositCancellation(t *testing.T) {
	t.Parallel()
	commands, err := fallenSaberEffects(game.Command{Type: "encounter.activate", Objective: "arc_hall"}, map[string]any{"arcHallCleared": map[string]any{"sq_mind_a_arc_hall": true}})
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		want := int16(4)
		if command.Name == "sq_mind_a_arc_hall" {
			want = 0
		}
		if !slices.Equal(*command.State.(SquadSensorState).DesiredMemberCounts, []int16{want}) {
			t.Fatal("reentry changed another cohort or resurrected an earned clear", command.Name)
		}
	}
	commands, err = fallenSaberEffects(game.Command{Type: "objective.complete", Objective: "carry"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	cancelled := 0
	for _, command := range commands {
		if command.Family != 1 {
			continue
		}
		cancelled++
		if command.Restart || !slices.Equal(*command.State.(SquadSensorState).DesiredMemberCounts, []int16{0}) {
			t.Fatal("deposit replaced a surviving Exploder lifetime", command.Name)
		}
	}
	if cancelled != 2 {
		t.Fatal("deposit failed to cancel both outstanding cohorts", cancelled)
	}
}
