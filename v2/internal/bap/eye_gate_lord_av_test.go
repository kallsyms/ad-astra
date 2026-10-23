package bap

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// Frozen actual registered-runtime event cohort; synthetic clocks are not retail time.
func TestEyeGateLordAVRuntimeDriver(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, eyeGateLordDefinition(), eyeGateLordSpec())
	var emissions, populations, steps []map[string]any
	projected := 0
	record := func(label string) {
		t.Helper()
		snapshot := trial.runtime.Snapshot()
		steps = append(steps, map[string]any{"id": label, "phase": snapshot.State["phase"], "campus_cleared": snapshot.State["campusCleared"]})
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
						"counts": state.DesiredMemberCounts, "restart": row.Restart, "resume_allocation": row.ResumeAllocation})
				}
				if row.Family != 5 {
					continue
				}
				key, err := row.sensorKey("eye-of-a-gate-lord")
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
	kill := func(label, name string, current int32) { trial.killFixed(current, name); record(label) }
	record("ready")
	send("fresh-arrival", "strike.scene.ready", map[string]any{"id": "headlands"})
	send("ember", "strike.scene.ready", map[string]any{"id": "ember-caves"})
	send("citadel", "strike.scene.ready", map[string]any{"id": "citadel"})
	send("conflux-guards-clear", "strike.squad", map[string]any{"name": "conflux-guards", "generation": 4, "authorityGeneration": 4, "quota": []int{1, 2}, "consumedByTemplate": []int{1, 2}})
	send("original-scan", "strike.interaction", map[string]any{"name": "scan-node", "token": gateLordScanToken, "serial": 41, "authorityGeneration": 4})
	send("waking-ruins", "strike.scene.ready", map[string]any{"id": "waking-ruins"})
	trigger("campus-approach", "narrative-campus-approach")
	send("campus", "strike.scene.ready", map[string]any{"id": "campus"})
	trigger("gates-warning", "narrative-gates")
	send("hydra-clear", "strike.squad", map[string]any{"name": "hydra", "generation": 4, "authorityGeneration": 4, "quota": []int{1}, "consumedByTemplate": []int{1}})
	actors := map[string]any{}
	for _, name := range []string{"gate-pocket", "gate-01", "gate-02", "gate-03", "gate-05", "gate-06"} {
		actors[name] = map[string]any{"generation": 4, "liveSequence": 2, "retiredZeroSequence": 3}
	}
	send("six-gates-clear", "strike.actor.cohort.dead", map[string]any{"id": "transfer-gates", "trusted": true, "authorityGeneration": 4, "terminalSerials": []int{10, 11, 12, 13, 14, 15}, "actors": actors})
	trigger("steps-approach", "narrative-steps-approach")
	send("steps", "strike.scene.ready", map[string]any{"id": "steps"})
	trigger("lower-steps", "narrative-lower-steps")
	trigger("optional-mid", "steps-mid")
	trigger("optional-top", "steps-top")
	trigger("earned-summit", "top-stairs")
	send("empty-pillar", "strike.monitor", map[string]any{"name": "pillar", "count": 0, "all": true})
	send("positive-pillar", "strike.monitor", map[string]any{"name": "pillar", "count": 1})
	kill("qualified-zydron-death", "zydron", 104)
	if trial.runtime.Snapshot().State["completed"] != true {
		t.Fatal("qualified current-life terminal did not complete registered mission")
	}
	trigger("duplicate-summit", "top-stairs")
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
