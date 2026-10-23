package bap

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// Ordered contract stimuli are fixed before policy changes. They exercise the
// registered script and production effects; their clock is not video time.
func TestLastRitesAVRuntimeDriver(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, lastRitesDefinition(), lastRitesSpec())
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
			commands, err := lastRitesEffects(command, snapshot.State)
			if err != nil {
				t.Fatal(label, err)
			}
			for _, sensor := range commands {
				key, err := sensor.sensorKey("last-rites")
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
				case ActorSensorState:
					row["enabled"], row["restart"], row["resume_allocation"] = state.Enabled, sensor.Restart, sensor.ResumeAllocation
					populations = append(populations, row)
				}
			}
		}
		projected = len(snapshot.Pending)
	}
	send := func(label, kind string, data map[string]any) {
		if data == nil {
			data = map[string]any{}
		}
		if _, present := data["atUnixMilli"]; !present {
			data["atUnixMilli"] = int64(1700000000000 + trial.serial*100)
		}
		trial.send(kind, data)
		record(label)
	}
	trigger := func(name string) { send(name, "strike.trigger", map[string]any{"name": name}) }
	record("ready")
	send("Stills admission", "strike.scene.ready", map[string]any{"id": "abyss"})
	trigger("abyss-exit")
	send("Lens admission", "strike.scene.ready", map[string]any{"id": "lens"})
	send("Husk pickup", "strike.object", map[string]any{"name": "husk", "generation": 2, "authorityGeneration": 2,
		"hasLiveEntity": true, "hasParent": true, "parentIsSelectedCharacter": true,
		"parentCharacterKey": "200000000ef35ec8", "parentPlayerSensor": map[string]any{"registry": uint32(0x4786c0e0), "family": 12, "index": 5}})
	send("Husk deposit", "strike.object", map[string]any{"name": "deposit", "generation": 3, "authorityGeneration": 3,
		"hasLiveEntity": true, "interactionActive": true, "interactionRevision": 4,
		"authorityInteractionRevision": 4, "authorityInteractionActive": false})
	trigger("bridge-approach")
	trigger("door-approach")
	trigger("interior")
	trigger("bridge-end")
	trigger("hallway-end")
	revision := trial.runtime.Snapshot().State["scanRevision"]
	send("coffin scanning", "strike.ghost-link", map[string]any{"name": "coffin", "authorityRevision": revision,
		"restartRevision": revision, "scanning": true, "normalizedProgress": 0.25})
	send("coffin complete", "strike.ghost-link", map[string]any{"name": "coffin", "authorityRevision": revision,
		"restartRevision": revision, "scanning": false, "normalizedProgress": 1.05})
	for _, group := range lastRitesEncounters["taken"].Groups {
		send("clear "+group.Name, "strike.squad", map[string]any{"name": "taken:" + group.Name,
			"generation": 1, "authorityGeneration": 1, "quota": group.Counts, "consumedByTemplate": group.Counts})
	}
	state := trial.runtime.Snapshot().State
	send("existing survival elapsed", "last-rites.survival.elapsed", map[string]any{"revision": state["survivalRevision"], "atUnixMilli": state["survivalDeadline"]})
	send("owned extraction", "last-rites.extraction", map[string]any{"eligible": true, "revision": trial.runtime.Snapshot().State["extractionRevision"], "count": 1})
	send("existing Results deadline", "mission.countdown.elapsed", nil)
	if trial.runtime.Snapshot().State["phase"] != "postgame" {
		t.Fatal("driver failed ordinary carry, scan, survival and extraction", trial.runtime.Snapshot().State)
	}
	body, err := json.Marshal(map[string]any{"runtime_kind": "registered_last_rites_contract_driver",
		"presentation_emissions": emissions, "population_emissions": populations, "steps": steps,
		"limits": []string{"Contract stimuli do not establish collector admission", "Step clocks are unregistered to either video", "F11 intent remains ungraded"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_LAST_RITES_AV_JSON=%s", body)
}
