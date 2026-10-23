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

// Use the existing earned-checkpoint observations and the registered script.
// These synthetic observations do not claim retail audio or physics coverage.
func echoAudioArenaTrial(t *testing.T) (*earnedCheckpointTrial, *db.Store) {
	t.Helper()
	store, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "echo-audio.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	spec := echoChamberSpec()
	scenes, err := spec.resolve()
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", spec.Definition(), store)
	if err != nil {
		t.Fatal(err)
	}
	trial := &earnedCheckpointTrial{t: t, runtime: runtime, activity: echoChamberDefinition(), spec: spec, scenes: scenes}
	trial.send("activity.created", nil)
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "campus"})
	trial.clear("sq_charge_guard[0]", "sq_charge_guard[1]")
	for gate := range 3 {
		echoCheckpointDeposit(trial, fmt.Sprintf("southern_deposit_%d", gate))
	}
	trial.send("strike.scene.ready", map[string]any{"id": "steps"})
	echoCheckpointDeposit(trial, "north_deposit")
	trial.send("strike.scene.ready", map[string]any{"id": "tracker"})
	if trial.runtime.Snapshot().State["phase"] != "arena" {
		t.Fatal("earned route did not reach the initial harpies")
	}
	return trial, store
}

func echoCapacitorCount(commands []game.Command) int {
	count := 0
	for _, command := range commands {
		if command.Type == "encounter.activate" && command.Objective == "presentation/capacitor" {
			count++
		}
	}
	return count
}

func TestEchoAudioCapacitorRequiresEarnedReleaseAndSurvivesReopen(t *testing.T) {
	trial, store := echoAudioArenaTrial(t)
	if echoCapacitorCount(trial.runtime.Snapshot().Pending) != 0 {
		t.Fatal("capacitor narrative preceded the initial arena clear")
	}
	trial.clear("sq_initial_harpies[0]")
	trial.send("strike.squad", map[string]any{"name": "sq_initial_harpies[1]", "generation": 3, "authorityGeneration": 4,
		"quota": []int{1}, "consumedByTemplate": []int{1}})
	trial.send("strike.squad", map[string]any{"name": "sq_initial_harpies[1]", "generation": 4, "authorityGeneration": 4,
		"quota": []int{0}, "consumedByTemplate": []int{0}})
	if snapshot := trial.runtime.Snapshot(); snapshot.State["phase"] != "arena" || echoCapacitorCount(snapshot.Pending) != 0 {
		t.Fatal("partial, stale or zero-demand clear released a narrative", snapshot.State)
	}
	refresh, err := echoChamberEffects(game.Command{Type: "encounter.activate", Objective: "arena_initial"}, trial.runtime.Snapshot().State)
	if err != nil || len(refresh) == 0 {
		t.Fatal("initial arena demand was not projected", err)
	}
	for _, command := range refresh {
		if command.Family == 5 {
			t.Fatal("arena restoration emitted a future narrative", command)
		}
	}
	trial.clear("sq_initial_harpies[1]")
	saved := trial.runtime.Snapshot()
	if saved.State["phase"] != "initial_charge" || echoCapacitorCount(saved.Pending) != 1 {
		t.Fatal("earned initial charge release lacks one capacitor narrative")
	}
	charge, narrative := -1, -1
	for index, command := range saved.Pending {
		if command.Type == "encounter.activate" && command.Objective == "initial_charge" {
			charge = index
		}
		if command.Objective == "presentation/capacitor" {
			narrative = index
		}
	}
	if charge < 0 || narrative <= charge {
		t.Fatal("narrative preceded the charge's activation demand")
	}
	reopened, err := game.OpenDefinition(t.Context(), saved.ID, saved.Owner, trial.spec.Definition(), store)
	if err != nil {
		t.Fatal(err)
	}
	trial.runtime = reopened
	trial.send("strike.observation.restarted", nil)
	trial.clear("sq_initial_harpies[0]", "sq_initial_harpies[1]")
	if echoCapacitorCount(trial.runtime.Snapshot().Pending) != 1 {
		t.Fatal("VM reopen or repeated observations duplicated the narrative")
	}
	if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	trial.death()
	_, retry := trial.resetRetry(200)
	if echoCapacitorCount(retry) != 0 {
		t.Fatal("checkpoint construction replayed an already delivered narrative")
	}
	trial.clear("sq_initial_harpies[0]", "sq_initial_harpies[1]")
	if trial.runtime.Snapshot().State["phase"] != "initial_charge" || echoCapacitorCount(trial.runtime.Snapshot().Pending) != 0 {
		t.Fatal("earned checkpoint clear lost the charge or replayed narrative")
	}
	// The actual projector still restores the initial carry object at this phase.
	commands, err := echoChamberEffects(game.Command{Type: "encounter.activate", Objective: "initial_charge"}, trial.runtime.Snapshot().State)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, command := range commands {
		if command.Family == 4 && command.Registry == echoMission && command.Name == "boss_tracker_phase.pf_carry_initial.carry_object" {
			found = command.State.(ObjectInitialState).Enabled
		}
	}
	if !found {
		t.Fatal("checkpoint restoration did not restore the earned carry object")
	}
}

func TestEchoAudioColdConstructorKeepsCapacitorStopped(t *testing.T) {
	scene, err := destinationPackageScene("echo-chamber", 200)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: "echo-chamber", Role: SelectedAccountPrimaryStream}
	if err := echoChamberDefinition().Mission.InitializeScene(core, scene); err != nil {
		t.Fatal(err)
	}
	state, found := core.MissionAuthority[StorySensorKey{0xde6a20d5, 5, 8}].(SequenceSensorState)
	if !found || state.Marker != SequenceStoppedMarker || state.StartTick != -1 {
		t.Fatal("cold scene constructor started future capacitor narrative", state)
	}
}

func TestEchoAudioFullScriptSourceEvidence(t *testing.T) {
	trial, _ := echoAudioArenaTrial(t)
	trial.clear("sq_initial_harpies[0]", "sq_initial_harpies[1]")
	echoCheckpointDeposit(trial, "initial_deposit")
	trial.killFixed(200, "restorative_mind")
	trial.send("mission.countdown.elapsed", nil)
	if trial.runtime.Snapshot().State["phase"] != "postgame" {
		t.Fatal("qualified boss death did not reach Results")
	}
	var emissions []map[string]any
	for _, command := range trial.runtime.Snapshot().Pending {
		if command.Type != "encounter.activate" || !strings.HasPrefix(command.Objective, "presentation/") {
			continue
		}
		projected, err := echoChamberEffects(command, trial.runtime.Snapshot().State)
		if err != nil {
			t.Fatal(err)
		}
		for _, cue := range projected {
			key, err := cue.sensorKey("echo-chamber")
			if err != nil {
				t.Fatal(err)
			}
			state := cue.State.(SequenceSensorState)
			emissions = append(emissions, map[string]any{"controller_key": fmt.Sprintf("%08x:%d:%d", key.Key, key.Variant, key.Index),
				"controller_name": cue.Name, "marker": state.Marker, "arguments": state.Arguments, "source": t.Name()})
		}
	}
	data, err := json.Marshal(map[string]any{"runtime_kind": "offline_contract_driver", "presentation_emissions": emissions,
		"limits": []string{"Real registered script and effect projection; synthetic admitted observations", "No retail/native audio, physics or video-clock registration"}})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("STRIKE_AUDIO_RUNTIME_JSON %s", data)
}
