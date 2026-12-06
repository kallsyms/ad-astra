package bap

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

// This exercises normal bound272 persistence policy, not native gameplay.
func TestTheDreadnaughtNormalSelectionCommitsOnlyOwnedQuestAndHistoryOnce(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "the-dreadnaught.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	account, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	itemDefinition, ok := investment.APIItemByRawKind(38916)
	if !ok || itemDefinition.Hash != 0xa19e91c9 {
		t.Fatal("installed owned quest item differs")
	}
	item, err := store.GrantItem(ctx, db.GrantItemInput{
		OwnerAccountID: account.ID, CharacterID: character.ID, PublicHash: int64(itemDefinition.Hash),
		RawBAPKind: 38916, Name: itemDefinition.Name, Bucket: "quest", Container: "inventory", StackCount: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ApplyQuestProgress(ctx, db.QuestProgressMutation{
		CharacterID: character.ID, RuntimeKeyHex: item.RuntimeKeyHex, EventID: "explicit-incomplete-starting-step", Mode: "set",
		Objectives: []db.QuestObjectiveChange{{Hash: 0x7e966fb8, Value: 0}},
	}); err != nil {
		t.Fatal(err)
	}
	main := &Session{id: "main", server: &Server{Store: store, Registry: NewRegistry()}}
	publishInitialMissionLevelForTest(t, main, account, character)
	if err := main.selectMissionInstance(ctx, true, 1, theDreadnaughtSelection); err != nil {
		t.Fatal(err)
	}
	activity := main.missionInstance()
	if activity == nil || activity.game == nil || activity.game.Snapshot().ActivityHash != theDreadnaughtSelection.ActivityHash {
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
	send("strike.scene.ready", map[string]any{"id": "landing"})
	send("strike.scene.ready", map[string]any{"id": "cores"})
	for _, name := range theDreadnaughtCoreNames {
		send("strike.object", map[string]any{"name": name, "generation": 3, "authorityGeneration": 3, "hasLiveEntity": true})
		send("strike.ghost-link", map[string]any{"name": "scan:" + name, "authorityRevision": 1,
			"restartRevision": 1, "scanning": false, "normalizedProgress": 1})
		send("strike.object", map[string]any{"name": name, "generation": 3, "authorityGeneration": 3, "boundDead": true})
	}
	send("strike.scene.ready", map[string]any{"id": "hull"})
	send("strike.interaction", map[string]any{"name": "beacon"})
	send("strike.actor", map[string]any{"name": "goliath", "generation": 4, "authorityGeneration": 4, "bodyVitality": 8, "retired": false})
	send("strike.actor.killed", map[string]any{"name": "goliath", "authorityGeneration": 4, "killed": true, "requiresDeathWitness": true})
	send("strike.actor", map[string]any{"name": "goliath", "generation": 4, "authorityGeneration": 4, "bodyVitality": 0, "retired": false})
	send("the-dreadnaught.dustoff.retired", nil)
	var completion, credit game.Command
	for _, command := range activity.game.Snapshot().Pending {
		if command.Type == "activity.complete" {
			completion = command
		} else if command.Type == "strike.quest.credit" {
			credit = command
		}
	}
	policy, ok := activity.completionPolicy()
	if !ok || policy.history != 936 || completion.ID == "" || credit.ID == "" {
		t.Fatal("normal bound policy lacks its earned completion commands")
	}
	award := db.ActivityAward{
		InstanceID: activity.id, EventID: "mission-complete", AccountID: account.ID, CharacterID: character.ID,
		ActivityHash: theDreadnaughtSelection.ActivityHash, CompletedHistory: []int{policy.history},
		CompletionCommandID: completion.ID, CompletedAtUnixMilli: completion.IssuedAtUnixMilli,
	}
	receipt, applied, err := store.ApplyActivityAward(ctx, award)
	if err != nil || !applied || receipt.ActivityHash != theDreadnaughtSelection.ActivityHash ||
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
	assertMissionQuestAutomaticSuccessor(t, store, character.ID, item.RuntimeKeyHex, 38917)
	if _, err := store.ItemByRuntimeKey(ctx, item.RuntimeKeyHex); err == nil {
		t.Fatal("completed mission quest item remains active beside its successor")
	}
}
