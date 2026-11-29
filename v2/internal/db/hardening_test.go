package db

import (
	"context"
	"encoding/json"
	"math"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestSecondaryLookupIndexesMigration(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t, ctx)
	defer s.Close()

	expected := []string{
		"idx_items_owner_character_container",
		"idx_characters_account_id",
		"idx_character_equipment_item_id",
		"idx_bounty_claims_runtime_key_hex",
		"idx_quest_reward_claims_runtime_key_hex",
		"idx_quest_fact_receipts_event_id",
		"idx_activity_pending_rewards_character_id",
		"idx_activity_pending_stack_awards_character_id",
		"idx_quest_progress_character_id",
		"idx_quest_loot_allocations_character_instance_lifetime",
		"idx_api_authorizations_expiry",
		"idx_accounts_lower_display_name",
	}
	for _, name := range expected {
		var count int
		if s.db.postgres {
			if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM pg_indexes WHERE indexname=?`, name).Scan(&count); err != nil || count != 1 {
				t.Fatalf("missing postgres index %s: count=%d err=%v", name, count, err)
			}
		} else {
			if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM sqlite_master WHERE type='index' AND name=?`, name).Scan(&count); err != nil || count != 1 {
				t.Fatalf("missing sqlite index %s: count=%d err=%v", name, count, err)
			}
		}
	}
}

func TestCharacterByRuntimeKeyAndAccountByDisplayName(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "lookups.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	alice, err := s.ResolveRPCNAccount(ctx, "lookup-test", "alice-sub", "Alice_One")
	if err != nil {
		t.Fatal(err)
	}
	bob, err := s.ResolveRPCNAccount(ctx, "lookup-test", "bob-sub", "Bob_Two")
	if err != nil {
		t.Fatal(err)
	}
	aliceStore, err := s.WithAccount(ctx, alice.ID)
	if err != nil {
		t.Fatal(err)
	}
	bobStore, err := s.WithAccount(ctx, bob.ID)
	if err != nil {
		t.Fatal(err)
	}
	aliceChar, err := aliceStore.CreateCharacter(ctx, CreateCharacterInput{Class: "titan"})
	if err != nil {
		t.Fatal(err)
	}
	bobChar, err := bobStore.CreateCharacter(ctx, CreateCharacterInput{Class: "hunter"})
	if err != nil {
		t.Fatal(err)
	}

	gotAcc, err := s.AccountByDisplayName(ctx, "alice_one")
	if err != nil || gotAcc.ID != alice.ID {
		t.Fatalf("AccountByDisplayName(alice_one) = %+v, %v", gotAcc, err)
	}
	if _, err := aliceStore.AccountByDisplayName(ctx, "bob_two"); err == nil {
		t.Fatal("scoped AccountByDisplayName crossed account boundary")
	}

	gotChar, err := s.CharacterByRuntimeKey(ctx, aliceChar.Character.RuntimeKeyHex)
	if err != nil || gotChar.ID != aliceChar.Character.ID {
		t.Fatalf("CharacterByRuntimeKey = %+v, %v", gotChar, err)
	}
	if _, err := aliceStore.CharacterByRuntimeKey(ctx, bobChar.Character.RuntimeKeyHex); err == nil {
		t.Fatal("scoped CharacterByRuntimeKey crossed account boundary")
	}
	gotScoped, err := aliceStore.CharacterByRuntimeKey(ctx, aliceChar.Character.RuntimeKeyHex)
	if err != nil || gotScoped.ID != aliceChar.Character.ID {
		t.Fatalf("scoped CharacterByRuntimeKey = %+v, %v", gotScoped, err)
	}
}

func TestWarmindSparrowAllocatesFromRuntimeKeyWatermark(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "sparrow-watermark.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a, c, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	preview, err := s.NextItemRuntimeKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	state, _ := json.Marshal(map[string]string{"owner": a.ID + "/" + c.ID, "activity": "warmind"})
	if err := s.CommitGameState(ctx, "warmind", 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	applied, err := s.GrantWarmindSparrow(ctx, "warmind", a.ID, c.ID)
	if err != nil || !applied {
		t.Fatalf("GrantWarmindSparrow: applied=%v err=%v", applied, err)
	}
	receipt, found, err := s.ActivityAwardReceipt(ctx, "warmind", "sparrow-link", c.ID)
	if err != nil || !found || len(receipt.Items) != 1 {
		t.Fatalf("unexpected receipt: found=%v items=%d err=%v", found, len(receipt.Items), err)
	}
	if receipt.Items[0].RuntimeKeyHex != preview {
		t.Fatalf("sparrow key=%s want watermark-allocated %s", receipt.Items[0].RuntimeKeyHex, preview)
	}
}

func TestScopedGrantItemAllowsVaultAndGuardsNamespaceExhaustion(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t, ctx)
	defer s.Close()

	a, _, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	scoped, err := s.WithAccount(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}

	vaultItem, err := scoped.GrantItem(ctx, GrantItemInput{
		RawBAPKind: 0x8d70,
		Bucket:     "shader",
		Container:  "vault",
		StackCount: 1,
	})
	if err != nil || vaultItem.CharacterID != "" || vaultItem.Container != "vault" {
		t.Fatalf("scoped vault grant failed: %+v, %v", vaultItem, err)
	}

	if _, err := scoped.GrantItem(ctx, GrantItemInput{
		RawBAPKind: 0x8d70,
		Bucket:     "shader",
		Container:  "backpack",
		StackCount: 1,
	}); err == nil {
		t.Fatal("scoped characterless backpack grant unexpectedly succeeded")
	}

	if _, err := scoped.GrantItem(ctx, GrantItemInput{
		RuntimeKeyHex: "6fffffffffffffff",
		RawBAPKind:    0x8d70,
		Bucket:        "shader",
		Container:     "vault",
		StackCount:    1,
	}); err == nil {
		t.Fatal("scoped grant allowed explicit key at end of runtime key space")
	}
}

func TestLightRecalculatedOnEquipAndDeletePaths(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "light-paths.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	acc, err := s.ResolveRPCNAccount(ctx, "light-test", "player-1", "Player1")
	if err != nil {
		t.Fatal(err)
	}
	scoped, err := s.WithAccount(ctx, acc.ID)
	if err != nil {
		t.Fatal(err)
	}
	created, err := scoped.CreateCharacter(ctx, CreateCharacterInput{Class: "titan"})
	if err != nil {
		t.Fatal(err)
	}
	cid := created.Character.ID

	// 1. GrantItem with Container="equipped" updates Light/Power.
	helmet, err := scoped.GrantItem(ctx, GrantItemInput{
		OwnerAccountID: acc.ID,
		CharacterID:    cid,
		RawBAPKind:     0x8188,
		Bucket:         "helmet",
		Container:      "equipped",
		PowerLevel:     100,
		StackCount:     1,
	})
	if err != nil {
		t.Fatal(err)
	}
	ch, err := scoped.Character(ctx, cid)
	if err != nil {
		t.Fatal(err)
	}
	if ch.Light == 0 || ch.Light != ch.Power {
		t.Fatalf("GrantItem equipped did not recalculate light/power: light=%d power=%d", ch.Light, ch.Power)
	}

	// 2. GrantMissionWeaponOnce updates Light/Power.
	primaryKey, err := s.NextItemRuntimeKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	granted, err := scoped.GrantMissionWeaponOnce(ctx, GrantItemInput{
		OwnerAccountID: acc.ID,
		CharacterID:    cid,
		RuntimeKeyHex:  primaryKey,
		RawBAPKind:     0x8e0e,
		Bucket:         "primary",
		PowerLevel:     200,
		StackCount:     1,
	})
	if err != nil || !granted {
		t.Fatalf("GrantMissionWeaponOnce: granted=%v err=%v", granted, err)
	}
	chAfterPrimary, err := scoped.Character(ctx, cid)
	if err != nil {
		t.Fatal(err)
	}
	if chAfterPrimary.Light <= ch.Light || chAfterPrimary.Light != chAfterPrimary.Power {
		t.Fatalf("GrantMissionWeaponOnce did not recalculate light/power: before=%d after=%d/%d", ch.Light, chAfterPrimary.Light, chAfterPrimary.Power)
	}

	// 3. DeliverActivityAward with EquipEmptyBucketsOnDelivery updates Light/Power.
	state, _ := json.Marshal(map[string]string{"owner": acc.ID + "/" + cid, "activity": "restoration"})
	if err := s.CommitGameState(ctx, "inst-light", 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	specialKey, err := s.NextItemRuntimeKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	award := ActivityAward{
		InstanceID:                  "inst-light",
		EventID:                     "deferred-special",
		AccountID:                   acc.ID,
		CharacterID:                 cid,
		DeferItemsUntilReturn:       true,
		EquipEmptyBucketsOnDelivery: true,
		Items: []GrantItemInput{{
			OwnerAccountID: acc.ID,
			CharacterID:    cid,
			RuntimeKeyHex:  specialKey,
			RawBAPKind:     0x882b,
			Bucket:         "special",
			Container:      "inventory",
			PowerLevel:     320,
			StackCount:     1,
			SelectedRef: &SelectedItemReferenceInput{
				CharacterID:   cid,
				RuntimeKeyHex: specialKey,
				RawBAPKind:    0x882b,
				Slot:          163,
			},
		}},
	}
	if _, applied, err := scoped.ApplyActivityAward(ctx, award); err != nil || !applied {
		t.Fatalf("ApplyActivityAward deferred: applied=%v err=%v", applied, err)
	}
	delivered, err := scoped.DeliverActivityAward(ctx, "inst-light", "deferred-special", cid, []SelectedItemReferenceInput{{
		CharacterID:   cid,
		RuntimeKeyHex: specialKey,
		RawBAPKind:    0x882b,
		Slot:          103,
	}})
	if err != nil || !delivered {
		t.Fatalf("DeliverActivityAward: delivered=%v err=%v", delivered, err)
	}
	chAfterDeliver, err := scoped.Character(ctx, cid)
	if err != nil {
		t.Fatal(err)
	}
	if chAfterDeliver.Light <= chAfterPrimary.Light || chAfterDeliver.Light != chAfterDeliver.Power {
		t.Fatalf("DeliverActivityAward did not recalculate light/power: before=%d after=%d/%d", chAfterPrimary.Light, chAfterDeliver.Light, chAfterDeliver.Power)
	}

	// 4. DeleteItemByRuntimeKey recalculates Light/Power and rebuilds references.
	if deleted, err := scoped.DeleteItemByRuntimeKey(ctx, specialKey); err != nil || !deleted {
		t.Fatalf("DeleteItemByRuntimeKey(special): deleted=%v err=%v", deleted, err)
	}
	chAfterDelete, err := scoped.Character(ctx, cid)
	if err != nil {
		t.Fatal(err)
	}
	if chAfterDelete.Light != chAfterPrimary.Light || chAfterDelete.Power != chAfterPrimary.Power {
		t.Fatalf("DeleteItemByRuntimeKey did not restore light/power: got %d/%d want %d/%d", chAfterDelete.Light, chAfterDelete.Power, chAfterPrimary.Light, chAfterPrimary.Power)
	}
	if _, err := scoped.SelectedItemReference(ctx, cid, specialKey); err == nil {
		t.Fatal("deleted item still has selected_item_references entry")
	}
	// Helmet reference still intact after rebuild.
	if _, err := scoped.SelectedItemReference(ctx, cid, helmet.RuntimeKeyHex); err != nil {
		t.Fatalf("remaining equipped item reference missing after delete rebuild: %v", err)
	}
}

func TestConsumeQuestCostSkipsLockedAndPendingAndRebuildsReferences(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t, ctx)
	defer s.Close()

	a, c, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	materialHash, ok := investment.WorldMaterialHash("patrol_world")
	if !ok {
		t.Fatal("missing patrol_world material hash")
	}
	def, ok := investment.APIItemByHash(materialHash)
	if !ok {
		t.Fatal("missing material definition")
	}
	bucket := investment.BucketName(def.BucketHash)

	// Grant locked stack (must not be consumed).
	lockedItem, err := s.GrantItem(ctx, GrantItemInput{
		OwnerAccountID: a.ID,
		CharacterID:    c.ID,
		PublicHash:     int64(def.Hash),
		RawBAPKind:     int(def.RawKind),
		Name:           def.Name,
		Bucket:         bucket,
		Container:      "backpack",
		StackCount:     5,
		Locked:         true,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Grant pending activity reward stack (must not be consumed).
	state, _ := json.Marshal(map[string]string{"owner": a.ID + "/" + c.ID, "activity": "restoration"})
	if err := s.CommitGameState(ctx, "pending-cost-inst", 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	pendingKey, err := s.NextItemRuntimeKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, applied, err := s.ApplyActivityAward(ctx, ActivityAward{
		InstanceID:            "pending-cost-inst",
		EventID:               "pending-mat",
		AccountID:             a.ID,
		CharacterID:           c.ID,
		DeferItemsUntilReturn: true,
		Items: []GrantItemInput{{
			OwnerAccountID: a.ID,
			CharacterID:    c.ID,
			RuntimeKeyHex:  pendingKey,
			PublicHash:     int64(def.Hash),
			RawBAPKind:     int(def.RawKind),
			Name:           def.Name,
			Bucket:         bucket,
			Container:      "inventory",
			StackCount:     5,
			SelectedRef: &SelectedItemReferenceInput{
				CharacterID:   c.ID,
				RuntimeKeyHex: pendingKey,
				RawBAPKind:    int(def.RawKind),
				Slot:          164,
			},
		}},
	}); err != nil || !applied {
		t.Fatalf("pending award setup failed: applied=%v err=%v", applied, err)
	}

	// Only locked and pending stacks exist: consuming 3 must fail.
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := consumeQuestCostTx(ctx, tx, a.ID, c.ID, investment.QuestRewardItem{Hash: materialHash, Quantity: 3}); err == nil {
		tx.Rollback()
		t.Fatal("consumeQuestCostTx consumed locked or pending stacks")
	}
	tx.Rollback()

	// Grant an unlocked stack of 10; consuming 4 decrements it to 6 and updates selected_item_references.meta0.
	freeItem, err := s.GrantItem(ctx, GrantItemInput{
		OwnerAccountID: a.ID,
		CharacterID:    c.ID,
		PublicHash:     int64(def.Hash),
		RawBAPKind:     int(def.RawKind),
		Name:           def.Name,
		Bucket:         bucket,
		Container:      "backpack",
		StackCount:     10,
	})
	if err != nil {
		t.Fatal(err)
	}
	tx, err = s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	retired, err := consumeQuestCostTx(ctx, tx, a.ID, c.ID, investment.QuestRewardItem{Hash: materialHash, Quantity: 4})
	if err != nil {
		tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if len(retired) != 0 {
		t.Fatalf("partial consumption unexpectedly retired keys: %v", retired)
	}
	gotFree, err := s.ItemByRuntimeKey(ctx, freeItem.RuntimeKeyHex)
	if err != nil || gotFree.StackCount != 6 {
		t.Fatalf("expected stack_count=6, got %+v %v", gotFree, err)
	}
	ref, err := s.SelectedItemReference(ctx, c.ID, freeItem.RuntimeKeyHex)
	if err != nil || ref.Meta0 == nil || *ref.Meta0 != 6 {
		t.Fatalf("selected_item_references.meta0 did not rebuild to 6: %+v %v", ref, err)
	}
	// Locked stack remains untouched.
	gotLocked, err := s.ItemByRuntimeKey(ctx, lockedItem.RuntimeKeyHex)
	if err != nil || gotLocked.StackCount != 5 {
		t.Fatalf("locked stack was modified: %+v %v", gotLocked, err)
	}
}

func TestAdmitGameParticipantUpdatesTimestampOnReadmission(t *testing.T) {
	ctx := context.Background()
	root, players := newParticipantTestCharacters(t)
	host, guest := players[0], players[1]

	state, _ := json.Marshal(map[string]any{"owner": host.owner(), "activity": "dark-within", "state": map[string]any{}})
	if err := host.store.CommitGameState(ctx, "readmit-inst", 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if err := guest.store.AdmitGameParticipant(ctx, "readmit-inst", guest.account.ID, guest.character.ID); err != nil {
		t.Fatal(err)
	}
	var firstAdmitted int64
	if err := root.db.QueryRowContext(ctx, `SELECT admitted_at_unix_milli FROM game_participants WHERE instance_id=? AND character_id=?`, "readmit-inst", guest.character.ID).Scan(&firstAdmitted); err != nil {
		t.Fatal(err)
	}

	time.Sleep(15 * time.Millisecond)
	// Idempotent re-admission while active must preserve admitted_at_unix_milli.
	if err := guest.store.AdmitGameParticipant(ctx, "readmit-inst", guest.account.ID, guest.character.ID); err != nil {
		t.Fatal(err)
	}
	var stillActive int64
	if err := root.db.QueryRowContext(ctx, `SELECT admitted_at_unix_milli FROM game_participants WHERE instance_id=? AND character_id=?`, "readmit-inst", guest.character.ID).Scan(&stillActive); err != nil {
		t.Fatal(err)
	}
	if stillActive != firstAdmitted {
		t.Fatalf("idempotent admission changed timestamp: before=%d after=%d", firstAdmitted, stillActive)
	}

	// Depart then re-admit: admitted_at_unix_milli must advance.
	if err := guest.store.DepartGameParticipant(ctx, "readmit-inst", guest.account.ID, guest.character.ID); err != nil {
		t.Fatal(err)
	}
	time.Sleep(15 * time.Millisecond)
	if err := guest.store.AdmitGameParticipant(ctx, "readmit-inst", guest.account.ID, guest.character.ID); err != nil {
		t.Fatal(err)
	}
	var readmitted int64
	if err := root.db.QueryRowContext(ctx, `SELECT admitted_at_unix_milli FROM game_participants WHERE instance_id=? AND character_id=?`, "readmit-inst", guest.character.ID).Scan(&readmitted); err != nil {
		t.Fatal(err)
	}
	if readmitted <= firstAdmitted {
		t.Fatalf("re-admission did not advance timestamp: first=%d readmitted=%d", firstAdmitted, readmitted)
	}
}

func TestApplyActivityAwardAlreadyCompletedDiscoveryPreservesBundledRewards(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "discovery-bundle.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a, c, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	state, _ := json.Marshal(map[string]string{"owner": a.ID + "/" + c.ID, "activity": "cosmodrome-patrol"})
	if err := s.CommitGameState(ctx, "patrol-bundle", 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	flag, _ := investment.DefinitionByPublicHash(0xfb1bae95)
	material, _ := investment.WorldMaterialHash("patrol_world")
	discovery := &DiscoveryAward{Slot: flag.SourceSlot, Group: []int{flag.SourceSlot}, Rewards: [][]StackAward{{{ItemHash: material, Quantity: 3}}}}

	// Complete the discovery first.
	if _, applied, err := s.ApplyActivityAward(ctx, ActivityAward{
		InstanceID:  "patrol-bundle",
		EventID:     "first-discovery",
		AccountID:   a.ID,
		CharacterID: c.ID,
		Discovery:   discovery,
	}); err != nil || !applied {
		t.Fatalf("first discovery: applied=%v err=%v", applied, err)
	}

	// Repeat with ONLY discovery: returns changed=false.
	if _, applied, err := s.ApplyActivityAward(ctx, ActivityAward{
		InstanceID:  "patrol-bundle",
		EventID:     "repeat-discovery-only",
		AccountID:   a.ID,
		CharacterID: c.ID,
		Discovery:   discovery,
	}); err != nil || applied {
		t.Fatalf("discovery-only repeat should be no-op: applied=%v err=%v", applied, err)
	}

	// Repeat with co-bundled Glimmer + Stacks: skips discovery reward (3) but applies Glimmer (125) and bundled Stack (2).
	if _, applied, err := s.ApplyActivityAward(ctx, ActivityAward{
		InstanceID:  "patrol-bundle",
		EventID:     "repeat-discovery-bundled",
		AccountID:   a.ID,
		CharacterID: c.ID,
		Discovery:   discovery,
		Glimmer:     125,
		Stacks:      []StackAward{{ItemHash: material, Quantity: 2}},
	}); err != nil || !applied {
		t.Fatalf("bundled award after completed discovery failed: applied=%v err=%v", applied, err)
	}

	var glimmer int
	if err := s.db.QueryRowContext(ctx, `SELECT value FROM account_currencies WHERE account_id=? AND public_hash=3159615086`, a.ID).Scan(&glimmer); err != nil || glimmer != 125 {
		t.Fatalf("co-bundled glimmer dropped: got %d err=%v", glimmer, err)
	}
	items, err := s.ItemsForCharacter(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	totalMat := 0
	for _, item := range items {
		if item.PublicHash == int64(material) {
			totalMat += item.StackCount
		}
	}
	if totalMat != 5 {
		t.Fatalf("expected 3 (first discovery) + 2 (bundled stack) = 5 materials, got %d", totalMat)
	}
}

func TestHasAccountImportRequiresAuthenticatedScope(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t, ctx)
	defer s.Close()

	if _, err := s.HasAccountImport(ctx); err == nil {
		t.Fatal("unscoped HasAccountImport succeeded without account scope")
	}
	a, _, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	scoped, err := s.WithAccount(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	has, err := scoped.HasAccountImport(ctx)
	if err != nil || has {
		t.Fatalf("scoped HasAccountImport = %v, %v", has, err)
	}
}

func TestNextAppSequenceGuardsUint32Overflow(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t, ctx)
	defer s.Close()

	a, c, err := s.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpsertActivitySession(ctx, ActivitySessionInput{
		ID:              "seq-overflow",
		AccountID:       a.ID,
		CharacterID:     c.ID,
		NextAppSequence: math.MaxUint32,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.NextAppSequence(ctx, "seq-overflow", 1); err == nil {
		t.Fatal("NextAppSequence wrapped past uint32 max")
	}
	if _, err := s.UpsertActivitySession(ctx, ActivitySessionInput{
		ID:              "seq-seed-overflow",
		AccountID:       a.ID,
		CharacterID:     c.ID,
		NextAppSequence: 1,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.NextAppSequence(ctx, "seq-seed-overflow", math.MaxUint32); err == nil {
		t.Fatal("NextAppSequence accepted seed at uint32 max")
	}
}
