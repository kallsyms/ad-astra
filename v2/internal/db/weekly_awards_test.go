package db

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func weeklyAwardFixture(t *testing.T) (*Store, ActivityAward) {
	t.Helper()
	s, err := openBackendStore(t, t.Context(), filepath.Join(t.TempDir(), "weekly.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	a, c, err := s.SelectedAccount(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	state, _ := json.Marshal(map[string]string{"owner": a.ID + "/" + c.ID, "activity": "crotas-end"})
	if err = s.CommitGameState(t.Context(), "raid", 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	return s, ActivityAward{InstanceID: "raid", EventID: "abyss", AccountID: a.ID, CharacterID: c.ID, CompletedAtUnixMilli: time.Date(2026, 10, 6, 9, 0, 0, 0, time.UTC).UnixMilli(), Weekly: []WeeklyAward{{PolicySlot: "crotas-end/abyss/normal", Stacks: []StackAward{{ItemHash: 769865458, Quantity: 2}}}}}
}

func TestWeeklyAwardAtomicRollbackRetryAndBoundary(t *testing.T) {
	s, award := weeklyAwardFixture(t)
	ctx := t.Context()
	bad := award
	bad.Weekly = append([]WeeklyAward(nil), award.Weekly...)
	bad.Weekly[0].Stacks = []StackAward{{ItemHash: 769865458, Quantity: 2}, {ItemHash: 1, Quantity: 1}}
	if _, _, err := s.ApplyActivityAward(ctx, bad); err == nil {
		t.Fatal("invalid inventory accepted")
	}
	receipt, applied, err := s.ApplyActivityAward(ctx, award)
	if err != nil || !applied || !receipt.Weekly[0].Claimed || len(receipt.Stacks) != 1 {
		t.Fatalf("rollback consumed claim: %+v %v", receipt, err)
	}
	// A committed event cannot become a new weekly grant when retried later.
	award.CompletedAtUnixMilli += int64(14 * 24 * time.Hour / time.Millisecond)
	retry, applied, err := s.ApplyActivityAward(ctx, award)
	if err != nil || applied || retry.CompletedAtUnixMilli != receipt.CompletedAtUnixMilli {
		t.Fatal("receipt rerolled", err)
	}
	award.EventID = "locked-out"
	award.CompletedAtUnixMilli = receipt.CompletedAtUnixMilli + int64(7*24*time.Hour/time.Millisecond) - 1
	denied, applied, err := s.ApplyActivityAward(ctx, award)
	if err != nil || !applied || denied.Weekly[0].Claimed || len(denied.Stacks) != 0 {
		t.Fatalf("same week credited %+v %v", denied, err)
	}
	award.EventID = "next-week"
	award.CompletedAtUnixMilli++
	next, _, err := s.ApplyActivityAward(ctx, award)
	if err != nil || !next.Weekly[0].Claimed {
		t.Fatal("reset did not renew", err)
	}
	// A late old-period event must not roll the bounded watermark backward.
	award.EventID = "delayed-old"
	award.CompletedAtUnixMilli = receipt.CompletedAtUnixMilli
	old, _, err := s.ApplyActivityAward(ctx, award)
	if err != nil || old.Weekly[0].Claimed {
		t.Fatal("stale award credited", err)
	}
	var quantity int
	if err = s.db.QueryRowContext(ctx, `SELECT sum(stack_count) FROM items WHERE character_id=? AND public_hash=?`, award.CharacterID, 769865458).Scan(&quantity); err != nil || quantity != 4 {
		t.Fatalf("quantity %d: %v", quantity, err)
	}
}

func TestWeeklyAwardConcurrentClaimsAndIndependentCharacters(t *testing.T) {
	s, award := weeklyAwardFixture(t)
	ctx := t.Context()
	const workers = 6
	results := make(chan bool, workers)
	failures := make(chan error, workers)
	var wg sync.WaitGroup
	for i := range workers {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			candidate := award
			candidate.EventID = fmt.Sprintf("attempt-%d", i)
			r, _, err := s.ApplyActivityAward(ctx, candidate)
			if err != nil {
				failures <- err
				return
			}
			results <- r.Weekly[0].Claimed
		}(i)
	}
	wg.Wait()
	close(results)
	close(failures)
	for err := range failures {
		t.Fatal(err)
	}
	claims := 0
	for claimed := range results {
		if claimed {
			claims++
		}
	}
	if claims != 1 {
		t.Fatalf("concurrent claims=%d", claims)
	}
	created, err := s.CreateCharacter(ctx, CreateCharacterInput{AccountID: award.AccountID, Class: "hunter", Race: "human", Gender: "feminine"})
	if err != nil {
		t.Fatal(err)
	}
	award.CharacterID = created.Character.ID
	award.InstanceID = "second-character"
	award.EventID = "abyss"
	state, _ := json.Marshal(map[string]string{"owner": award.AccountID + "/" + award.CharacterID})
	if err = s.CommitGameState(ctx, award.InstanceID, 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	r, _, err := s.ApplyActivityAward(ctx, award)
	if err != nil || !r.Weekly[0].Claimed {
		t.Fatal("character lockouts leaked", err)
	}
}

func TestWeeklyAwardHardFirstAndNormalFirst(t *testing.T) {
	for _, hardFirst := range []bool{false, true} {
		t.Run(fmt.Sprint(hardFirst), func(t *testing.T) {
			s, normal := weeklyAwardFixture(t)
			ctx := t.Context()
			hard := normal
			hard.EventID = "hard"
			hard.Weekly = append([]WeeklyAward(nil), normal.Weekly...)
			hard.Weekly = append(hard.Weekly, WeeklyAward{PolicySlot: "crotas-end/abyss/hard", Stacks: []StackAward{{ItemHash: 616706469, Quantity: 2}}})
			first, second := normal, hard
			if hardFirst {
				first, second = hard, normal
			}
			a, _, err := s.ApplyActivityAward(ctx, first)
			if err != nil {
				t.Fatal(err)
			}
			b, _, err := s.ApplyActivityAward(ctx, second)
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, r := range []ActivityAward{a, b} {
				for _, credit := range r.Weekly {
					if credit.Claimed {
						count++
					}
				}
			}
			if count != 2 || hardFirst && len(b.Stacks) != 0 || !hardFirst && (b.Weekly[0].Claimed || !b.Weekly[1].Claimed) {
				t.Fatalf("difficulty credits %+v %+v", a, b)
			}
		})
	}
}

func TestDestinyWeeklyResetUTC(t *testing.T) {
	boundary := time.Date(2026, 10, 6, 9, 0, 0, 0, time.UTC)
	for _, delta := range []time.Duration{-time.Nanosecond, 0, time.Nanosecond, 6 * 24 * time.Hour} {
		want := boundary
		if delta < 0 {
			want = want.AddDate(0, 0, -7)
		}
		// Local wall time and DST do not alter the UTC boundary.
		if got := DestinyWeeklyReset(boundary.Add(delta).In(time.FixedZone("local", -7*3600))); !got.Equal(want) {
			t.Fatalf("%s -> %s want %s", delta, got, want)
		}
	}
}

func TestWeeklyLootSurvivesDatabaseCopyAndWaitsForInventorySpace(t *testing.T) {
	s, award := weeklyAwardFixture(t)
	ctx := t.Context()
	definition, _ := investment.APIItemByHash(1462595581) // Willbreaker's Fists.
	layout, ok := investment.InventoryLayout(definition.BucketHash)
	if !ok {
		t.Fatal("missing gauntlet layout")
	}
	var carried int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM items WHERE character_id=? AND bucket=? AND container!='vault'`, award.CharacterID, investment.BucketName(definition.BucketHash)).Scan(&carried); err != nil {
		t.Fatal(err)
	}
	fill := award
	fill.EventID = "fill"
	fill.Weekly = nil
	fill.Stacks = []StackAward{{ItemHash: definition.Hash, Quantity: layout.Capacity - carried}}
	if _, _, err := s.ApplyActivityAward(ctx, fill); err != nil {
		t.Fatal(err)
	}
	award.QueueStacksOnOverflow = true
	award.Weekly[0].Stacks = append(award.Weekly[0].Stacks, StackAward{ItemHash: definition.Hash, Quantity: 1, PowerLevel: 38})
	receipt, applied, err := s.ApplyActivityAward(ctx, award)
	if err != nil || !applied || !receipt.Weekly[0].Claimed {
		t.Fatal("full bucket blocked earned decision", err)
	}
	var pending, material int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM activity_pending_stack_awards WHERE character_id=?`, award.CharacterID).Scan(&pending); err != nil || pending != 1 {
		t.Fatal("loot decision not queued", err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM items WHERE character_id=? AND public_hash=769865458`, award.CharacterID).Scan(&material); err != nil || material != 0 {
		t.Fatal("partial grant escaped savepoint", err)
	}
	if err = s.DeliverPendingStackAwards(ctx, award.CharacterID); err != nil {
		t.Fatal("full bucket blocks normal refresh", err)
	}
	// An offline database move must preserve both the undelivered decision and
	// its weekly entitlement. Receipts alone cannot recover either index.
	copied, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "copied-weekly.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { copied.Close() })
	if _, err = s.CopyTo(ctx, copied); err != nil {
		t.Fatal(err)
	}
	s = copied
	other := award
	other.EventID = "repeat-encounter"
	r, _, err := s.ApplyActivityAward(ctx, other)
	if err != nil || r.Weekly[0].Claimed {
		t.Fatal("pending reward left claim available", err)
	}
	var key string
	if err = s.db.QueryRowContext(ctx, `SELECT runtime_key_hex FROM items WHERE character_id=? AND public_hash=? LIMIT 1`, award.CharacterID, definition.Hash).Scan(&key); err != nil {
		t.Fatal(err)
	}
	if _, err = s.DeleteItemByRuntimeKey(ctx, key); err != nil {
		t.Fatal(err)
	}
	// Two delivery workers must not grant the same retained decision twice.
	failures := make(chan error, 2)
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() { defer wg.Done(); failures <- s.DeliverPendingStackAwards(ctx, award.CharacterID) }()
	}
	wg.Wait()
	close(failures)
	for err := range failures {
		if err != nil {
			t.Fatal(err)
		}
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM activity_pending_stack_awards WHERE character_id=?`, award.CharacterID).Scan(&pending); err != nil || pending != 0 {
		t.Fatal("delivered loot remained pending", err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT sum(stack_count) FROM items WHERE character_id=? AND public_hash=769865458`, award.CharacterID).Scan(&material); err != nil || material != 2 {
		t.Fatalf("material granted %d times: %v", material, err)
	}
	var poweredEquipment int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM items WHERE character_id=? AND public_hash=? AND power_level=38`, award.CharacterID, definition.Hash).Scan(&poweredEquipment); err != nil || poweredEquipment != 1 {
		t.Fatalf("retained equipment decision delivered %d times: %v", poweredEquipment, err)
	}
	r, _, err = s.ApplyActivityAward(ctx, award)
	if err != nil || len(r.Stacks) != 2 || r.CompletedAtUnixMilli != receipt.CompletedAtUnixMilli {
		t.Fatal("delivery mutated immutable reward decision", err)
	}
}
