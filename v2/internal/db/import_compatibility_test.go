package db

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestImportRiseOfIronAcrossCharacterPostmasterAndVault(t *testing.T) {
	ctx := context.Background()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "compatibility.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	a, err := root.ResolveShadNetAccount(ctx, "issuer", "roi", "IronLord")
	if err != nil {
		t.Fatal(err)
	}
	s, err := root.WithAccount(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	snap := accountImportSnapshot(t)
	snap.Character.Base.PowerLevel = 400
	weapon := func(id string, power int, equipped bool) identity.Item {
		i := importedWeapon(t)
		i.ID, i.Equipped, i.PrimaryStat.Value = id, equipped, power
		return i
	}
	instance := func(hash uint32, id string) identity.Item {
		return identity.Item{Hash: hash, ID: id, Stack: 1}
	}
	snap.Inventory.Buckets["Equippable"] = []identity.Bucket{{Items: []identity.Item{
		weapon("equipped", 400, true), weapon("backpack", 336, false),
		instance(3742521821, "outbreak"), instance(0xffffffff, "unknown"),
	}}}
	snap.Inventory.Buckets["Item"] = []identity.Bucket{{Hash: investment.BucketLostItems, Items: []identity.Item{
		weapon("postmaster", 399, false), instance(2672107542, "jolder"),
	}}}
	snap.Inventory.Buckets["Item"] = append(snap.Inventory.Buckets["Item"], identity.Bucket{
		Hash: investment.OrbisOrnamentBucket, Items: []identity.Item{{Hash: 110672197, ID: "silver-dust", Stack: 125}},
	})
	snap.Account.Vault = []identity.Bucket{{Items: []identity.Item{
		weapon("vault", 400, false), weapon("already-capped", 335, false), weapon("lower-light", 280, false),
		instance(3564229425, "year3-gjallarhorn"),
	}}}
	snap.Account.Inventory.Buckets = map[string][]identity.Bucket{"Item": {{Items: []identity.Item{instance(4244618453, "splicer-key")}}}}
	snap.Account.Inventory.Currencies = append(snap.Account.Inventory.Currencies, identity.Currency{Hash: 110672197, Value: 500})
	before, _ := json.Marshal(snap)
	result, err := s.ImportBungieCharacter(ctx, snap)
	if err != nil {
		t.Fatal(err)
	}
	if result.ImportedItems != 11 || result.ImportedVaultItems != 5 || result.ImportedCurrencies != 2 {
		t.Fatal(result)
	}
	// Silver Dust is an owned stack in the Ornaments bucket. Only its
	// spurious entry in the shared balance list is rejected.
	expectedSkipped := []uint32{0xffffffff, 110672197}
	slices.Sort(expectedSkipped)
	actualSkipped := slices.Clone(result.Skipped)
	slices.Sort(actualSkipped)
	if !slices.Equal(actualSkipped, expectedSkipped) {
		t.Fatalf("skipped %v, want %v", actualSkipped, expectedSkipped)
	}
	warnings := strings.Join(result.Warnings, "\n")
	if strings.Contains(warnings, "335") || !strings.Contains(warnings, "4294967295") {
		t.Fatal("missing compatibility warnings", warnings)
	}
	c, err := s.Character(ctx, result.CharacterID)
	if err != nil || c.Light != 400 || c.Power != 400 || c.Level != 40 {
		t.Fatal(c, err)
	}
	items, err := s.ListItems(ctx)
	if err != nil || len(items) != 11 {
		t.Fatal(items, err)
	}
	containers := map[string]int{}
	for _, item := range items {
		containers[item.Container]++
		var sourceID string
		if err := s.db.QueryRowContext(ctx, `SELECT source_item_id FROM bungie_item_receipts WHERE runtime_key_hex=?`, item.RuntimeKeyHex).Scan(&sourceID); err != nil {
			t.Fatal(err)
		}
		if sourceID == "silver-dust" && (item.StackCount != 125 || item.Bucket != "ornament") {
			t.Fatalf("incorrect Silver Dust stack: %+v", item)
		}
		want, weapon := map[string]int{"equipped": 400, "backpack": 336, "postmaster": 399, "vault": 400, "already-capped": 335, "lower-light": 280}[sourceID]
		if !weapon {
			continue
		}
		if item.PowerLevel != want {
			t.Errorf("%s power %d, want %d", sourceID, item.PowerLevel, want)
		}
		// Item XP, talent ranks and rolls are independent of Attack.
		original := importedWeapon(t)
		def, _ := investment.APIItemByHash(original.Hash)
		wantTalent, err := importTalents(original, def)
		if err != nil {
			t.Fatal(err)
		}
		gotTalent, err := s.ItemTalents(ctx, item.ID)
		if err != nil || gotTalent != wantTalent {
			t.Fatal("compatibility adjustment changed talents", gotTalent, err)
		}
	}
	if !reflect.DeepEqual(containers, map[string]int{"equipped": 1, "backpack": 3, "postmaster": 2, "vault": 5}) {
		t.Fatal(containers)
	}
	balances, err := s.AccountCurrencies(ctx)
	if err != nil || len(balances) != 2 {
		t.Fatal(balances, err)
	}
	// Light cap must not truncate currency quantities.
	wantBalances := map[uint32]int64{3159615086: 12345, 2534352370: 187}
	for _, currency := range balances {
		if currency.Value != wantBalances[currency.Hash] {
			t.Fatal(currency)
		}
	}
	after, _ := json.Marshal(snap)
	if string(before) != string(after) {
		t.Fatal("import mutated source snapshot")
	}
	// Retrying neither duplicates the retained items nor imports rejected ones.
	again, err := s.ImportBungieCharacter(ctx, snap)
	if err != nil || !again.AlreadyImported || !again.AccountAlreadyImported {
		t.Fatal(again, err)
	}
	items, err = s.ListItems(ctx)
	if err != nil || len(items) != 11 {
		t.Fatal(items, err)
	}
	for _, light := range []int{280, 335} {
		snap.Character.Base.CharacterID = fmt.Sprintf("light-%d", light)
		snap.Character.Base.PowerLevel = light
		other, err := s.ImportBungieCharacter(ctx, snap)
		if err != nil {
			t.Fatal(err)
		}
		character, err := s.Character(ctx, other.CharacterID)
		if err != nil || character.Light != light || character.Power != light {
			t.Fatal("supported Light changed", character, err)
		}
	}
	// A durable copy must preserve the imported Light across reopen and backend copies.
	copy, err := Open(ctx, filepath.Join(t.TempDir(), "copy.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer copy.Close()
	if _, err = root.CopyTo(ctx, copy); err != nil {
		t.Fatal(err)
	}
	c, err = copy.Character(ctx, result.CharacterID)
	if err != nil || c.Light != 400 || c.Power != 400 {
		t.Fatal(c, err)
	}
}
