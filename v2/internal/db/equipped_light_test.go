package db

import (
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestEquippingItemPersistsRiseOfIronLight(t *testing.T) {
	ctx := t.Context()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "light.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	account, err := root.ResolveShadNetAccount(ctx, "test", "light", "Light")
	if err != nil {
		t.Fatal(err)
	}
	owner, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	created, err := owner.CreateCharacter(ctx, CreateCharacterInput{Class: "hunter"})
	if err != nil {
		t.Fatal(err)
	}
	character := created.Character
	// A single slot isolates the cap from starter-loadout weights. This
	// models stored powers, not a claim that this creation recipe renders400.
	for _, item := range created.Items {
		if _, err := owner.DeleteItemByRuntimeKey(ctx, item.RuntimeKeyHex); err != nil {
			t.Fatal(err)
		}
	}
	item, err := owner.GrantItem(ctx, GrantItemInput{CharacterID: character.ID,
		PublicHash: 0x1cba8a98, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "backpack", PowerLevel: 400, StackCount: 1,
		NativeCreation: &investment.ItemCreationParameters{ItemLevel: 1, RequiredLevel: 1}})
	if err != nil {
		t.Fatal(err)
	}
	equip := APIMutation{Action: "EquipItem", CharacterID: character.ID, ItemKey: item.RuntimeKeyHex}
	if err := owner.APIMutate(ctx, equip); err != nil {
		t.Fatal(err)
	}
	character, err = owner.Character(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	if character.Light != 400 || character.Power != 400 {
		t.Fatal("equipping a 400 Light item calculated", character.Light, character.Power)
	}
}
