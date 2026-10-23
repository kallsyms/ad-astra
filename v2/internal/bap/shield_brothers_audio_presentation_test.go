package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

// The inputs are admitted contract events, not retail packets or a playback
// simulator. Every output executes the registered script and production effect
// projection; the synthetic step clock cannot be compared with video seconds.
func TestShieldBrothersAudioRuntimeDriver(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, shieldBrothersDefinition(), shieldBrothersSpec())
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
				key, err := command.sensorKey("shield-brothers")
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
	send := func(label, kind string, data map[string]any) {
		t.Helper()
		trial.send(kind, data)
		record(label)
	}
	scene := func(name string) { send("enter-"+name, "strike.scene.ready", map[string]any{"id": name}) }
	trigger := func(label, name string) { send(label, "strike.trigger", map[string]any{"name": name}) }
	actor := func(label, name string, body int) {
		send(label, "strike.actor", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4, "bodyVitality": body, "retired": false})
	}
	clear := func(label string, names ...string) { trial.clear(names...); record(label) }
	record("ready")
	scene("mausoleum")
	trigger("tracking-before-hold", "hold-entry")
	scene("hold")
	trigger("hold-owned", "hold-entry")
	trigger("hold-duplicate", "hold-entry")
	send("tank-old-epoch", "strike.trigger", map[string]any{"name": "tank-reveal", "epoch": 0})
	trigger("tank-owned", "tank-reveal")
	trigger("tank-duplicate", "tank-reveal")
	trial.killFixed(96, "tank")
	record("tank-terminal")
	scene("deck")
	trigger("bridge-owned", "bridge-entry")
	trigger("bridge-duplicate", "bridge-entry")
	trigger("core-approach-owned", "core-approach")
	scene("narthex")
	trigger("core-entry-owned", "core-entry")
	clear("arena-cleared", "sq_psions01", "sq_phalanx01", "sq_legionary01")
	send("scan-owned", "strike.object", map[string]any{"name": "scan", "generation": 3, "authorityGeneration": 3,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	actor("melee-positive", "melee", 8)
	actor("melee-retreat", "melee", 7)
	clear("intermission-one", "sq_enforcers_lite01", "sq_legionary02")
	actor("mortar-positive", "mortar", 8)
	actor("mortar-retreat", "mortar", 7)
	clear("intermission-two", "sq_enforcers_heavy01", "sq_centurion01")
	trial.killFixed(80, "melee")
	record("melee-terminal")
	trial.killFixed(80, "mortar")
	record("mortar-terminal")
	send("results", "mission.countdown.elapsed", nil)
	if phase := trial.runtime.Snapshot().State["phase"]; phase != "postgame" {
		t.Fatal("full registered flow did not reach Results", phase)
	}
	result := map[string]any{"schema_version": 1, "runtime_kind": "offline_contract_driver",
		"presentation_emissions": emissions, "steps": steps,
		"limits": []string{"Admitted synthetic events, not retail packet replay or native gameplay", "Production effect projection, not audible playback", "Step clock is not the source recording clock", "Unrecovered bridge-anchor death/reminder/music producers are outside trusted coverage"}}
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("D1_AUDIO_RUNTIME_JSON=%s", data)
	t.Logf("%d real-runtime F5 emissions across %d steps", len(emissions), len(steps))
}

func TestShieldBrothersAudioRevealRequiresOwnedTriggerAndSurvivesRefresh(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, shieldBrothersDefinition(), shieldBrothersSpec())
	var source struct {
		Triggers []struct {
			ID, Registry  string
			Family, Index int
			SceneIndex    int32             `json:"scene_index"`
			ConfigSHA256  string            `json:"config_sha256"`
			Sources       []json.RawMessage `json:"source_resources"`
		} `json:"trigger_bindings"`
	}
	data, err := os.ReadFile("testdata/strike-audio/shield-brothers.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &source); err != nil || len(source.Triggers) != 5 {
		t.Fatal("missing independently extracted trigger sources", err)
	}
	for _, trigger := range source.Triggers {
		registry, err := strconv.ParseUint(trigger.Registry, 16, 32)
		if err != nil || trigger.Family != 29 || len(trigger.ConfigSHA256) != 64 || len(trigger.Sources) != 1 {
			t.Fatal("invalid source-qualified trigger fixture", trigger, err)
		}
		key := StorySensorKey{uint32(registry), trigger.Family, trigger.Index}
		if binding, ok := trial.scenes[trigger.SceneIndex].bindings[key]; !ok || binding.ID != trigger.ID {
			t.Fatal("source-qualified trigger was not resolved by the production adapter", trigger, binding)
		}
	}
	core := &selectedAccountCore{Catalog: "shield-brothers", Role: SelectedAccountPrimaryStream,
		Selection: installedStrikeActivities[291].Selection, Definition: trial.activity.Global}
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
		// Force the real scene constructor/serializer even on no-command paths.
		// An empty script outbox alone does not establish stopped authority.
		if _, err := core.buildDestinationSensorSnapshot(96, true, true); err != nil {
			t.Fatal(err)
		}
	}
	tank := StorySensorKey{0xd1edbe7a, 5, 5}
	tracking := StorySensorKey{0xd1edbe7a, 5, 4}
	assertStopped := func(key StorySensorKey) {
		t.Helper()
		if state, ok := core.MissionAuthority[key].(SequenceSensorState); !ok || state.Marker != SequenceStoppedMarker || state.StartTick != -1 {
			t.Fatal("unearned source acquired active sequence authority", key, core.MissionAuthority[key])
		}
	}
	trial.send("strike.scene.ready", map[string]any{"id": "hold"})
	refresh()
	assertStopped(tank)
	assertStopped(tracking)
	for _, values := range []map[string]any{
		{"name": "tank-reveal", "epoch": 0},
		{"name": "tank-reveal", "scene": "deck"},
		{"name": "tank-reveal", "observationEpoch": 99},
		{"name": "core-entry"},
	} {
		trial.send("strike.trigger", values)
		refresh()
		assertStopped(tank)
	}
	trial.send("strike.trigger", map[string]any{"name": "hold-entry"})
	refresh()
	if core.MissionAuthority[tracking].(SequenceSensorState).Marker != 0 {
		t.Fatal("owned Hold entry did not request tracking narration")
	}
	assertStopped(tank)
	trial.send("strike.trigger", map[string]any{"name": "tank-reveal"})
	refresh()
	started := core.MissionAuthority[tank].(SequenceSensorState)
	if started.Marker != 0 || started.StartTick < 0 {
		t.Fatal("owned reveal did not start the actual installed tank controller", started)
	}
	for _, kind := range []string{"strike.trigger", "strike.observation.restarted", "strike.trigger"} {
		trial.send(kind, map[string]any{"name": "tank-reveal"})
		refresh()
		retained := core.MissionAuthority[tank].(SequenceSensorState)
		if retained.StartTick != started.StartTick || retained.Marker != started.Marker {
			t.Fatal("duplicate/observation refresh restarted the earned narrative age", retained, started)
		}
	}
}

func TestShieldBrothersAudioOrdinarySourceCannotAlterQuestPolicy(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, shieldBrothersShotgunQuestDefinition(), shieldBrothersVariantSpec(true))
	trial.send("strike.scene.ready", map[string]any{"id": "hold"})
	trial.send("strike.trigger", map[string]any{"name": "hold-entry"})
	trial.send("strike.trigger", map[string]any{"name": "tank-reveal"})
	for _, command := range trial.runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && strings.HasPrefix(command.Objective, "presentation/") {
			t.Fatal("ordinary narration leaked into the separately registered shotgun quest", command)
		}
	}
}
