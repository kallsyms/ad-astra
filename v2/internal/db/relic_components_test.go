package db

import (
	"fmt"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestCoreComponentsUseOneTemporarySlotAndRetainAllEarnedHistory(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	grantRelicFixture(t, store, account, cid, 37366)
	var previous string
	for index, component := range []uint16{37369, 37370, 37371, 37367, 37368} {
		tx, err := store.db.BeginTx(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := lockQuestCharacterTx(t.Context(), tx, account, cid); err != nil {
			t.Fatal(err)
		}
		result := QuestVendorActionResult{CharacterID: cid}
		if err := applyRelicComponentRewardTx(t.Context(), tx, account, cid, component, &result); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
		if len(result.GrantedKeys) != 1 || len(result.RetiredKeys) != boolCount(previous != "") {
			t.Fatal("temporary component did not replace precisely one notice", result)
		}
		if previous != "" && result.RetiredKeys[0] != previous {
			t.Fatal("temporary replacement retired another identity", result)
		}
		previous = result.GrantedKeys[0]
		item, err := store.ItemByRuntimeKey(t.Context(), previous)
		if err != nil || item.Bucket != "temporary" || item.RawBAPKind != int(component) {
			t.Fatal("wrong temporary component identity", item, err)
		}
		var slot, count int
		if err := store.db.QueryRowContext(t.Context(), `SELECT slot FROM selected_item_references WHERE character_id=? AND runtime_key_hex=?`, cid, previous).Scan(&slot); err != nil || slot != 209 {
			t.Fatal("component omitted from installed temporary slot209", slot, err)
		}
		if err := store.db.QueryRowContext(t.Context(), `SELECT count(*) FROM items WHERE character_id=? AND bucket='temporary'`, cid).Scan(&count); err != nil || count != 1 {
			t.Fatal("temporary component notices accumulated", count, err)
		}
		// Repair eligibility comes from durable history, even after a later
		// component replaces this temporary item notification.
		for _, earned := range []uint16{5096, 5097, 5098, 5094, 5095}[:index+1] {
			if readRelicHistory(t, store, cid, earned) != 3 {
				t.Fatal("temporary replacement erased earned history", earned)
			}
		}
	}
	core, err := store.ItemByRuntimeKey(t.Context(), fmt.Sprintf("60000019fa00%04x", 37366))
	if err != nil {
		t.Fatal(err)
	}
	// Each repair node is now permitted by actual component decisions.
	policy, _ := investment.RelicTalentPolicyByKind(37366)
	for _, node := range policy.Nodes {
		if len(node.HistoryFlags) == 0 {
			continue
		}
		if _, _, err := store.UpgradeItemTalent(t.Context(), TalentNodeUpgradeRequest{AccountID: account, CharacterID: cid, ItemKey: core.RuntimeKeyHex, RequestID: fmt.Sprint("earned-repair/", node.Index), NodeIndex: node.Index}); err != nil {
			t.Fatal("earned component could not repair original core", node.Index, err)
		}
	}
}
