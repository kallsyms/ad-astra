package db

import (
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func prepareSigilPurchase(t *testing.T, store *Store, account, cid string) {
	t.Helper()
	setQuestCharacterRank(t, store, cid, 40)
	baseline := map[int]uint8{}
	for slot := range investment.AccountOfferEntryCount {
		baseline[slot] = 1
	}
	baseline[248] = 3 // Qualified entitlement; not an effect of buying a Sigil.
	own, err := store.WithAccount(t.Context(), account)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := own.UpdateAccountOffers(t.Context(), baseline); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(t.Context(), `INSERT INTO account_currencies(account_id,public_hash,value) VALUES(?,?,350) ON CONFLICT(account_id,public_hash) DO UPDATE SET value=350`, account, questGlimmerHash); err != nil {
		t.Fatal(err)
	}
}

func grantSigilObjective(t *testing.T, store *Store, account, cid string) string {
	t.Helper()
	const key = "6001ff0000000400"
	if _, err := store.GrantItem(t.Context(), GrantItemInput{OwnerAccountID: account, CharacterID: cid, RuntimeKeyHex: key, RawBAPKind: 39312, PublicHash: 51732987, Bucket: "quest", Container: "inventory", StackCount: 1}); err != nil {
		t.Fatal(err)
	}
	initializeMissionQuest(t, store, cid, key, 39312)
	return key
}

func TestQuestPurchaseOriginalOwnedDecisionAndRestartRetry(t *testing.T) {
	for _, owned := range []bool{true, false} {
		t.Run(map[bool]string{true: "owned", false: "later-acquired"}[owned], func(t *testing.T) {
			store, account, cid, path := freshQuestCharacterStore(t)
			prepareSigilPurchase(t, store, account, cid)
			var key string
			if owned {
				key = grantSigilObjective(t, store, account, cid)
			}
			request := QuestVendorPurchaseRequest{AccountID: account, CharacterID: cid, RequestID: "native-purchase/8", Vendor: 38, Sale: 23}
			result, applied, err := store.ApplyQuestVendorPurchase(t.Context(), request)
			if err != nil || !applied || len(result.GrantedKeys) == 0 || len(result.Claims) != map[bool]int{true: 1, false: 0}[owned] {
				t.Fatal("ordinary paid purchase failed original owned decision", result, applied, err)
			}
			item, err := store.ItemByRuntimeKey(t.Context(), result.GrantedKeys[0])
			if err != nil || item.RawBAPKind != 38324 || item.PublicHash != 3595264322 || item.StackCount != 1 {
				t.Fatal("purchase granted wrong native material", item, err)
			}
			if owned {
				if result.Claim == nil || result.Claim.RuntimeKeyHex != key || result.Claim.StepHash != 51732987 {
					t.Fatal("purchase omitted original step claim", result)
				}
				next, err := store.ItemByRuntimeKey(t.Context(), result.Claim.SuccessorKey)
				if err != nil || next.RawBAPKind != 39313 || next.PublicHash != 2464681521 {
					t.Fatal("purchase skipped Variks followup", next, err)
				}
			} else {
				grantSigilObjective(t, store, account, cid)
			}
			if _, err := store.ReplaceDebugItem(t.Context(), cid, item.RuntimeKeyHex, nil); err != nil {
				t.Fatal(err)
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			store, err = openBackendStore(t, t.Context(), path, "")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			retry, applied, err := store.ApplyQuestVendorPurchase(t.Context(), request)
			if err != nil || applied || !reflect.DeepEqual(result, retry) {
				t.Fatal("purchase restart retry reinterpreted original decision", retry, applied, err)
			}
			if _, err := store.ItemByRuntimeKey(t.Context(), item.RuntimeKeyHex); err == nil {
				t.Fatal("purchase retry resurrected spent material")
			}
			var balance int
			if err := store.db.QueryRowContext(t.Context(), `SELECT value FROM account_currencies WHERE account_id=? AND public_hash=?`, account, questGlimmerHash).Scan(&balance); err != nil || balance != 250 {
				t.Fatal("purchase retry debited currency twice", balance, err)
			}
			if !owned {
				states, _ := store.ListQuestProgress(t.Context(), cid)
				if findQuestProgressKind(t, states, 39312).Values != [8]int32{} {
					t.Fatal("older purchase credited later acquisition")
				}
			}
			changed := request
			changed.HasTimestamp, changed.Timestamp = true, 123
			if _, _, err := store.ApplyQuestVendorPurchase(t.Context(), changed); err == nil {
				t.Fatal("actual request identity accepted changed payload")
			}
		})
	}
}

func TestQuestPurchasePrerequisitesRejectionReceiptAndAtomicRollback(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	request := QuestVendorPurchaseRequest{AccountID: account, CharacterID: cid, RequestID: "native-purchase/old", Vendor: 38, Sale: 23}
	if _, _, err := store.ApplyQuestVendorPurchase(t.Context(), request); err == nil {
		t.Fatal("unknown entitlement/low rank purchase accepted")
	}
	prepareSigilPurchase(t, store, account, cid)
	if _, _, err := store.ApplyQuestVendorPurchase(t.Context(), request); err == nil {
		t.Fatal("delayed rejected request gained later eligibility")
	}
	request.RequestID = "native-purchase/current"
	foreign := request
	foreign.AccountID = "foreign-account"
	if _, _, err := store.ApplyQuestVendorPurchase(t.Context(), foreign); err == nil {
		t.Fatal("foreign account purchased material")
	}
	wrongNPC := request
	wrongNPC.Vendor = 39
	if _, _, err := store.ApplyQuestVendorPurchase(t.Context(), wrongNPC); err == nil {
		t.Fatal("unqualified sale tuple purchased material")
	}
	key := grantSigilObjective(t, store, account, cid)
	// Fail after the currency debit/item insertion by pinning an incompatible
	// owned objective version. The whole purchase, including allocation, rolls back.
	if _, err := store.db.ExecContext(t.Context(), `UPDATE quest_progress SET policy_version='incompatible' WHERE runtime_key_hex=?`, key); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ApplyQuestVendorPurchase(t.Context(), request); err == nil {
		t.Fatal("purchase ignored incompatible owned objective")
	}
	var balance, sigils, receipts int
	if err := store.db.QueryRowContext(t.Context(), `SELECT value FROM account_currencies WHERE account_id=? AND public_hash=?`, account, questGlimmerHash).Scan(&balance); err != nil {
		t.Fatal(err)
	}
	if err := store.db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM items WHERE character_id=? AND raw_bap_kind=38324`, cid).Scan(&sigils); err != nil {
		t.Fatal(err)
	}
	if err := store.db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM quest_purchase_requests WHERE account_id=? AND request_id=?`, account, request.RequestID).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if balance != 350 || sigils != 0 || receipts != 0 {
		t.Fatal("failed purchase leaked partial mutation", balance, sigils, receipts)
	}
}

func TestQuestPurchaseSchemaUpgradesRecordedProgressionFixture(t *testing.T) {
	store, account, cid, path := freshQuestCharacterStore(t)
	initial, _ := store.ListQuestProgress(t.Context(), cid)
	// Model the exact intermediate schema: the original progression migration
	// is already recorded, while the later native-purchase table does not exist.
	if _, err := store.db.ExecContext(t.Context(), `DROP TABLE quest_purchase_requests`); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(t.Context(), `DELETE FROM schema_migrations WHERE version>=(SELECT version FROM schema_migrations WHERE name='quest-vendor-purchase-decisions')`); err != nil {
		t.Fatal(err)
	}
	var receipt string
	if err := store.db.QueryRowContext(t.Context(), `SELECT applied_at FROM schema_migrations WHERE name='quest-progression-receipts'`).Scan(&receipt); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err := openBackendStore(t, t.Context(), path, "")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	var after string
	if err := store.db.QueryRowContext(t.Context(), `SELECT applied_at FROM schema_migrations WHERE name='quest-progression-receipts'`).Scan(&after); err != nil || after != receipt {
		t.Fatal("follow-up rewrote preceding migration receipt", after, receipt, err)
	}
	current, err := store.ListQuestProgress(t.Context(), cid)
	if err != nil || !reflect.DeepEqual(initial, current) {
		t.Fatal("schema upgrade changed owned starter state", current, err)
	}
	prepareSigilPurchase(t, store, account, cid)
	if _, applied, err := store.ApplyQuestVendorPurchase(t.Context(), QuestVendorPurchaseRequest{AccountID: account, CharacterID: cid, RequestID: "post-schema-upgrade/1", Vendor: 38, Sale: 23}); err != nil || !applied {
		t.Fatal("follow-up did not make normal purchase durable", applied, err)
	}
}
