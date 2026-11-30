package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestWillOfCrotaHillsideThrallsUseFixedSourceAndColdAliases(t *testing.T) {
	t.Parallel()
	var source struct {
		Scenario  string
		Objective struct {
			Index int
			AI    struct {
				Policies []struct {
					Row, Selector int32
					NameHash      string `json:"name_hash"`
				} `json:"policies"`
			} `json:"ai"`
		}
		Groups []struct {
			Squad struct {
				Key, Name     string
				Family, Index int
			}
			Candidates publicSquadDefinition
			Actor      struct {
				Key         string
				Index       int
				SquadKey    string `json:"squad_key"`
				SquadPacked string `json:"squad_packed"`
			}
		}
		Triggers []struct {
			Controller struct {
				Name  string
				Index int
			}
			Volume struct{ Minimum, Maximum [3]float32 }
		}
	}
	raw, err := os.ReadFile("testdata/will_of_crota_hillside_thralls_source.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	if source.Scenario != "80cb8120" || len(source.Groups) != 6 || len(source.Objective.AI.Policies) != 6 || len(source.Triggers) != 3 {
		t.Fatal("independent source fixture lost its installed scope")
	}
	// These authored volumes establish route order, not a safe teleport floor.
	if source.Triggers[0].Volume.Maximum[1] >= source.Triggers[1].Volume.Minimum[1] ||
		source.Triggers[1].Volume.Maximum[1] >= source.Triggers[2].Volume.Minimum[1] {
		t.Fatal("final hillside is not between first hill and final chamber")
	}
	resolved, err := willOfCrotaSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	trigger := source.Triggers[1].Controller
	if binding := resolved[80].bindings[StorySensorKey{willJovian, 29, trigger.Index}]; binding.ID != "final_hillside" || trigger.Name != "pt_final_hillside" {
		t.Fatal("new boundary is not the independently authored final-hillside trigger", binding)
	}
	commands, err := willOfCrotaEffects(game.Command{Type: "encounter.activate", Objective: "pursuit_thralls"}, nil)
	if err != nil || len(commands) != 12 {
		t.Fatal("fixed cohort projection", len(commands), err)
	}
	aliases := 0
	for node, installed := range installedStrikeActivities {
		if installed.Scenario != 0x80cb8120 {
			continue
		}
		definition, exists := activityDefinitions[installed.Selection]
		if !exists || definition.Catalog != "will-of-crota" {
			t.Fatal("missing alias", node)
		}
		aliases++
		scene, err := destinationPackageScene(definition.Catalog, 80)
		if err != nil {
			t.Fatal(err)
		}
		layout, err := destinationAdmissionLayout(scene)
		if err != nil {
			t.Fatal(err)
		}
		core := &selectedAccountCore{Catalog: definition.Catalog, Selection: installed.Selection,
			Role: SelectedAccountPrimaryStream, Definition: definition.Global, Admission: &layout}
		if err := definition.Adapter.InitializeScene(core, scene); err != nil {
			t.Fatal(err)
		}
		if _, err := core.buildDestinationSensorSnapshot(80, true, true); err != nil {
			t.Fatal("cold Jovian snapshot", err)
		}
		for index, group := range source.Groups {
			packed, err := strconv.ParseUint(group.Actor.SquadPacked, 16, 32)
			if err != nil || group.Squad.Key != group.Actor.SquadKey || packed != uint64(1<<24|group.Squad.Index) ||
				len(group.Candidates.Members) != 1 || group.Candidates.Members[0].NameHash != "72c51822" {
				t.Fatal("fixed source join changed", group, err)
			}
			for _, alternatives := range group.Candidates.Members[0].Alternatives {
				if !slices.Equal(alternatives, []string{"80cc0795"}) {
					t.Fatal("fixed Thrall template changed", alternatives)
				}
			}
			actorKey := StorySensorKey{willJovian, 2, group.Actor.Index}
			if state, ok := core.MissionAuthority[actorKey].(ActorSensorState); ok && state.Enabled {
				t.Fatal("cold construction enabled Thrall", actorKey)
			}
			policy := source.Objective.AI.Policies[index]
			if policy.NameHash != fmt.Sprintf("%08x", authoredNameHash(fmt.Sprintf("exploder%d", index+1))) {
				t.Fatal("route is not the named exploder policy")
			}
			parent, actor := commands[index*2], commands[index*2+1]
			parentKey, err := parent.sensorKey(definition.Catalog)
			if err != nil {
				t.Fatal(err)
			}
			actualActorKey, err := actor.sensorKey(definition.Catalog)
			if err != nil {
				t.Fatal(err)
			}
			state := parent.State.(SquadSensorState)
			if parentKey != (StorySensorKey{willJovian, 1, group.Squad.Index}) || actualActorKey != actorKey ||
				parent.Name != group.Squad.Name || actor.Name != group.Squad.Name+"__exploder" ||
				!parent.Restart || !actor.Restart || !actor.State.(ActorSensorState).Enabled ||
				!slices.Equal(*state.DesiredMemberCounts, []int16{0}) || state.MemberSelection.CandidateSet != 0 ||
				*state.AIObjective != (SensorReference{willJovian, 3, int16(source.Objective.Index)}) ||
				*state.Unknown68 != policy.Selector || *state.ObjectiveAttachment != policy.Row {
				t.Fatal("fixed allocation lost source join/route or duplicated dynamic demand", node, parent, actor)
			}
		}
		for _, command := range commands {
			key, err := command.sensorKey(definition.Catalog)
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := core.applyMissionSensorCommand(key, command.State, command.Restart, 1); err != nil {
				t.Fatal(err)
			}
		}
		// Same-scene refresh and a returning scene use the same retained owned
		// authority. They do not request another generation for a spent actor.
		before := core.MissionAuthority[StorySensorKey{willJovian, 2, source.Groups[0].Actor.Index}].(ActorSensorState)
		if err := definition.Adapter.InitializeScene(core, scene); err != nil {
			t.Fatal(err)
		}
		after := core.MissionAuthority[StorySensorKey{willJovian, 2, source.Groups[0].Actor.Index}].(ActorSensorState)
		if *before.Generation != *after.Generation {
			t.Fatal("scene initialization restarted the one-shot cohort")
		}
		if _, err := core.buildDestinationSensorSnapshot(80, false, false); err != nil {
			t.Fatal("active snapshot", err)
		}
	}
	if aliases != 5 {
		t.Fatal("installed alias coverage", aliases)
	}
}

func prepareWillThrallPursuit(t *testing.T) *earnedCheckpointTrial {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, willOfCrotaDefinition(), willOfCrotaSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "terrestrial"})
	for _, names := range [][]string{
		{"sq_fallen_initial01", "sq_fallen_initial02", "sq_fallen_initial03", "sq_fallen_shanks"},
		{"sq_hive_trash00", "sq_hive_trash01", "sq_hive_trash04", "sq_hive_trash05"},
		{"sq_fallen_captain02", "sq_fallen_stealth", "sq_hive_trash06"},
		{"sq_phase02_initial01", "sq_phase02_initial02", "sq_fallen_sniper01", "sq_fallen_sniper02"},
		{"sq_phase02_reinforce01", "sq_phase02_reinforce01_1", "sq_phase02_reinforce02", "sq_phase02_reinforce02_1"},
		{"sq_objective_endsquad"},
	} {
		trial.clear(names...)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "jovian"})
	return trial
}

func willThrallActivations(trial *earnedCheckpointTrial) int {
	count := 0
	for _, command := range trial.runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "pursuit_thralls" {
			count++
		}
	}
	return count
}

func TestWillOfCrotaHillsideThrallsEarnedOncePerAttempt(t *testing.T) {
	t.Parallel()
	trial := prepareWillThrallPursuit(t)
	trial.send("strike.trigger", map[string]any{"name": "hillside"})
	trial.send("strike.trigger", map[string]any{"name": "final_hillside"})
	if willThrallActivations(trial) != 0 {
		t.Fatal("Thralls skipped the Ghost")
	}
	trial.send("strike.interaction", map[string]any{"name": "jovian_ghost"})
	trial.send("strike.trigger", map[string]any{"name": "final_hillside"})
	if willThrallActivations(trial) != 0 {
		t.Fatal("future hill visit was banked before pursuit")
	}
	trial.send("strike.trigger", map[string]any{"name": "hillside"})
	trial.send("strike.trigger", map[string]any{"name": "final_hillside", "epoch": 0})
	trial.send("strike.trigger", map[string]any{"name": "final_hillside", "scene": "route-11"})
	if willThrallActivations(trial) != 0 {
		t.Fatal("stale or foreign trigger started Thralls")
	}
	trial.send("strike.trigger", map[string]any{"name": "final_hillside"})
	trial.send("strike.trigger", map[string]any{"name": "final_hillside"})
	if willThrallActivations(trial) != 1 || trial.runtime.Snapshot().State["phase"] != "pursuit" {
		t.Fatal("cohort is not optional/one-shot")
	}
	// A native self-explosion/retirement is not a personal kill or a gate.
	trial.send("strike.actor", map[string]any{"name": "sq_hillside_thrall01__exploder", "generation": 4, "authorityGeneration": 4, "bodyVitality": 0, "retired": true})
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "jovian"})
	trial.send("strike.trigger", map[string]any{"name": "final_hillside"})
	if willThrallActivations(trial) != 1 {
		t.Fatal("same-scene reconnect replenished Thralls")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "route-11"})
	trial.send("strike.scene.ready", map[string]any{"id": "jovian"})
	trial.send("strike.trigger", map[string]any{"name": "final_hillside"})
	if willThrallActivations(trial) != 1 || trial.runtime.Snapshot().State["hillsideThrallsStarted"] != true {
		t.Fatal("true scene reentry rearmed one-shot pursuit")
	}
	if trial.runtime.Snapshot().State["stats"].(map[string]any)["kills"] != float64(0) {
		t.Fatal("retirement credited a personal kill")
	}
	trial.send("strike.trigger", map[string]any{"name": "final_chamber"})
	if trial.runtime.Snapshot().State["phase"] != "omnigul" {
		t.Fatal("optional Thralls blocked final entry")
	}
	trial.send("strike.trigger", map[string]any{"name": "final_hillside"})
	if willThrallActivations(trial) != 1 {
		t.Fatal("late trigger reactivated retired pursuit")
	}
}

func TestWillOfCrotaHillsideThrallsRetireOnFinalEntryAndRetry(t *testing.T) {
	t.Parallel()
	for _, objective := range []string{"pursuit", "pursuit_thralls"} {
		commands, err := willOfCrotaEffects(game.Command{Type: "objective.complete", Objective: objective}, nil)
		if err != nil {
			t.Fatal(err)
		}
		retired := 0
		for _, command := range commands {
			if command.Family == 2 && command.Name != "sq_bossbattle_boss01__wizard01" {
				retired++
				if command.Restart || command.State.(ActorSensorState).Enabled {
					t.Fatal("cleanup left a fixed actor enabled", objective, command)
				}
			} else if command.Family == 1 && !slices.Equal(*command.State.(SquadSensorState).DesiredMemberCounts, []int16{0}) {
				t.Fatal("cleanup left dynamic demand")
			}
		}
		if retired != 6 {
			t.Fatal("cleanup did not address all six fixed actors", objective, retired)
		}
	}
	trial := prepareWillThrallPursuit(t)
	trial.send("strike.interaction", map[string]any{"name": "jovian_ghost"})
	trial.send("strike.trigger", map[string]any{"name": "hillside"})
	trial.send("strike.trigger", map[string]any{"name": "final_hillside"})
	oldEpoch := trial.runtime.Snapshot().State["sceneEpoch"]
	trial.death()
	core, commands := trial.resetRetry(80)
	if trial.runtime.Snapshot().State["hillsideThrallsStarted"] != false || trial.runtime.Snapshot().State["phase"] != "jovian_door" {
		t.Fatal("retry did not reset prerequisites")
	}
	if !slices.Contains(earnedCheckpointObjectives(commands), "objective.complete/pursuit_thralls") {
		t.Fatal("retry omitted fixed-actor cleanup")
	}
	for _, command := range commands {
		if command.Type != "objective.complete" || command.Objective != "pursuit_thralls" {
			continue
		}
		rows, err := willOfCrotaEffects(command, trial.runtime.Snapshot().State)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range rows {
			key, err := row.sensorKey("will-of-crota")
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := core.applyMissionSensorCommand(key, row.State, row.Restart, 1); err != nil {
				t.Fatal(err)
			}
			if row.Family == 2 && core.MissionAuthority[key].(ActorSensorState).Enabled {
				t.Fatal("retry retained a live Thrall")
			}
		}
	}
	trial.send("strike.trigger", map[string]any{"name": "final_hillside", "epoch": oldEpoch})
	trial.send("strike.interaction", map[string]any{"name": "jovian_ghost"})
	trial.send("strike.trigger", map[string]any{"name": "final_hillside"})
	if willThrallActivations(trial) != 1 {
		t.Fatal("retry skipped hill prerequisite or accepted old attempt")
	}
	trial.send("strike.trigger", map[string]any{"name": "hillside"})
	trial.send("strike.trigger", map[string]any{"name": "final_hillside"})
	if willThrallActivations(trial) != 2 {
		t.Fatal("earned replacement attempt did not rearm Thralls")
	}
}
