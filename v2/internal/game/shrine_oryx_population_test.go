package game_test

import (
	"encoding/json"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func shrineOryxReinforcementCommands(run *game.Instance) []string {
	var result []string
	for _, command := range run.Snapshot().Pending {
		if command.Type == "encounter.activate" &&
			(command.Objective == "reinforcements-1" || command.Objective == "reinforcements-2") {
			result = append(result, command.Objective)
		}
	}
	return result
}

func shrineOryxBody(send func(string, map[string]any), sequence, body int, changes map[string]any) {
	event := map[string]any{"name": "sardok", "sequence": sequence,
		"generation": 1, "authorityGeneration": 1, "bodyVitality": body, "retired": false}
	for key, value := range changes {
		event[key] = value
	}
	send("strike.actor", event)
}

func TestShrineOryxReinforcementsRequireCurrentPositiveBossDamage(t *testing.T) {
	for _, test := range []struct {
		name    string
		body    int
		changes map[string]any
	}{
		{"above seventy percent", 11, nil},
		{"unbound full default", 15, nil},
		{"zero default", 0, nil},
		{"retired body", 6, map[string]any{"retired": true}},
		{"foreign generation", 6, map[string]any{"generation": 2}},
		{"old observation", 6, map[string]any{"observationEpoch": -1}},
		{"wrong boss", 6, map[string]any{"name": "frigoris"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			run, send := shrineOryxReachBoss(t)
			shrineOryxBody(send, 1, test.body, test.changes)
			if len(shrineOryxReinforcementCommands(run)) != 0 {
				t.Fatal("unqualified damage released optional troops")
			}
		})
	}
	run, send := shrineOryxTrial(t)
	shrineOryxBody(send, 1, 6, nil)
	if len(shrineOryxReinforcementCommands(run)) != 0 {
		t.Fatal("pre-Ghost boss report released optional troops")
	}
}

func TestShrineOryxReinforcementCrossingsAreOrderedAndOnceOnly(t *testing.T) {
	for _, skipFirst := range []bool{false, true} {
		t.Run(map[bool]string{false: "separate crossings", true: "both crossings in one getter"}[skipFirst], func(t *testing.T) {
			run, send := shrineOryxReachBoss(t)
			if !skipFirst {
				shrineOryxBody(send, 1, 10, nil)
				if got := shrineOryxReinforcementCommands(run); len(got) != 1 || got[0] != "reinforcements-1" {
					t.Fatal("first representable seventy-percent crossing", got)
				}
				shrineOryxBody(send, 2, 7, nil)
				if len(shrineOryxReinforcementCommands(run)) != 1 {
					t.Fatal("second round released above forty percent")
				}
			}
			shrineOryxBody(send, 3, 6, nil)
			shrineOryxBody(send, 3, 5, nil)
			shrineOryxBody(send, 2, 4, nil)
			shrineOryxBody(send, 4, 5, nil)
			got := shrineOryxReinforcementCommands(run)
			if len(got) != 2 || got[0] != "reinforcements-1" || got[1] != "reinforcements-2" {
				t.Fatal("crossings were postponed, duplicated or reordered", got)
			}
			if run.Snapshot().State["phase"] != "kill-sardok" {
				t.Fatal("optional population advanced a required objective")
			}
		})
	}
}

func TestShrineOryxOptionalClearsPersistAcrossFreshReentry(t *testing.T) {
	run, send := shrineOryxReachBoss(t)
	// Future source controller reports do not consume the later round.
	chamberNightQuota(send, "sq_minions_c_trooper_a", 1, 1, []int{2})
	cleared := run.Snapshot().State["clearedGroups"].(map[string]any)
	if cleared["sq_minions_c_trooper_a"] == true {
		t.Fatal("unreleased future cohort was accepted")
	}
	shrineOryxBody(send, 1, 10, nil)
	chamberNightQuota(send, "sq_minions_b_trooper_a", 1, 1, []int{2})
	send("strike.observation.restarted", nil)
	shrineOryxBody(send, 2, 6, nil)
	send("strike.scene.ready", map[string]any{"id": "shrine"})
	state := run.Snapshot().State
	if state["phase"] != "kill-sardok" || state["reinforcements"] != float64(1) ||
		state["clearedGroups"].(map[string]any)["sq_minions_b_trooper_a"] != true {
		t.Fatal("fresh reentry lost earned releases/clear or used an old observation", state)
	}
	shrineOryxBody(send, 1, 6, map[string]any{"generation": 2, "authorityGeneration": 2})
	if len(shrineOryxReinforcementCommands(run)) != 2 {
		t.Fatal("fresh current generation did not release the remaining round")
	}
}

func TestShrineOryxLegacyEarnedBossRestoreDoesNotInventOptionalHistory(t *testing.T) {
	run, _ := shrineOryxReachBoss(t)
	snapshot := run.Snapshot()
	delete(snapshot.State, "reinforcements")
	delete(snapshot.State, "legacyMinionsUnobserved")
	snapshot.Pending = nil
	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	store := &definitionStore{state: data}
	restored, err := game.OpenDefinition(t.Context(), snapshot.ID, snapshot.Owner, game.ShrineOryxDefinition(), store)
	if err != nil {
		t.Fatal(err)
	}
	for index, event := range []game.Event{
		{ID: "legacy-restart", Type: "strike.observation.restarted"},
		{ID: "legacy-ready", Type: "strike.scene.ready", Data: map[string]any{
			"id": "shrine", "epoch": snapshot.State["sceneEpoch"], "observationEpoch": float64(1)}},
	} {
		if err := restored.Dispatch(t.Context(), event); err != nil {
			t.Fatal(index, err)
		}
	}
	state := restored.Snapshot().State
	if state["legacyMinionsUnobserved"] != true || state["reinforcements"] != float64(2) ||
		state["phase"] != "kill-sardok" || state["ghostDeployed"] != true || state["chamberCleared"] != true {
		t.Fatal("legacy compatibility changed required progress or invented a new encounter", state)
	}
	if state["clearedGroups"].(map[string]any)["sq_minions_b_trooper_a"] != nil {
		t.Fatal("unknown historical optional troops became a claimed earned clear")
	}
}
