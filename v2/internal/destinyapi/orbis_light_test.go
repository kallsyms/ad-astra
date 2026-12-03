package destinyapi

import (
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestStoredLightProjectionUsesEachCharactersQualifiedBuild(t *testing.T) {
	server, legacy, _ := apiSetup(t)
	ctx := t.Context()
	owner, err := server.Store.WithAccount(ctx, legacy.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	native, err := owner.CreateCharacter(ctx, db.CreateCharacterInput{Class: "hunter", OrbisNativeDefaults: true})
	if err != nil {
		t.Fatal(err)
	}
	account, err := owner.CurrentAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, trial := range []struct {
		character db.Character
		cachedBy  bapwire.ClientBuild
		want      int
	}{
		{legacy, bapwire.ClientBuildOrbis56578, 335},
		{native.Character, bapwire.ClientBuildPS3, 400},
	} {
		items, err := owner.ItemsForCharacter(ctx, trial.character.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, item := range items {
			if _, err := owner.DeleteItemByRuntimeKey(ctx, item.RuntimeKeyHex); err != nil {
				t.Fatal(err)
			}
		}
		writer, err := owner.WithClientBuild(trial.cachedBy)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := writer.GrantItem(ctx, db.GrantItemInput{CharacterID: trial.character.ID,
			PublicHash: 0x1cba8a98, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "equipped", PowerLevel: 400, StackCount: 1,
			NativeCreation: &investment.ItemCreationParameters{ItemLevel: 1, RequiredLevel: 1}}); err != nil {
			t.Fatal(err)
		}
		character, err := owner.Character(ctx, trial.character.ID)
		if err != nil {
			t.Fatal(err)
		}
		view, err := storedCharView(ctx, owner, account, character)
		if err != nil {
			t.Fatal(err)
		}
		if view.CharacterBase.PowerLevel != trial.want || view.CharacterBase.Stats["STAT_LIGHT"].Value != trial.want {
			t.Fatal("API reused a cached total from another client generation", view.CharacterBase.PowerLevel, trial.want)
		}
	}
}
