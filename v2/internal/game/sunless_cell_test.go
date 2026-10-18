package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestSunlessCellRunesWavesAndOptionalCorridor(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.SunlessCellDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	serial := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		serial++
		if data == nil {
			data = map[string]any{}
		}
		state := runtime.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		data["sequence"] = serial
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	phase := func(want string) {
		t.Helper()
		if got := runtime.Snapshot().State["phase"]; got != want {
			t.Fatalf("phase %v, want %s", got, want)
		}
	}
	rune := func(name string, revision int, authorityActive bool) {
		send("strike.object", map[string]any{"name": name, "generation": 3, "authorityGeneration": 3,
			"authorityInteractionRevision": 1, "authorityInteractionActive": authorityActive,
			"interactionRevision": revision, "interactionActive": true})
	}
	clear := func(names ...string) {
		for _, name := range names {
			send("strike.squad", map[string]any{"name": name, "generation": 2, "authorityGeneration": 2,
				"quota": []int{1}, "consumedByTemplate": []int{1}})
		}
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "crypts"})
	send("strike.trigger", map[string]any{"name": "descended"})
	phase("approach")
	send("strike.scene.ready", map[string]any{"id": "founts"})
	clear("sq_wizard1", "sq_wizard2", "sq_anchor_wizard")
	send("strike.scene.ready", map[string]any{"id": "asylum"})
	rune("rune_right", 0, false)
	rune("rune_left", 1, true)
	phase("runes")
	rune("rune_left", 1, false)
	rune("rune_left", 1, false)
	phase("runes")
	// Re-entry restarts the incomplete encounter; the old left rune is not
	// permission to skip half of the new attempt.
	send("strike.scene.ready", map[string]any{"id": "founts"})
	send("strike.scene.ready", map[string]any{"id": "asylum"})
	rune("rune_right", 1, false)
	phase("runes")
	rune("rune_left", 1, false)
	phase("defense")
	clear("sq_door_bouncer", "sq_door_enforcer", "sq_door_guardian")
	if runtime.Snapshot().State["wave"] != float64(1) {
		t.Fatal("future defense skipped an active wave")
	}
	clear("sq_terrace_left", "sq_terrace_right")
	clear("sq_suppress_left", "sq_suppress_right")
	clear("sq_stormers_weak", "sq_stormers_strong")
	phase("defense")
	clear("sq_door_bouncer", "sq_door_enforcer", "sq_door_guardian")
	phase("travel")
	// A fresh scene constructor closes the exit by default. Backtracking
	// must restore the earned opening without demanding the runes again.
	send("strike.scene.ready", map[string]any{"id": "founts"})
	send("strike.scene.ready", map[string]any{"id": "asylum"})
	phase("travel")
	opened := 0
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "encounter.activate" && command.Objective == "asylum_open" {
			opened++
		}
	}
	if opened != 2 {
		t.Fatal("completed Asylum exit was not restored after re-entry")
	}
	send("strike.scene.ready", map[string]any{"id": "crypts"})
	// No Shrieker kills are required to reach the bridge or the cell.
	send("strike.trigger", map[string]any{"name": "bridge"})
	send("strike.trigger", map[string]any{"name": "descended"})
	phase("darkblade")
	send("combat.report", map[string]any{"kind": "death", "solo": false})
	if runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("one fireteam death interrupted everyone")
	}
	send("strike.actor", map[string]any{"name": "darkblade", "generation": 4, "authorityGeneration": 4,
		"bodyVitality": 2, "shieldVitality": 0, "retired": false})
	if runtime.Snapshot().State["enraged"] != true || runtime.Snapshot().State["bossAdds"] != float64(3) {
		t.Fatal("rapid damage lost health crossings")
	}
	send("strike.actor", map[string]any{"name": "darkblade", "generation": 4, "authorityGeneration": 4,
		"bodyVitality": 0, "shieldVitality": 0, "retired": true})
	phase("darkblade")
	send("strike.actor.killed", map[string]any{"name": "darkblade", "authorityGeneration": 4, "killed": true, "requiresDeathWitness": true})
	phase("darkblade")
	send("strike.actor", map[string]any{"name": "darkblade", "generation": 4, "authorityGeneration": 4,
		"bodyVitality": 0, "shieldVitality": 0, "retired": false})
	phase("mission_complete")
	send("strike.actor.killed", map[string]any{"name": "darkblade", "authorityGeneration": 4, "killed": true})
	count := 0
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "activity.complete" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("got %d completion awards", count)
	}
}

func TestSunlessCellFountsRequiresCurrentWizardCohorts(t *testing.T) {
	trial := newDreadnaughtQuestTrial(t, game.SunlessCellDefinition())
	trial.send("activity.ready", nil)
	// A later scene is not permission to skip the opening encounter.
	trial.send("strike.scene.ready", map[string]any{"id": "asylum"})
	if trial.count("encounter.activate", "runes_arm") != 0 {
		t.Fatal("unearned Asylum admission armed the runes")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "founts"})
	trial.clear("sq_initial_lower", "sq_initial_thrall01", "sq_main_trooper")
	trial.send("strike.squad", map[string]any{"name": "sq_wizard1", "generation": 1,
		"authorityGeneration": 2, "quota": []int{1, 1}, "consumedByTemplate": []int{1, 1}})
	trial.send("strike.squad", map[string]any{"name": "sq_wizard1", "generation": 2,
		"authorityGeneration": 2, "quota": []int{1, 1}, "consumedByTemplate": []int{1, 0}})
	trial.clear("sq_wizard2", "sq_anchor_wizard")
	if trial.count("encounter.activate", "founts_open") != 0 {
		t.Fatal("unrelated, stale or partial demand opened the Founts door")
	}
	trial.send("strike.squad", map[string]any{"name": "sq_wizard1", "generation": 2,
		"authorityGeneration": 2, "quota": []int{1, 1}, "consumedByTemplate": []int{1, 1}})
	trial.clear("sq_wizard1")
	if trial.count("encounter.activate", "founts_open") != 1 ||
		trial.runtime.Snapshot().State["fountsComplete"] != true {
		t.Fatal("current complete Wizard cohorts did not open the door exactly once")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "asylum"})
	if trial.count("encounter.activate", "runes_arm") != 1 {
		t.Fatal("earned opening did not admit the rune encounter")
	}
}

func TestSunlessCellFountsRetryAndReentryPreserveOnlyEarnedOpening(t *testing.T) {
	for _, boundary := range []string{"retry", "reentry"} {
		t.Run(boundary, func(t *testing.T) {
			trial := newDreadnaughtQuestTrial(t, game.SunlessCellDefinition())
			trial.send("activity.ready", nil)
			trial.send("strike.scene.ready", map[string]any{"id": "founts"})
			trial.clear("sq_wizard1", "sq_wizard2")
			stale := trial.runtime.Snapshot().State
			if boundary == "retry" {
				trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
				trial.send("strike.checkpoint.retry", map[string]any{"epoch": stale["sceneEpoch"].(float64) + 1})
			} else {
				trial.send("strike.scene.ready", map[string]any{"id": "mausoleum"})
				trial.send("strike.scene.ready", map[string]any{"id": "founts"})
			}
			trial.clear("sq_anchor_wizard")
			if err := trial.runtime.Dispatch(t.Context(), game.Event{ID: "stale-founts", Type: "strike.squad", Data: map[string]any{
				"scene": "founts", "epoch": stale["sceneEpoch"], "observationEpoch": stale["observationEpoch"],
				"sequence": 100, "name": "sq_wizard1", "generation": 2, "authorityGeneration": 2,
				"quota": []int{1}, "consumedByTemplate": []int{1},
			}}); err != nil {
				t.Fatal(err)
			}
			if trial.count("encounter.activate", "founts_open") != 0 ||
				trial.count("encounter.activate", "founts_reset") != 2 {
				t.Fatal("unfinished opening survived a reset or stale observation")
			}
			trial.clear("sq_wizard1", "sq_wizard2")
			trial.send("strike.scene.ready", map[string]any{"id": "asylum"})
			trial.send("strike.scene.ready", map[string]any{"id": "founts"})
			trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
			trial.send("strike.checkpoint.retry", map[string]any{"epoch": trial.runtime.Snapshot().State["sceneEpoch"].(float64) + 1})
			if trial.count("encounter.activate", "founts_open") != 3 ||
				trial.count("encounter.activate", "founts_reset") != 2 ||
				trial.runtime.Snapshot().State["phase"] != "approach" ||
				trial.runtime.Snapshot().State["fountsComplete"] != true ||
				trial.runtime.Snapshot().State["asylumComplete"] != false {
				t.Fatal("current Founts restore lost earned opening or borrowed later Asylum completion")
			}
		})
	}
}

func TestSunlessCellLifecycleRejectsStaleSceneAndUnownedRetry(t *testing.T) {
	trial := newDreadnaughtQuestTrial(t, game.SunlessCellDefinition())
	trial.send("activity.ready", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "founts"})
	epoch := trial.runtime.Snapshot().State["sceneEpoch"].(float64)
	trial.send("strike.scene.ready", map[string]any{"id": "mausoleum", "epoch": epoch - 1})
	trial.send("strike.scene.ready", map[string]any{"id": "mausoleum", "observationEpoch": -1})
	trial.send("strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
	if trial.runtime.Snapshot().State["scene"] != "founts" ||
		trial.count("encounter.activate", "founts_reset") != 1 {
		t.Fatal("stale scene or uninterrupted retry changed the opening")
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	trial.send("strike.scene.ready", map[string]any{"id": "mausoleum"})
	trial.send("strike.checkpoint.retry", map[string]any{"scene": "asylum", "epoch": epoch + 1})
	trial.send("strike.checkpoint.retry", map[string]any{"epoch": epoch})
	if trial.runtime.Snapshot().State["scene"] != "founts" ||
		trial.count("encounter.activate", "founts_reset") != 1 {
		t.Fatal("foreign/stale retry or interrupted travel reset the opening")
	}
	// Match the real handshake shape: scene and next scene epoch only.
	if err := trial.runtime.Dispatch(t.Context(), game.Event{ID: "owned-retry", Type: "strike.checkpoint.retry",
		Data: map[string]any{"scene": "founts", "epoch": epoch + 1}}); err != nil {
		t.Fatal(err)
	}
	if trial.runtime.Snapshot().State["interrupted"] != false ||
		trial.runtime.Snapshot().State["sceneEpoch"] != epoch+1 ||
		trial.count("encounter.activate", "founts_reset") != 2 {
		t.Fatal("owned next-epoch handshake did not reset the incomplete encounter")
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	trial.send("player.respawned", map[string]any{"epoch": epoch})
	if trial.runtime.Snapshot().State["interrupted"] != true {
		t.Fatal("old respawn resumed the current encounter")
	}
	trial.send("player.respawned", nil)
	if trial.runtime.Snapshot().State["interrupted"] != false ||
		trial.count("encounter.activate", "founts_reset") != 2 {
		t.Fatal("ordinary owned respawn did not resume without a hard-wipe reconstruction")
	}
}
