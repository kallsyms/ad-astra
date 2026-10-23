package bap

import (
	"encoding/json"
	"fmt"
	"testing"
)

// The same driver runs against intake and candidate source. Its ordered inputs
// are contract stimuli, not recording times or a claim of native admission.
func TestEnemyOfMyEnemyAVRuntimeDriver(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, enemyOfMyEnemyDefinition(), enemyOfMyEnemySpec())
	var emissions, populations, steps []map[string]any
	projected := 0
	record := func(label string) {
		t.Helper()
		snapshot := trial.runtime.Snapshot()
		steps = append(steps, map[string]any{"id": label, "phase": snapshot.State["phase"], "scene": snapshot.State["scene"]})
		for _, command := range snapshot.Pending[projected:] {
			if command.Type != "encounter.activate" && command.Type != "objective.activate" || command.Objective == "strike.retire-cleared" {
				continue
			}
			commands, err := enemyOfMyEnemyEffects(command, snapshot.State)
			if err != nil {
				t.Fatal(label, err)
			}
			for _, sensor := range commands {
				key, err := sensor.sensorKey("enemy-of-my-enemy")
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
	trigger := func(label, name string) { send(label, "strike.trigger", map[string]any{"name": name}) }
	quota := func(name string, counts []int) {
		send("clear-"+name, "strike.squad", map[string]any{"name": name, "generation": 4,
			"authorityGeneration": 4, "quota": counts, "consumedByTemplate": counts})
	}
	scan := func(name string) {
		revision := trial.runtime.Snapshot().State["scanRevision"]
		send("scan-"+name, "strike.ghost-link", map[string]any{"name": name, "authorityRevision": revision,
			"restartRevision": revision, "scanning": false, "normalizedProgress": 1})
	}
	record("ready")
	send("first-playable-hull", "strike.scene.ready", map[string]any{"id": "hull"})
	trigger("ship-approach", "ship-approach")
	for _, name := range []string{"sq_cabal_initial_center", "sq_cabal_initial_left", "sq_cabal_initial_right"} {
		quota(name, []int{1, 1})
	}
	quota("sq_cabal_miniboss", []int{1})
	send("hold-entry", "strike.scene.ready", map[string]any{"id": "hold"})
	trigger("hold-floor", "hold-floor")
	trigger("hold-catwalk", "hold-catwalk")
	quota("_sq_front_room_floor_fodder", []int{1})
	trigger("terminal-fight", "terminal-fight")
	trigger("terminal-psions", "terminal-psions")
	quota("_sq_final_room_terminal_core", []int{1, 1})
	scan("terminal")
	trigger("wall-transition", "wall-transition")
	send("mausoleum-entry", "strike.scene.ready", map[string]any{"id": "mausoleum"})
	trigger("wall-view", "wall")
	trigger("rocksteady-retreat", "rocksteady-retreat")
	trigger("first-rupture-approach", "gate")
	trigger("statue-near", "statue-near")
	scan("statue:first")
	scan("statue:0")
	scan("statue:1")
	trigger("return-to-rupture", "contain-gate")
	trigger("open-rupture", "enter-gate")
	for _, name := range []string{"_sq_hive_portal_thrall_bot", "_sq_hive_portal_thrall_mid", "_sq_hive_portal_thrall_top"} {
		quota(name, []int{1})
	}
	trigger("second-rupture-entry", "contain-enter-gate")
	send("qualified-live-echo", "strike.actor", map[string]any{"name": "echo", "authorityGeneration": 4,
		"generation": 4, "bodyVitality": 8, "retired": false})
	trial.killFixed(152, "echo")
	record("qualified-echo-terminal")
	send("existing-results-deadline", "mission.countdown.elapsed", nil)
	if trial.runtime.Snapshot().State["phase"] != "postgame" {
		t.Fatal("driver failed terminal/statues/containment/owned Echo gates")
	}
	body, err := json.Marshal(map[string]any{"runtime_kind": "registered_enemy_of_my_enemy_contract_driver",
		"presentation_emissions": emissions, "population_emissions": populations, "steps": steps,
		"limits": []string{"Explicit contract inputs are not gameplay or native collector admission", "Step clocks are unregistered to either video", "F11 publication proves intent only"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_ENEMY_AV_JSON=%s", body)
}
