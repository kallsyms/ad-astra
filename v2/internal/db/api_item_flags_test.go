package db

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestAPIItemFlagsExpectedKindRejectsBeforeMutation(t *testing.T) {
	ctx := t.Context()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "item-flags.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	account, err := root.ResolveShadNetAccount(ctx, "flags", "owner", "Owner")
	if err != nil {
		t.Fatal(err)
	}
	store, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	created, err := store.CreateCharacter(ctx, CreateCharacterInput{Class: "titan"})
	if err != nil {
		t.Fatal(err)
	}
	before, err := store.GrantItem(ctx, GrantItemInput{CharacterID: created.Character.ID, RawBAPKind: 38747, Bucket: "quest", Container: "backpack", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"SetLockState", "SetQuestTrackedState"} {
		if err := store.APIMutate(ctx, APIMutation{Action: action, CharacterID: created.Character.ID, ItemKey: before.RuntimeKeyHex, ExpectedRawBAPKind: 38771, State: true}); err == nil {
			t.Fatal("transaction accepted mismatched raw kind", action)
		}
		after, err := store.ItemByRuntimeKey(ctx, before.RuntimeKeyHex)
		if err != nil || !reflect.DeepEqual(before, after) {
			t.Fatal("kind mismatch partially mutated item", before, after, err)
		}
		states, err := store.ItemTrackedStates(ctx, created.Character.ID)
		if err != nil || len(states) != 0 {
			t.Fatal("kind mismatch inserted tracking preference", states, err)
		}
	}
}

func TestAPIItemTrackedUsesLegacyQuestFallbackAndExplicitPreference(t *testing.T) {
	ctx := t.Context()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "legacy-tracked.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	account, err := root.ResolveShadNetAccount(ctx, "tracked", "owner", "Owner")
	if err != nil {
		t.Fatal(err)
	}
	store, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	created, err := store.CreateCharacter(ctx, CreateCharacterInput{Class: "titan"})
	if err != nil {
		t.Fatal(err)
	}
	flags := 0x142
	item, err := store.GrantItem(ctx, GrantItemInput{CharacterID: created.Character.ID, RawBAPKind: 38747, Bucket: "quest", Container: "backpack", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	// Model an existing imported reference without assuming that the starter
	// character leaves any particular quest membership position unoccupied.
	if _, err := store.db.ExecContext(ctx, `UPDATE selected_item_references SET meta2=? WHERE character_id=? AND runtime_key_hex=?`, flags, created.Character.ID, item.RuntimeKeyHex); err != nil {
		t.Fatal(err)
	}
	tracked, err := store.APIItemTracked(ctx, item.ID)
	if err != nil || !tracked {
		t.Fatal("API disagrees with absent-row legacy native Track flag", tracked, err)
	}
	states, err := store.ItemTrackedStates(ctx, created.Character.ID)
	if err != nil || len(states) != 0 {
		t.Fatal("legacy read fabricated an explicit preference", states, err)
	}
	for _, desired := range []bool{false, true, false, true} {
		if err := store.APIMutate(ctx, APIMutation{Action: "SetQuestTrackedState", CharacterID: created.Character.ID, ItemKey: item.RuntimeKeyHex, ExpectedRawBAPKind: 38747, State: desired}); err != nil {
			t.Fatal(err)
		}
		tracked, err = store.APIItemTracked(ctx, item.ID)
		if err != nil || tracked != desired {
			t.Fatal("explicit preference did not override legacy bit", desired, tracked, err)
		}
		states, err = store.ItemTrackedStates(ctx, created.Character.ID)
		if value, present := states[item.RuntimeKeyHex]; err != nil || !present || value != desired {
			t.Fatal("projection lost explicit preference", states, err)
		}
		ref, err := store.SelectedItemReference(ctx, created.Character.ID, item.RuntimeKeyHex)
		if err != nil || ref.Meta2 == nil || *ref.Meta2 != flags {
			t.Fatal("preference overwrote legacy or unrelated flags", ref, err)
		}
	}
	other, err := root.ResolveShadNetAccount(ctx, "tracked", "other", "Other")
	if err != nil {
		t.Fatal(err)
	}
	foreign, err := root.WithAccount(ctx, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	tracked, err = foreign.APIItemTracked(ctx, item.ID)
	if err != nil || tracked {
		t.Fatal("tracking read crossed account boundary", tracked, err)
	}
}
