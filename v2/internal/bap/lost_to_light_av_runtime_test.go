package bap

import (
	"encoding/json"
	"fmt"
	"testing"
)

// Ordered contract stimuli are unchanged between intake, candidate and removal
// runs. They are not video times, original packets or proof of native admission.
func TestLostToLightAVRuntimeDriver(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, lostToLightDefinition(), lostToLightSpec())
	var emissions, populations, steps []map[string]any
	projected := 0
	record := func(label string) {
		t.Helper()
		snapshot := trial.runtime.Snapshot()
		steps = append(steps, map[string]any{"id": label, "phase": snapshot.State["phase"], "scene": snapshot.State["scene"]})
		for _, command := range snapshot.Pending[projected:] {
			if command.Type != "encounter.activate" && command.Type != "objective.activate" || command.Objective == "strike.carry.changed" {
				continue
			}
			commands, err := lostToLightEffects(command, snapshot.State)
			if err != nil {
				t.Fatal(label, err)
			}
			for _, sensor := range commands {
				key, err := sensor.sensorKey("lost-to-light")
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
	trigger := func(name string) { send(name, "strike.trigger", map[string]any{"name": name}) }
	scene := func(name string) { send("scene-"+name, "strike.scene.ready", map[string]any{"id": name}) }
	interaction := func(name string) {
		send("interact-"+name, "strike.object", map[string]any{"name": name, "generation": 1, "authorityGeneration": 1,
			"hasLiveEntity": true, "authorityInteractionActive": false, "authorityInteractionRevision": 2,
			"interactionActive": true, "interactionRevision": 2})
	}
	record("ready")
	scene("circle")
	scene("grave")
	trigger("ambient_first_ambush_trigger")
	trigger("ambient_second_ambush_trigger")
	trigger("selection_to_strength_trigger")
	scene("chamber")
	trigger("selection_entrance_phase.destination_trigger")
	trigger("boss-approach")
	for _, vitality := range []int{14, 3} {
		send(fmt.Sprintf("native-baxx-%d", vitality), "strike.actor", map[string]any{"name": "baxx", "generation": 1,
			"authorityGeneration": 1, "bodyVitality": vitality, "retired": false})
	}
	interaction("crystal")
	trigger("selection_escape_phase.boss_room_trigger")
	trigger("selection_escape_phase.exit_trigger")
	trigger("ambush_forward_b_trigger")
	trigger("ambush_forward_c_trigger")
	scene("grave")
	trigger("door-1")
	interaction("husk-1-0-deposit")
	trigger("ambush_b_hunters_trigger")
	trigger("door-2")
	interaction("husk-2-1-deposit")
	trigger("ambush_c_trigger")
	interaction("husk-2-0-deposit")
	scene("temple")
	trigger("door-3")
	for _, name := range []string{"husk-3-2", "husk-3-0", "husk-3-1"} {
		interaction(name + "-deposit")
	}
	trigger("ambush_e_trigger")
	trigger("ambush_f_trigger")
	trigger("launchtubes_escape_a_phase.destination_trigger")
	trigger("exterior")
	send("existing-results-deadline", "mission.countdown.elapsed", nil)
	if trial.runtime.Snapshot().State["phase"] != "postgame" {
		t.Fatal("driver failed current Baxx/crystal/six-deposit/exterior gates", trial.runtime.Snapshot().State)
	}
	body, err := json.Marshal(map[string]any{"runtime_kind": "registered_lost_to_light_contract_driver",
		"presentation_emissions": emissions, "population_emissions": populations, "steps": steps,
		"limits": []string{"Explicit contract inputs are not gameplay or native collector admission", "Step clocks are unregistered to either video", "F11 publication proves intent only"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_LOST_AV_JSON=%s", body)
}
