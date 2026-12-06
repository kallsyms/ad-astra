package db

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func discoveryHistoryForTest(t *testing.T, store *Store, character string) []uint8 {
	t.Helper()
	c, err := store.Character(t.Context(), character)
	if err != nil {
		t.Fatal(err)
	}
	history, err := investment.StoredCharacterHistory(c.ProgressionJSON)
	if err != nil {
		t.Fatal(err)
	}
	return history
}

func TestInventoryDiscoveryCharacterBaselineIsNotAcquisition(t *testing.T) {
	store, err := openBackendStore(t, t.Context(), filepath.Join(t.TempDir(), "baseline.sqlite"), "account")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	created, err := store.CreateCharacter(t.Context(), CreateCharacterInput{Class: "warlock", Race: "human", Gender: "feminine"})
	if err != nil {
		t.Fatal(err)
	}
	history := discoveryHistoryForTest(t, store, created.Character.ID)
	if history[609] != investment.HistoryFalse || history[615] != investment.HistoryFalse {
		t.Fatal("initial Default Shader was treated as an acquired shader")
	}
	if _, err := store.GrantItem(t.Context(), GrantItemInput{OwnerAccountID: created.Character.AccountID,
		CharacterID: created.Character.ID, RuntimeKeyHex: "60000019fc010006", RawBAPKind: 34609,
		PublicHash: 3671454768, Bucket: "shader", Container: "backpack", StackCount: 1}); err != nil {
		t.Fatal(err)
	}
	history = discoveryHistoryForTest(t, store, created.Character.ID)
	if history[609] != investment.HistoryTrue || history[615] != investment.HistoryFalse {
		t.Fatal("later acquired shader did not discover only Shader")
	}
}

func TestInventoryDiscoveryVaultTransferAndGrant(t *testing.T) {
	ctx := context.Background()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "discovery.sqlite"), "guardian-intro")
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
	before := discoveryHistoryForTest(t, store, character.ID)
	if before[615] != investment.HistoryFalse {
		t.Fatal("unarmed fixture already discovered Primary")
	}
	item, err := store.GrantItem(ctx, GrantItemInput{CharacterID: character.ID, RuntimeKeyHex: "60000019fc010001",
		RawBAPKind: 0x8e0e, PublicHash: 0x1cba8a98, Bucket: "primary", Container: "vault", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	if history := discoveryHistoryForTest(t, store, character.ID); history[615] != investment.HistoryFalse {
		t.Fatal("vault-only ownership discovered an arbitrary character bucket")
	}
	if err := store.APIMutate(ctx, APIMutation{Action: "TransferItem", CharacterID: character.ID, ItemKey: item.RuntimeKeyHex, Amount: 2}); err == nil {
		t.Fatal("wrong amount accepted")
	}
	if history := discoveryHistoryForTest(t, store, character.ID); history[615] != investment.HistoryFalse {
		t.Fatal("refused transfer completed discovery")
	}
	if err := store.APIMutate(ctx, APIMutation{Action: "TransferItem", CharacterID: character.ID, ItemKey: item.RuntimeKeyHex, Amount: 1}); err != nil {
		t.Fatal(err)
	}
	after := discoveryHistoryForTest(t, store, character.ID)
	for slot, value := range after {
		want := before[slot]
		if slot == 615 {
			want = investment.HistoryTrue
		}
		if value != want {
			t.Fatalf("transfer changed history%d: %d, want%d", slot, value, want)
		}
	}
	if err := store.APIMutate(ctx, APIMutation{Action: "TransferItem", CharacterID: character.ID, ItemKey: item.RuntimeKeyHex, ToVault: true, Amount: 1}); err != nil {
		t.Fatal(err)
	}
	if history := discoveryHistoryForTest(t, store, character.ID); history[615] != investment.HistoryTrue {
		t.Fatal("storing a discovered item erased history")
	}
}

func TestInventoryDiscoveryRequiresDeliveredDefinition(t *testing.T) {
	for _, trial := range []struct {
		name, container, bucket string
		hash                    int64
	}{
		{"postmaster", "postmaster", "primary", 0x1cba8a98},
		{"wrong-bucket", "backpack", "special", 0x1cba8a98},
		{"conflicting-public-identity", "backpack", "primary", 0xe7fb8eef},
	} {
		t.Run(trial.name, func(t *testing.T) {
			store, err := openBackendStore(t, t.Context(), filepath.Join(t.TempDir(), "discovery.sqlite"), "guardian-intro")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			account, character, err := store.SelectedAccount(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			_, err = store.GrantItem(t.Context(), GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID,
				RuntimeKeyHex: "60000019fc010002", RawBAPKind: 0x8e0e, PublicHash: trial.hash,
				Bucket: trial.bucket, Container: trial.container, StackCount: 1})
			if err != nil {
				t.Fatal(err)
			}
			history := discoveryHistoryForTest(t, store, character.ID)
			if history[615] != investment.HistoryFalse || history[616] != investment.HistoryFalse {
				t.Fatal("unqualified item metadata completed bucket discovery")
			}
		})
	}
}

func TestInventoryDiscoveryRollsBackWithRejectedGrant(t *testing.T) {
	store, err := openBackendStore(t, t.Context(), filepath.Join(t.TempDir(), "full.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, character, err := store.SelectedAccount(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	input := GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID, RawBAPKind: 0x8e0e,
		PublicHash: 0x1cba8a98, Bucket: "primary", Container: "backpack", StackCount: 1}
	layout, _ := investment.InventoryLayout(investment.BucketHash("primary"))
	for n := 0; n < layout.Capacity; n++ {
		input.RuntimeKeyHex = fmt.Sprintf("60000019fc02%04x", n)
		if _, err := store.GrantItem(t.Context(), input); err != nil {
			t.Fatal(err)
		}
	}
	// Disclosed legacy-state fixture: owned items can predate the discovery fix.
	value := uint8(investment.LegacyHistoryFalse)
	if _, _, err := store.UpdateCharacterUnlockFlag(t.Context(), character.ID, 615, &value); err != nil {
		t.Fatal(err)
	}
	before, err := store.Character(t.Context(), character.ID)
	if err != nil {
		t.Fatal(err)
	}
	input.RuntimeKeyHex = "60000019fc02ffff"
	if _, err := store.GrantItem(t.Context(), input); err == nil {
		t.Fatal("full bucket accepted another item")
	}
	after, err := store.Character(t.Context(), character.ID)
	if err != nil || after.ProgressionJSON != before.ProgressionJSON {
		t.Fatal("failed grant retained discovery or changed unrelated progress", err)
	}
	if _, err := store.ItemByRuntimeKey(t.Context(), input.RuntimeKeyHex); err == nil {
		t.Fatal("failed grant left an inventory identity")
	}
}

func TestMissionWeaponDiscoveryPreservesCurrentProgressionAndReplay(t *testing.T) {
	store, err := openBackendStore(t, t.Context(), filepath.Join(t.TempDir(), "mission.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, character, err := store.SelectedAccount(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var profile map[string]json.RawMessage
	if err := json.Unmarshal([]byte(character.ProgressionJSON), &profile); err != nil {
		t.Fatal(err)
	}
	profile["unrelated_large_counter"] = json.RawMessage(`18446744073709551614`)
	encoded, _ := json.Marshal(profile)
	if _, err := store.DB().ExecContext(t.Context(), `UPDATE characters SET progression_json=? WHERE id=?`, string(encoded), character.ID); err != nil {
		t.Fatal(err)
	}
	input := GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: "60000019fc010003",
		RawBAPKind: 0x8e0e, PublicHash: 0x1cba8a98, Bucket: "primary", PowerLevel: 5, StackCount: 1,
		NativeCreation: &investment.ItemCreationParameters{ItemLevel: 1, RequiredLevel: 1}}
	if created, err := store.GrantMissionWeaponOnce(t.Context(), input); err != nil || !created {
		t.Fatal(created, err)
	}
	if history := discoveryHistoryForTest(t, store, character.ID); history[615] != investment.HistoryTrue {
		t.Fatal("mission receipt overwrote the committed discovery")
	}
	// Repair only a still-owned legacy grant; replay cannot duplicate or reroll it.
	saved, err := store.ItemTalents(t.Context(), input.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	value := uint8(investment.LegacyHistoryFalse)
	if _, _, err := store.UpdateCharacterUnlockFlag(t.Context(), character.ID, 615, &value); err != nil {
		t.Fatal(err)
	}
	if created, err := store.GrantMissionWeaponOnce(t.Context(), input); err != nil || created {
		t.Fatal("replay created another item", created, err)
	}
	if history := discoveryHistoryForTest(t, store, character.ID); history[615] != investment.HistoryTrue {
		t.Fatal("owned legacy grant did not repair discovery")
	}
	if current, err := store.ItemTalents(t.Context(), input.RuntimeKeyHex); err != nil || current != saved {
		t.Fatal("discovery repair rerolled saved talents", err)
	}
	current, err := store.Character(t.Context(), character.ID)
	if err != nil || json.Unmarshal([]byte(current.ProgressionJSON), &profile) != nil || string(profile["unrelated_large_counter"]) != "18446744073709551614" {
		t.Fatal("receipt/discovery merge changed unrelated progression", err)
	}
	if removed, err := store.DeleteItemByRuntimeKey(t.Context(), input.RuntimeKeyHex); err != nil || !removed {
		t.Fatal(removed, err)
	}
	if _, _, err := store.UpdateCharacterUnlockFlag(t.Context(), character.ID, 615, &value); err != nil {
		t.Fatal(err)
	}
	if created, err := store.GrantMissionWeaponOnce(t.Context(), input); err != nil || created {
		t.Fatal("replay resurrected a consumed grant", created, err)
	}
	if history := discoveryHistoryForTest(t, store, character.ID); history[615] != investment.HistoryFalse {
		t.Fatal("bare receipt without owned item discovered the bucket")
	}
}
