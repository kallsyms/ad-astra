package bap

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func willAudioDoorTrial(t *testing.T) (*earnedCheckpointTrial, *db.Store) {
	t.Helper()
	store, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "will-audio.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	spec := willOfCrotaSpec()
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", spec.Definition(), store)
	if err != nil {
		t.Fatal(err)
	}
	trial := &earnedCheckpointTrial{t: t, runtime: runtime, activity: willOfCrotaDefinition(), spec: spec, scenes: scenes}
	trial.send("activity.created", nil)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "terrestrial"})
	for _, names := range [][]string{
		{"sq_fallen_initial01", "sq_fallen_initial02", "sq_fallen_initial03", "sq_fallen_shanks"},
		{"sq_hive_trash00", "sq_hive_trash01", "sq_hive_trash04", "sq_hive_trash05"},
		{"sq_fallen_captain02", "sq_fallen_stealth", "sq_hive_trash06"},
		{"sq_phase02_initial01", "sq_phase02_initial02", "sq_fallen_sniper01", "sq_fallen_sniper02"},
		{"sq_phase02_reinforce01", "sq_phase02_reinforce01_1", "sq_phase02_reinforce02", "sq_phase02_reinforce02_1"},
		{"sq_objective_endsquad"},
	} {
		trial.clear(names...)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "jovian"})
	if trial.runtime.Snapshot().State["phase"] != "jovian_door" {
		t.Fatal("earned defense route did not reach the Jovian Ghost door")
	}
	return trial, store
}

func willAudioBossCount(commands []game.Command) int {
	count := 0
	for _, command := range commands {
		if command.Type == "encounter.activate" && command.Objective == "presentation/boss" {
			count++
		}
	}
	return count
}

func TestWillAudioRevealUsesIndependentSourceVolume(t *testing.T) {
	var source struct {
		Scenario string
		Trigger  struct {
			Key, Name     string
			Family, Index int
		}
		Volumes []struct{ Minimum, Maximum [3]float32 }
	}
	raw, err := os.ReadFile("testdata/strike-audio/will-of-crota.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	if source.Scenario != "80cb8120" || len(source.Volumes) != 2 || source.Trigger.Key != "74d68dd5" ||
		source.Volumes[0].Maximum[1] >= source.Volumes[1].Minimum[1] {
		t.Fatal("independent first-appearance and final-arena volumes lost their distinct scope")
	}
	scenes, err := willOfCrotaSpec().resolve()
	if err != nil {
		t.Fatal(err)
	}
	binding := scenes[80].bindings[StorySensorKey{willJovian, source.Trigger.Family, source.Trigger.Index}]
	if binding.ID != "omnigul_reveal" || binding.Name != source.Trigger.Name {
		t.Fatal("reveal input is not bound to the independently extracted first-appearance volume", binding)
	}
	scene, err := destinationPackageScene("will-of-crota", 80)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "will-of-crota", Role: SelectedAccountPrimaryStream}
	if err := willOfCrotaDefinition().Mission.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	state, found := core.MissionAuthority[StorySensorKey{0x63a7c9c8, 5, 15}].(SequenceSensorState)
	if !found || state.Marker != SequenceStoppedMarker || state.StartTick != -1 {
		t.Fatal("cold constructor played future pursuit narrative", state)
	}
}

func TestWillAudioBossCueRequiresEarnedRevealAndRemainsOnce(t *testing.T) {
	trial, store := willAudioDoorTrial(t)
	trial.send("strike.trigger", map[string]any{"name": "omnigul_reveal"})
	if willAudioBossCount(trial.runtime.Snapshot().Pending) != 0 {
		t.Fatal("reveal before the earned Ghost door played narrative")
	}
	refresh, err := willOfCrotaEffects(game.Command{Type: "objective.activate", Objective: "jovian"}, trial.runtime.Snapshot().State)
	if err != nil || len(refresh) == 0 {
		t.Fatal("Ghost-door objective was not actually projected", err)
	}
	for _, command := range refresh {
		if command.Family == 5 && command.Name == "md_020_70" {
			t.Fatal("door restoration played future narrative", command)
		}
	}
	trial.send("strike.interaction", map[string]any{"name": "jovian_ghost"})
	state := trial.runtime.Snapshot().State
	for _, invalid := range []map[string]any{
		{"name": "omnigul_reveal", "scene": "terrestrial"},
		{"name": "omnigul_reveal", "epoch": state["sceneEpoch"].(float64) - 1},
		{"name": "omnigul_reveal", "observationEpoch": state["observationEpoch"].(float64) - 1},
	} {
		trial.send("strike.trigger", invalid)
	}
	if willAudioBossCount(trial.runtime.Snapshot().Pending) != 0 {
		t.Fatal("door opening, foreign scene or stale epoch played narrative")
	}
	trial.send("strike.trigger", map[string]any{"name": "omnigul_reveal"})
	saved := trial.runtime.Snapshot()
	if saved.State["phase"] != "pursuit" || willAudioBossCount(saved.Pending) != 1 {
		t.Fatal("first appearance lacks the existing cue or advanced the final boss early")
	}
	reopened, err := game.OpenDefinition(t.Context(), saved.ID, saved.Owner, trial.spec.Definition(), store)
	if err != nil {
		t.Fatal(err)
	}
	trial.runtime = reopened
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.trigger", map[string]any{"name": "omnigul_reveal"})
	trial.send("strike.trigger", map[string]any{"name": "final_chamber"})
	if snapshot := trial.runtime.Snapshot(); snapshot.State["phase"] != "omnigul" || willAudioBossCount(snapshot.Pending) != 1 {
		t.Fatal("VM reopen, observation restart or final entry duplicated the cue or lost final admission")
	}
	if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	trial.death()
	core, retry := trial.resetRetry(80)
	if willAudioBossCount(retry) != 0 || trial.runtime.Snapshot().State["phase"] != "jovian_door" {
		t.Fatal("retry replayed narrative or bypassed the Ghost door")
	}
	door := earnedCheckpointSensor(t, trial.activity.Catalog, willScenario, "o_dome_hive_gate01", 4)
	if core.MissionAuthority[door].(ObjectInitialState).Arguments[0].Fields.Channel2Target != 0 {
		t.Fatal("retry did not restore the actual closed Ghost door")
	}
	trial.send("strike.trigger", map[string]any{"name": "omnigul_reveal"})
	trial.send("strike.interaction", map[string]any{"name": "jovian_ghost"})
	trial.send("strike.trigger", map[string]any{"name": "omnigul_reveal"})
	if willAudioBossCount(trial.runtime.Snapshot().Pending) != 0 {
		t.Fatal("checkpoint replayed delivered narrative")
	}
}

func TestWillAudioFullScriptSourceEvidence(t *testing.T) {
	trial, _ := willAudioDoorTrial(t)
	trial.send("strike.interaction", map[string]any{"name": "jovian_ghost"})
	door := willAudioBossCount(trial.runtime.Snapshot().Pending)
	trial.send("strike.trigger", map[string]any{"name": "omnigul_reveal"})
	reveal := willAudioBossCount(trial.runtime.Snapshot().Pending)
	trial.send("strike.trigger", map[string]any{"name": "hillside"})
	trial.send("strike.trigger", map[string]any{"name": "final_hillside"})
	trial.send("strike.trigger", map[string]any{"name": "final_chamber"})
	final := willAudioBossCount(trial.runtime.Snapshot().Pending)
	trial.killFixed(80, "omnigul_final")
	trial.send("mission.countdown.elapsed", nil)
	if trial.runtime.Snapshot().State["phase"] != "postgame" {
		t.Fatal("qualified final actor death did not reach Results")
	}
	var emissions []map[string]any
	for _, command := range trial.runtime.Snapshot().Pending {
		if command.Type != "encounter.activate" || !strings.HasPrefix(command.Objective, "presentation/") {
			continue
		}
		projected, err := willOfCrotaEffects(command, trial.runtime.Snapshot().State)
		if err != nil {
			t.Fatal(err)
		}
		for _, cue := range projected {
			if strings.HasPrefix(cue.Name, "music_") {
				continue
			}
			key, err := cue.sensorKey("will-of-crota")
			if err != nil {
				t.Fatal(err)
			}
			state := cue.State.(SequenceSensorState)
			emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:%d:%d", key.Key, key.Variant, key.Index),
				"controller_name": cue.Name, "marker": state.Marker, "arguments": state.Arguments, "source": t.Name()})
		}
	}
	want := []string{"md_010_20", "md_010_60", "md_020_70", "md_020_100"}
	if len(emissions) != len(want) {
		t.Fatal("full earned route omitted an independently bound narrative", emissions)
	}
	for index, name := range want {
		if emissions[index]["controller_name"] != name {
			t.Fatal("full route narrative identity/order changed", emissions)
		}
	}
	checks := []map[string]any{
		{"id": "boss-not-at-door", "passed": door == 0, "actual_count": door},
		{"id": "boss-at-first-reveal", "passed": reveal == 1, "actual_count": reveal},
		{"id": "no-new-boss-cue-at-final-entry", "passed": final == reveal, "actual_count": final - reveal},
	}
	data, err := json.Marshal(map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions, "causal_checks": checks,
		"limits": []string{"Actual registered script and effect projection; synthetic source-qualified trigger premises", "Causal checks are observed runtime counts, not independent proof of retail predicate or audio timing"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("STRIKE_AUDIO_RUNTIME_JSON %s", data)
}
