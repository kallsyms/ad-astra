package bap

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// This frozen event cohort executes the registered script and real effects.
// Its step clock is deliberately unrelated to either recording's clock.
func TestQueensRansomAVRuntimeDriver(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, queensRansomDefinition(), queensRansomSpec())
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
				key, err := row.sensorKey("queens-ransom")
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
	clear := func(name string, counts []int) {
		send("quota-"+name, "strike.squad", map[string]any{"name": name, "generation": 4,
			"authorityGeneration": 4, "quota": counts, "consumedByTemplate": counts})
	}
	record("ready")
	enter("ruins")
	enter("citadel")
	enter("juncture")
	trigger("lower-admission", "lower")
	trigger("lower-corridor-advance", "lower-advance")
	trigger("lower-main-room-view", "lower-view")
	for _, group := range []struct {
		name   string
		counts []int
	}{
		{"sq_fallen_entrance", []int{1}}, {"sq_fallen_btm01", []int{1}},
		{"sq_major_vandal_blade", []int{1}}, {"sq_vex_btm01", []int{1, 1}},
		{"sq_vex_btm03", []int{1, 0}}, {"sq_vex_btm02", []int{1}},
		{"sq_fallen_sniper", []int{1}}, {"sq_fallen_reinf_left", []int{1}},
		{"sq_fallen_reinf_right", []int{1}},
	} {
		clear(group.name, group.counts)
	}
	send("earned-lift-console", "strike.object", map[string]any{"name": "lift", "generation": 4,
		"authorityGeneration": 4, "authorityInteractionRevision": 1, "authorityInteractionActive": false,
		"interactionRevision": 1, "interactionActive": true})
	enter("terminus")
	trigger("top-of-lift", "ascend")
	trigger("mid-chasm-volume", "jump-mid")
	trigger("last-platform-volume", "jump-end")
	trigger("upper-side-volume", "upper-side")
	trigger("earned-chasm-crossing", "chasm")
	trigger("rear-bend-volume", "upper-reinforcements")
	clear("sq_top_front01", []int{1, 1})
	clear("sq_captain", []int{1})
	trigger("boss-approach", "boss")
	clear("sq_servitor01", []int{1})
	clear("sq_servitor02", []int{1})
	for i, body := range []int{14, 4, 3} {
		send("skolas-body-"+fmt.Sprint(body), "strike.actor", map[string]any{"name": "skolas",
			"generation": 4, "authorityGeneration": 4, "sequence": 100 + i,
			"bodyVitality": body, "retired": false})
	}
	send("native-capture-retirement", "strike.actor", map[string]any{"name": "skolas", "generation": 4,
		"authorityGeneration": 4, "sequence": 104, "bodyVitality": 0, "retired": true})
	if trial.runtime.Snapshot().State["completed"] != true {
		t.Fatal("qualified nonlethal capture did not complete registered mission")
	}
	send("results", "mission.countdown.elapsed", nil)
	if trial.runtime.Snapshot().State["phase"] != "postgame" {
		t.Fatal("capture lost Results")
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
