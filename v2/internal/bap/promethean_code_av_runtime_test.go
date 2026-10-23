package bap

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// Ordered contract stimuli are frozen before policy changes. They exercise the
// registered script and production projector, not original packets or video time.
func TestPrometheanCodeAVRuntimeDriver(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, prometheanCodeDefinition(), prometheanCodeSpec())
	var emissions, populations, steps []map[string]any
	projected := 0
	record := func(label string) {
		t.Helper()
		snapshot := trial.runtime.Snapshot()
		steps = append(steps, map[string]any{"id": label, "phase": snapshot.State["phase"], "scene": snapshot.State["scene"]})
		for _, command := range snapshot.Pending[projected:] {
			if command.Type != "encounter.activate" && command.Type != "objective.activate" {
				continue
			}
			// Shared retirement is handled before mission-specific effects in the
			// serving projector. The actual-writer tests cover its native output.
			if strings.HasPrefix(command.Objective, "strike.") {
				continue
			}
			commands, err := prometheanCodeEffects(command, snapshot.State)
			if err != nil {
				t.Fatal(label, err)
			}
			for _, sensor := range commands {
				key, err := sensor.sensorKey("promethean-code")
				if err != nil {
					t.Fatal(err)
				}
				row := map[string]any{"controller_key": fmt.Sprintf("%08x:%d:%d", key.Key, key.Variant, key.Index),
					"controller_name": sensor.Name, "source": label, "scene": snapshot.State["scene"],
					"step_index": trial.serial, "time_us": trial.serial * 1_000_000,
					"clock_kind": "synthetic_contract_step_not_retail_time"}
				switch state := sensor.State.(type) {
				case SequenceSensorState:
					row["marker"], row["arguments"] = state.Marker, state.Arguments
					emissions = append(emissions, row)
				case MusicSensorState:
					row["arguments"] = state.Arguments
					emissions = append(emissions, row)
				case SquadSensorState:
					row["desired_counts"], row["restart"], row["resume_allocation"] = state.DesiredMemberCounts, sensor.Restart, sensor.ResumeAllocation
					populations = append(populations, row)
				}
			}
		}
		projected = len(snapshot.Pending)
	}
	send := func(label, kind string, data map[string]any) { trial.send(kind, data); record(label) }
	scene := func(name string) { send("scene-"+name, "strike.scene.ready", map[string]any{"id": name}) }
	trigger := func(name string) { send(name, "strike.trigger", map[string]any{"name": name}) }
	quota := func(name string, counts []int16) {
		send("clear-"+name, "strike.squad", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1,
			"quota": counts, "consumedByTemplate": counts})
	}
	record("ready")
	scene("route-11")
	scene("route-18")
	scene("route-17")
	trigger("thrall_squad02_trigger")
	trigger("thrall_squad03_trigger")
	for _, name := range []string{"sniper_front_squad", "sniper_mid_squad", "sniper_stairs_squad", "sniper_back_squad", "mid_anchor_squad", "back_anchor_squad", "thrall_squad01", "thrall_squad02", "thrall_squad03"} {
		quota(name, []int16{1})
	}
	scene("bunker")
	trigger("centurion_spawn_trigger")
	for _, group := range prometheanCodeEncounters["bunker"].Groups {
		quota(group.Name, group.Counts)
	}
	trigger("end_music_trigger")
	scene("mine")
	for _, stage := range []string{"entry", "hall", "depths"} {
		for _, group := range prometheanCodeEncounters[stage].Groups {
			quota(group.Name, group.Counts)
		}
	}
	revision := trial.runtime.Snapshot().State["scanRevision"]
	send("codes-scanning", "strike.ghost-link", map[string]any{"name": "codes", "authorityRevision": revision,
		"restartRevision": revision, "scanning": true, "normalizedProgress": 0.25})
	send("codes-complete", "strike.ghost-link", map[string]any{"name": "codes", "authorityRevision": revision,
		"restartRevision": revision, "scanning": false, "normalizedProgress": 1.05})
	send("existing-results-deadline", "mission.countdown.elapsed", nil)
	if trial.runtime.Snapshot().State["phase"] != "postgame" {
		t.Fatal("driver failed existing18 required groups and final scan", trial.runtime.Snapshot().State)
	}
	body, err := json.Marshal(map[string]any{"runtime_kind": "registered_promethean_code_contract_driver",
		"presentation_emissions": emissions, "population_emissions": populations, "steps": steps,
		"limits": []string{"Contract stimuli do not establish collector admission", "Step clocks are unregistered to either video", "F11 intent remains ungraded"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_PROMETHEAN_AV_JSON=%s", body)
}
