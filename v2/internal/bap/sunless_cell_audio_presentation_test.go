package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

// Admitted contract events exercise the registered mission and production
// effects. They are not retail packet replay; step time is not video time.
func TestSunlessCellAudioRuntimeDriver(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, sunlessCellDefinition(), sunlessCellSpec())
	var emissions, steps []map[string]any
	projected := 0
	record := func(label string) {
		t.Helper()
		snapshot := trial.runtime.Snapshot()
		steps = append(steps, map[string]any{"id": label, "scene": snapshot.State["scene"], "phase": snapshot.State["phase"]})
		for _, command := range snapshot.Pending[projected:] {
			if command.Type != "objective.activate" && command.Type != "encounter.activate" || strings.HasPrefix(command.Objective, "strike.") {
				continue
			}
			commands, err := trial.spec.Effects(command, snapshot.State)
			if err != nil {
				t.Fatal(label, err)
			}
			for _, command := range commands {
				if command.Family != 5 {
					continue
				}
				state, ok := command.State.(SequenceSensorState)
				if !ok {
					t.Fatalf("F5 %s has state %T", command.Name, command.State)
				}
				key, err := command.sensorKey("sunless-cell")
				if err != nil {
					t.Fatal(err)
				}
				emissions = append(emissions, map[string]any{
					"controller_name": command.Name, "controller_key": fmt.Sprintf("%08x:5:%d", key.Key, key.Index),
					"scene": snapshot.State["scene"], "marker": state.Marker, "arguments": state.Arguments,
					"source": label, "step_index": trial.serial, "time_us": trial.serial * 1_000_000,
					"clock_kind": "synthetic_contract_step_not_retail_time",
				})
			}
		}
		projected = len(snapshot.Pending)
	}
	send := func(label, kind string, values map[string]any) {
		t.Helper()
		trial.send(kind, values)
		record(label)
	}
	scene := func(name string) { send("enter-"+name, "strike.scene.ready", map[string]any{"id": name}) }
	trigger := func(label, name string) { send(label, "strike.trigger", map[string]any{"name": name}) }
	clear := func(label string, names ...string) { trial.clear(names...); record(label) }
	rune := func(label, name string) {
		send(label, "strike.object", map[string]any{"name": name, "generation": 3, "authorityGeneration": 3,
			"authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	}
	record("ready")
	scene("mausoleum")
	trigger("crypts-before-route", "crypts-entry")
	scene("founts")
	clear("founts-wizards", "sq_wizard1", "sq_wizard2", "sq_anchor_wizard")
	scene("asylum")
	rune("first-battery", "rune_left")
	rune("duplicate-battery", "rune_left")
	rune("second-battery", "rune_right")
	clear("defense-one", "sq_terrace_left", "sq_terrace_right")
	clear("defense-two", "sq_suppress_left", "sq_suppress_right")
	clear("defense-three", "sq_stormers_weak", "sq_stormers_strong")
	clear("defense-four", "sq_door_bouncer", "sq_door_enforcer", "sq_door_guardian")
	scene("crypts")
	send("crypts-old-epoch", "strike.trigger", map[string]any{"name": "crypts-entry", "epoch": -1})
	trigger("crypts-owned-entry", "crypts-entry")
	trigger("crypts-duplicate-entry", "crypts-entry")
	trigger("bridge-owned", "bridge")
	trigger("bridge-duplicate", "bridge")
	trigger("descended-owned", "descended")
	send("darkblade-low-health", "strike.actor", map[string]any{"name": "darkblade", "generation": 4, "authorityGeneration": 4, "bodyVitality": 2, "retired": false})
	trial.killFixed(24, "darkblade")
	record("darkblade-terminal")
	send("results", "mission.countdown.elapsed", nil)
	if phase := trial.runtime.Snapshot().State["phase"]; phase != "postgame" {
		t.Fatal("full registered flow did not reach Results", phase)
	}
	result := map[string]any{"schema_version": 1, "runtime_kind": "offline_contract_driver",
		"presentation_emissions": emissions, "steps": steps,
		"limits": []string{"Admitted contract events, not retail replay or native gameplay", "Production effects, not audible playback", "Step clock has no registration to source video", "Boss-death speech scheduling, optional lines and music producers outside trusted coverage"}}
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_AUDIO_RUNTIME_JSON=%s", data)
	t.Logf("%d real-runtime F5 emissions across %d steps", len(emissions), len(steps))
}

func sunlessAudioEnterCrypts(trial *earnedCheckpointTrial) {
	trial.t.Helper()
	trial.send("strike.scene.ready", map[string]any{"id": "founts"})
	trial.clear("sq_wizard1", "sq_wizard2", "sq_anchor_wizard")
	trial.send("strike.scene.ready", map[string]any{"id": "asylum"})
	for _, name := range []string{"rune_left", "rune_right"} {
		trial.send("strike.object", map[string]any{"name": name, "generation": 3, "authorityGeneration": 3,
			"authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	}
	trial.clear("sq_terrace_left", "sq_terrace_right")
	trial.clear("sq_suppress_left", "sq_suppress_right")
	trial.clear("sq_stormers_weak", "sq_stormers_strong")
	trial.clear("sq_door_bouncer", "sq_door_enforcer", "sq_door_guardian")
	trial.send("strike.scene.ready", map[string]any{"id": "crypts"})
	if trial.runtime.Snapshot().State["phase"] != "cell_intro" {
		trial.t.Fatal("source route did not earn Crypts admission")
	}
}

func TestSunlessCellAudioRequiresOwnedRouteVolumesAndRetainsAge(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, sunlessCellDefinition(), sunlessCellSpec())
	var source struct {
		Triggers []struct {
			ID, Registry  string
			Family, Index int
			SceneIndex    int32             `json:"scene_index"`
			ConfigSHA256  string            `json:"config_sha256"`
			Sources       []json.RawMessage `json:"source_resources"`
		} `json:"trigger_bindings"`
	}
	data, err := os.ReadFile("testdata/strike-audio/sunless-cell.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &source); err != nil || len(source.Triggers) != 3 {
		t.Fatal("missing independent ordinary trigger source fixture", err)
	}
	for _, trigger := range source.Triggers {
		registry, err := strconv.ParseUint(trigger.Registry, 16, 32)
		if err != nil || trigger.Family != 29 || len(trigger.ConfigSHA256) != 64 || len(trigger.Sources) != 1 {
			t.Fatal("invalid source-qualified trigger", trigger, err)
		}
		key := StorySensorKey{uint32(registry), trigger.Family, trigger.Index}
		if binding, ok := trial.scenes[trigger.SceneIndex].bindings[key]; !ok || binding.ID != trigger.ID {
			t.Fatal("production adapter does not resolve the source-qualified trigger", trigger, binding)
		}
	}
	core := &selectedAccountCore{Catalog: "sunless-cell", Role: SelectedAccountPrimaryStream,
		Selection: installedStrikeActivities[288].Selection, Definition: trial.activity.Global}
	projected := 0
	refresh := func() {
		t.Helper()
		snapshot := trial.runtime.Snapshot()
		for _, command := range snapshot.Pending[projected:] {
			if command.Type != "objective.activate" && command.Type != "encounter.activate" || strings.HasPrefix(command.Objective, "strike.") {
				continue
			}
			sensors, err := trial.spec.Effects(command, snapshot.State)
			if err != nil {
				t.Fatal(err)
			}
			for _, sensor := range sensors {
				if sensor.Family != 5 {
					continue
				}
				key, err := sensor.sensorKey(core.Catalog)
				if err != nil {
					t.Fatal(err)
				}
				if _, _, err := core.applyMissionSensorCommand(key, sensor.State, sensor.Restart, uint32(trial.serial)); err != nil {
					t.Fatal(err)
				}
			}
		}
		projected = len(snapshot.Pending)
		// A real constructor/serializer refresh must keep unearned authority
		// stopped even when the registered script emits no command.
		if _, err := core.buildDestinationSensorSnapshot(24, true, true); err != nil {
			t.Fatal(err)
		}
	}
	entry, banter := StorySensorKey{0x822c64ec, 5, 7}, StorySensorKey{0x822c64ec, 5, 8}
	assertStopped := func(key StorySensorKey) {
		t.Helper()
		if state, ok := core.MissionAuthority[key].(SequenceSensorState); !ok || state.Marker != SequenceStoppedMarker || state.StartTick != -1 {
			t.Fatal("unearned Crypts cue has active authority", key, core.MissionAuthority[key])
		}
	}
	trial.send("strike.scene.ready", map[string]any{"id": "founts"})
	trial.send("strike.trigger", map[string]any{"name": "crypts-entry"})
	trial.send("strike.trigger", map[string]any{"name": "bridge"})
	refresh()
	assertStopped(entry)
	assertStopped(banter)
	sunlessAudioEnterCrypts(trial)
	refresh()
	assertStopped(entry)
	assertStopped(banter)
	for _, values := range []map[string]any{
		{"name": "crypts-entry", "epoch": -1},
		{"name": "crypts-entry", "scene": "asylum"},
		{"name": "bridge", "observationEpoch": 99},
		{"name": "crypts-entry", "observationEpoch": 99},
		{"name": "pt_enter_bosspit"},
	} {
		trial.send("strike.trigger", values)
		refresh()
		assertStopped(entry)
		assertStopped(banter)
	}
	trial.send("strike.trigger", map[string]any{"name": "crypts-entry"})
	refresh()
	startedEntry := core.MissionAuthority[entry].(SequenceSensorState)
	if startedEntry.Marker != 0 || startedEntry.StartTick < 0 {
		t.Fatal("owned entry did not request the installed guidance", startedEntry)
	}
	assertStopped(banter)
	trial.send("strike.trigger", map[string]any{"name": "bridge"})
	refresh()
	startedBanter := core.MissionAuthority[banter].(SequenceSensorState)
	if startedBanter.Marker != 0 || startedBanter.StartTick < 0 {
		t.Fatal("owned bridge did not request the client-owned banter sequence", startedBanter)
	}
	for _, kind := range []string{"strike.trigger", "strike.observation.restarted", "strike.trigger"} {
		trial.send(kind, map[string]any{"name": "crypts-entry"})
		trial.send("strike.trigger", map[string]any{"name": "bridge"})
		refresh()
		if got := core.MissionAuthority[entry].(SequenceSensorState); got.StartTick != startedEntry.StartTick {
			t.Fatal("refresh restarted earned entry narration", got, startedEntry)
		}
		if got := core.MissionAuthority[banter].(SequenceSensorState); got.StartTick != startedBanter.StartTick {
			t.Fatal("refresh restarted earned native banter selection", got, startedBanter)
		}
	}
}

func TestSunlessCellAudioOrdinaryRouteCannotLeakIntoSwordQuest(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, sunlessCellSwordQuestDefinition(), sunlessCellVariantSpec(true))
	sunlessAudioEnterCrypts(trial)
	trial.send("strike.trigger", map[string]any{"name": "crypts-entry"})
	trial.send("strike.trigger", map[string]any{"name": "bridge"})
	trial.send("strike.trigger", map[string]any{"name": "descended"})
	for _, command := range trial.runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && strings.HasPrefix(command.Objective, "presentation/") {
			t.Fatal("ordinary narration leaked into the sword quest", command)
		}
	}
	if trial.runtime.Snapshot().State["phase"] != "darkblade" {
		t.Fatal("variant guard altered the separate quest's earned progression")
	}
}
