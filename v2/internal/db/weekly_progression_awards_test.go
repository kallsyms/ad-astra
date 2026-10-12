package db

import (
	"math"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func weeklyProgressionValues(t *testing.T, store *Store, character string, slot int) [3]int32 {
	t.Helper()
	rows, err := store.ListRewardProgressions(t.Context(), character)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.Slot == slot {
			return row.Values
		}
	}
	return [3]int32{}
}

func TestWeeklyProgressionBundleAtomicMixedRewardAndLockedOutValidation(t *testing.T) {
	store, award := weeklyAwardFixture(t)
	award.Weekly[0].Progressions = []ActivityProgressionAward{{Slot: 17, Amount: 500}}
	bad := award
	bad.Weekly = append([]WeeklyAward(nil), award.Weekly...)
	bad.Weekly[0].Progressions = []ActivityProgressionAward{{Slot: 17, Amount: 500}, {Slot: 5, Amount: -1}}
	if _, _, err := store.ApplyActivityAward(t.Context(), bad); err == nil {
		t.Fatal("invalid progression accepted")
	}
	receipt, applied, err := store.ApplyActivityAward(t.Context(), award)
	if err != nil || !applied || !receipt.Weekly[0].Claimed || len(receipt.Stacks) != 1 || len(receipt.Progressions) != 1 {
		t.Fatalf("invalid bundle consumed claim or mixed reward failed: %+v %v", receipt, err)
	}
	if values := weeklyProgressionValues(t, store, award.CharacterID, 17); values != [3]int32{500, 500, 500} {
		t.Fatal("progression not granted once", values)
	}
	award.EventID = "locked-out"
	receipt, _, err = store.ApplyActivityAward(t.Context(), award)
	if err != nil || receipt.Weekly[0].Claimed || len(receipt.Stacks) != 0 || len(receipt.Progressions) != 0 {
		t.Fatalf("locked-out bundle granted again: %+v %v", receipt, err)
	}
	bad.EventID = "invalid-locked-out"
	if _, _, err = store.ApplyActivityAward(t.Context(), bad); err == nil {
		t.Fatal("weekly lockout concealed invalid progression")
	}
}

func TestWeeklyProgressionBundleRejectsInvalidEmptyAndOverflowWithoutClaim(t *testing.T) {
	for _, candidate := range []struct {
		name   string
		grants []ActivityProgressionAward
	}{
		{"empty", nil},
		{"negative-slot", []ActivityProgressionAward{{Slot: -1, Amount: 500}}},
		{"unknown-slot", []ActivityProgressionAward{{Slot: len(investment.ProgressionDefinitions()), Amount: 500}}},
		{"zero-amount", []ActivityProgressionAward{{Slot: 17, Amount: 0}}},
		{"negative-amount", []ActivityProgressionAward{{Slot: 17, Amount: -1}}},
		{"overflow", []ActivityProgressionAward{{Slot: 17, Amount: 500}}},
	} {
		t.Run(candidate.name, func(t *testing.T) {
			store, award := weeklyAwardFixture(t)
			award.Weekly[0].Stacks = nil
			award.Weekly[0].Progressions = candidate.grants
			if candidate.name == "overflow" {
				if err := store.InitializeRewardProgression(t.Context(), award.CharacterID, RewardProgression{EntryCount: 37, Slot: 17, Values: [3]int32{math.MaxInt32, 0, 0}}); err != nil {
					t.Fatal(err)
				}
			}
			if _, _, err := store.ApplyActivityAward(t.Context(), award); err == nil {
				t.Fatal("invalid progression bundle accepted")
			}
			var claims, receipts int
			if err := store.db.QueryRowContext(t.Context(), `SELECT count(*) FROM weekly_award_claims WHERE character_id=?`, award.CharacterID).Scan(&claims); err != nil {
				t.Fatal(err)
			}
			if err := store.db.QueryRowContext(t.Context(), `SELECT count(*) FROM activity_awards WHERE instance_id=?`, award.InstanceID).Scan(&receipts); err != nil {
				t.Fatal(err)
			}
			if claims != 0 || receipts != 0 {
				t.Fatal("invalid bundle escaped rollback", claims, receipts)
			}
			if candidate.name == "overflow" {
				if values := weeklyProgressionValues(t, store, award.CharacterID, 17); values != [3]int32{math.MaxInt32, 0, 0} {
					t.Fatal("partial overflow grant escaped rollback", values)
				}
			}
		})
	}
}

func TestWeeklyProgressionOnlyBundleNeedsNoInventoryGrant(t *testing.T) {
	store, award := weeklyAwardFixture(t)
	award.Weekly[0].Stacks = nil
	award.Weekly[0].Progressions = []ActivityProgressionAward{{Slot: 17, Amount: 500}}
	receipt, applied, err := store.ApplyActivityAward(t.Context(), award)
	if err != nil || !applied || !receipt.Weekly[0].Claimed || len(receipt.Stacks) != 0 || len(receipt.Items) != 0 {
		t.Fatalf("progression-only bundle: %+v %v", receipt, err)
	}
	if values := weeklyProgressionValues(t, store, award.CharacterID, 17); values != [3]int32{500, 500, 500} {
		t.Fatal("progression-only values", values)
	}
}
