package db

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestGrantNativeCreationIsIndependentAndPreservesSavedTalents(t *testing.T) {
	ctx := context.Background()
	store, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "creation.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	input := GrantItemInput{
		OwnerAccountID: account.ID, CharacterID: character.ID, RuntimeKeyHex: "60000019fc000001",
		RawBAPKind: 0x8e0e, PublicHash: 0x1cba8a98, Bucket: "primary", Container: "backpack", PowerLevel: 5, StackCount: 1,
		NativeCreation: &investment.ItemCreationParameters{ItemLevel: 1, RequiredLevel: 1, QualityLevel: 0},
	}
	item, err := store.GrantItem(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	want := investment.InitialTalentState(0x8e0e)
	want.ItemLevel, want.RequiredLevel, want.QualityLevel = 1, 1, 0
	state, err := store.ItemTalents(ctx, item.ID)
	if err != nil || state != want || item.PowerLevel != 5 {
		t.Fatal("native recipe and stored power were conflated", item.PowerLevel, state, err)
	}
	// A same-kind retry preserves every earned/saved leaf, including scalars.
	want.ItemLevel, want.RequiredLevel, want.QualityLevel = 3, 1, 5
	want.XP[0], want.Nodes[0] = 27, 2
	writeTalentFixture(t, store, item, want)
	input.NativeCreation = &investment.ItemCreationParameters{ItemLevel: 0, RequiredLevel: 40, QualityLevel: 0}
	if _, err := store.GrantItem(ctx, input); err != nil {
		t.Fatal(err)
	}
	if got, err := store.ItemTalents(ctx, item.ID); err != nil || got != want {
		t.Fatal("same-kind grant reset saved talent state", got, err)
	}
	// Unspecified callers retain their old policy; no global Power conversion.
	input.RuntimeKeyHex = "60000019fc000002"
	input.NativeCreation = nil
	item, err = store.GrantItem(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	want = investment.InitialTalentState(0x8e0e)
	want.ItemLevel = 5
	if got, err := store.ItemTalents(ctx, item.ID); err != nil || got != want {
		t.Fatal("unrelated grant fallback changed", got, err)
	}
	// Explicit zero is valid and is distinct from an omitted recipe.
	input.RuntimeKeyHex = "60000019fc000003"
	input.NativeCreation = &investment.ItemCreationParameters{RequiredLevel: 40}
	item, err = store.GrantItem(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	want.ItemLevel, want.RequiredLevel = 0, 40
	if got, err := store.ItemTalents(ctx, item.ID); err != nil || got != want {
		t.Fatal("explicit creation zero or independent requirement lost", got, err)
	}
}

func TestGrantNativeCreationRejectsNegativeParametersAtomically(t *testing.T) {
	for _, parameters := range []investment.ItemCreationParameters{
		{ItemLevel: -1}, {RequiredLevel: -1}, {QualityLevel: -1},
	} {
		t.Run("negative-parameter", func(t *testing.T) {
			store, err := openBackendStore(t, t.Context(), filepath.Join(t.TempDir(), "creation.sqlite"), "guardian-intro")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			account, character, err := store.SelectedAccount(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			key := "60000019fc000004"
			_, err = store.GrantItem(t.Context(), GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID,
				RuntimeKeyHex: key, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "backpack", NativeCreation: &parameters})
			if err == nil {
				t.Fatal("negative authored creation parameter accepted")
			}
			var count int
			if err := store.DB().QueryRowContext(t.Context(), "SELECT count(*) FROM items WHERE runtime_key_hex=?", key).Scan(&count); err != nil || count != 0 {
				t.Fatal("refused grant left an item", count, err)
			}
		})
	}
}
