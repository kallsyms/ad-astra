package db

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
)

func accountImportSnapshot(t *testing.T) identity.Snapshot {
	weapon := importedWeapon(t)
	weapon.ID = "vault-weapon"
	weapon.Equipped = false
	return identity.Snapshot{MembershipType: 1, MembershipID: "source", Character: identity.Character{Base: identity.CharacterBase{MembershipID: "source", CharacterID: "one", ClassType: 0}, Level: 40},
		Inventory:   identity.Inventory{Buckets: map[string][]identity.Bucket{}},
		Account:     &identity.AccountSnapshot{Inventory: identity.Inventory{Currencies: []identity.Currency{{Hash: 3159615086, Value: 12345}, {Hash: 2534352370, Value: 187}}}, Vault: []identity.Bucket{{Hash: 138197802, Items: []identity.Item{weapon}}}},
		Progression: json.RawMessage(`{"progressions":[{"progressionHash":3233510749,"currentProgress":12345,"dailyProgress":20,"weeklyProgress":250,"level":5},{"progressionHash":3298204156,"currentProgress":42,"dailyProgress":12,"weeklyProgress":42}],"levelProgression":{"progressionHash":1716568313,"currentProgress":346000}}`),
		Activities:  json.RawMessage(`{"available":[{"activityHash":123,"canLead":true,"canJoin":true,"isVisible":true,"isCompleted":true}]}`),
		Advisors:    json.RawMessage(`{"quests":{"456":{"questHash":456,"completed":true,"stepHash":789},"888":{"questHash":888,"completed":false}}}`)}
}
func TestAccountImportPersistsOnceAndDoesNotRewind(t *testing.T) {
	ctx := context.Background()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "account.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	a, err := root.ResolveRPCNAccount(ctx, "issuer", "a", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	s, _ := root.WithAccount(ctx, a.ID)
	snap := accountImportSnapshot(t)
	result, err := s.ImportBungieCharacter(ctx, snap)
	if err != nil {
		t.Fatal(err)
	}
	if result.ImportedVaultItems != 1 || result.ImportedCurrencies != 2 || result.ImportedProgressions != 3 || result.ImportedQuestHistory != 1 || result.ImportedActivities != 1 {
		t.Fatal(result)
	}
	items, err := s.ListItems(ctx)
	if err != nil {
		t.Fatal(err)
	}
	vault := ""
	for _, i := range items {
		if i.Container == "vault" {
			if i.CharacterID != "" {
				t.Fatal("vault scoped to a character")
			}
			vault = i.RuntimeKeyHex
		}
	}
	if vault == "" {
		t.Fatal("vault missing")
	}
	talents, err := s.ItemTalentsForCharacter(ctx, result.CharacterID)
	talents = importedFirearmTalents(talents)
	if err != nil || len(talents) != 1 || talents[0].State.Rolls[1] != 1 {
		t.Fatal(talents, err)
	}
	ps, err := s.ListRewardProgressions(ctx, result.CharacterID)
	if err != nil || len(ps) != 3 {
		t.Fatal(ps, err)
	}
	for _, p := range ps {
		if p.Slot == 17 && p.Values != [3]int32{12345, 20, 250} {
			t.Fatal(p)
		}
	}
	// Spend currency, progress reputation, and dismantle the imported weapon.
	if _, err = s.db.ExecContext(ctx, `UPDATE account_currencies SET value=9 WHERE account_id=?`, a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE reward_progressions SET value0=13000 WHERE character_id=? AND slot=17`, result.CharacterID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.DeleteItemByRuntimeKey(ctx, vault); err != nil {
		t.Fatal(err)
	}
	again, err := s.ImportBungieCharacter(ctx, snap)
	if err != nil || !again.AlreadyImported || !again.AccountAlreadyImported {
		t.Fatal(again, err)
	}
	snap.Character.Base.CharacterID = "two"
	second, err := s.ImportBungieCharacter(ctx, snap)
	if err != nil || !second.AccountAlreadyImported || second.ImportedVaultItems != 0 {
		t.Fatal(second, err)
	}
	// A moved upstream instance must not be duplicated as character inventory.
	snap.Character.Base.CharacterID = "three"
	snap.Inventory.Buckets["Equippable"] = snap.Account.Vault
	third, err := s.ImportBungieCharacter(ctx, snap)
	if err != nil || third.ImportedItems != 0 {
		t.Fatal(third, err)
	}
	balances, err := s.AccountCurrencies(ctx)
	if err != nil || len(balances) != 2 || balances[0].Value != 9 || balances[1].Value != 9 {
		t.Fatal(balances, err)
	}
	view, err := s.ProgressionView(ctx, result.CharacterID)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range view {
		if p["progressionHash"] == float64(3233510749) && p["currentProgress"] != int32(13000) {
			t.Fatal(p)
		}
	}
	copy, err := Open(ctx, filepath.Join(t.TempDir(), "copied.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer copy.Close()
	if _, err = root.CopyTo(ctx, copy); err != nil {
		t.Fatal(err)
	}
	copied, _ := copy.WithAccount(ctx, a.ID)
	copiedBalances, err := copied.AccountCurrencies(ctx)
	if err != nil || len(copiedBalances) != 2 || copiedBalances[0].Value != 9 {
		t.Fatal(copiedBalances, err)
	}
	copiedHistory, err := copied.ImportedQuestHistory(ctx, result.CharacterID)
	if err != nil || len(copiedHistory) != 1 {
		t.Fatal(copiedHistory, err)
	}
	other, err := root.ResolveRPCNAccount(ctx, "issuer", "b", "Bob")
	if err != nil {
		t.Fatal(err)
	}
	scoped, _ := root.WithAccount(ctx, other.ID)
	snap.Character.Base.CharacterID = "four"
	if _, err = scoped.ImportBungieCharacter(ctx, snap); err == nil {
		t.Fatal("membership imported into a second account")
	}
	chars, _ := scoped.ListCharacters(ctx)
	if len(chars) != 0 {
		t.Fatal("failed ownership import left a character")
	}
	history, err := scoped.ImportedQuestHistory(ctx, result.CharacterID)
	if err != nil || len(history) != 0 {
		t.Fatal("history ownership", history, err)
	}
}
func TestAccountImportInvalidStateRollsBackEverything(t *testing.T) {
	ctx := context.Background()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "invalid.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	a, _ := root.ResolveRPCNAccount(ctx, "issuer", "a", "A")
	s, _ := root.WithAccount(ctx, a.ID)
	snap := accountImportSnapshot(t)
	snap.Account.Inventory.Currencies[0].Value = -1
	if _, err = s.ImportBungieCharacter(ctx, snap); err == nil {
		t.Fatal("negative balance accepted")
	}
	for _, table := range []string{"characters", "items", "bungie_imports", "bungie_account_imports", "bungie_item_receipts", "reward_progressions", "imported_progressions", "account_currencies", "imported_quest_history", "imported_activity_access"} {
		var count int
		if err = s.db.QueryRowContext(ctx, "SELECT count(*) FROM "+table).Scan(&count); err != nil || count != 0 {
			t.Fatal(table, count, err)
		}
	}
	snap.Account.Inventory.Currencies[0].Value = 5
	if _, err = s.ImportBungieCharacter(ctx, snap); err != nil {
		t.Fatal("rollback poisoned retry", err)
	}
}

func TestImportedVaultTransfersKeepReferenceOwnershipAndRolls(t *testing.T) {
	ctx := context.Background()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "transfer.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	a, _ := root.ResolveRPCNAccount(ctx, "issuer", "a", "A")
	s, _ := root.WithAccount(ctx, a.ID)
	result, err := s.ImportBungieCharacter(ctx, accountImportSnapshot(t))
	if err != nil {
		t.Fatal(err)
	}
	items, _ := s.ListItems(ctx)
	key := ""
	for _, i := range items {
		if i.Container == "vault" {
			key = i.RuntimeKeyHex
		}
	}
	for _, toVault := range []bool{false, true, false} {
		if err = s.APIMutate(ctx, APIMutation{Action: "TransferItem", CharacterID: result.CharacterID, ItemKey: key, Amount: 1, ToVault: toVault}); err != nil {
			t.Fatal(err)
		}
		refs, err := s.ListSelectedItemReferences(ctx, result.CharacterID)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, ref := range refs {
			if ref.RuntimeKeyHex == key {
				found = true
				if ref.Slot != 93 {
					t.Fatal(ref)
				}
			}
		}
		if found == toVault {
			t.Fatal("reference membership did not follow transfer", found, toVault)
		}
		talents, err := s.ItemTalentsForCharacter(ctx, result.CharacterID)
		talents = importedFirearmTalents(talents)
		if err != nil || len(talents) != 1 || talents[0].State.Rolls[1] != 1 {
			t.Fatal(talents, err)
		}
	}
}

// A currency already earned on this server keeps its balance. The import
// result must say so instead of counting the Bungie balance as imported.
func TestAccountImportReportsRetainedLocalCurrencyBalance(t *testing.T) {
	ctx := context.Background()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "account.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	a, err := root.ResolveRPCNAccount(ctx, "issuer", "a", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	s, _ := root.WithAccount(ctx, a.ID)
	const glimmer = 3159615086
	if _, err := s.db.ExecContext(ctx, `INSERT INTO account_currencies(account_id,public_hash,value) VALUES(?,?,?)`, a.ID, glimmer, 500); err != nil {
		t.Fatal(err)
	}
	result, err := s.ImportBungieCharacter(ctx, accountImportSnapshot(t))
	if err != nil {
		t.Fatal(err)
	}
	if result.ImportedCurrencies != 1 || len(result.Warnings) == 0 {
		t.Fatal("retained local balance was reported as imported", result.ImportedCurrencies, result.Warnings)
	}
	currencies, err := s.AccountCurrencies(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, currency := range currencies {
		if currency.Hash == glimmer && currency.Value != 500 {
			t.Fatal("local balance changed", currency.Value)
		}
	}
}
