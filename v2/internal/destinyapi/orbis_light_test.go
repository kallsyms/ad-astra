package destinyapi

import (
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestStoredLightProjectsEquippedNativeGear(t *testing.T) {
	server, character, _ := apiSetup(t)
	ctx := t.Context()
	owner, err := server.Store.WithAccount(ctx, character.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	account, err := owner.CurrentAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	items, err := owner.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if _, err := owner.DeleteItemByRuntimeKey(ctx, item.RuntimeKeyHex); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := owner.GrantItem(ctx, db.GrantItemInput{CharacterID: character.ID,
		PublicHash: 0x1cba8a98, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "equipped", PowerLevel: 400, StackCount: 1,
		NativeCreation: &investment.ItemCreationParameters{ItemLevel: 1, RequiredLevel: 1}}); err != nil {
		t.Fatal(err)
	}
	character, err = owner.Character(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	view, err := storedCharView(ctx, owner, account, character)
	if err != nil {
		t.Fatal(err)
	}
	if view.CharacterBase.PowerLevel != 400 || view.CharacterBase.Stats["STAT_LIGHT"].Value != 400 {
		t.Fatal("API reused a cached total instead of equipped powers", view.CharacterBase.PowerLevel, 400)
	}
}
