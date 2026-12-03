package db

import (
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestEquippedLightBuildViewsPreserveCharacterAndItemOrigins(t *testing.T) {
	ctx := t.Context()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "light.sqlite"), "none")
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
	for _, native := range []bool{false, true} {
		created, err := owner.CreateCharacter(ctx, CreateCharacterInput{Class: "hunter", OrbisNativeDefaults: native})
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
		want := 335
		if native {
			want = 400
		}
		if character.Light != want || character.Power != want {
			t.Fatal("ordinary equipment mutation used another profile's dialect", native, character.Light)
		}
		originalProfile := character.ProgressionJSON
		for _, build := range []bapwire.ClientBuild{bapwire.ClientBuildPS3, bapwire.ClientBuildOrbis56578} {
			view, err := root.WithClientBuild(build)
			if err != nil {
				t.Fatal(err)
			}
			view, err = view.WithAccount(ctx, account.ID)
			if err != nil {
				t.Fatal(err)
			}
			if err := view.APIMutate(ctx, equip); err != nil {
				t.Fatal(err)
			}
			updated, err := owner.Character(ctx, character.ID)
			if err != nil {
				t.Fatal(err)
			}
			want := 335
			if build == bapwire.ClientBuildOrbis56578 {
				want = 400
			}
			if updated.Light != want || updated.ProgressionJSON != originalProfile {
				t.Fatal("build view was lost or adopted a native profile", build, updated.Light)
			}
		}
		retained, err := owner.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
		if err != nil || retained.PowerLevel != 400 {
			t.Fatal("calculation rewrote the item power", retained.PowerLevel, err)
		}
		values, err := investment.OrbisCharacterNativeValues(originalProfile)
		if err != nil || (values != nil) != native {
			t.Fatal("calculation changed native origin", err)
		}
	}
	if _, err := root.WithClientBuild("unknown"); err == nil {
		t.Fatal("accepted an unqualified client build")
	}
	if _, err := owner.EquippedLight(Character{ProgressionJSON: `{"orbis_native_values":[0]}`}, map[string]int{"primary": 400}); err == nil {
		t.Fatal("malformed native profile authorized an extended calculation")
	}
}
