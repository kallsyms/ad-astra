package db

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func accountImportSnapshot(t *testing.T) identity.Snapshot {
	weapon := importedWeapon(t)
	weapon.ID = "vault-weapon"
	weapon.Equipped = false
	return identity.Snapshot{MembershipType: investment.MembershipPlayStation, MembershipID: "source", Character: identity.Character{Base: identity.CharacterBase{MembershipID: "source", CharacterID: "one", ClassType: 0}, Level: 40},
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
	a, err := root.ResolveShadNetAccount(ctx, "issuer", "a", "Alice")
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
	if !strings.Contains(strings.Join(result.Warnings, "\n"), "PS4 gameplay talent fields are unverified") {
		t.Fatal("missing warning for the exported weapon's retained roll", result.Warnings)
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
	copy, err := Open(ctx, filepath.Join(t.TempDir(), "copied.sqlite"))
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
	other, err := root.ResolveShadNetAccount(ctx, "issuer", "b", "Bob")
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
	a, _ := root.ResolveShadNetAccount(ctx, "issuer", "a", "A")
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
	a, _ := root.ResolveShadNetAccount(ctx, "issuer", "a", "A")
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
	a, err := root.ResolveShadNetAccount(ctx, "issuer", "a", "Alice")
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

func TestOrbisImportClaimsMembershipBeforeSharedSnapshotAndSerializesRetries(t *testing.T) {
	ctx := t.Context()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "claims.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	owner := func(id string) *Store {
		t.Helper()
		account, err := root.ResolveShadNetAccount(ctx, "import-test", id, id)
		if err != nil {
			t.Fatal(err)
		}
		store, err := root.WithAccount(ctx, account.ID)
		if err != nil {
			t.Fatal(err)
		}
		return store
	}
	alice, bob := owner("alice"), owner("bob")
	snapshot := accountImportSnapshot(t)
	shared := snapshot.Account
	snapshot.Account = nil
	snapshot.MembershipType = 999
	if _, err := alice.ImportBungieCharacter(ctx, snapshot); err == nil {
		t.Fatal("unsupported membership claimed the destination")
	}
	snapshot.MembershipType = investment.MembershipPlayStation
	if _, err := root.ImportBungieCharacter(ctx, snapshot); err == nil {
		t.Fatal("unscoped import accepted")
	}
	start := make(chan struct{})
	type outcome struct {
		result ImportResult
		err    error
	}
	outcomes := make(chan outcome, 2)
	for range 2 {
		go func() {
			<-start
			result, err := alice.ImportBungieCharacter(ctx, snapshot)
			outcomes <- outcome{result, err}
		}()
	}
	close(start)
	one, two := <-outcomes, <-outcomes
	if one.err != nil || two.err != nil || one.result.CharacterID == "" || one.result.CharacterID != two.result.CharacterID || one.result.AlreadyImported == two.result.AlreadyImported {
		t.Fatal("racing imports must converge on one character", one, two)
	}
	if imported, err := alice.HasAccountImport(ctx); err != nil || imported {
		t.Fatal("missing shared snapshot marked as complete", err)
	}
	other := snapshot
	other.Character.Base.CharacterID = "two"
	if _, err := bob.ImportBungieCharacter(ctx, other); err == nil {
		t.Fatal("character-only export allowed another account to claim a sibling")
	}
	snapshot.Account = shared
	updated, err := alice.ImportBungieCharacter(ctx, snapshot)
	if err != nil || !updated.AlreadyImported || updated.AccountAlreadyImported || updated.ImportedVaultItems != 1 {
		t.Fatal("later shared export lost vault state", updated, err)
	}
	if imported, err := alice.HasAccountImport(ctx); err != nil || !imported {
		t.Fatal("shared snapshot receipt missing", err)
	}
	other.MembershipType = investment.MembershipXbox
	if _, err := bob.ImportBungieCharacter(ctx, other); err != nil {
		t.Fatal("an independent current-generation Xbox source could not import", err)
	}

}

func TestOrbisImportPreservesNativeOnlyWeaponAndCreationInputs(t *testing.T) {
	ctx := t.Context()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "gear.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	account, err := root.ResolveShadNetAccount(ctx, "import", "player", "Player")
	if err != nil {
		t.Fatal(err)
	}
	store, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	prior, err := store.CreateCharacter(ctx, CreateCharacterInput{Class: "titan"})
	if err != nil {
		t.Fatal(err)
	}
	snapshot := accountImportSnapshot(t)
	snapshot.Account = nil
	snapshot.Character.Base.PowerLevel = 400
	const gjallarhorn = 3564229425
	var weapon identity.Item
	if err := json.Unmarshal([]byte(`{"itemHash":3564229425,"itemInstanceId":"weapon","isEquipped":true,"isLocked":true,"state":1,"stackSize":1,"itemLevel":50,"equipRequiredLevel":40,"qualityLevel":100,"primaryStat":{"value":400},"talentGridHash":1170904292}`), &weapon); err != nil {
		t.Fatal(err)
	}
	snapshot.Inventory.Buckets["Equippable"] = []identity.Bucket{{Items: []identity.Item{weapon}}}
	result, err := store.ImportBungieCharacter(ctx, snapshot)
	if err != nil || result.ImportedItems != 1 {
		t.Fatal(result, err)
	}
	character, err := store.Character(ctx, result.CharacterID)
	if err != nil || character.Light != 400 || character.Power != 400 {
		t.Fatal(character, err)
	}
	if defaults, err := investment.OrbisCharacterNativeValues(character.ProgressionJSON); err != nil || defaults == nil {
		t.Fatal("import lost native scalar defaults", err)
	}
	_, selected, err := store.SelectedAccount(ctx)
	if err != nil || selected.ID != prior.Character.ID {
		t.Fatal("import changed active character", err)
	}
	items, err := store.ItemsForCharacter(ctx, result.CharacterID)
	if err != nil || len(items) != 1 {
		t.Fatal("import has missing gear or unexpected starters", items, err)
	}
	item := items[0]
	if item.PublicHash != gjallarhorn || item.Bucket != "heavy" || item.Container != "equipped" || item.PowerLevel != 400 || !item.Locked {
		t.Fatal(item)
	}
	state, err := store.ItemTalents(ctx, item.ID)
	if err != nil || state.ItemLevel != 50 || state.QualityLevel != 100 || state.RequiredLevel != 40 {
		t.Fatal("imported creation inputs were replaced by Power", state, err)
	}
	source, err := store.APIItemSource(ctx, item.ID)
	var exported identity.Item
	if err != nil || json.Unmarshal([]byte(source), &exported) != nil || exported.Hash != gjallarhorn || exported.TalentGridHash != weapon.TalentGridHash {
		t.Fatal("source item grid or metadata lost", source, err)
	}
}

func TestImportedRecordBookUsesSharedPoolAcrossSnapshots(t *testing.T) {
	ctx := t.Context()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "record-book.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	account, err := root.ResolveShadNetAccount(ctx, "issuer", "books", "Books")
	if err != nil {
		t.Fatal(err)
	}
	store, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	const riseOfIronBook = 2360768126
	book := identity.Bucket{Hash: investment.OrbisRecordBookBucket, Items: []identity.Item{{Hash: riseOfIronBook, Stack: 1}}}
	snapshot := accountImportSnapshot(t)
	snapshot.Inventory.Buckets["Item"] = []identity.Bucket{book}
	snapshot.Account.Inventory.Buckets = map[string][]identity.Bucket{"Item": {book}}
	snapshot.Account.Vault = nil
	snapshot.Account.Inventory.Currencies = []identity.Currency{{Hash: riseOfIronBook, Value: 1}}
	first, err := store.ImportBungieCharacter(ctx, snapshot)
	if err != nil || first.ImportedItems != 1 || first.ImportedVaultItems != 1 || first.ImportedCurrencies != 0 {
		t.Fatal("overlapping character and account inventory", first, err)
	}
	snapshot.Character.Base.CharacterID = "two"
	second, err := store.ImportBungieCharacter(ctx, snapshot)
	if err != nil || second.ImportedItems != 0 {
		t.Fatal("shared book duplicated on sibling", second, err)
	}
	items, err := store.ListItems(ctx)
	if err != nil || len(items) != 1 || items[0].CharacterID != "" || items[0].Bucket != "record_book" || items[0].PublicHash != riseOfIronBook {
		t.Fatal("shared account record book lost", items, err)
	}
}

func TestImportIncompleteRollRetainsOwnershipWithoutAutomaticNodes(t *testing.T) {
	item := importedWeapon(t)
	item.Nodes = nil
	definition, ok := investment.APIItemByHash(item.Hash)
	if !ok {
		t.Fatal(item.Hash)
	}
	state, warning := importItemTalentState(item, definition)
	if state == nil || warning == "" || state.Grid != -1 || state.ItemLevel != item.ItemLevel || state.Abilities[0] != [3]int8{-1, -1, -1} {
		t.Fatal("partial roll was replaced with unearned perks", state, warning)
	}
}
