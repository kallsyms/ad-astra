package db

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestGuardianCompletionPersistsAndRejectsOtherMissions(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "intro.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a, c, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, activity := range []string{"restoration", "guardian-intro"} {
		state, _ := json.Marshal(map[string]string{"owner": a.ID + "/" + c.ID, "activity": activity})
		if err := s.CommitGameState(ctx, activity, 0, state, []byte(`{}`)); err != nil {
			t.Fatal(err)
		}
	}
	award := ActivityAward{InstanceID: "restoration", EventID: "mission-complete", AccountID: a.ID, CharacterID: c.ID, CompleteGuardianIntro: true, CompletedHistory: []int{40}}
	if _, _, err := s.ApplyActivityAward(ctx, award); err == nil {
		t.Fatal("other mission completed intro")
	}
	read := func() string {
		t.Helper()
		var raw string
		if err := s.db.QueryRowContext(ctx, "SELECT progression_json FROM characters WHERE id=?", c.ID).Scan(&raw); err != nil {
			t.Fatal(err)
		}
		return raw
	}
	if read() != c.ProgressionJSON {
		t.Fatal("rejected completion changed character")
	}
	award.InstanceID = "guardian-intro"
	if _, applied, err := s.ApplyActivityAward(ctx, award); err != nil || !applied {
		t.Fatalf("complete: %v %v", applied, err)
	}
	raw := read()
	var profile struct {
		GuardianIntro bool    `json:"guardian_intro"`
		Cinematics    bool    `json:"first_run_cinematics_played"`
		History       []uint8 `json:"native_history"`
	}
	if err := json.Unmarshal([]byte(raw), &profile); err != nil {
		t.Fatal(err)
	}
	if profile.GuardianIntro || !profile.Cinematics || profile.History[673] != investment.HistoryFalse || profile.History[40] != investment.HistoryTrue || profile.History[41] == investment.HistoryTrue {
		t.Fatalf("completion profile: %+v", profile)
	}
	flags, err := investment.CharacterUnlockFlags(raw)
	if err != nil || flags != nil && flags[673] != 3 {
		t.Fatal("legacy flags override completed intro", err)
	}
	if _, applied, err := s.ApplyActivityAward(ctx, award); err != nil || applied {
		t.Fatalf("retry: %v %v", applied, err)
	}
	if read() != raw {
		t.Fatal("retry mutated completed character")
	}
}

func TestActivityAwardReceiptAndRollback(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "awards.sqlite")
	s, err := openBackendStore(t, ctx, path, "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	a, c, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	state, _ := json.Marshal(map[string]string{"owner": a.ID + "/" + c.ID})
	if err = s.CommitGameState(ctx, "mission", 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if err = s.InitializeRewardProgression(ctx, c.ID, RewardProgression{EntryCount: 8, Slot: 3, Values: [3]int32{10, 100, 1000}}); err != nil {
		t.Fatal(err)
	}
	award := ActivityAward{InstanceID: "mission", EventID: "complete", AccountID: a.ID, CharacterID: c.ID, Progressions: []ActivityProgressionAward{{Slot: 3, Amount: 35}}, Items: []GrantItemInput{{OwnerAccountID: a.ID, CharacterID: c.ID, RuntimeKeyHex: "60000019f0000001", RawBAPKind: 0x87ee, PublicHash: 0x592fb552, Bucket: "primary", Container: "backpack", StackCount: 1, SelectedRef: &SelectedItemReferenceInput{CharacterID: c.ID, RuntimeKeyHex: "60000019f0000001", RawBAPKind: 0x87ee, Slot: 1, NextItemOrder: 112}}}}
	// A late inventory failure must roll back the preceding XP update.
	bad := award
	bad.Items = append([]GrantItemInput(nil), award.Items...)
	bad.Items[0].CharacterID = "another-character"
	if _, _, err = s.ApplyActivityAward(ctx, bad); err == nil {
		t.Fatal("foreign reward accepted")
	}
	p, _ := s.ListRewardProgressions(ctx, c.ID)
	if p[0].Values != [3]int32{10, 100, 1000} {
		t.Fatal("XP escaped rollback")
	}
	receipt, applied, err := s.ApplyActivityAward(ctx, award)
	if err != nil || !applied {
		t.Fatalf("award: %v %v", applied, err)
	}
	s.Close()
	s, err = openBackendStore(t, ctx, path, "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	// A retry with a different proposed roll returns the committed roll.
	retry := award
	retry.Items = nil
	retry.Progressions = []ActivityProgressionAward{{Slot: 3, Amount: 999}}
	got, applied, err := s.ApplyActivityAward(ctx, retry)
	if err != nil || applied || !reflect.DeepEqual(receipt, got) {
		t.Fatalf("retry: %+v %v %v", got, applied, err)
	}
	p, _ = s.ListRewardProgressions(ctx, c.ID)
	if p[0].Values != [3]int32{45, 135, 1035} {
		t.Fatal("duplicate XP", p)
	}
	// Another award cannot overwrite the first award's item or slot.
	award.EventID = "collision"
	if _, _, err = s.ApplyActivityAward(ctx, award); err == nil {
		t.Fatal("item collision accepted")
	}
	p, _ = s.ListRewardProgressions(ctx, c.ID)
	if p[0].Values != [3]int32{45, 135, 1035} {
		t.Fatal("collision leaked XP")
	}
	award.CharacterID = "not-owned"
	if _, _, err = s.ApplyActivityAward(ctx, award); err == nil {
		t.Fatal("foreign character accepted")
	}
}

func TestDeferredActivityAwardDelivery(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "pending.sqlite")
	s, err := openBackendStore(t, ctx, path, "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	a, c, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	state, _ := json.Marshal(map[string]string{"owner": a.ID + "/" + c.ID})
	if err = s.CommitGameState(ctx, "pending", 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if err = s.InitializeRewardProgression(ctx, c.ID, RewardProgression{EntryCount: 8, Slot: 3, Values: [3]int32{10, 100, 1000}}); err != nil {
		t.Fatal(err)
	}
	award := ActivityAward{InstanceID: "pending", EventID: "complete", AccountID: a.ID, CharacterID: c.ID, DeferItemsUntilReturn: true, Progressions: []ActivityProgressionAward{{Slot: 3, Amount: 35}}}
	for i, key := range []string{"60000019f0000163", "60000019f0000164"} {
		award.Items = append(award.Items, GrantItemInput{OwnerAccountID: a.ID, CharacterID: c.ID, RuntimeKeyHex: key, RawBAPKind: 0x87ee, Bucket: "primary", Container: "inventory", StackCount: 1, SelectedRef: &SelectedItemReferenceInput{CharacterID: c.ID, RuntimeKeyHex: key, RawBAPKind: 0x87ee, Slot: 163 + i, NextItemOrder: 112}})
	}
	if _, _, err = s.ApplyActivityAward(ctx, award); err != nil {
		t.Fatal(err)
	}
	if history := discoveryHistoryForTest(t, s, c.ID); history[615] != investment.HistoryFalse {
		t.Fatal("pending Results item discovered Primary before delivery")
	}
	// An unrelated grant rebuilds membership; it must not pull pending loot
	// out of the results bucket before Continue.
	_, err = s.GrantItem(ctx, GrantItemInput{OwnerAccountID: a.ID, CharacterID: c.ID, RuntimeKeyHex: "60000019f0000999", RawBAPKind: 0x87ee, Bucket: "primary", Container: "backpack", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range award.Items {
		ref, e := s.SelectedItemReference(ctx, c.ID, item.RuntimeKeyHex)
		if e != nil || ref.Slot != item.SelectedRef.Slot {
			t.Fatalf("pending reward moved by rebuild: %+v %v", ref, e)
		}
	}
	for _, item := range award.Items {
		if err = testInventoryMutation(t, s, APIMutation{Action: "EquipItem", CharacterID: c.ID, ItemKey: item.RuntimeKeyHex}); err == nil {
			t.Fatal("equipped pending reward")
		}
		if err = testInventoryMutation(t, s, APIMutation{Action: "TransferItem", CharacterID: c.ID, ItemKey: item.RuntimeKeyHex, ToVault: true, Amount: 1}); err == nil {
			t.Fatal("moved pending reward")
		}
		if _, err = s.DeleteItemByRuntimeKey(ctx, item.RuntimeKeyHex); err == nil {
			t.Fatal("deleted pending reward")
		}
	}
	s.Close()
	s, err = openBackendStore(t, ctx, path, "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	pending, err := s.PendingActivityAwards(ctx, c.ID)
	if err != nil || len(pending) != 1 {
		t.Fatalf("pending recovery: %+v %v", pending, err)
	}
	var refs []SelectedItemReferenceInput
	for i, item := range award.Items {
		refs = append(refs, SelectedItemReferenceInput{CharacterID: c.ID, RuntimeKeyHex: item.RuntimeKeyHex, RawBAPKind: item.RawBAPKind, Slot: 95 + i, NextItemOrder: 114})
	}
	// A collision on the second item must roll back the first transfer, too.
	bad := append([]SelectedItemReferenceInput(nil), refs...)
	bad[1].Slot = bad[0].Slot
	if _, err = s.DeliverActivityAward(ctx, "pending", "complete", c.ID, bad); err == nil {
		t.Fatal("colliding delivery accepted")
	}
	for _, item := range award.Items {
		got, err := s.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
		if err != nil || got.Container != "inventory" {
			t.Fatalf("partial delivery escaped rollback: %+v %v", got, err)
		}
	}
	for attempt := 0; attempt < 2; attempt++ {
		applied, err := s.DeliverActivityAward(ctx, "pending", "complete", c.ID, refs)
		if err != nil || applied != (attempt == 0) {
			t.Fatalf("delivery %d: %v %v", attempt, applied, err)
		}
	}
	for i, item := range award.Items {
		got, err := s.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
		if err != nil || got.Container != "backpack" {
			t.Fatalf("delivery: %+v %v", got, err)
		}
		ref, err := s.SelectedItemReference(ctx, c.ID, item.RuntimeKeyHex)
		if err != nil || ref.Slot != refs[i].Slot {
			t.Fatalf("membership: %+v %v", ref, err)
		}
	}
	if _, applied, err := s.ApplyActivityAward(ctx, award); err != nil || applied {
		t.Fatalf("completion retry: %v %v", applied, err)
	}
	pending, err = s.PendingActivityAwards(ctx, c.ID)
	if err != nil || len(pending) != 0 {
		t.Fatalf("restaged delivery: %+v %v", pending, err)
	}
	p, _ := s.ListRewardProgressions(ctx, c.ID)
	if p[0].Values != [3]int32{45, 135, 1035} {
		t.Fatal("delivery changed XP", p)
	}
	if err = testInventoryMutation(t, s, APIMutation{Action: "EquipItem", CharacterID: c.ID, ItemKey: award.Items[0].RuntimeKeyHex}); err != nil {
		t.Fatal("delivered item unusable", err)
	}
}

func TestAllStoryMissionPoliciesAtCompletionBoundary(t *testing.T) {
	for _, tc := range []struct {
		kind string
		xp   int32
	}{
		{"restoration", 1800}, {"dark-within", 3500}, {"warmind", 3700}, {"last-array", 1800},
		{"dark-beyond", 2000}, {"worlds-grave", 2000}, {"chamber-night", 2000},
		{"a-strangers-call", 3000}, {"ishtar-collective", 3000}, {"the-archive", 3000}, {"eye-of-a-gate-lord", 3000},
		{"exclusion-zone", 4000}, {"gardens-spire", 4000}, {"buried-city", 4000}, {"black-garden", 4000},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			ctx := context.Background()
			s, e := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "mission.sqlite"), "guardian-intro")
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			a, c, e := s.SelectedAccount(ctx)
			if e != nil {
				t.Fatal(e)
			}
			state, _ := json.Marshal(map[string]string{"owner": a.ID + "/" + c.ID, "activity": tc.kind})
			if e = s.CommitGameState(ctx, "launch", 0, state, []byte(`{}`)); e != nil {
				t.Fatal(e)
			}
			award := ActivityAward{InstanceID: "launch", EventID: "mission-complete", AccountID: a.ID, CharacterID: c.ID, Progressions: []ActivityProgressionAward{{Slot: 3, Amount: 999}, {Slot: 5, Amount: 999}, {Slot: 7, Amount: 5}}}
			receipt, applied, e := s.ApplyActivityAward(ctx, award)
			if e != nil || !applied || len(receipt.Progressions) != 3 || receipt.Progressions[0].Amount != tc.xp || receipt.Progressions[1].Amount != tc.xp || receipt.Progressions[2] != (ActivityProgressionAward{Slot: 7, Amount: 5}) || receipt.ActivityHash == 0 {
				t.Fatalf("award %+v %v %v", receipt, applied, e)
			}
			if _, applied, e = s.ApplyActivityAward(ctx, award); e != nil || applied {
				t.Fatal("duplicate completion", applied, e)
			}
			if len(receipt.Items) != 0 {
				t.Fatal("invented mission loot")
			}
		})
	}
}

func TestCompletionUsesPersistedActivityVariant(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "variants.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a, c, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	base, ok := investment.MissionRewardByKind("devils-lair")
	if !ok {
		t.Fatal("missing base strike reward policy")
	}
	// A second variant sharing a script does not inherit the base strike's
	// bonus. Its explicit progression award stands until its own policy exists.
	const variantHash = uint32(0x10203040)
	state, err := json.Marshal(map[string]any{
		"owner": a.ID + "/" + c.ID, "activity": "devils-lair", "activity_hash": variantHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CommitGameState(ctx, "variant", 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	award := ActivityAward{
		InstanceID: "variant", EventID: "mission-complete", AccountID: a.ID, CharacterID: c.ID,
		ActivityHash: base.ActivityHash, Progressions: []ActivityProgressionAward{{Slot: 3, Amount: 25}},
	}
	if _, _, err := s.ApplyActivityAward(ctx, award); err == nil {
		t.Fatal("base activity award accepted for different admitted variant")
	}
	if _, found, err := s.ActivityAwardReceipt(ctx, "variant", "mission-complete", c.ID); err != nil || found {
		t.Fatal("rejected variant left a completion receipt", err)
	}
	award.ActivityHash = 0 // Recover identity from the durable launch.
	receipt, applied, err := s.ApplyActivityAward(ctx, award)
	if err != nil || !applied || receipt.ActivityHash != variantHash || !reflect.DeepEqual(receipt.Progressions, award.Progressions) {
		t.Fatalf("variant completion: %+v %v %v", receipt, applied, err)
	}
	award.ActivityHash = variantHash
	award.Progressions = []ActivityProgressionAward{{Slot: 3, Amount: 999}}
	retried, applied, err := s.ApplyActivityAward(ctx, award)
	if err != nil || applied || !reflect.DeepEqual(receipt, retried) {
		t.Fatalf("retry changed earned rewards: %+v %v %v", retried, applied, err)
	}
}

func TestActivityDeliveryEquipsOnlyEmptyBuckets(t *testing.T) {
	for _, occupied := range []bool{false, true} {
		t.Run(fmt.Sprint(occupied), func(t *testing.T) {
			ctx := context.Background()
			s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "ship.sqlite"), "guardian-intro")
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			a, c, err := s.SelectedAccount(ctx)
			if err != nil {
				t.Fatal(err)
			}
			const existing = "60000019f0000123"
			if occupied {
				_, err = s.GrantItem(ctx, GrantItemInput{OwnerAccountID: a.ID, CharacterID: c.ID, RuntimeKeyHex: existing, RawBAPKind: 0x8dbd, Bucket: "ship", Container: "backpack", StackCount: 1})
				if err != nil {
					t.Fatal(err)
				}
				if err = testInventoryMutation(t, s, APIMutation{Action: "EquipItem", CharacterID: c.ID, ItemKey: existing}); err != nil {
					t.Fatal(err)
				}
			}
			state, _ := json.Marshal(map[string]string{"owner": a.ID + "/" + c.ID})
			if err = s.CommitGameState(ctx, "ship", 0, state, []byte(`{}`)); err != nil {
				t.Fatal(err)
			}
			const key = "60000019f0000163"
			item := GrantItemInput{OwnerAccountID: a.ID, CharacterID: c.ID, RuntimeKeyHex: key, RawBAPKind: 0x8dbd, Bucket: "ship", Container: "inventory", StackCount: 1, SelectedRef: &SelectedItemReferenceInput{CharacterID: c.ID, RuntimeKeyHex: key, RawBAPKind: 0x8dbd, Slot: 163}}
			award := ActivityAward{InstanceID: "ship", EventID: "complete", AccountID: a.ID, CharacterID: c.ID, DeferItemsUntilReturn: true, EquipEmptyBucketsOnDelivery: true, Items: []GrantItemInput{item}}
			if _, _, err = s.ApplyActivityAward(ctx, award); err != nil {
				t.Fatal(err)
			}
			discovery, known := investment.InventoryDiscoveryFlag(investment.BucketHash("ship"))
			if !known {
				t.Fatal("installed ship discovery binding missing")
			}
			wantHistory := investment.HistoryFalse
			if occupied {
				wantHistory = investment.HistoryTrue
			}
			if history := discoveryHistoryForTest(t, s, c.ID); history[discovery.SourceSlot] != wantHistory {
				t.Fatal("pending award changed discovery before delivery")
			}
			slot := 123
			if occupied {
				slot++
			}
			ref := *item.SelectedRef
			ref.Slot = slot
			if _, err = s.DeliverActivityAward(ctx, "ship", "complete", c.ID, []SelectedItemReferenceInput{ref}); err != nil {
				t.Fatal(err)
			}
			if history := discoveryHistoryForTest(t, s, c.ID); history[discovery.SourceSlot] != investment.HistoryTrue {
				t.Fatal("actual delivery did not complete discovery")
			}
			got, err := s.ItemByRuntimeKey(ctx, key)
			want := "equipped"
			wantKey := key
			if occupied {
				want, wantKey = "backpack", existing
			}
			if err != nil || got.Container != want {
				t.Fatalf("delivered ship: %+v %v", got, err)
			}
			var equipment string
			if err = s.db.QueryRowContext(ctx, `SELECT item_id FROM character_equipment WHERE character_id=? AND bucket='ship'`, c.ID).Scan(&equipment); err != nil || equipment != wantKey {
				t.Fatalf("equipment %q %v", equipment, err)
			}
		})
	}
}
