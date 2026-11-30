package game_test

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestShieldBrothersRequiresTankScanBothRoundsAndDeaths(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.ShieldBrothersDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	sequence := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		sequence++
		if data == nil {
			data = map[string]any{}
		}
		state := runtime.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		data["sequence"] = sequence
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(sequence), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	phase := func(want string) {
		t.Helper()
		if got := runtime.Snapshot().State["phase"]; got != want {
			t.Fatalf("phase %v, want %s", got, want)
		}
	}
	actor := func(name string, vitality int, retired bool) {
		send("strike.actor", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4,
			"bodyVitality": vitality, "shieldVitality": 0, "retired": retired})
	}
	kill := func(name string) {
		send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 4,
			"killed": true, "requiresDeathWitness": true})
	}
	clear := func(names ...string) {
		for _, name := range names {
			send("strike.squad", map[string]any{"name": name, "generation": 2, "authorityGeneration": 2,
				"quota": []int{1}, "consumedByTemplate": []int{1}})
		}
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "narthex"})
	phase("approach")
	send("strike.scene.ready", map[string]any{"id": "hold"})
	actor("tank", 0, true)
	kill("tank")
	phase("tank")
	actor("tank", 0, false)
	phase("travel")
	send("strike.scene.ready", map[string]any{"id": "narthex"})
	clear("sq_enforcers_lite01", "sq_legionary02")
	phase("arena")
	clear("sq_psions01", "sq_phalanx01", "sq_legionary01")
	phase("scan")
	send("strike.object", map[string]any{"name": "scan", "generation": 3, "authorityGeneration": 3,
		"authorityInteractionRevision": 1, "authorityInteractionActive": true,
		"interactionRevision": 1, "interactionActive": true})
	phase("scan")
	send("strike.object", map[string]any{"name": "scan", "generation": 3, "authorityGeneration": 3,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false,
		"interactionRevision": 1, "interactionActive": true})
	phase("melee")
	actor("melee", 8, false)
	phase("melee")
	actor("melee", 6, false)
	phase("intermission_1")
	clear("sq_enforcers_lite01", "sq_legionary02")
	phase("mortar")
	actor("mortar", 7, false)
	phase("intermission_2")
	clear("sq_enforcers_heavy01", "sq_centurion01")
	phase("joint")
	actor("melee", 0, true)
	kill("melee")
	if runtime.Snapshot().State["empowered"] != "" {
		t.Fatal("retirement empowered the other brother without a native death witness")
	}
	actor("melee", 0, false)
	if runtime.Snapshot().State["empowered"] != "mortar" {
		t.Fatal("first real death did not empower the survivor")
	}
	send("strike.scene.ready", map[string]any{"id": "deck"})
	send("strike.scene.ready", map[string]any{"id": "narthex"})
	if runtime.Snapshot().State["empowered"] != "mortar" {
		t.Fatal("normal backtracking reset the survivor's earned phase")
	}
	phase("joint")
	kill("mortar")
	phase("joint")
	actor("mortar", 0, false)
	phase("mission_complete")
	kill("mortar")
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

func TestShieldBrothersSoloBurstWaitsForBoundTerminalWitness(t *testing.T) {
	runtime, err := game.OpenDefinition(t.Context(), t.Name(), "guardian", game.ShieldBrothersDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	sequence := 0
	send := func(kind string, data map[string]any) {
		t.Helper()
		sequence++
		state := runtime.Snapshot().State
		data["scene"], data["epoch"], data["observationEpoch"] = state["scene"], state["sceneEpoch"], state["observationEpoch"]
		data["sequence"] = sequence
		if err := runtime.Dispatch(t.Context(), game.Event{ID: fmt.Sprint(sequence), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	kill := func(name string) {
		send("strike.actor.killed", map[string]any{"name": name, "authorityGeneration": 6,
			"killed": true, "requiresDeathWitness": true})
	}
	terminal := func(name string) {
		send("strike.actor", map[string]any{"name": name, "authorityGeneration": 6, "generation": 6,
			"retired": false, "bodyVitality": 0})
	}
	clear := func(names ...string) {
		for _, name := range names {
			send("strike.squad", map[string]any{"name": name, "generation": 2, "authorityGeneration": 2,
				"quota": []int{1}, "consumedByTemplate": []int{1}})
		}
	}
	send("activity.ready", map[string]any{})
	send("strike.scene.ready", map[string]any{"id": "hold"})
	kill("tank")
	terminal("tank")
	send("strike.scene.ready", map[string]any{"id": "narthex"})
	clear("sq_psions01", "sq_phalanx01", "sq_legionary01")
	send("strike.object", map[string]any{"name": "scan", "generation": 3, "authorityGeneration": 3,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false,
		"interactionRevision": 1, "interactionActive": true})
	for _, round := range []struct {
		name, next string
		cohort     []string
	}{
		{"melee", "intermission_1", []string{"sq_enforcers_lite01", "sq_legionary02"}},
		{"mortar", "intermission_2", []string{"sq_enforcers_heavy01", "sq_centurion01"}},
	} {
		// The incident can arrive before the actor's first bound sense. Neither
		// an unbound default nor the incident alone may end the solo round.
		kill(round.name)
		if got := runtime.Snapshot().State["phase"]; got != round.name {
			t.Fatalf("incident alone advanced %s to %v", round.name, got)
		}
		terminal(round.name)
		if got := runtime.Snapshot().State["phase"]; got != round.next {
			t.Fatalf("terminal %s remained in %v, want %s", round.name, got, round.next)
		}
		clear(round.cohort...)
	}
	if got := runtime.Snapshot().State["phase"]; got != "mission_complete" {
		t.Fatalf("both burst deaths did not finish the joint stage: %v", got)
	}
}

func TestShieldBrothersRejectsStaleSceneAndUnownedCheckpointRetry(t *testing.T) {
	trial := newDreadnaughtQuestTrial(t, game.ShieldBrothersDefinition())
	trial.startShield()
	state := trial.runtime.Snapshot().State
	epoch, observation := state["sceneEpoch"].(float64), state["observationEpoch"].(float64)
	for _, data := range []map[string]any{
		{"id": "deck", "epoch": epoch - 1},
		{"id": "deck", "observationEpoch": observation + 1},
	} {
		trial.send("strike.scene.ready", data)
	}
	trial.send("strike.checkpoint.retry", map[string]any{"epoch": epoch + 1})
	if got := trial.runtime.Snapshot().State["phase"]; got != "joint" {
		t.Fatalf("stale scene/uninterrupted retry changed joint to%v", got)
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	trial.send("strike.scene.ready", map[string]any{"id": "deck"})
	for _, data := range []map[string]any{
		{"scene": "hold", "epoch": epoch + 1}, {"epoch": epoch}, {"epoch": epoch + 2},
	} {
		trial.send("strike.checkpoint.retry", data)
	}
	state = trial.runtime.Snapshot().State
	if state["scene"] != "narthex" || state["sceneEpoch"] != epoch || state["interrupted"] != true || state["phase"] != "joint" {
		t.Fatal("interrupted attempt accepted stale/foreign retry or scene change")
	}
	// Dispatch exactly the shared handshake shape, without synthetic observation
	// metadata. Genuine reconstruction resets the arena and advances once.
	if err := trial.runtime.Dispatch(t.Context(), game.Event{ID: "owned-reload", Type: "strike.checkpoint.retry", Data: map[string]any{"scene": "narthex", "epoch": epoch + 1}}); err != nil {
		t.Fatal(err)
	}
	state = trial.runtime.Snapshot().State
	if state["phase"] != "arena" || state["sceneEpoch"] != epoch+1 || state["interrupted"] != false {
		t.Fatal("owned next-epoch retry failed to reset the arena")
	}
	trial.send("strike.checkpoint.retry", map[string]any{"epoch": epoch + 2})
	if trial.runtime.Snapshot().State["sceneEpoch"] != epoch+1 {
		t.Fatal("duplicate/uninterrupted retry advanced again")
	}
}

func TestShieldBrothersOrdinaryObjectiveAndEarnedRetry(t *testing.T) {
	for _, quest := range []bool{false, true} {
		definition := game.ShieldBrothersDefinition()
		if quest {
			definition = game.ShieldBrothersShotgunQuestDefinition()
		}
		h := openMission(t, definition)
		h.dispatch("activity.created", nil)
		h.dispatch("activity.ready", nil)
		h.dispatch("strike.scene.ready", map[string]any{"id": "hold"})
		want := "hold"
		if quest {
			want = "tank"
		}
		if !h.hasCommand("objective.activate", want) {
			t.Fatalf("missing initial objective %s (quest=%v)", want, quest)
		}
		if !quest && h.hasCommand("objective.activate", "tank") {
			t.Fatal("ordinary admission exposed tank objective before reveal")
		}
		h.dispatch("strike.trigger", map[string]any{"name": "tank-reveal", "epoch": 0})
		if !quest && h.snapshot().State["tankRevealed"] != false {
			t.Fatal("stale trigger earned reveal")
		}
		h.dispatch("combat.report", map[string]any{"kind": "death", "solo": true})
		h.dispatch("strike.checkpoint.retry", map[string]any{"epoch": h.snapshot().State["sceneEpoch"].(float64) + 1})
		if !quest && h.snapshot().State["tankRevealed"] != true {
			t.Fatal("tank checkpoint required an already-passed volume")
		}
	}
}
