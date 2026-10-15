package db

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func grantRelicFixture(t *testing.T, store *Store, account, character string, kind uint16) string {
	t.Helper()
	definition, known := investment.APIItemByRawKind(kind)
	if !known {
		t.Fatal("missing relic fixture definition")
	}
	key := fmt.Sprintf("60000019fa00%04x", kind)
	_, err := store.GrantItem(t.Context(), GrantItemInput{
		OwnerAccountID: account, CharacterID: character, RuntimeKeyHex: key,
		PublicHash: int64(definition.Hash), RawBAPKind: int(kind), Name: definition.Name,
		Bucket: investment.BucketName(definition.BucketHash), Container: "backpack", StackCount: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func TestTransceiverCodesReplaceOnlyTheOwnedStageAndReplaySafely(t *testing.T) {
	store, account, character, _ := freshQuestCharacterStore(t)
	key := grantRelicFixture(t, store, account, character, 37361)
	// Retail top/bottom sequences joined to the independently exported native
	// UI coordinates. Deliberately do not obtain these from the runtime policy.
	codes := [][]int{
		{11, 7, 8, 13, 2, 6, 1, 17, 16},
		{11, 7, 8, 13, 2, 6, 9, 16},
		{11, 7, 0, 5, 10, 6, 1, 12, 19, 18},
		{11, 7, 8, 5, 10, 6, 9, 16},
	}
	for stage, code := range codes {
		request := TalentNodeUpgradeRequest{AccountID: account, CharacterID: character,
			ItemKey: key, NodeIndex: 4, RequestID: fmt.Sprintf("stage-%d/early-submit", stage)}
		if _, _, err := store.UpgradeItemTalent(t.Context(), request); err == nil {
			t.Fatal("incomplete code accepted")
		}
		for position, node := range code {
			input := request
			input.NodeIndex, input.RequestID = node, fmt.Sprintf("stage-%d/input-%d", stage, position)
			if _, _, err := store.UpgradeItemTalent(t.Context(), input); err != nil {
				t.Fatal(err)
			}
		}
		// Change the first choice from top to bottom, then correct it. Mutual
		// exclusion must clear the previous choice; accumulating both is wrong.
		input := request
		input.SwitchOnly = true
		input.NodeIndex, input.RequestID = 3, fmt.Sprintf("stage-%d/wrong-first", stage)
		if _, _, err := store.UpgradeItemTalent(t.Context(), input); err != nil {
			t.Fatal(err)
		}
		wrong := request
		wrong.RequestID = fmt.Sprintf("stage-%d/wrong-submit", stage)
		if _, _, err := store.UpgradeItemTalent(t.Context(), wrong); err == nil {
			t.Fatal("incorrect first code position accepted")
		}
		input.NodeIndex, input.RequestID = 11, fmt.Sprintf("stage-%d/correct-first", stage)
		if _, _, err := store.UpgradeItemTalent(t.Context(), input); err != nil {
			t.Fatal(err)
		}
		if _, _, err := store.UpgradeItemTalent(t.Context(), wrong); err == nil {
			t.Fatal("replaying a rejected submission gained new eligibility")
		}
		request.RequestID = fmt.Sprintf("stage-%d/submit", stage)
		switchSubmission := request
		switchSubmission.SwitchOnly = true
		switchSubmission.RequestID += "/switch"
		if _, _, err := store.UpgradeItemTalent(t.Context(), switchSubmission); err == nil {
			t.Fatal("switch operation transformed a relic")
		}
		result, changed, err := store.UpgradeItemTalent(t.Context(), request)
		if err != nil || !changed || len(result.RetiredKeys) != 1 || result.RetiredKeys[0] != key || len(result.GrantedKeys) != 1 {
			t.Fatal("code submission", result, changed, err)
		}
		if _, changed, err := store.UpgradeItemTalent(t.Context(), request); err != nil || changed {
			t.Fatal("replayed transformation", changed, err)
		}
		if _, err := store.ItemByRuntimeKey(t.Context(), key); err == nil {
			t.Fatal("old transceiver survived transformation")
		}
		key = result.GrantedKeys[0]
		item, err := store.ItemByRuntimeKey(t.Context(), key)
		if err != nil || item.RawBAPKind != 37362+stage {
			t.Fatal("wrong successor", item, err)
		}
	}
}

func TestCoreRepairRequiresEarnedComponentHistory(t *testing.T) {
	store, account, character, _ := freshQuestCharacterStore(t)
	key := grantRelicFixture(t, store, account, character, 37366)
	request := TalentNodeUpgradeRequest{AccountID: account, CharacterID: character,
		ItemKey: key, NodeIndex: 0, RequestID: "unearned-earth-module"}
	if _, _, err := store.UpgradeItemTalent(t.Context(), request); err == nil {
		t.Fatal("unearned Earth module repaired")
	}
	// A component's native history is distinct from character level or owning
	// the core. Each event producer is tested separately from this UI operation.
	for _, component := range []struct {
		node int
		flag uint16
	}{{0, 5096}, {1, 5094}, {3, 5098}, {4, 5095}, {5, 5097}} {
		definition, _ := investment.QuestNativeFlagDefinitionByRuntimeID(component.flag)
		tx, err := store.db.BeginTx(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		err = applyQuestNativeFlagsTx(t.Context(), tx, account, character, []investment.QuestNativeFlag{{
			RuntimeID: component.flag, Scope: definition.Scope, SourceSlot: definition.SourceSlot, Value: 3,
		}})
		if err != nil {
			tx.Rollback()
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		request.NodeIndex, request.RequestID = component.node, fmt.Sprintf("repair-%d", component.node)
		if _, _, err := store.UpgradeItemTalent(t.Context(), request); err != nil {
			t.Fatal(err)
		}
	}
	request.NodeIndex, request.RequestID = 2, "reactivate-core"
	result, changed, err := store.UpgradeItemTalent(t.Context(), request)
	if err != nil || !changed || len(result.GrantedKeys) != 1 {
		t.Fatal("reactivation", result, changed, err)
	}
	item, err := store.ItemByRuntimeKey(t.Context(), result.GrantedKeys[0])
	if err != nil || item.RawBAPKind != 37372 {
		t.Fatal("wrong reassembled core", item, err)
	}
}
