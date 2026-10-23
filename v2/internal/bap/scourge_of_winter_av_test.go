package bap

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"
)

// The fixed intake reconstruction drives every candidate/control unchanged.
// These finite vectors are not an independently measured retail census.
var scourgeAVQuotas = []map[string][]int{
	{"sq_den_entrance": {1, 1}, "sq_dock01": {1, 1}, "sq_dock_anchor": {1, 1}},
	{"sq_bridge01": {1}, "sq_bridge02": {1, 1}, "sq_bay01": {1}, "sq_bay_captain": {1}, "sq_bay_vandals": {1}},
	{"sq_equipment01": {1, 1}, "sq_hall_dregs": {1}, "sq_hall_vandals": {1}, "sq_control_anchor": {1}, "sq_control_servitor": {1}},
}

func scourgeAVClear(trial *earnedCheckpointTrial, index int) {
	names := make([]string, 0, len(scourgeAVQuotas[index]))
	for name := range scourgeAVQuotas[index] {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		quota := scourgeAVQuotas[index][name]
		trial.send("strike.squad", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4,
			"quota": quota, "consumedByTemplate": quota})
	}
}

func TestScourgeOfWinterAVRuntimeDriver(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, scourgeOfWinterDefinition(), scourgeOfWinterSpec())
	var emissions, populations, steps []map[string]any
	projected := 0
	record := func(label string) {
		t.Helper()
		snapshot := trial.runtime.Snapshot()
		steps = append(steps, map[string]any{"id": label, "phase": snapshot.State["phase"], "dock_reached": snapshot.State["dockReached"]})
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
				key, err := row.sensorKey("scourge-of-winter")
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
	clear := func(label string, index int) { scourgeAVClear(trial, index); record(label) }
	kill := func(label, name string, current int32) { trial.killFixed(current, name); record(label) }
	record("ready")
	send("fresh-arrival", "strike.scene.ready", map[string]any{"id": "headlands"})
	send("ember", "strike.scene.ready", map[string]any{"id": "ember-caves"})
	trigger("lair-approach", "narrative-lair-approach")
	trigger("lair-entry", "narrative-lair-entry")
	send("lair", "strike.scene.ready", map[string]any{"id": "lair"})
	trigger("guard-warning", "narrative-guards")
	trigger("optional-lair-support", "lair-bottom")
	kill("first-fixed-guard", "guard-rifle", 184)
	kill("second-fixed-guard", "guard-blade-1", 184)
	kill("fixed-guards-clear", "guard-blade-2", 184)
	trigger("dock-music-start", "music-dock-start")
	send("cinders", "strike.scene.ready", map[string]any{"id": "cinders"})
	trigger("dock-overlook-with-live-enemies", "dock")
	trigger("dock-lower", "music-dock-lower")
	trigger("dock-ramp", "music-dock-ramp")
	clear("dock-clear", 0)
	clear("boarding-clear", 1)
	send("ketch", "strike.scene.ready", map[string]any{"id": "ketch"})
	trigger("ketch-entry", "ketch-entry")
	trigger("ketch-music-start", "music-ketch-start")
	trigger("ketch-lower-hall", "music-ketch-hall")
	clear("interior-clear", 2)
	trigger("ketch-upper-stair", "music-ketch-throne")
	trigger("earned-throne", "throne")
	kill("qualified-draksis-death", "draksis", 88)
	if trial.runtime.Snapshot().State["completed"] != true {
		t.Fatal("the fixed current-life terminal did not complete the registered mission")
	}
	send("duplicate-throne", "strike.trigger", map[string]any{"name": "throne"})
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
