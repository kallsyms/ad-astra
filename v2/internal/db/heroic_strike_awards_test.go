package db

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

var heroicTestBoundary = time.Date(2026, 10, 6, 9, 0, 0, 0, time.UTC)

func heroicAwardFixture(t *testing.T) (*Store, ActivityAward, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "heroic.sqlite")
	s, err := openBackendStore(t, t.Context(), path, "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	a, c, err := s.SelectedAccount(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, slot := range []int{3, 5} {
		if err = s.InitializeRewardProgression(t.Context(), c.ID, RewardProgression{EntryCount: 37, Slot: slot, Values: [3]int32{0, 6150, 6150}}); err != nil {
			t.Fatal(err)
		}
	}
	return s, ActivityAward{AccountID: a.ID, CharacterID: c.ID, EventID: "mission-complete", CompletedHistory: []int{40}, CompletedAtUnixMilli: time.Now().UnixMilli()}, path
}

func stageHeroicCompletion(t *testing.T, s *Store, award ActivityAward, instance, kind string, hash uint32, at time.Time) ActivityAward {
	t.Helper()
	award.InstanceID, award.CompletionCommandID = instance, instance+"/complete"
	state, err := json.Marshal(map[string]any{"owner": award.AccountID + "/" + award.CharacterID, "activity": kind, "activity_hash": hash,
		"pending": []completionAwardCommand{{ID: award.CompletionCommandID, Type: "activity.complete", IssuedAtUnixMilli: at.UnixMilli()}}})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.CommitGameState(t.Context(), instance, 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	return award
}

func heroicCurrency(t *testing.T, s *Store, account string) int {
	t.Helper()
	var value int
	if err := s.db.QueryRowContext(t.Context(), `SELECT coalesce((SELECT value FROM account_currencies WHERE account_id=? AND public_hash=?),0)`, account, investment.LegendaryMarksHash).Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func TestHeroicCompletionRejectsInferredEligibilityAndHistoricalTimestamps(t *testing.T) {
	for _, tc := range []struct {
		name, kind string
		hash       uint32
		command    bool
		issued     int64
		callerHash uint32
		wantError  bool
	}{
		{"ordinary", "devils-lair", 0xfbfdf050, true, heroicTestBoundary.UnixMilli(), 0, false},
		{"nightfall", "will-of-crota", 0x494032b9, true, heroicTestBoundary.UnixMilli(), 0, false},
		{"hunger-pangs", "undying-mind-taken", 0xf9988d64, true, heroicTestBoundary.UnixMilli(), 0, false},
		{"sword-quest", "sunless-cell", 0x8529c59a, true, heroicTestBoundary.UnixMilli(), 0, false},
		{"shotgun-quest", "shield-brothers", 0xd51e1dca, true, heroicTestBoundary.UnixMilli(), 0, false},
		{"wrong-kind", "devils-lair", 0x440b2150, true, heroicTestBoundary.UnixMilli(), 0, false},
		{"unknown", "will-of-crota", 1, true, heroicTestBoundary.UnixMilli(), 0, false},
		{"no-command", "will-of-crota", 0x440b2150, false, heroicTestBoundary.UnixMilli(), 0, false},
		{"historical-zero", "will-of-crota", 0x440b2150, true, 0, 0, false},
		{"caller-only", "will-of-crota", 0, true, heroicTestBoundary.UnixMilli(), 0x440b2150, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, award, _ := heroicAwardFixture(t)
			award = stageHeroicCompletion(t, s, award, "ineligible", tc.kind, tc.hash, time.UnixMilli(tc.issued))
			if !tc.command {
				award.CompletionCommandID = "absent"
			}
			award.ActivityHash = tc.callerHash
			r, applied, err := s.ApplyActivityAward(t.Context(), award)
			if tc.wantError {
				if err == nil {
					t.Fatal("caller invented launch eligibility")
				}
				return
			}
			if err != nil || !applied || len(r.Weekly) != 0 || len(r.AccountWeekly) != 0 || heroicCurrency(t, s, award.AccountID) != 0 {
				t.Fatalf("ordinary completion lost or bonus invented: %+v %v", r, err)
			}
		})
	}
}

func TestHeroicCompletionAccountAllowanceCharacterEngramsAndReset(t *testing.T) {
	s, base, _ := heroicAwardFixture(t)
	characters := []string{base.CharacterID}
	for _, class := range []string{"hunter", "warlock"} {
		created, err := s.CreateCharacter(t.Context(), CreateCharacterInput{AccountID: base.AccountID, Class: class})
		if err != nil {
			t.Fatal(err)
		}
		characters = append(characters, created.Character.ID)
	}
	for i, character := range []string{characters[0], characters[0], characters[1], characters[2]} {
		award := base
		award.CharacterID = character
		award = stageHeroicCompletion(t, s, award, fmt.Sprint("clear-", i), "will-of-crota", 0x440b2150, heroicTestBoundary)
		r, _, err := s.ApplyActivityAward(t.Context(), award)
		if err != nil || len(r.AccountWeekly) != 1 || r.AccountWeekly[0].Claimed != (i < 3) || r.Weekly[0].Claimed != (i != 1) || r.CompletedAtUnixMilli != heroicTestBoundary.UnixMilli() {
			t.Fatalf("clear%d: %+v %v", i, r, err)
		}
	}
	if got := heroicCurrency(t, s, base.AccountID); got != 30 {
		t.Fatalf("balance=%d", got)
	}
	for _, character := range characters {
		var count, distinct int
		if err := s.db.QueryRowContext(t.Context(), `SELECT count(*),count(DISTINCT runtime_key_hex) FROM items WHERE character_id=? AND public_hash=? AND stack_count=1`, character, investment.HeroicStrikeEngramHash).Scan(&count, &distinct); err != nil || count != 1 || distinct != 1 {
			t.Fatalf("individual engram %d/%d: %v", count, distinct, err)
		}
	}
	for i, at := range []time.Time{heroicTestBoundary.AddDate(0, 0, 7).Add(-time.Millisecond), heroicTestBoundary.AddDate(0, 0, 7), heroicTestBoundary} {
		award := stageHeroicCompletion(t, s, base, fmt.Sprint("boundary-", i), "sunless-cell", 0xa9a7de7a, at)
		r, _, err := s.ApplyActivityAward(t.Context(), award)
		if err != nil || r.AccountWeekly[0].Claimed != (i == 1) || r.Weekly[0].Claimed != (i == 1) {
			t.Fatalf("boundary%d: %+v %v", i, r, err)
		}
	}
	if got := heroicCurrency(t, s, base.AccountID); got != 40 {
		t.Fatalf("reset balance=%d", got)
	}
}

func TestHeroicCompletionCapsAndAtomicRollbackReopen(t *testing.T) {
	for _, before := range []int{0, 195, 200, 220} {
		t.Run(fmt.Sprint(before), func(t *testing.T) {
			s, base, path := heroicAwardFixture(t)
			if _, err := s.db.ExecContext(t.Context(), `INSERT INTO account_currencies(account_id,public_hash,value) VALUES(?,?,?) ON CONFLICT(account_id,public_hash) DO UPDATE SET value=excluded.value`, base.AccountID, investment.LegendaryMarksHash, before); err != nil {
				t.Fatal(err)
			}
			award := stageHeroicCompletion(t, s, base, "cap", "shield-brothers", 0xb47b3ff6, heroicTestBoundary)
			bad := award
			bad.Items = []GrantItemInput{{CharacterID: "foreign"}}
			if _, _, err := s.ApplyActivityAward(t.Context(), bad); err == nil {
				t.Fatal("invalid item accepted")
			}
			if got := heroicCurrency(t, s, base.AccountID); got != before {
				t.Fatal("currency escaped rollback", got)
			}
			r, _, err := s.ApplyActivityAward(t.Context(), award)
			credit := min(10, max(0, 200-before))
			if err != nil || !r.AccountWeekly[0].Claimed || r.AccountWeekly[0].ClaimIndex != 1 || r.AccountWeekly[0].Credited != credit || heroicCurrency(t, s, base.AccountID) != before+credit {
				t.Fatalf("cap %+v: %v", r, err)
			}
			s.Close()
			reopened, err := openBackendStore(t, t.Context(), path, "")
			if err != nil {
				t.Fatal(err)
			}
			defer reopened.Close()
			award.CompletedAtUnixMilli = heroicTestBoundary.AddDate(0, 0, 7).UnixMilli()
			award.CompletionCommandID = "different"
			retry, applied, err := reopened.ApplyActivityAward(t.Context(), award)
			if err != nil || applied || !reflect.DeepEqual(retry, r) {
				t.Fatalf("reopen replay %+v: %v", retry, err)
			}
		})
	}
}

func TestHeroicCompletionConcurrentCharactersAndQuestMarks(t *testing.T) {
	s, base, _ := heroicAwardFixture(t)
	created, err := s.CreateCharacter(t.Context(), CreateCharacterInput{AccountID: base.AccountID, Class: "hunter"})
	if err != nil {
		t.Fatal(err)
	}
	var awards []ActivityAward
	for i := range 6 {
		a := base
		if i%2 == 1 {
			a.CharacterID = created.Character.ID
		}
		awards = append(awards, stageHeroicCompletion(t, s, a, fmt.Sprint("parallel-", i), "sunless-cell", 0xa9a7de7a, heroicTestBoundary))
	}
	var wg sync.WaitGroup
	results := make(chan ActivityAward, len(awards))
	failures := make(chan error, len(awards))
	for _, a := range awards {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, _, e := s.ApplyActivityAward(t.Context(), a)
			if e != nil {
				failures <- e
			} else {
				results <- r
			}
		}()
	}
	wg.Wait()
	close(results)
	close(failures)
	for e := range failures {
		t.Fatal(e)
	}
	claims, engrams := 0, 0
	for r := range results {
		if r.AccountWeekly[0].Claimed {
			claims++
		}
		if r.Weekly[0].Claimed {
			engrams++
		}
	}
	if claims != 3 || engrams != 2 || heroicCurrency(t, s, base.AccountID) != 30 {
		t.Fatalf("concurrent marks=%d engrams=%d balance=%d", claims, engrams, heroicCurrency(t, s, base.AccountID))
	}

	// Exercise the existing automatic quest-Marks path against a different
	// character's Heroic completion, rather than testing the helper in isolation.
	if err = s.SelectCharacter(t.Context(), created.Character.ID); err != nil {
		t.Fatal(err)
	}
	_, _, _, mutation := rewardQuest(t, s, 38889)
	questPolicy, _ := investment.QuestRewardByKind(38889)
	next := stageHeroicCompletion(t, s, base, "quest-parallel", "will-of-crota", 0x440b2150, heroicTestBoundary.AddDate(0, 0, 7))
	start := make(chan struct{})
	errors := make(chan error, 2)
	wg.Add(2)
	go func() { defer wg.Done(); <-start; _, _, e := s.ApplyQuestProgress(t.Context(), mutation); errors <- e }()
	go func() { defer wg.Done(); <-start; _, _, e := s.ApplyActivityAward(t.Context(), next); errors <- e }()
	close(start)
	wg.Wait()
	close(errors)
	for e := range errors {
		if e != nil {
			t.Fatal(e)
		}
	}
	if got := heroicCurrency(t, s, base.AccountID); got != 40+questPolicy.Marks {
		t.Fatalf("lost quest/completion currency: %d", got)
	}
}

func TestHeroicQueuedEngramCopyDeliveryPreservesDeferredReferencesAndDecrypts(t *testing.T) {
	s, base, _ := heroicAwardFixture(t)
	ctx := t.Context()
	definition, _ := investment.APIItemByRawKind(0x87ee)
	layout, _ := investment.InventoryLayout(definition.BucketHash)
	var carried int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM items WHERE character_id=? AND bucket='primary' AND container!='vault'`, base.CharacterID).Scan(&carried); err != nil {
		t.Fatal(err)
	}
	fill := stageHeroicCompletion(t, s, base, "fill", "will-of-crota", 0x440b2150, heroicTestBoundary)
	fill.EventID = "fill"
	fill.CompletionCommandID = ""
	fill.Stacks = []StackAward{{ItemHash: definition.Hash, Quantity: layout.Capacity - carried}}
	if _, _, err := s.ApplyActivityAward(ctx, fill); err != nil {
		t.Fatal(err)
	}
	award := stageHeroicCompletion(t, s, base, "queued", "shield-brothers", 0xb47b3ff6, heroicTestBoundary)
	award.DeferItemsUntilReturn = true
	ordinary, _ := investment.APIItemByRawKind(0x93b0)
	for i := range 2 {
		key := fmt.Sprintf("60000019f001%04x", 163+i)
		award.Items = append(award.Items, GrantItemInput{OwnerAccountID: base.AccountID, CharacterID: base.CharacterID, RuntimeKeyHex: key, RawBAPKind: int(ordinary.RawKind), PublicHash: int64(ordinary.Hash), Bucket: "heavy", Container: "inventory", StackCount: 1,
			SelectedRef: &SelectedItemReferenceInput{CharacterID: base.CharacterID, RuntimeKeyHex: key, RawBAPKind: int(ordinary.RawKind), Slot: 163 + i}})
	}
	receipt, _, err := s.ApplyActivityAward(ctx, award)
	if err != nil || !receipt.Weekly[0].Claimed {
		t.Fatal("mixed queued/deferred award", err)
	}
	var pending int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM activity_pending_stack_awards WHERE character_id=?`, base.CharacterID).Scan(&pending); err != nil || pending != 1 {
		t.Fatal("engram was not retained", err)
	}
	copied, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "copy.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer copied.Close()
	counts, err := s.CopyTo(ctx, copied)
	if err != nil || counts["account_weekly_award_counts"] != 1 {
		t.Fatal("weekly counter copy", err)
	}
	s = copied
	if err = s.DeliverPendingStackAwards(ctx, base.CharacterID); err != nil {
		t.Fatal("full bucket refresh", err)
	}
	var key string
	if err = s.db.QueryRowContext(ctx, `SELECT runtime_key_hex FROM items WHERE character_id=? AND bucket='primary' AND container='backpack' LIMIT 1`, base.CharacterID).Scan(&key); err != nil {
		t.Fatal(err)
	}
	if _, err = s.DeleteItemByRuntimeKey(ctx, key); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	failures := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() { defer wg.Done(); failures <- s.DeliverPendingStackAwards(ctx, base.CharacterID) }()
	}
	wg.Wait()
	close(failures)
	for err := range failures {
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, item := range receipt.Items {
		ref, err := s.SelectedItemReference(ctx, base.CharacterID, item.RuntimeKeyHex)
		if err != nil || ref.Slot != item.SelectedRef.Slot || ref.ItemOrder == nil || *ref.ItemOrder != *item.SelectedRef.ItemOrder {
			t.Fatalf("pending reference moved: %+v %v", ref, err)
		}
	}
	if err = s.db.QueryRowContext(ctx, `SELECT runtime_key_hex FROM items WHERE character_id=? AND public_hash=? AND stack_count=1`, base.CharacterID, investment.HeroicStrikeEngramHash).Scan(&key); err != nil {
		t.Fatal("individual engram not delivered", err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM activity_pending_stack_awards WHERE character_id=?`, base.CharacterID).Scan(&pending); err != nil || pending != 0 {
		t.Fatal("queue not removed", err)
	}
	scoped, err := s.WithAccount(ctx, base.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	request := VendorPurchase{CharacterID: base.CharacterID, Vendor: 17, Sale: 88}
	decrypted, applied, err := scoped.PurchaseEngram(ctx, "heroic-decrypt", request)
	if err != nil || !applied || decrypted.ConsumedKey != key {
		t.Fatalf("Heroic engram cannot decrypt: %+v %v", decrypted, err)
	}
	if _, err = s.ItemByRuntimeKey(ctx, key); err == nil {
		t.Fatal("consumed engram survived")
	}
	retry, applied, err := scoped.PurchaseEngram(ctx, "heroic-decrypt", request)
	if err != nil || applied || retry != decrypted {
		t.Fatal("decryption retry minted loot", err)
	}
	replayed, applied, err := s.ApplyActivityAward(ctx, award)
	if err != nil || applied || !reflect.DeepEqual(replayed, receipt) {
		t.Fatal("queued delivery changed receipt", err)
	}
	next := stageHeroicCompletion(t, s, base, "after-copy", "sunless-cell", 0xa9a7de7a, heroicTestBoundary)
	r, _, err := s.ApplyActivityAward(ctx, next)
	if err != nil || r.AccountWeekly[0].ClaimIndex != 2 || r.Weekly[0].Claimed {
		t.Fatal("copied entitlement lost", err)
	}
}
