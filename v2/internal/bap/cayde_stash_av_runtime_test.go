package bap

import (
	"encoding/json"
	"fmt"
	"testing"
)

// The same event driver is used for the immutable intake and each candidate.
// Its step clock is deliberately unregistered to either source recording.
func TestCaydeStashAVRuntimeDriver(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, caydeStashDefinition(), caydeStashSpec())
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
			commands, err := caydeStashEffects(command, snapshot.State)
			if err != nil {
				t.Fatal(label, err)
			}
			for _, sensor := range commands {
				key, err := sensor.sensorKey("cayde-stash")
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
	record("ready")
	send("first-playable-blast", "strike.scene.ready", map[string]any{"id": "blast"})
	trigger("blast-blights", "blast-blights")
	trigger("leave-blast", "goto-ship")
	send("lair-entry", "strike.scene.ready", map[string]any{"id": "lair"})
	trigger("lair-psion-volume", "lair-psions")
	send("spire-entry", "strike.scene.ready", map[string]any{"id": "spire"})
	trigger("lower-room", "goto-ball")
	send("seven-member-lift-quota", "strike.squad", map[string]any{"name": "optional:elevator_squad", "authorityGeneration": 1, "generation": 1,
		"quota": []int{1, 1, 1, 1, 1, 1, 1}, "consumedByTemplate": []int{1, 1, 1, 1, 1, 1, 1}})
	revision := trial.runtime.Snapshot().State["liftRevision"]
	send("matched-car-boarding", "cayde.lift.monitor", map[string]any{"name": "b:bottom", "revision": revision, "count": 1})
	send("matched-car-top", "cayde.lift.monitor", map[string]any{"name": "b:top", "revision": revision, "count": 1})
	trigger("ordinary-gantry-exit", "goto-bridge")
	scan := trial.runtime.Snapshot().State["scanRevision"]
	send("owned-physical-power-scan", "strike.ghost-link", map[string]any{"name": "gantry-ghost", "authorityRevision": scan,
		"restartRevision": scan, "scanning": false, "normalizedProgress": 1})
	trigger("bridge-ambush", "climb-ambush")
	trigger("midsection", "climb-midsection")
	trigger("climb-checkpoint", "checkpoint")
	trigger("outer-ring", "climb-ring")
	trigger("taken-ring", "climb-taken-ring")
	trigger("upper-lift", "climb-lift")
	trigger("echo-entry", "goto-boss")
	trial.killFixed(8, "echo")
	record("owned-echo-terminal")
	send("owned-cache-interaction", "strike.interaction", map[string]any{"name": "cache"})
	send("results", "mission.countdown.elapsed", nil)
	if trial.runtime.Snapshot().State["phase"] != "postgame" {
		t.Fatal("driver bypassed or failed the owned scan, Echo and cache gates")
	}
	body, err := json.Marshal(map[string]any{"runtime_kind": "registered_cayde_stash_contract_driver",
		"presentation_emissions": emissions, "population_emissions": populations, "steps": steps,
		"limits": []string{"Contract inputs are not a gameplay recording", "Step clocks are unregistered to source video", "F11 masks do not establish native predicate admission or audible playback"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_CAYDE_STASH_AV_JSON=%s", body)
}
