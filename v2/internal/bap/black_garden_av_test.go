package bap

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// This frozen event cohort executes the registered script and real effects.
// Its step clock is deliberately unrelated to either recording's clock.
func TestBlackGardenAVRuntimeDriver(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, blackGardenDefinition(), blackGardenSpec())
	var emissions, populations, steps []map[string]any
	projected := 0
	record := func(label string) {
		t.Helper()
		snapshot := trial.runtime.Snapshot()
		steps = append(steps, map[string]any{"id": label, "phase": snapshot.State["phase"], "scene": snapshot.State["scene"]})
		for _, command := range snapshot.Pending[projected:] {
			if command.Type != "encounter.activate" && command.Type != "objective.activate" || strings.HasPrefix(command.Objective, "strike.") {
				continue
			}
			commands, err := trial.spec.Effects(command, snapshot.State)
			if err != nil {
				t.Fatal(label, err)
			}
			for _, row := range commands {
				if row.Family == 1 {
					state := row.State.(SquadSensorState)
					populations = append(populations, map[string]any{"name": row.Name, "source": label,
						"counts": state.DesiredMemberCounts, "restart": row.Restart, "resume_allocation": row.ResumeAllocation,
						"retain_world": row.RetainWorld})
				}
				if row.Family != 5 {
					continue
				}
				key, err := row.sensorKey("black-garden")
				if err != nil {
					t.Fatal(err)
				}
				state := row.State.(SequenceSensorState)
				emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:5:%d", key.Key, key.Index),
					"controller_name": row.Name, "marker": state.Marker, "arguments": state.Arguments,
					"scene": snapshot.State["scene"], "source": label, "step_index": trial.serial,
					"time_us": trial.serial * 1_000_000, "clock_kind": "synthetic_contract_step_not_retail_time"})
			}
		}
		projected = len(snapshot.Pending)
	}
	send := func(label, kind string, values map[string]any) { trial.send(kind, values); record(label) }
	trigger := func(label, name string) { send(label, "strike.trigger", map[string]any{"name": name}) }
	enter := func(id string) { send("admit-"+id, "strike.scene.ready", map[string]any{"id": id}) }
	kill := func(name string, current int32) { trial.killFixed(current, name); record("qualified-death-" + name) }
	clear := func(stage string) {
		for _, group := range blackGardenCohorts[stage].Groups {
			quota := make([]int, len(group.Counts))
			for i, count := range group.Counts {
				quota[i] = int(count)
			}
			send("quota-"+group.Name, "strike.squad", map[string]any{"name": group.Name, "generation": 4,
				"authorityGeneration": 4, "quota": quota, "consumedByTemplate": quota})
		}
	}
	record("ready")
	enter("barrens")
	enter("route-1")
	enter("route-3")
	enter("valley")
	trigger("gate-approach", "valley")
	clear("gate")
	trigger("actual-garden-arrival", "gate")
	enter("catacombs")
	trigger("catacombs-progression", "catacombs")
	enter("upper")
	trigger("upper-approach", "upper")
	kill("cyclops", 200)
	trigger("barrier-approach", "pit")
	kill("hydra", 200)
	enter("lower")
	trigger("lower-arena", "lower")
	send("west-held-scan", "strike.interaction", map[string]any{"name": "west"})
	trigger("earned-spire-approach", "narrative-spire")
	send("east-held-scan", "strike.interaction", map[string]any{"name": "east"})
	send("conflux-held-scan", "strike.interaction", map[string]any{"name": "conflux"})
	trigger("heart-threshold", "heart")
	enter("heart-movie")
	enter("lower")
	send("actual-heart-movie-retirement", "black-garden.heart.retired", map[string]any{"id": "heart"})
	clear("worshippers")
	trigger("actual-boss-volume", "boss")
	for _, name := range []string{"progeny-a", "progeny-b", "progeny-c"} {
		kill(name, 104)
	}
	if trial.runtime.Snapshot().State["completed"] != true {
		t.Fatal("qualified current-life terminal did not complete registered mission")
	}
	trigger("duplicate-boss-volume", "boss")
	send("results", "mission.countdown.elapsed", nil)
	if trial.runtime.Snapshot().State["phase"] != "postgame" {
		t.Fatal("registered completion did not reach Results")
	}
	data, err := json.Marshal(map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions,
		"population_demands": populations, "steps": steps,
		"limits": []string{"Registered script and production effects; decoder-boundary premises are not original retail inputs",
			"Synthetic step clocks are not video clocks", "Selected-writer/native-input tests and reward delivery are separate"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_AUDIO_RUNTIME_JSON=%s", data)
}
