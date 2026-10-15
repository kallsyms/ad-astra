package db

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func relicCompletionFixture(t *testing.T, store *Store, account, character, instance, kind string, hash uint32) ActivityAward {
	t.Helper()
	snapshot := game.Snapshot{ID: instance, Owner: account + "/" + character,
		Activity: kind, ActivityHash: hash, State: map[string]any{"completed": true}}
	raw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CommitGameState(t.Context(), instance, 0, raw, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	return ActivityAward{InstanceID: instance, EventID: "mission-complete", AccountID: account, CharacterID: character,
		ActivityHash: hash, CompletionCommandID: "mission-complete", Glimmer: 1}
}

func TestRelicMissionRewardsRequireOwnershipAtTheOriginalCompletion(t *testing.T) {
	for _, mission := range []struct {
		kind          string
		hash          uint32
		owned, reward uint16
		consume       bool
	}{{"shadow-call", 0xdd6fb356, 37365, 37366, true}, {"the-archive", 0xcaa57e4c, 37366, 37367, false}} {
		t.Run(mission.kind, func(t *testing.T) {
			store, account, character, _ := freshQuestCharacterStore(t)
			old := relicCompletionFixture(t, store, account, character, "before-relic", mission.kind, mission.hash)
			before, changed, err := store.ApplyActivityAward(t.Context(), old)
			if err != nil || !changed || before.QuestChanges == nil || len(before.QuestChanges.GrantedKeys) != 0 {
				t.Fatal("unowned relic received mission reward", before, changed, err)
			}
			key := grantRelicFixture(t, store, account, character, mission.owned)
			if replay, changed, err := store.ApplyActivityAward(t.Context(), old); err != nil || changed || !reflect.DeepEqual(before, replay) {
				t.Fatal("old completion gained new ownership", replay, changed, err)
			}
			award := relicCompletionFixture(t, store, account, character, "owned-relic", mission.kind, mission.hash)
			receipt, changed, err := store.ApplyActivityAward(t.Context(), award)
			if err != nil || !changed || receipt.QuestChanges == nil || len(receipt.QuestChanges.GrantedKeys) != 1 {
				t.Fatal("qualified completion omitted reward", receipt, changed, err)
			}
			material, err := store.ItemByRuntimeKey(t.Context(), receipt.QuestChanges.GrantedKeys[0])
			if err != nil || material.RawBAPKind != int(mission.reward) || material.StackCount != 1 {
				t.Fatal("incorrect quest material", material, err)
			}
			_, sourceErr := store.ItemByRuntimeKey(t.Context(), key)
			if (sourceErr != nil) != mission.consume || len(receipt.QuestChanges.RetiredKeys) != boolCount(mission.consume) {
				t.Fatal("wrong source consumption", sourceErr, receipt.QuestChanges)
			}
			if mission.kind == "the-archive" {
				// Earned Archive history now enables the real core node. Merely
				// counting an item notification would not prove repairability.
				if _, _, err := store.UpgradeItemTalent(t.Context(), TalentNodeUpgradeRequest{
					AccountID: account, CharacterID: character, RequestID: "repair-archive", ItemKey: key, NodeIndex: 1,
				}); err != nil {
					t.Fatal("Archive reward did not enable core repair", err)
				}
			}
			second := relicCompletionFixture(t, store, account, character, "second-completion", mission.kind, mission.hash)
			repeat, _, err := store.ApplyActivityAward(t.Context(), second)
			if err != nil || repeat.QuestChanges == nil || len(repeat.QuestChanges.GrantedKeys) != 0 {
				t.Fatal("repeated mission duplicated relic or component", repeat, err)
			}
		})
	}
}

func TestShadowCallMaterialDoesNotComeFromAnotherActivity(t *testing.T) {
	store, account, character, _ := freshQuestCharacterStore(t)
	key := grantRelicFixture(t, store, account, character, 37365)
	for index, activity := range []struct {
		kind string
		hash uint32
	}{
		{"cayde-stash", 0xf3a68342}, {"shadow-call", 0xf3a68342}, {"cayde-stash", 0xdd6fb356},
	} {
		award := relicCompletionFixture(t, store, account, character, fmt.Sprint(index), activity.kind, activity.hash)
		receipt, _, err := store.ApplyActivityAward(t.Context(), award)
		// Contradictory launch identities may be rejected before reward policy
		// evaluation; either outcome must preserve the broadcasting item.
		if err == nil && (receipt.QuestChanges == nil || len(receipt.QuestChanges.GrantedKeys) != 0 || len(receipt.QuestChanges.RetiredKeys) != 0) {
			t.Fatal("unrelated or contradictory mission identity awarded core", receipt, err)
		}
		if _, err := store.ItemByRuntimeKey(t.Context(), key); err != nil {
			t.Fatal("unrelated completion consumed broadcasting relic", err)
		}
	}
}

func TestFirewallCannotRestartRelicChainAfterCoreHandIn(t *testing.T) {
	store, account, character, _ := freshQuestCharacterStore(t)
	tx, err := store.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	// Firewall remains available through4803, but returning the reassembled
	// core permanently ends this character's introductory relic chain. The
	// final quest is still waiting for its next-reset availability flag5080.
	for _, runtime := range []uint16{4803, 338} {
		definition, known := investment.QuestNativeFlagDefinitionByRuntimeID(runtime)
		if !known {
			t.Fatal("missing installed history", runtime)
		}
		flag := investment.QuestNativeFlag{RuntimeID: runtime, Scope: definition.Scope, SourceSlot: definition.SourceSlot, Value: 3}
		if err := applyQuestNativeFlagsTx(t.Context(), tx, account, character, []investment.QuestNativeFlag{flag}); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if readRelicHistory(t, store, character, 5080) == 3 {
		t.Fatal("fixture already unlocked the next-reset quest")
	}
	award := relicCompletionFixture(t, store, account, character, "returned-core-firewall", "first-firewall", 0x3bf1dac0)
	receipt, applied, err := store.ApplyActivityAward(t.Context(), award)
	if err != nil || !applied || receipt.QuestChanges == nil || len(receipt.QuestChanges.GrantedKeys) != 0 {
		t.Fatal("Firewall restarted relic chain after core hand-in", receipt, applied, err)
	}
}
