package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestNexusRequiresItsThreeServitorsAndSixArenaGuards(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.NexusDefinition(), nil)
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
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	clear := func(name string, generation int) {
		t.Helper()
		send("strike.squad", map[string]any{"name": name, "sequence": serial + 1, "authorityGeneration": 2,
			"generation": generation, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	wantPhase := func(phase string) {
		t.Helper()
		if got := runtime.Snapshot().State["phase"]; got != phase {
			t.Fatalf("phase=%v, want %s", got, phase)
		}
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "engineering"})
	send("combat.report", map[string]any{"kind": "death", "solo": false})
	if runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("one fireteam death interrupted the shared encounter")
	}
	clear("optional_dreg", 2)
	clear("servitor_1", 2)
	clear("servitor_2", 2)
	clear("servitor_3", 1) // A retired cohort cannot open the current gate.
	wantPhase("servitors")
	clear("servitor_3", 2)
	wantPhase("travel")
	send("strike.scene.ready", map[string]any{"id": "ruins"})
	for i := 1; i <= 5; i++ {
		clear(fmt.Sprintf("guard_%d", i), 2)
	}
	send("strike.actor.killed", map[string]any{"name": "sekrion", "authorityGeneration": 2, "killed": true})
	wantPhase("guards")
	clear("guard_6", 2)
	wantPhase("boss")
	send("strike.actor.killed", map[string]any{"name": "enforcer", "authorityGeneration": 2, "killed": true})
	wantPhase("boss")
	// Actual terminal boss death completes while the optional population remains.
	send("strike.actor.killed", map[string]any{"name": "sekrion", "authorityGeneration": 2, "killed": true})
	wantPhase("mission_complete")
	send("strike.actor.killed", map[string]any{"name": "sekrion", "authorityGeneration": 2, "killed": true})
	completions := 0
	for _, command := range runtime.Snapshot().Pending {
		if command.Type == "activity.complete" {
			completions++
		}
	}
	if completions != 1 {
		t.Fatalf("completion emitted %d times", completions)
	}
	send("mission.countdown.elapsed", nil)
	wantPhase("postgame")
}

func TestNexusWipeRestartsCurrentEncounterButKeepsServitorGateEarned(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.NexusDefinition(), nil)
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
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(serial), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "engineering"})
	for i := 1; i <= 3; i++ {
		send("strike.squad", map[string]any{"name": fmt.Sprintf("servitor_%d", i), "sequence": 1,
			"authorityGeneration": 1, "generation": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	send("strike.scene.ready", map[string]any{"id": "ruins"})
	for i := 1; i <= 6; i++ {
		send("strike.squad", map[string]any{"name": fmt.Sprintf("guard_%d", i), "sequence": 1,
			"authorityGeneration": 1, "generation": 1, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	send("strike.observation.restarted", nil)
	if runtime.Snapshot().State["phase"] != "boss" {
		t.Fatal("transport replacement reset earned encounter progress")
	}
	send("strike.checkpoint.retry", nil)
	state := runtime.Snapshot().State
	if state["phase"] != "guards" || state["engineeringComplete"] != true {
		t.Fatal("wipe did not reconstruct the arena while retaining the earlier gate")
	}
	send("strike.actor.killed", map[string]any{"name": "sekrion", "authorityGeneration": 1, "killed": true})
	if runtime.Snapshot().State["completed"] == true {
		t.Fatal("late previous-attempt boss death completed the retry")
	}
	for i := 1; i <= 6; i++ {
		send("strike.squad", map[string]any{"name": fmt.Sprintf("guard_%d", i), "sequence": 2,
			"authorityGeneration": 2, "generation": 2, "quota": []int{1}, "consumedByTemplate": []int{1}})
	}
	send("strike.scene.ready", map[string]any{"id": "dig_site"})
	send("strike.scene.ready", map[string]any{"id": "ruins"})
	if runtime.Snapshot().State["phase"] != "guards" {
		t.Fatal("returning to an unloaded arena left a boss phase without reconstructed populations")
	}
}

func TestNexusLedgeHazardRequiresOccupancyAndCannotRespawnAfterCompletion(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.NexusDefinition(), nil)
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
	clear := func(name string) {
		send("strike.squad", map[string]any{"name": name, "authorityGeneration": 1, "generation": 1,
			"quota": []int{1}, "consumedByTemplate": []int{1}, "atUnixMilli": 1000})
	}
	spawns := func() int {
		count := 0
		for _, command := range runtime.Snapshot().Pending {
			if command.Type == "encounter.activate" && command.Objective == "nexus_enforcer" {
				count++
			}
		}
		return count
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "engineering"})
	for i := 1; i <= 3; i++ {
		clear(fmt.Sprintf("servitor_%d", i))
	}
	send("strike.scene.ready", map[string]any{"id": "ruins"})
	for i := 1; i <= 6; i++ {
		clear(fmt.Sprintf("guard_%d", i))
	}
	send("strike.monitor", map[string]any{"name": "upper_ledge", "count": 0, "all": true})
	if spawns() != 0 {
		t.Fatal("vacuously all-matched empty ledge spawned a hazard")
	}
	send("strike.monitor", map[string]any{"name": "upper_ledge", "count": 1})
	send("strike.monitor", map[string]any{"name": "upper_ledge", "count": 2})
	if spawns() != 1 {
		t.Fatal("occupied ledge must admit only one live enforcer")
	}
	clear("enforcer")
	state := runtime.Snapshot().State
	deadline, revision := state["enforcerDeadline"], state["enforcerRevision"]
	send("strike.monitor", map[string]any{"name": "upper_ledge", "count": 0})
	send("strike.enforcer.elapsed", map[string]any{"deadline": deadline, "revision": revision, "atUnixMilli": 40000})
	if spawns() != 1 {
		t.Fatal("departed players left a stale hazard deadline")
	}
	send("strike.monitor", map[string]any{"name": "upper_ledge", "count": 1})
	clear("enforcer")
	state = runtime.Snapshot().State
	deadline, revision = state["enforcerDeadline"], state["enforcerRevision"]
	send("strike.actor.killed", map[string]any{"name": "sekrion", "authorityGeneration": 1, "killed": true})
	send("strike.enforcer.elapsed", map[string]any{"deadline": deadline, "revision": revision, "atUnixMilli": 50000})
	if spawns() != 2 || runtime.Snapshot().State["completed"] != true {
		t.Fatalf("terminal Sekrion death did not stop the optional hazard: spawns=%d state=%#v", spawns(), runtime.Snapshot().State)
	}
}
