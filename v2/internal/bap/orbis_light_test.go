package bap

import (
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestOrbisExtendedEquipmentProjection(t *testing.T) {
	ctx := t.Context()
	root, err := db.Open(ctx, filepath.Join(t.TempDir(), "light.sqlite"))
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
	created, err := owner.CreateCharacter(ctx, db.CreateCharacterInput{Class: "hunter"})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range created.Items {
		if _, err := owner.DeleteItemByRuntimeKey(ctx, item.RuntimeKeyHex); err != nil {
			t.Fatal(err)
		}
	}
	_, err = owner.GrantItem(ctx, db.GrantItemInput{CharacterID: created.Character.ID,
		PublicHash: 0x1cba8a98, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "equipped", PowerLevel: 400, StackCount: 1,
		NativeCreation: &investment.ItemCreationParameters{ItemLevel: 1, RequiredLevel: 1}})
	if err != nil {
		t.Fatal(err)
	}
	state, err := loadCharacterInvestmentState(ctx, owner, created.Character.ID)
	if err != nil || state.Character.Light != 400 || state.Character.Power != 400 {
		t.Fatal("PS4 inventory projection lost 400 Light", state.Character, err)
	}
}
