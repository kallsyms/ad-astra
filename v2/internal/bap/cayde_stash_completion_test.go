package bap

import (
	"fmt"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"path/filepath"
	"testing"
)

// Policy/persistence fixture on a normally selected238 instance; no native claim.
func TestCaydeStashNormalSelectionCommitsCompletionAndOwnedQuestWithoutInventedLoot(t *testing.T) {
	ctx := t.Context()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "cayde-stash.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	account, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	itemDefinition, ok := investment.APIItemByRawKind(38915)
	if !ok || itemDefinition.Hash != 0xa0596c1e {
		t.Fatal("installed owned quest item differs")
	}
	item, err := store.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: account.ID, CharacterID: character.ID, PublicHash: int64(itemDefinition.Hash),
		RawBAPKind: 38915, Name: itemDefinition.Name, Bucket: "quest", Container: "inventory", StackCount: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ApplyQuestProgress(ctx, db.QuestProgressMutation{
		CharacterID: character.ID, RuntimeKeyHex: item.RuntimeKeyHex, EventID: "explicit-incomplete-starting-step", Mode: "set",
		Objectives: []db.QuestObjectiveChange{{Hash: 0xfeaf6922, Value: 0}},
	}); err != nil {
		t.Fatal(err)
	}
	main := &Session{id: "main", server: &Server{Store: store, Registry: NewRegistry()}}
	publishInitialMissionLevelForTest(t, main, account, character)
	if err := main.selectMissionInstance(ctx, true, 1, caydeStashSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	if activity == nil || activity.game == nil || activity.game.Snapshot().ActivityHash != caydeStashSelection.ActivityHash {
		t.Fatal("normal selection created an unbound new-kind instance")
	}
	sequence := 0
	send := func(kind string, fields map[string]any) {
		t.Helper()
		state := activity.game.Snapshot().State
		sequence++
		data := map[string]any{
			"scene": state["scene"], "epoch": state["sceneEpoch"], "observationEpoch": state["observationEpoch"], "sequence": sequence,
		}
		for key, value := range fields {
			data[key] = value
		}
		if err := activity.game.Dispatch(ctx, game.Event{ID: "policy-fixture/" + fmt.Sprint(sequence), Type: kind, Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	send("activity.ready", nil)
	send("strike.scene.ready", map[string]any{"id": "blast"})
	send("strike.trigger", map[string]any{"name": "goto-ship"})
	send("strike.scene.ready", map[string]any{"id": "spire"})
	send("strike.trigger", map[string]any{"name": "goto-ball"})
	send("strike.squad", map[string]any{"name": "optional:elevator_squad", "authorityGeneration": 1, "generation": 1,
		"quota": []int{1, 1, 1, 1, 1, 1, 1}, "consumedByTemplate": []int{1, 1, 1, 1, 1, 1, 1}})
	revision := activity.game.Snapshot().State["liftRevision"]
	send("cayde.lift.monitor", map[string]any{"name": "a:bottom", "revision": revision, "count": 1})
	send("cayde.lift.monitor", map[string]any{"name": "a:top", "revision": revision, "count": 1})
	send("strike.trigger", map[string]any{"name": "goto-bridge"})
	send("strike.ghost-link", map[string]any{"name": "gantry-ghost", "authorityRevision": 1, "restartRevision": 1, "scanning": false, "normalizedProgress": 1.0})
	send("strike.trigger", map[string]any{"name": "goto-boss"})
	send("strike.actor", map[string]any{"name": "echo", "generation": 7, "authorityGeneration": 7, "bodyVitality": 8, "retired": false})
	send("strike.actor.killed", map[string]any{"name": "echo", "authorityGeneration": 7, "killed": true, "requiresDeathWitness": true})
	send("strike.actor", map[string]any{"name": "echo", "generation": 7, "authorityGeneration": 7, "bodyVitality": 0, "retired": false})
	send("strike.interaction", map[string]any{"name": "cache"})
	var completion, credit game.Command
	for _, command := range activity.game.Snapshot().Pending {
		if command.Type == "activity.complete" {
			completion = command
		} else if command.Type == "strike.quest.credit" {
			credit = command
		}
	}
	policy, ok := activity.completionPolicy()
	if !ok || policy.history != 914 || completion.ID == "" || credit.ID == "" {
		t.Fatal("normal bound policy lacks its earned completion commands")
	}
	award := db.ActivityAward{
		InstanceID: activity.id, EventID: "mission-complete", AccountID: account.ID, CharacterID: character.ID,
		ActivityHash: caydeStashSelection.ActivityHash, CompletedHistory: []int{policy.history},
		CompletionCommandID: completion.ID, CompletedAtUnixMilli: completion.IssuedAtUnixMilli,
	}
	receipt, applied, err := store.ApplyActivityAward(ctx, award)
	if err != nil || !applied || receipt.ActivityHash != caydeStashSelection.ActivityHash ||
		len(receipt.Progressions) != 0 || len(receipt.Items) != 0 || len(receipt.Stacks) != 0 {
		t.Fatalf("bound story completion invented or rejected an award: %+v %v", receipt, err)
	}
	if _, applied, err := store.ApplyActivityAward(ctx, award); err != nil || applied {
		t.Fatal("completion retry was not idempotent", err)
	}
	questReceipt, applied, err := store.ApplyStrikeQuestCredit(ctx, account.ID, character.ID, activity.id, credit)
	if err != nil || !applied || len(questReceipt.RuntimeKeys) != 1 || questReceipt.RuntimeKeys[0] != item.RuntimeKeyHex {
		t.Fatal("earned completion did not credit the exact owned step", err)
	}
	if _, applied, err := store.ApplyStrikeQuestCredit(ctx, account.ID, character.ID, activity.id, credit); err != nil || applied {
		t.Fatal("quest delivery retry was not idempotent", err)
	}
	states, err := store.ListQuestProgress(ctx, character.ID)
	if err != nil || len(states) != 1 || states[0].Values != [8]int32{1} || states[0].Revision != 2 || !states[0].ObjectivesComplete {
		t.Fatalf("owned objective did not advance exactly once: %+v %v", states, err)
	}
}
