package bap

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func wintersLateSupportState() map[string]any {
	return map[string]any{"scene": "arena", "phase": "aksor", "reinforcements": float64(2)}
}

func TestWintersLateSnipersMatchOrdinarySourceAndRetainedClear(t *testing.T) {
	blob, err := os.ReadFile("testdata/winters-late-sniper-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Scenario string
		Squads   []struct {
			Name    string
			Index   int
			Members []publicSquadMember
		}
		Policies []struct {
			Selector int32
			Row      int32
			Areas    []string `json:"firing_area_sets"`
		}
	}
	if err := json.Unmarshal(blob, &source); err != nil || source.Scenario != "80fe00e1" || len(source.Squads) != 2 {
		t.Fatal("ordinary source fixture is incomplete or belongs to Taken Winter", err)
	}
	scene, err := destinationPackageScene("winters-run", 176)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "winters-run", Role: SelectedAccountPrimaryStream}
	if err := wintersRunSpec().adapter().InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	state := wintersLateSupportState()
	commands, err := wintersRunPopulation("boss_adds_2", state)
	if err != nil {
		t.Fatal(err)
	}
	matched := 0
	for _, command := range commands {
		for _, squad := range source.Squads {
			if command.Name != squad.Name {
				continue
			}
			matched++
			key, err := command.sensorKey("winters-run")
			if err != nil || key != (StorySensorKey{wintersArena, 1, squad.Index}) {
				t.Fatal("late sniper has another scenario's identity", key, err)
			}
			members, err := missionSquadMembers("winters-run", scene, wintersArena, command.Name)
			if err != nil || !reflect.DeepEqual(members, squad.Members) || len(members) != 1 ||
				!reflect.DeepEqual(members[0].Alternatives[0], []string{"80ff5963"}) ||
				!reflect.DeepEqual(members[0].Alternatives[1], []string{"80fe7a22"}) {
				t.Fatal("ordinary and Major sniper alternatives were conflated", command.Name, err)
			}
			demand := command.State.(SquadSensorState)
			routed := false
			for _, policy := range source.Policies {
				if *demand.Unknown68 == policy.Selector && *demand.ObjectiveAttachment == policy.Row && len(policy.Areas) == 1 {
					routed = true
				}
			}
			if !routed || demand.AIObjective == nil || *demand.AIObjective != (SensorReference{wintersArena, 3, 0}) ||
				demand.MemberSelection == nil || demand.MemberSelection.CandidateSet != 0 ||
				!reflect.DeepEqual(*demand.DesiredMemberCounts, []int16{1}) {
				t.Fatal("late sniper lost its authored route or finite normal-tier policy")
			}
			if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, 1); err != nil {
				t.Fatal(err)
			}
		}
	}
	if matched != 2 {
		t.Fatal("ordinary late round omitted the source sniper pair")
	}
	if _, err := core.destinationSensorSnapshot(176, true); err != nil {
		t.Fatal(err)
	}
	left := StorySensorKey{wintersArena, 1, 10}
	generation := *core.MissionAuthority[left].(SquadSensorState).Generation
	state["squads"] = map[string]any{"arena:sq_ledge_sniper01": map[string]any{"cleared": true}}
	commands, err = wintersRunPopulation("boss_adds_2", state)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if command.Name != "sq_ledge_sniper01" {
			continue
		}
		if command.Restart {
			t.Fatal("restoring a cleared sniper restarted its generation")
		}
		if _, _, err := core.applyMissionSensorCommand(left, command.State, command.Restart, 2); err != nil {
			t.Fatal(err)
		}
	}
	cleared := core.MissionAuthority[left].(SquadSensorState)
	if *cleared.Generation != generation || !reflect.DeepEqual(*cleared.DesiredMemberCounts, []int16{0}) {
		t.Fatal("cleared restore retained positive sniper demand", cleared)
	}
	for _, effect := range []string{"arena_clear", "finished"} {
		commands, err := wintersRunPopulation(effect, nil)
		if err != nil {
			t.Fatal(err)
		}
		retired := 0
		for _, command := range commands {
			if command.Name == "sq_ledge_sniper01" || command.Name == "sq_ledge_sniper02" {
				retired++
				if !reflect.DeepEqual(*command.State.(SquadSensorState).DesiredMemberCounts, []int16{0}) {
					t.Fatal("reset or completion kept sniper demand active", effect)
				}
			}
		}
		if retired != 2 {
			t.Fatal("reset or completion omitted a late sniper", effect)
		}
	}
}

func TestWintersLateSnipersRequireEarnedLateSupportAndRemainOptional(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, wintersRunDefinition(), wintersRunSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "dock"})
	trial.clear("dock:sq_fallen01", "dock:sq_fallen02", "dock:sq_vex01", "dock:sq_vex02")
	trial.send("strike.interaction", map[string]any{"name": "ghost_terminal"})
	trial.clear("dock:sq_wave01_minotaur", "dock:sq_wave01_goblins01", "dock:sq_wave01_goblins02")
	trial.clear("dock:sq_wave02_goblins01", "dock:sq_wave02_goblins02", "dock:sq_wave02_hobgoblins", "dock:sq_wave02_snipers")
	trial.clear("dock:sq_wave03_hydra", "dock:sq_wave03_harpies01", "dock:sq_wave03_harpies02")
	trial.send("strike.scene.ready", map[string]any{"id": "arena"})
	trial.clear("arena:sq_vex", "arena:sq_vex_snipers", "arena:sq_fallen_init")
	trial.clear("arena:sq_ledge01", "arena:sq_ledge02", "arena:sq_ledge03", "arena:sq_lower01")
	trial.send("strike.trigger", map[string]any{"name": "summon"})
	if trial.runtime.Snapshot().State["phase"] != "aksor" {
		t.Fatal("earned Aksor prefix did not reach the ordinary boss phase")
	}
	trial.clear("arena:sq_ledge_sniper01")
	if _, premature := trial.runtime.Snapshot().State["squads"].(map[string]any)["arena:sq_ledge_sniper01"]; premature {
		t.Fatal("future late sniper clear was accepted before its support round")
	}
	for _, effect := range []string{"arena_clear", "aksor", "boss_adds_1"} {
		commands, err := wintersRunPopulation(effect, trial.runtime.Snapshot().State)
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			if command.Name == "sq_ledge_sniper01" || command.Name == "sq_ledge_sniper02" {
				if counts := command.State.(SquadSensorState).DesiredMemberCounts; counts != nil && (*counts)[0] > 0 {
					t.Fatal("early boss stage admitted late snipers", effect)
				}
			}
		}
	}
	// A single coarse native sample may cross both reconstructed thresholds.
	trial.send("strike.actor", map[string]any{"name": "aksor", "generation": 2, "authorityGeneration": 2, "bodyVitality": 5})
	trial.send("strike.actor", map[string]any{"name": "aksor", "generation": 2, "authorityGeneration": 2, "bodyVitality": 5})
	counts := map[string]int{}
	for _, command := range trial.runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" {
			counts[command.Objective]++
		}
	}
	if counts["boss_adds_1"] != 1 || counts["boss_adds_2"] != 1 {
		t.Fatal("skipped or duplicate health sample lost/duplicated a support round", counts)
	}
	trial.send("strike.observation.restarted", nil)
	if trial.runtime.Snapshot().State["reinforcements"] != float64(2) {
		t.Fatal("reconnect rerolled the late support round")
	}
	// Existing fixed-boss terminal policy completes with both optional snipers alive.
	trial.send("strike.actor.killed", map[string]any{"name": "aksor", "authorityGeneration": 2, "killed": true})
	if trial.runtime.Snapshot().State["completed"] != true {
		t.Fatal("late snipers became a mandatory completion gate")
	}
	if _, err := wintersRunSpec().Effects(game.Command{Type: "encounter.activate", Objective: "finished"}, trial.runtime.Snapshot().State); err != nil {
		t.Fatal(err)
	}
}
