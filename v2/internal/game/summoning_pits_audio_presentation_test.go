package game_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func pitsAudioSend(t *testing.T, runtime *game.Instance, serial *int, kind string, data map[string]any) {
	t.Helper()
	*serial += 1
	if data == nil {
		data = map[string]any{}
	}
	state := runtime.Snapshot().State
	for key, stateKey := range map[string]string{"scene": "scene", "epoch": "sceneEpoch", "observationEpoch": "observationEpoch"} {
		if _, supplied := data[key]; !supplied {
			data[key] = state[stateKey]
		}
	}
	if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(*serial), Type: kind, Data: data}); err != nil {
		t.Fatal(err)
	}
}

func pitsAudioCueCount(runtime *game.Instance, cue string) int {
	count := 0
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "presentation/"+cue {
			count++
		}
	}
	return count
}

func TestSummoningPitsAudioNarrativeVolumesReplaceSceneEntryGuesses(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.SummoningPitsDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	serial := 0
	send := func(kind string, data map[string]any) { pitsAudioSend(t, runtime, &serial, kind, data) }
	send("activity.created", nil)
	send("activity.ready", nil)
	send("strike.trigger", map[string]any{"name": "narrative-landing"})
	if pitsAudioCueCount(runtime, "landing") != 0 {
		t.Fatal("pre-admission report acquired narrative intent")
	}
	send("strike.scene.ready", map[string]any{"id": "route-2"})
	for _, cue := range []string{"landing", "arrival", "gate", "closer"} {
		if pitsAudioCueCount(runtime, cue) != 0 {
			t.Fatal("scene readiness guessed a narrative volume", cue)
		}
	}
	for _, badScope := range []map[string]any{
		{"scene": "gatehouse"}, {"epoch": float64(999)}, {"observationEpoch": float64(999)},
	} {
		badScope["name"] = "narrative-landing"
		send("strike.trigger", badScope)
	}
	if pitsAudioCueCount(runtime, "landing") != 0 {
		t.Fatal("foreign or stale trigger acquired narrative intent")
	}
	send("strike.trigger", map[string]any{"name": "narrative-landing"})
	send("strike.trigger", map[string]any{"name": "narrative-landing"})
	send("strike.trigger", map[string]any{"name": "narrative-descent"})
	send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	if pitsAudioCueCount(runtime, "gate") != 0 {
		t.Fatal("Gatehouse entry spoke before the distinct locked-door volume")
	}
	send("strike.trigger", map[string]any{"name": "narrative-gate"})
	send("strike.trigger", map[string]any{"name": "narrative-closer"})
	if pitsAudioCueCount(runtime, "landing") != 1 || pitsAudioCueCount(runtime, "arrival") != 1 ||
		pitsAudioCueCount(runtime, "gate") != 1 || pitsAudioCueCount(runtime, "closer") != 0 {
		t.Fatal("distinct source volumes lost identity, duplicated or skipped the gate prerequisite")
	}

	// Real script events earn the gate; no checkpoint or counter is written.
	send("strike.interaction", map[string]any{"name": "gate-ghost"})
	for _, name := range []string{"sq_wave_left01", "sq_wave_left_sustain01", "sq_wave_right01", "sq_wave_right_sustain01", "sq_wave_left03", "sq_wave_right03", "sq_wave_rear03", "sq_wave_boss"} {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 3,
			"authorityGeneration": 3, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	send("strike.trigger", map[string]any{"name": "narrative-closer"})
	if pitsAudioCueCount(runtime, "closer") != 1 || runtime.Snapshot().State["gateComplete"] != true {
		t.Fatal("earned gate and lower-hall volume did not produce the installed line")
	}
	raw, err := json.Marshal(runtime.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	runtime, err = game.OpenDefinition(t.Context(), t.Name(), "guardian", game.SummoningPitsDefinition(), &definitionStore{state: raw})
	if err != nil {
		t.Fatal(err)
	}
	send("strike.observation.restarted", nil)
	send("strike.trigger", map[string]any{"name": "narrative-closer"})
	if pitsAudioCueCount(runtime, "closer") != 1 {
		t.Fatal("durable reopen or observer replacement repeated once-only narration")
	}
	send("strike.scene.ready", map[string]any{"id": "route-5"})
	send("strike.scene.ready", map[string]any{"id": "gatehouse"})
	send("strike.trigger", map[string]any{"name": "narrative-landing"})
	send("strike.trigger", map[string]any{"name": "narrative-descent"})
	if pitsAudioCueCount(runtime, "landing") != 1 || pitsAudioCueCount(runtime, "arrival") != 1 {
		t.Fatal("return travel replayed approach narration")
	}
	send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
	if runtime.Snapshot().State["interrupted"] != true {
		t.Fatal("declared Gatehouse checkpoint wipe was not exercised")
	}
	epoch := runtime.Snapshot().State["sceneEpoch"].(float64)
	send("strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
	send("strike.trigger", map[string]any{"name": "narrative-closer"})
	if pitsAudioCueCount(runtime, "closer") != 1 || runtime.Snapshot().State["gateComplete"] != true {
		t.Fatal("checkpoint retry replayed narration or lost earned gate progress")
	}
}
