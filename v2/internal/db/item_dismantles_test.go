package db

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestWeaponDismantleAwardsSalvageAndHeavyCouplingOnlyOnce(t *testing.T) {
	for _, trial := range []struct {
		kind      uint16
		component bool
	}{{34853, true}, {34863, true}, {34925, false}, {35046, false}} {
		t.Run(fmt.Sprint(trial.kind), func(t *testing.T) {
			store, account, cid, _ := freshQuestCharacterStore(t)
			grantRelicFixture(t, store, account, cid, 37366)
			key := grantRelicFixture(t, store, account, cid, trial.kind)
			request := ItemDismantleRequest{AccountID: account, CharacterID: cid, RequestID: "native-square", ItemKey: key, RawKind: trial.kind, Count: 1}
			receipt, applied, err := store.DismantleWeapon(t.Context(), request)
			if err != nil || !applied || !reflect.DeepEqual(receipt.Inventory.RetiredKeys, []string{key}) || receipt.PolicyVersion == "" || len(receipt.Materials) == 0 && receipt.Glimmer == 0 && receipt.Marks == 0 {
				t.Fatal("weapon did not retire with normal salvage", receipt, applied, err)
			}
			if _, err := store.ItemByRuntimeKey(t.Context(), key); err == nil {
				t.Fatal("dismantled weapon remains owned")
			}
			if (readRelicHistory(t, store, cid, 5095) == 3) != trial.component || (len(receipt.Inventory.GrantedKeys) == 1) != trial.component {
				t.Fatal("wrong heavy component eligibility", receipt)
			}
			if trial.component {
				item, err := store.ItemByRuntimeKey(t.Context(), receipt.Inventory.GrantedKeys[0])
				if err != nil || item.RawBAPKind != 37368 {
					t.Fatal("wrong heavy coupling", item, err)
				}
			}
			for _, requestID := range []string{"native-square", "new-native-context"} {
				request.RequestID = requestID
				replay, applied, err := store.DismantleWeapon(t.Context(), request)
				if err != nil || applied || !reflect.DeepEqual(receipt, replay) {
					t.Fatal("repeated dismantle changed receipt", replay, applied, err)
				}
			}
			definition, known := investment.APIItemByRawKind(trial.kind)
			if !known {
				t.Fatal("missing dismantled item source")
			}
			if _, err := store.GrantItem(t.Context(), GrantItemInput{OwnerAccountID: account, CharacterID: cid, RuntimeKeyHex: key, PublicHash: int64(definition.Hash), RawBAPKind: int(trial.kind), Bucket: investment.BucketName(definition.BucketHash), Container: "backpack", StackCount: 1}); err == nil {
				t.Fatal("dismantled runtime identity was resurrected")
			}
		})
	}
}

func TestWeaponDismantleBeforeCoreCannotGainComponentOnReplay(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	key := grantRelicFixture(t, store, account, cid, 34853)
	request := ItemDismantleRequest{AccountID: account, CharacterID: cid, RequestID: "before-core", ItemKey: key, RawKind: 34853, Count: 1}
	receipt, applied, err := store.DismantleWeapon(t.Context(), request)
	if err != nil || !applied || len(receipt.Inventory.GrantedKeys) != 0 {
		t.Fatal(receipt, applied, err)
	}
	grantRelicFixture(t, store, account, cid, 37366)
	request.RequestID = "after-core"
	if replay, applied, err := store.DismantleWeapon(t.Context(), request); err != nil || applied || !reflect.DeepEqual(receipt, replay) {
		t.Fatal("old dismantle gained later core ownership", replay, applied, err)
	}
	if readRelicHistory(t, store, cid, 5095) == 3 {
		t.Fatal("old dismantle changed heavy coupling history")
	}
}

func TestWeaponDismantleRejectsUnownedLockedEquippedAndMismatchedItems(t *testing.T) {
	for _, trial := range []string{"locked", "equipped", "vault", "foreign", "kind", "hash", "stack", "count", "untyped"} {
		t.Run(trial, func(t *testing.T) {
			store, account, cid, _ := freshQuestCharacterStore(t)
			kind := uint16(34853)
			if trial == "untyped" {
				kind = 37366
			}
			key := grantRelicFixture(t, store, account, cid, kind)
			request := ItemDismantleRequest{AccountID: account, CharacterID: cid, RequestID: "rejected", ItemKey: key, RawKind: kind, Count: 1}
			setItem := func(query string, args ...any) {
				t.Helper()
				if _, err := store.db.ExecContext(t.Context(), query, args...); err != nil {
					t.Fatal(err)
				}
			}
			switch trial {
			case "locked":
				setItem(`UPDATE items SET locked=1 WHERE runtime_key_hex=?`, key)
			case "equipped", "vault":
				setItem(`UPDATE items SET container=? WHERE runtime_key_hex=?`, trial, key)
			case "foreign":
				other, err := store.CreateCharacter(t.Context(), CreateCharacterInput{Class: "hunter"})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := store.db.ExecContext(t.Context(), `UPDATE items SET character_id=? WHERE runtime_key_hex=?`, other.Character.ID, key); err != nil {
					t.Fatal(err)
				}
			case "kind":
				request.RawKind = 34863
			case "hash":
				setItem(`UPDATE items SET public_hash=1 WHERE runtime_key_hex=?`, key)
			case "stack":
				setItem(`UPDATE items SET stack_count=2 WHERE runtime_key_hex=?`, key)
			case "count":
				request.Count = 2
			}
			if _, _, err := store.DismantleWeapon(t.Context(), request); err == nil {
				t.Fatal("invalid dismantle accepted", trial)
			}
			if _, err := store.ItemByRuntimeKey(t.Context(), key); err != nil {
				t.Fatal("rejected dismantle deleted source", err)
			}
			if trial == "locked" {
				setItem(`UPDATE items SET locked=0 WHERE runtime_key_hex=?`, key)
				if _, _, err := store.DismantleWeapon(t.Context(), request); err == nil {
					t.Fatal("rejected native request gained later unlocked eligibility")
				}
				request.RequestID = "new-unlocked-action"
				if _, applied, err := store.DismantleWeapon(t.Context(), request); err != nil || !applied {
					t.Fatal("new unlocked action failed", applied, err)
				}
			}
		})
	}
}

func TestWeaponDismantleMaterialOverflowRollsBackWeaponAndComponent(t *testing.T) {
	store, account, cid, _ := freshQuestCharacterStore(t)
	grantRelicFixture(t, store, account, cid, 37366)
	key := grantRelicFixture(t, store, account, cid, 34853)
	parts, known := investment.APIItemByHash(1898539128)
	if !known {
		t.Fatal("missing installed Weapon Parts")
	}
	for i := 0; i < 20; i++ {
		if _, err := store.GrantItem(t.Context(), GrantItemInput{OwnerAccountID: account, CharacterID: cid, RuntimeKeyHex: fmt.Sprintf("60000019fb00%04x", i), PublicHash: int64(parts.Hash), RawBAPKind: int(parts.RawKind), Bucket: "material", Container: "backpack", StackCount: parts.MaxStack}); err != nil {
			t.Fatal(err)
		}
	}
	request := ItemDismantleRequest{AccountID: account, CharacterID: cid, RequestID: "full-materials", ItemKey: key, RawKind: 34853, Count: 1}
	if _, _, err := store.DismantleWeapon(t.Context(), request); err == nil {
		t.Fatal("overflow dismantle accepted")
	}
	if _, err := store.ItemByRuntimeKey(t.Context(), key); err != nil || readRelicHistory(t, store, cid, 5095) == 3 {
		t.Fatal("failed salvage committed weapon deletion or heavy credit", err)
	}
	// Free space for both new material stacks and retry the same uncommitted
	// request. A capacity failure is not a successfully consumed source receipt.
	for i := 0; i < 2; i++ {
		if removed, err := store.DeleteItemByRuntimeKey(t.Context(), fmt.Sprintf("60000019fb00%04x", i)); err != nil || !removed {
			t.Fatal("could not free fixture capacity", removed, err)
		}
	}
	if _, applied, err := store.DismantleWeapon(t.Context(), request); err != nil || !applied || readRelicHistory(t, store, cid, 5095) != 3 {
		t.Fatal("capacity recovery did not atomically complete dismantle", applied, err)
	}
}
