package destinyapi

import (
	"context"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestEquipProjectionAgreesWithMutation(t *testing.T) {
	for _, tc := range []struct {
		name, container, class string
		hash                   int64
		want                   int
	}{
		{"eligible", "backpack", "titan", 0, 0},
		{"vault", "vault", "titan", 0, db.EquipNotOnCharacter},
		{"postmaster", "postmaster", "titan", 0, db.EquipNotOnCharacter},
		{"wrong-class", "backpack", "warlock", 2994845059, db.EquipFailedUnlock},
		{"unknown", "backpack", "titan", 4294967295, db.EquipUnequippable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server, c, _ := apiSetup(t)
			ctx := context.Background()
			store, err := server.Store.WithAccount(ctx, c.AccountID)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = store.DB().ExecContext(ctx, `UPDATE characters SET class=?,level=40 WHERE id=?`, tc.class, c.ID); err != nil {
				t.Fatal(err)
			}
			item, err := store.GrantItem(ctx, db.GrantItemInput{CharacterID: c.ID, RawBAPKind: 0x8e0e, PublicHash: tc.hash, Bucket: "primary", Container: tc.container, StackCount: 1})
			if err != nil {
				t.Fatal(err)
			}
			view := itemView(ctx, store, item)
			if view["canEquip"] != (tc.want == 0) || view["cannotEquipReason"] != tc.want {
				t.Fatalf("eligibility: %v / %v", view["canEquip"], view["cannotEquipReason"])
			}
			err = store.APIMutate(ctx, db.APIMutation{Action: "EquipItem", CharacterID: c.ID, ItemKey: item.RuntimeKeyHex})
			if (err == nil) != (tc.want == 0) {
				t.Fatalf("mutation disagrees: %v", err)
			}
		})
	}
}

func TestExoticProjectionAndAtomicLoadoutSwap(t *testing.T) {
	server, c, _ := apiSetup(t)
	ctx := context.Background()
	store, err := server.Store.WithAccount(ctx, c.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.DB().ExecContext(ctx, `UPDATE characters SET level=40 WHERE id=?`, c.ID); err != nil {
		t.Fatal(err)
	}
	grant := func(hash int64, kind int, bucket string) db.Item {
		t.Helper()
		item, err := store.GrantItem(ctx, db.GrantItemInput{CharacterID: c.ID, PublicHash: hash, RawBAPKind: kind, Bucket: bucket, Container: "backpack", StackCount: 1})
		if err != nil {
			t.Fatal(err)
		}
		return item
	}
	hardLight := grant(119482464, 0x8818, "primary")
	suros := grant(119482465, 0x8819, "primary")
	planC := grant(346443851, 0x881b, "special")
	ordinary := grant(0x1cba8a98, 0x8e0e, "primary")
	equip := func(item db.Item) error {
		return store.APIMutate(ctx, db.APIMutation{Action: "EquipItem", CharacterID: c.ID, ItemKey: item.RuntimeKeyHex})
	}
	if err := equip(hardLight); err != nil {
		t.Fatal(err)
	}
	if v := itemView(ctx, store, planC); v["canEquip"] != false || v["cannotEquipReason"] != db.EquipUniqueRestricted {
		t.Fatal("second exotic advertised eligible", v)
	}
	if err := equip(planC); err == nil {
		t.Fatal("second exotic accepted")
	}
	if v := itemView(ctx, store, suros); v["canEquip"] != true {
		t.Fatal("same-slot replacement blocked", v)
	}
	if err := equip(suros); err != nil {
		t.Fatal(err)
	}
	// The exotic goes first: sequential exotic checking would reject this valid
	// batch before the second item replaces the existing exotic primary.
	if err := store.APIMutate(ctx, db.APIMutation{Action: "EquipItems", CharacterID: c.ID, ItemKeys: []string{planC.RuntimeKeyHex, ordinary.RuntimeKeyHex}}); err != nil {
		t.Fatal("valid batch rejected", err)
	}
	if err := store.APIMutate(ctx, db.APIMutation{Action: "EquipItems", CharacterID: c.ID, ItemKeys: []string{hardLight.RuntimeKeyHex, planC.RuntimeKeyHex}}); err == nil {
		t.Fatal("invalid final loadout accepted")
	}
	current, err := store.ItemByRuntimeKey(ctx, ordinary.RuntimeKeyHex)
	if err != nil || current.Container != "equipped" {
		t.Fatal("failed batch did not roll back", current, err)
	}
}
