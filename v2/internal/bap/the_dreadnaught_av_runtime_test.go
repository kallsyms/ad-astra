package bap

import (
	"encoding/json"
	"fmt"
	"testing"
)

// This unchanged driver is executed against intake and candidate source. Step
// clocks are contract ordering only and are not registered to either recording.
func TestTheDreadnaughtAVRuntimeDriver(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, theDreadnaughtDefinition(), theDreadnaughtSpec())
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
			commands, err := theDreadnaughtEffects(command, snapshot.State)
			if err != nil {
				t.Fatal(label, err)
			}
			for _, sensor := range commands {
				key, err := sensor.sensorKey("the-dreadnaught")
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
	send("first-playable-landing", "strike.scene.ready", map[string]any{"id": "landing"})
	trigger("approach-orb", "near-platform")
	trigger("chasm-edge", "chasm")
	trigger("owned-ghost-prompt", "ghost-prompt")
	trigger("after-first-chasm", "find-path")
	trigger("first-cave", "cave1")
	trigger("exploration", "explore1")
	send("hall-entry", "strike.scene.ready", map[string]any{"id": "cores"})
	trigger("core-view", "core-view")
	trigger("hall-defense", "defend")
	for _, name := range theDreadnaughtCoreNames {
		trigger("arena-"+name, "capture:"+name)
		send("live-"+name, "strike.object", map[string]any{"name": name, "authorityGeneration": 3,
			"generation": 3, "hasLiveEntity": true, "boundDead": false})
		revision := trial.runtime.Snapshot().State["scanRevision"]
		send("scan-"+name, "strike.ghost-link", map[string]any{"name": "scan:" + name, "authorityRevision": revision,
			"restartRevision": revision, "scanning": false, "normalizedProgress": 1})
		send("physical-core-death-"+name, "strike.object", map[string]any{"name": name, "authorityGeneration": 3,
			"generation": 3, "hasLiveEntity": false, "boundDead": true})
	}
	trigger("earned-core-exit", "core-exit")
	send("hull-entry", "strike.scene.ready", map[string]any{"id": "hull"})
	trigger("cabal-ship-view", "hull-view")
	trigger("cabal-investigation", "investigate-cabal")
	trigger("hull-assault", "assault")
	send("owned-transmat-beacon", "strike.interaction", map[string]any{"name": "beacon"})
	send("live-goliath", "strike.actor", map[string]any{"name": "goliath", "authorityGeneration": 4,
		"generation": 4, "bodyVitality": 100, "retired": false})
	trial.killFixed(8, "goliath")
	record("qualified-goliath-terminal")
	send("owned-dustoff-retired", "the-dreadnaught.dustoff.retired", nil)
	send("results", "mission.countdown.elapsed", nil)
	if trial.runtime.Snapshot().State["phase"] != "postgame" {
		t.Fatal("driver failed owned scan/core/beacon/tank/dustoff gates")
	}
	body, err := json.Marshal(map[string]any{"runtime_kind": "registered_the_dreadnaught_contract_driver",
		"presentation_emissions": emissions, "population_emissions": populations, "steps": steps,
		"limits": []string{"Contract inputs are not gameplay", "Step clocks are unregistered to either video", "F11 output proves intent only"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_DREADNAUGHT_AV_JSON=%s", body)
}
