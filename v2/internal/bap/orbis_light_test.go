package bap

import (
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestOrbisExtendedEquipmentProjectionIgnoresOtherBuildsCachedLight(t *testing.T) {
	ctx := t.Context()
	root, err := db.Open(ctx, filepath.Join(t.TempDir(), "light.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	account, err := root.ResolveRPCNAccount(ctx, "test", "light", "Light")
	if err != nil {
		t.Fatal(err)
	}
	owner, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	created, err := owner.CreateCharacter(ctx, db.CreateCharacterInput{Class: "hunter", OrbisNativeDefaults: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range created.Items {
		if _, err := owner.DeleteItemByRuntimeKey(ctx, item.RuntimeKeyHex); err != nil {
			t.Fatal(err)
		}
	}
	for _, build := range []bapwire.ClientBuild{bapwire.ClientBuildPS3, bapwire.ClientBuildOrbis56578} {
		writer, err := owner.WithClientBuild(build)
		if err != nil {
			t.Fatal(err)
		}
		item, err := writer.GrantItem(ctx, db.GrantItemInput{CharacterID: created.Character.ID,
			PublicHash: 0x1cba8a98, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "equipped", PowerLevel: 400, StackCount: 1,
			NativeCreation: &investment.ItemCreationParameters{ItemLevel: 1, RequiredLevel: 1}})
		if err != nil {
			t.Fatal(err)
		}
		for _, readerBuild := range []bapwire.ClientBuild{bapwire.ClientBuildPS3, bapwire.ClientBuildOrbis56578} {
			reader, err := owner.WithClientBuild(readerBuild)
			if err != nil {
				t.Fatal(err)
			}
			state, err := loadCharacterInvestmentState(ctx, reader, created.Character.ID)
			if err != nil {
				t.Fatal(err)
			}
			want := 335
			if readerBuild == bapwire.ClientBuildOrbis56578 {
				want = 400
			}
			if state.Character.Light != want || state.Character.Power != want {
				t.Fatal("resource reused another generation's cached Light", build, readerBuild, state.Character.Light)
			}
		}
		if _, err := owner.DeleteItemByRuntimeKey(ctx, item.RuntimeKeyHex); err != nil {
			t.Fatal(err)
		}
	}
}
