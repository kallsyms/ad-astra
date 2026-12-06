package bap

import (
	"context"
	_ "embed"
	"encoding/json"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

//go:embed testdata/guardian-first-weapon-discovery-retail.json
var guardianDiscoveryRetailFixture []byte

func apiDiscoveryHistoryForTest(t *testing.T, payload []byte) map[int]uint64 {
	t.Helper()
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		t.Fatal(err)
	}
	values := make(map[int]uint64)
	for _, parent := range list.Parents {
		for _, child := range parent.Children {
			if child.Token != selectedCharacterSummaryChildToken {
				continue
			}
			spans, err := selectedFieldSpans(child.Body)
			if err != nil {
				t.Fatal(err)
			}
			for _, field := range []int{6, 7, 8} {
				if spans[field].Present {
					t.Fatalf("inventory update initialized unrelated field%d", field)
				}
			}
			if !spans[11].Present {
				continue
			}
			for field, span := range spans {
				if field != 11 && span.Present {
					t.Fatalf("discovery child also changed field%d", field)
				}
			}
			reader := newBubbleReader(child.Body)
			reader.Position = spans[11].Start
			if !reader.bit() {
				t.Fatal("history presence mismatch")
			}
			for slot := 0; slot < investment.HistoryEntryCount; slot++ {
				if reader.bit() {
					if _, exists := values[slot]; exists {
						t.Fatal("duplicate discovery publication")
					}
					values[slot] = reader.u(2)
				}
			}
			if reader.err != nil {
				t.Fatal(reader.err)
			}
		}
	}
	return values
}

func TestAPIInventoryPublishesCurrentBucketDiscoveryOnly(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	root, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "discovery.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	account, character, err := root.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	store, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Before, After map[string]struct {
			Present bool
			Value   *uint64
		}
	}
	if err := json.Unmarshal(guardianDiscoveryRetailFixture, &fixture); err != nil {
		t.Fatal(err)
	}
	snapshot, err := ProjectCharacterInventory(ctx, store, character.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	baseline, err := selectedHistoryValuesFromInventory(snapshot, []int{609, 615})
	if err != nil {
		t.Fatal(err)
	}
	for text, expected := range fixture.Before {
		slot, err := strconv.Atoi(text)
		if err != nil || !expected.Present || expected.Value == nil || baseline[slot] != *expected.Value {
			t.Fatal("initial authored baseline differs from retained retail discovery", text, err)
		}
	}
	before, err := BuildAPIInventoryUpdate(ctx, store, character.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, present := apiDiscoveryHistoryForTest(t, before)[615]; present {
		t.Fatal("unarmed character published a Primary membership discovery")
	}
	const key = "60000019fc010004"
	if _, err := store.GrantItem(ctx, db.GrantItemInput{CharacterID: character.ID, RuntimeKeyHex: key,
		RawBAPKind: 0x8e0e, PublicHash: 0x1cba8a98, Bucket: "primary", Container: "backpack", StackCount: 1,
		PowerLevel: 5, NativeCreation: &investment.ItemCreationParameters{ItemLevel: 1, RequiredLevel: 1}}); err != nil {
		t.Fatal(err)
	}
	updated, err := BuildAPIInventoryUpdate(ctx, store, character.ID, 2)
	if err != nil {
		t.Fatal(err)
	}
	values := apiDiscoveryHistoryForTest(t, updated)
	for text, expected := range fixture.After {
		slot, err := strconv.Atoi(text)
		value, present := values[slot]
		if err != nil || present != expected.Present || (present && (expected.Value == nil || value != *expected.Value)) {
			t.Fatal("acquisition discovery differs from retained retail", text, err)
		}
	}
	if len(values) != 1 {
		t.Fatal("fresh Primary acquisition published unrelated history")
	}
	if err := store.APIMutate(ctx, db.APIMutation{Action: "TransferItem", CharacterID: character.ID, ItemKey: key, ToVault: true, Amount: 1}); err != nil {
		t.Fatal(err)
	}
	vault, err := BuildAPIInventoryUpdate(ctx, store, character.ID, 3)
	if err != nil {
		t.Fatal(err)
	}
	if _, present := apiDiscoveryHistoryForTest(t, vault)[615]; present {
		t.Fatal("vault-only identity supplied character discovery publication")
	}
	// A normal later acquisition discovers Shader; the initial Default Shader
	// baseline alone did not. Polar Oak is an installed actual shader item.
	if _, err := store.GrantItem(ctx, db.GrantItemInput{CharacterID: character.ID, RuntimeKeyHex: "60000019fc010005",
		RawBAPKind: 34609, PublicHash: 3671454768, Bucket: "shader", Container: "backpack", StackCount: 1}); err != nil {
		t.Fatal(err)
	}
	shader, err := BuildAPIInventoryUpdate(ctx, store, character.ID, 4)
	if err != nil {
		t.Fatal(err)
	}
	if values := apiDiscoveryHistoryForTest(t, shader); len(values) != 1 || values[609] != uint64(investment.HistoryTrue) {
		t.Fatal("later Shader acquisition did not publish its own discovery")
	}
}
