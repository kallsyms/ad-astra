package db

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestWretchedEyeHoardConsumesOneOwnedKeyAndRetriesReceipt(t *testing.T) {
	store, err := openBackendStore(t, t.Context(), filepath.Join(t.TempDir(), "hoard.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, character, err := store.SelectedAccount(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	const instance = "wretched-hoard-fixture"
	when := time.Now().UnixMilli()
	// Explicit offline completed-game fixture. The serving regression earns
	// its terminal through the adapter; this test isolates transactional cost.
	state, _ := json.Marshal(map[string]any{
		"owner": account.ID + "/" + character.ID, "activity": "wretched-eye", "activity_hash": uint32(3101766066),
		"state": map[string]any{"completed": true}, "pending": []map[string]any{{
			"command_id": "done", "type": "activity.complete", "objective": "wretched-eye", "issued_at_unix_milli": when,
		}},
	})
	if err := store.CommitGameState(t.Context(), instance, 0, state, []byte(`{"type":"test.completed-game-fixture"}`)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ApplyActivityAward(t.Context(), ActivityAward{InstanceID: instance, EventID: "mission-complete",
		AccountID: account.ID, CharacterID: character.ID, ActivityHash: 3101766066,
		CompletionCommandID: "done", CompletedAtUnixMilli: when}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.ClaimWretchedEyeHoard(t.Context(), account.ID, character.ID, instance); !errors.Is(err, ErrStrikeHoardKeyUnavailable) {
		t.Fatal("keyless chest claimed a reward", err)
	}
	definition, known := investment.APIItemByHash(investment.ROISkeletonKeyHash)
	if !known {
		t.Fatal("native Skeleton Key definition unavailable")
	}
	key, err := store.GrantItem(t.Context(), GrantItemInput{OwnerAccountID: account.ID, CharacterID: character.ID,
		RawBAPKind: int(definition.RawKind), PublicHash: int64(definition.Hash), Bucket: "consumable", Container: "backpack", StackCount: 2})
	if err != nil {
		t.Fatal(err)
	}
	const attempts = 4
	start := make(chan struct{})
	results := make(chan bool, attempts)
	errors := make(chan error, attempts)
	var group sync.WaitGroup
	for range attempts {
		group.Go(func() {
			<-start
			_, applied, err := store.ClaimWretchedEyeHoard(t.Context(), account.ID, character.ID, instance)
			results <- applied
			errors <- err
		})
	}
	close(start)
	group.Wait()
	applied := 0
	for range attempts {
		if err := <-errors; err != nil {
			t.Fatal(err)
		}
		if <-results {
			applied++
		}
	}
	if applied != 1 {
		t.Fatalf("concurrent source reports committed %d claims", applied)
	}
	receipt, repeated, err := store.ClaimWretchedEyeHoard(t.Context(), account.ID, character.ID, instance)
	if err != nil || repeated || len(receipt.GrantedKeys) != 1 || len(receipt.Items) != 1 {
		t.Fatal("duplicate changed the immutable reward", receipt, repeated, err)
	}
	items, err := store.ItemsForCharacter(t.Context(), character.ID)
	if err != nil {
		t.Fatal(err)
	}
	remaining, rewards := 0, 0
	for _, item := range items {
		if item.RuntimeKeyHex == key.RuntimeKeyHex {
			remaining = item.StackCount
		}
		if item.RuntimeKeyHex == receipt.GrantedKeys[0] {
			rewards++
			if item.PublicHash != receipt.Items[0].PublicHash {
				t.Fatal("receipt changed reward identity")
			}
		}
	}
	if remaining != 1 || rewards != 1 || len(receipt.RetiredKeys) != 0 {
		t.Fatal("key debit and reward were not atomic", remaining, rewards, receipt)
	}
	for _, invalid := range []struct{ account, character, instance string }{
		{"foreign", character.ID, instance}, {account.ID, "foreign", instance}, {account.ID, character.ID, "unknown"},
	} {
		if _, _, err := store.ClaimWretchedEyeHoard(t.Context(), invalid.account, invalid.character, invalid.instance); err == nil {
			t.Fatal("foreign Hoard identity admitted", invalid)
		}
	}
	var receipts int
	if err := store.db.QueryRowContext(t.Context(), `SELECT COUNT(*) FROM activity_awards WHERE instance_id=? AND event_id=?`, instance, wretchedEyeHoardEvent).Scan(&receipts); err != nil || receipts != 1 {
		t.Fatal("Hoard receipt count", receipts, err)
	}
	// A completed-state bit in another activity cannot borrow this strike's cost
	// policy, even when an item balance and completed receipt already exist.
	for index, kind := range []string{"wretched-eye-incomplete", "another-strike"} {
		id := fmt.Sprintf("invalid-hoard-%d", index)
		body, _ := json.Marshal(map[string]any{"owner": account.ID + "/" + character.ID, "activity": kind,
			"activity_hash": uint32(3101766066), "state": map[string]any{"completed": true}})
		if err := store.CommitGameState(t.Context(), id, 0, body, []byte(`{}`)); err != nil {
			t.Fatal(err)
		}
		if _, _, err := store.ClaimWretchedEyeHoard(t.Context(), account.ID, character.ID, id); err == nil {
			t.Fatal("unqualified game state claimed a Hoard")
		}
	}
}
