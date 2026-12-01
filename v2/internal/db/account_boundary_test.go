package db

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
)

func foreignAccountView(t *testing.T, root *Store) (*Store, Character) {
	t.Helper()
	ctx := context.Background()
	account, err := root.ResolveRPCNAccount(ctx, "scope-tests", "other", "Other")
	if err != nil {
		t.Fatal(err)
	}
	scoped, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	created, err := scoped.CreateCharacter(ctx, CreateCharacterInput{Class: "titan"})
	if err != nil {
		t.Fatal(err)
	}
	return scoped, created.Character
}

func TestScopedResearchReadsRejectForeignOwners(t *testing.T) {
	ctx := context.Background()
	root := openTestStore(t, ctx)
	defer root.Close()
	owner, character, err := root.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	scoped, other := foreignAccountView(t, root)
	refs, err := root.ListSelectedItemReferences(ctx, character.ID)
	if err != nil || len(refs) == 0 {
		t.Fatal("missing positive reference fixture", err)
	}
	key := refs[0].RuntimeKeyHex
	if _, err := scoped.Account(ctx, owner.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("foreign account exposed", err)
	}
	if _, err := scoped.WithAccount(ctx, owner.ID); err == nil {
		t.Fatal("scoped store rebound to foreign account")
	}
	if _, err := root.WithAccount(ctx, ""); err == nil {
		t.Fatal("empty account created an unscoped view")
	}
	if got, err := scoped.ListSelectedItemReferences(ctx, ""); err != nil || len(got) != 0 {
		t.Fatal("empty character disclosed references", err)
	}
	if _, err := scoped.SelectedItemReference(ctx, character.ID, key); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("foreign reference exposed", err)
	}
	if got, err := scoped.ListSelectedItemReferences(ctx, character.ID); err != nil || len(got) != 0 {
		t.Fatal("foreign references exposed", err)
	}
	if got, err := scoped.ItemsForCharacter(ctx, character.ID); err != nil || len(got) != 0 {
		t.Fatal("foreign inventory exposed", err)
	}
	item, err := root.ItemByRuntimeKey(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = root.db.ExecContext(ctx, `INSERT INTO api_item_state(item_id,tracked) VALUES(?,1) ON CONFLICT(item_id) DO UPDATE SET tracked=1`, item.ID); err != nil {
		t.Fatal(err)
	}
	if tracked, err := scoped.APIItemTracked(ctx, item.ID); err != nil || tracked {
		t.Fatal("foreign item tracking exposed", err)
	}
	if tracked, err := root.APIItemTracked(ctx, item.ID); err != nil || !tracked {
		t.Fatal("operator read lost", err)
	}
	ownRefs, err := scoped.ListSelectedItemReferences(ctx, other.ID)
	if err != nil || len(ownRefs) == 0 {
		t.Fatal("legitimate scoped inventory hidden", err)
	}
}

func TestGrantAndReplacementReferencesCannotRedirectMutation(t *testing.T) {
	ctx := context.Background()
	root := openTestStore(t, ctx)
	defer root.Close()
	_, foreign, err := root.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	scoped, character := foreignAccountView(t, root)
	refs, err := root.ListSelectedItemReferences(ctx, foreign.ID)
	if err != nil || len(refs) == 0 {
		t.Fatal(err)
	}
	oldItems, err := scoped.ItemsForCharacter(ctx, character.ID)
	if err != nil || len(oldItems) == 0 {
		t.Fatal(err)
	}
	beforeItems, err := root.ListItems(ctx)
	if err != nil {
		t.Fatal(err)
	}
	beforeKey, err := root.NextItemRuntimeKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, ref := range []SelectedItemReferenceInput{
		{CharacterID: foreign.ID, Slot: refs[0].Slot},
		{RuntimeKeyHex: refs[0].RuntimeKeyHex, Slot: refs[0].Slot},
	} {
		in := GrantItemInput{OwnerAccountID: character.AccountID, CharacterID: character.ID, RuntimeKeyHex: beforeKey, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "backpack", SelectedRef: &ref}
		if _, err := scoped.GrantItem(ctx, in); err == nil {
			t.Fatal("redirected grant reference accepted")
		}
		if _, err := scoped.ReplaceDebugItem(ctx, character.ID, oldItems[0].RuntimeKeyHex, &in); err == nil {
			t.Fatal("redirected replacement reference accepted")
		}
	}
	afterItems, err := root.ListItems(ctx)
	if err != nil {
		t.Fatal(err)
	}
	afterRefs, err := root.ListSelectedItemReferences(ctx, foreign.ID)
	if err != nil {
		t.Fatal(err)
	}
	afterKey, err := root.NextItemRuntimeKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(beforeItems, afterItems) || !reflect.DeepEqual(refs, afterRefs) || beforeKey != afterKey {
		t.Fatal("rejected nested reference changed inventory, foreign slots or allocation")
	}
}

func TestScopedQuestProgressChecksOwnershipBeforeLiveOrRetiredState(t *testing.T) {
	ctx := context.Background()
	root := openTestStore(t, ctx)
	defer root.Close()
	scoped, _ := foreignAccountView(t, root)
	ownerView, err := root.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	account, cid, key, complete := rewardQuest(t, ownerView, 38889)
	before, err := root.ListItems(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, applied, err := scoped.ApplyQuestProgress(ctx, complete); err == nil || applied {
		t.Fatal("foreign live quest awarded", err)
	}
	after, err := root.ListItems(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatal("foreign quest rejection changed items")
	}
	var eventCount int
	if err := root.db.QueryRowContext(ctx, `SELECT count(*) FROM quest_progress_events WHERE runtime_key_hex=?`, key).Scan(&eventCount); err != nil || eventCount != 0 {
		t.Fatal("foreign request persisted event", err)
	}
	owner, err := root.WithAccount(ctx, account)
	if err != nil {
		t.Fatal(err)
	}
	if _, applied, err := owner.ApplyQuestProgress(ctx, complete); err != nil || !applied {
		t.Fatal("owned completion rejected", err)
	}
	if _, err := root.ItemByRuntimeKey(ctx, key); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("quest not retired", err)
	}
	claimsBefore, err := root.ListQuestRewardClaims(ctx, cid)
	if err != nil || len(claimsBefore) != 1 {
		t.Fatal(err)
	}
	if progress, applied, err := scoped.ApplyQuestProgress(ctx, complete); err == nil || applied || progress.CharacterID != "" {
		t.Fatal("foreign retired receipt disclosed", err)
	}
	if _, applied, err := owner.ApplyQuestProgress(ctx, complete); err != nil || applied {
		t.Fatal("legitimate retired retry failed", err)
	}
	claimsAfter, err := root.ListQuestRewardClaims(ctx, cid)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(claimsBefore, claimsAfter) {
		t.Fatal("rejected retry changed receipt")
	}
	if err := root.InitializeRewardProgression(ctx, cid, RewardProgression{EntryCount: 37, Slot: 3, Values: [3]int32{1, 2, 3}}); err != nil {
		t.Fatal(err)
	}
	if got, err := scoped.ListRewardProgressions(ctx, cid); err != nil || len(got) != 0 {
		t.Fatal("foreign progression exposed", err)
	}
	// Exercise active numeric state and durable bounty receipts, not empty tables.
	bounty, err := owner.GrantItem(ctx, GrantItemInput{CharacterID: cid, RawBAPKind: 0x96fe, Bucket: "bounty", Container: "inventory"})
	if err != nil {
		t.Fatal(err)
	}
	mutation := change(cid, bounty.RuntimeKeyHex, "complete-bounty", "set", QuestObjectiveChange{1730759188, 30})
	if _, _, err := owner.ApplyQuestProgress(ctx, mutation); err != nil {
		t.Fatal(err)
	}
	if got, err := scoped.ListQuestProgress(ctx, cid); err != nil || len(got) != 0 {
		t.Fatal("foreign active quest exposed", err)
	}
	if got, err := owner.ListQuestProgress(ctx, cid); err != nil || len(got) == 0 {
		t.Fatal("owned active quest missing", err)
	}
	if _, _, err := owner.ClaimBounty(ctx, account, cid, bounty.RuntimeKeyHex, 0x96fe); err != nil {
		t.Fatal(err)
	}
	if got, err := scoped.ListBountyClaims(ctx, cid); err != nil || len(got) != 0 {
		t.Fatal("foreign bounty receipt exposed", err)
	}
	if got, err := owner.ListBountyClaims(ctx, cid); err != nil || len(got) == 0 {
		t.Fatal("owned bounty receipt missing", err)
	}
}

func TestDebugEventOwnershipAndLegacyColumnUpgrade(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "events.sqlite")
	root, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	makeGameStoreUnversioned(t, root)
	// Recreate the previous schema while preserving an ownerless operator event.
	if _, err = root.db.ExecContext(ctx, `ALTER TABLE debug_events DROP COLUMN owner_account_id`); err != nil {
		t.Fatal(err)
	}
	var legacy int64
	if err = root.db.QueryRowContext(ctx, `INSERT INTO debug_events(type,status,session_id,payload_json,created_at) VALUES('legacy','queued','','{}','then') RETURNING id`).Scan(&legacy); err != nil {
		t.Fatal(err)
	}
	root.Close()
	root, err = openBackendStore(t, ctx, path, "")
	if err != nil {
		t.Fatal("legacy upgrade", err)
	}
	defer func() { root.Close() }()
	owner, err := root.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}
	other, character := foreignAccountView(t, root)
	event, err := owner.InsertDebugEvent(ctx, "grant_item", "", `{"owner_account_id":"forged"}`)
	if err != nil {
		t.Fatal(err)
	}
	var recordedOwner string
	if err = root.db.QueryRowContext(ctx, `SELECT owner_account_id FROM debug_events WHERE id=?`, event).Scan(&recordedOwner); err != nil || recordedOwner != "local-account" {
		t.Fatal("event owner taken from caller payload", err)
	}
	if _, err = root.UpsertActivitySession(ctx, ActivitySessionInput{ID: "foreign-session", AccountID: character.AccountID, CharacterID: character.ID, Kind: "main"}); err != nil {
		t.Fatal(err)
	}
	if _, err = owner.InsertDebugEvent(ctx, "grant_item", "foreign-session", "{}"); err == nil {
		t.Fatal("foreign session accepted")
	}
	if _, err = root.UpsertActivitySession(ctx, ActivitySessionInput{ID: "owned-session", AccountID: "local-account", Kind: "main"}); err != nil {
		t.Fatal(err)
	}
	sessionEvent, err := owner.InsertDebugEvent(ctx, "grant_item", "owned-session", "{}")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = root.UpsertActivitySession(ctx, ActivitySessionInput{ID: "owned-session", AccountID: character.AccountID, Kind: "main"}); err != nil {
		t.Fatal(err)
	}
	if err = other.MarkDebugEvent(ctx, sessionEvent, "sent", "{}"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("session reassignment transferred event ownership", err)
	}
	if err = owner.MarkDebugEvent(ctx, sessionEvent, "sent", "{}"); err != nil {
		t.Fatal("creator lost event ownership after session reassignment", err)
	}
	for _, id := range []int64{legacy, event} {
		if err := other.MarkDebugEvent(ctx, id, "sent", "{}"); !errors.Is(err, sql.ErrNoRows) {
			t.Fatal("foreign/ownerless event writable", err)
		}
	}
	if err := owner.MarkDebugEvent(ctx, legacy, "sent", "{}"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("legacy row adopted by scoped caller", err)
	}
	var status string
	for _, id := range []int64{legacy, event} {
		if err := root.db.QueryRowContext(ctx, `SELECT status FROM debug_events WHERE id=?`, id).Scan(&status); err != nil || status != "queued" {
			t.Fatal("rejected mark mutated audit record", err)
		}
	}
	if err := owner.MarkDebugEvent(ctx, event, "sent", "{}"); err != nil {
		t.Fatal(err)
	}
	if err := root.MarkDebugEvent(ctx, legacy, "sent", "{}"); err != nil {
		t.Fatal("operator cannot complete legacy event", err)
	}
	// A repeated open must retain ownership and not add/reassign the column.
	root.Close()
	root, err = openBackendStore(t, ctx, path, "")
	if err != nil {
		t.Fatal(err)
	}
	if err = root.db.QueryRowContext(ctx, `SELECT owner_account_id FROM debug_events WHERE id=?`, event).Scan(&recordedOwner); err != nil || recordedOwner != "local-account" {
		t.Fatal("repeat upgrade lost owner", err)
	}
}

func TestPostmasterPullRejectsWrongCharacterWithoutMutation(t *testing.T) {
	ctx := context.Background()
	root := openTestStore(t, ctx)
	defer root.Close()
	account, character, err := root.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	owner, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	item, err := owner.GrantItem(ctx, GrantItemInput{CharacterID: character.ID, RawBAPKind: 0x8e0e, Bucket: "primary", Container: "postmaster"})
	if err != nil {
		t.Fatal(err)
	}
	before, err := owner.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	other, err := owner.CreateCharacter(ctx, CreateCharacterInput{Class: "hunter"})
	if err != nil {
		t.Fatal(err)
	}
	if err := owner.APIMutate(ctx, APIMutation{Action: "PullFromPostmaster", CharacterID: other.Character.ID, ItemKey: item.RuntimeKeyHex, Amount: 1}); err == nil {
		t.Fatal("another character pulled the owned Postmaster item")
	}
	after, err := owner.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatal("rejected cross-character pull mutated inventory")
	}
}
