package game_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func shadowAudioSend(t *testing.T, runtime *game.Instance, serial *int, kind string, data map[string]any) {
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

func shadowAudioCueCount(runtime *game.Instance, cue string) int {
	count := 0
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "presentation/"+cue {
			count++
		}
	}
	return count
}

func TestShadowThiefAudioOwnedVolumesAndEarnedBoarding(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.ShadowThiefDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	serial := 0
	send := func(kind string, data map[string]any) { shadowAudioSend(t, runtime, &serial, kind, data) }
	trigger := func(name string) { send("strike.trigger", map[string]any{"name": name}) }
	send("activity.created", nil)
	send("activity.ready", nil)
	trigger("narrative-lift-exit")
	if shadowAudioCueCount(runtime, "lift-field") != 0 {
		t.Fatal("unadmitted trigger acquired narrative intent")
	}
	send("strike.scene.ready", map[string]any{"id": "launch-tubes"})
	if shadowAudioCueCount(runtime, "arrival") != 1 || shadowAudioCueCount(runtime, "lift-field") != 0 {
		t.Fatal("scene allocation replaced the distinct exit volume or lost existing arrival")
	}
	for _, scope := range []map[string]any{{"scene": "warrens"}, {"epoch": float64(99)}, {"observationEpoch": float64(99)}} {
		scope["name"] = "narrative-lift-exit"
		send("strike.trigger", scope)
	}
	if shadowAudioCueCount(runtime, "lift-field") != 0 {
		t.Fatal("foreign or stale exit report started the line")
	}
	trigger("narrative-upper-lift")
	trigger("narrative-lift-exit")
	trigger("narrative-lift-exit")
	if shadowAudioCueCount(runtime, "lift-field") != 1 || shadowAudioCueCount(runtime, "challenge") != 0 {
		t.Fatal("exit volume duplicated narration or borrowed a different scene's trigger")
	}
	send("strike.scene.ready", map[string]any{"id": "warrens"})
	trigger("narrative-upper-lift")
	for _, name := range []string{"sq_captain", "sq_vandals_right", "sq_sniper_rock", "sq_vandal_sword_left", "sq_vandal_sword_right"} {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 7,
			"authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	trigger("narrative-upper-lift")
	for sequence, vitality := range []int{14, 6} {
		send("strike.actor", map[string]any{"name": "warrens-taniks", "sequence": sequence + 1,
			"generation": 7, "authorityGeneration": 7, "bodyVitality": vitality, "retired": false})
	}
	if runtime.Snapshot().State["boardingEarned"] != true || shadowAudioCueCount(runtime, "challenge") != 0 {
		t.Fatal("first introduction or retreat guessed upper-lift narration", runtime.Snapshot().State)
	}
	send("strike.trigger", map[string]any{"name": "narrative-upper-lift", "scene": "launch-tubes"})
	send("strike.trigger", map[string]any{"name": "narrative-upper-lift", "epoch": float64(99)})
	if shadowAudioCueCount(runtime, "challenge") != 0 {
		t.Fatal("earned progression admitted a stale or foreign upper-lift report")
	}
	trigger("narrative-upper-lift")
	trigger("narrative-upper-lift")
	if shadowAudioCueCount(runtime, "challenge") != 1 {
		t.Fatal("earned upper-lift volume failed or repeated its native sequence")
	}
	raw, err := json.Marshal(runtime.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	runtime, err = game.OpenDefinition(t.Context(), t.Name(), "guardian", game.ShadowThiefDefinition(), &definitionStore{state: raw})
	if err != nil {
		t.Fatal(err)
	}
	send("strike.observation.restarted", nil)
	trigger("narrative-upper-lift")
	send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
	if runtime.Snapshot().State["interrupted"] != true {
		t.Fatal("earned boarding checkpoint wipe was not exercised")
	}
	epoch := runtime.Snapshot().State["sceneEpoch"].(float64)
	send("strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
	trigger("narrative-upper-lift")
	send("strike.scene.ready", map[string]any{"id": "launch-tubes"})
	trigger("narrative-lift-exit")
	send("strike.scene.ready", map[string]any{"id": "warrens"})
	trigger("narrative-upper-lift")
	if shadowAudioCueCount(runtime, "lift-field") != 1 || shadowAudioCueCount(runtime, "challenge") != 1 || runtime.Snapshot().State["boardingEarned"] != true {
		t.Fatal("durable reopen, reconnect, checkpoint or return travel replayed narrative speech")
	}
}

func TestShadowThiefAudioLegacyReturnDoesNotInventHistoricalApproach(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.ShadowThiefDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	serial := 0
	send := func(kind string, data map[string]any) { shadowAudioSend(t, runtime, &serial, kind, data) }
	send("activity.created", nil)
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "warrens"})
	for _, name := range []string{"sq_captain", "sq_vandals_right", "sq_sniper_rock", "sq_vandal_sword_left", "sq_vandal_sword_right"} {
		send("strike.squad", map[string]any{"name": name, "sequence": 1, "generation": 7,
			"authorityGeneration": 7, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	for sequence, vitality := range []int{14, 6} {
		send("strike.actor", map[string]any{"name": "warrens-taniks", "sequence": sequence + 1,
			"generation": 7, "authorityGeneration": 7, "bodyVitality": vitality, "retired": false})
	}
	legacyBoard := runtime.Snapshot()
	delete(legacyBoard.State, "presentationKetchEntered")
	legacyBoard.Pending = nil
	rawBoard, err := json.Marshal(legacyBoard)
	if err != nil {
		t.Fatal(err)
	}
	runtime, err = game.OpenDefinition(t.Context(), t.Name(), "guardian", game.ShadowThiefDefinition(), &definitionStore{state: rawBoard})
	if err != nil {
		t.Fatal(err)
	}
	send("strike.trigger", map[string]any{"name": "narrative-upper-lift"})
	if shadowAudioCueCount(runtime, "challenge") != 0 {
		t.Fatal("legacy board snapshot guessed whether historical upper-lift narration was pending")
	}
	send("strike.scene.ready", map[string]any{"id": "ketch"})
	saved := runtime.Snapshot()
	// Model the actual earlier shape after earning boarding, without fabricating
	// encounter progress or retroactively adding a cue to the durable ledger.
	for key := range saved.State {
		if key == "presentationCues" || key == "presentationKetchEntered" {
			delete(saved.State, key)
		}
	}
	saved.Pending = nil
	raw, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	runtime, err = game.OpenDefinition(t.Context(), t.Name(), "guardian", game.ShadowThiefDefinition(), &definitionStore{state: raw})
	if err != nil {
		t.Fatal(err)
	}
	send("strike.scene.ready", map[string]any{"id": "launch-tubes"})
	send("strike.trigger", map[string]any{"name": "narrative-lift-exit"})
	send("strike.scene.ready", map[string]any{"id": "warrens"})
	send("strike.trigger", map[string]any{"name": "narrative-upper-lift"})
	if shadowAudioCueCount(runtime, "lift-field") != 0 || shadowAudioCueCount(runtime, "challenge") != 0 ||
		runtime.Snapshot().State["boardingEarned"] != true || runtime.Snapshot().State["phase"] != "board" {
		t.Fatal("legacy return invented historical approach narration or lost earned traversal", runtime.Snapshot().State)
	}
}
