package bap

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

// Existing checkpoint helpers drive the real registered strike. This fixture
// admits synthetic observations; it does not claim original retail F5 inputs.
func saberAudioArenaTrial(t *testing.T, quest bool) (*earnedCheckpointTrial, *db.Store) {
	t.Helper()
	store, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "saber-audio.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	activity := fallenSaberDefinition()
	if quest {
		activity = fallenSaberSleeperQuestDefinition()
	}
	spec := *activity.Adapter.inventorySpec
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", spec.Definition(), store)
	if err != nil {
		t.Fatal(err)
	}
	trial := &earnedCheckpointTrial{t: t, runtime: runtime, activity: activity, spec: spec, scenes: scenes}
	trial.send("activity.created", nil)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "warsat"})
	trial.send("strike.object", map[string]any{"name": "warsat_ghost", "atUnixMilli": 1000, "generation": 4, "authorityGeneration": 4,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	trial.send("strike.monitor", map[string]any{"name": "warsat_ring", "count": 1, "atUnixMilli": 1000})
	earnSaberCheckpointCapture(trial)
	trial.send("strike.ghost-link", map[string]any{"name": "shore_ghost", "restartRevision": 1, "authorityRevision": 1, "scanning": false, "normalizedProgress": 1.05})
	trial.send("strike.scene.ready", map[string]any{"id": "bunker"})
	trial.clear("sq_mind_a_fodder", "sq_mind_a_fallen", "sq_mind_a_fallen_1", "sq_mind_a_fallen_anchor")
	trial.send("strike.object", map[string]any{"name": "coolant", "generation": 4, "authorityGeneration": 4, "hasLiveEntity": false, "boundDead": true})
	trial.send("strike.object", map[string]any{"name": "deposit", "generation": 4, "authorityGeneration": 4,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	trial.send("strike.scene.ready", map[string]any{"id": "arena"})
	if trial.runtime.Snapshot().State["phase"] != "arena_guards" {
		t.Fatal("earned route did not reach guards")
	}
	return trial, store
}

func saberBossIntroCount(commands []game.Command) int {
	count := 0
	for _, command := range commands {
		if command.Type == "encounter.activate" && command.Objective == "presentation/boss-intro" {
			count++
		}
	}
	return count
}

func TestFallenSaberAudioBossIntroRequiresBothEarnedGuardsAndSurvivesReopen(t *testing.T) {
	trial, store := saberAudioArenaTrial(t, false)
	if saberBossIntroCount(trial.runtime.Snapshot().Pending) != 0 {
		t.Fatal("intro preceded arena guard completion")
	}
	trial.clear("sq_intro_servitor_1")
	trial.send("strike.squad", map[string]any{"name": "sq_intro_servitor_2", "generation": 3, "authorityGeneration": 4,
		"quota": []int{1}, "consumedByTemplate": []int{1}})
	trial.send("strike.squad", map[string]any{"name": "sq_intro_servitor_2", "generation": 4, "authorityGeneration": 4,
		"quota": []int{0}, "consumedByTemplate": []int{0}})
	if state := trial.runtime.Snapshot(); state.State["phase"] != "arena_guards" || saberBossIntroCount(state.Pending) != 0 {
		t.Fatal("stale generation or zero demand manufactured the intro", state.State)
	}
	guardRefresh, err := fallenSaberEffects(game.Command{Type: "encounter.activate", Objective: "arena_guards"}, trial.runtime.Snapshot().State)
	if err != nil || len(guardRefresh) == 0 {
		t.Fatal("guard demand was not actually projected", err)
	}
	for _, command := range guardRefresh {
		if command.Family == 5 && command.State.(SequenceSensorState).Marker != SequenceStoppedMarker {
			t.Fatal("guard projection released a future narrative", command)
		}
	}
	trial.clear("sq_intro_servitor_2")
	saved := trial.runtime.Snapshot()
	if saved.State["phase"] != "boss" || saberBossIntroCount(saved.Pending) != 1 {
		t.Fatal("earned boss release lacks one intro")
	}
	spawn, intro := -1, -1
	for index, command := range saved.Pending {
		if command.Type == "encounter.activate" && command.Objective == "saber" {
			spawn = index
		}
		if command.Objective == "presentation/boss-intro" {
			intro = index
		}
	}
	if spawn < 0 || intro <= spawn {
		t.Fatal("intro was queued before the earned boss demand")
	}
	reopened, err := game.OpenDefinition(t.Context(), saved.ID, saved.Owner, trial.spec.Definition(), store)
	if err != nil {
		t.Fatal(err)
	}
	trial.runtime = reopened
	trial.send("strike.observation.restarted", nil)
	trial.clear("sq_intro_servitor_1", "sq_intro_servitor_2")
	if saberBossIntroCount(trial.runtime.Snapshot().Pending) != 1 {
		t.Fatal("VM/observation reopen duplicated the retained intro")
	}

	if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	trial.death()
	trial.resetRetry(40)
	trial.clear("sq_intro_servitor_1", "sq_intro_servitor_2")
	if saberBossIntroCount(trial.runtime.Snapshot().Pending) != 0 {
		t.Fatal("earned checkpoint replayed delivered narrative")
	}
}

func TestFallenSaberAudioBossIntroColdConstructorAndQuestIsolation(t *testing.T) {
	scene, err := destinationPackageScene("fallen-saber", 40)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "fallen-saber", Role: SelectedAccountPrimaryStream}
	if err := fallenSaberDefinition().Adapter.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{0x43d0e587, 5, 38}
	initial, found := core.MissionAuthority[key].(SequenceSensorState)
	if !found || initial.Marker != SequenceStoppedMarker || initial.StartTick != -1 {
		t.Fatal("cold constructor did not stop the newly opted-in intro", initial)
	}
	trial, _ := saberAudioArenaTrial(t, true)
	trial.clear("sq_intro_servitor_1", "sq_intro_servitor_2")
	if trial.runtime.Snapshot().State["phase"] != "boss" || saberBossIntroCount(trial.runtime.Snapshot().Pending) != 0 {
		t.Fatal("ordinary intro leaked into the Sleeper quest policy")
	}
}

func logSaberAudioEvidence(t *testing.T, trial *earnedCheckpointTrial) {
	t.Helper()
	// Actually project every retained narrative through the production adapter.
	// Its synthetic event clock is deliberately absent from the audio ledger.
	var emissions []map[string]any
	for _, command := range trial.runtime.Snapshot().Pending {
		if command.Type != "encounter.activate" || !strings.HasPrefix(command.Objective, "presentation/") {
			continue
		}
		commands, err := fallenSaberEffects(command, trial.runtime.Snapshot().State)
		if err != nil {
			t.Fatal(err)
		}
		for _, cue := range commands {
			if cue.Family != 5 || cue.Name == "cue1" || cue.Name == "cue2" {
				continue
			}
			key, err := cue.sensorKey("fallen-saber")
			if err != nil {
				t.Fatal(err)
			}
			state := cue.State.(SequenceSensorState)
			emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:%d:%d", key.Key, key.Variant, key.Index), "controller_name": cue.Name,
				"marker": state.Marker, "arguments": state.Arguments, "source": t.Name()})
		}
	}
	data, err := json.Marshal(map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions,
		"limits": []string{"Real registered script and effect projection; synthetic admitted observations", "No retail/native audio, physics or video-clock registration"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("STRIKE_AUDIO_RUNTIME_JSON %s", data)
}

func TestFallenSaberAudioFullScriptSourceEvidence(t *testing.T) {
	trial, _ := saberAudioArenaTrial(t, false)
	trial.clear("sq_intro_servitor_1", "sq_intro_servitor_2")
	trial.killFixed(40, "saber")
	trial.send("mission.countdown.elapsed", nil)
	if trial.runtime.Snapshot().State["phase"] != "postgame" {
		t.Fatal("earned boss death did not reach Results")
	}
	logSaberAudioEvidence(t, trial)
}
