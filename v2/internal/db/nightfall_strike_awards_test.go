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

var nightfallTestBoundary = time.Date(2026, 10, 6, 9, 0, 0, 0, time.UTC)

func nightfallAwardFixture(t *testing.T) (*Store, ActivityAward, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "nightfall.sqlite")
	store, err := openBackendStore(t, t.Context(), path, "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	account, character, err := store.SelectedAccount(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return store, ActivityAward{AccountID: account.ID, CharacterID: character.ID, EventID: "mission-complete", CompletedHistory: []int{40}}, path
}

func stageNightfallCompletion(t *testing.T, store *Store, award ActivityAward, instance, kind string, hash uint32, at time.Time) ActivityAward {
	t.Helper()
	award.InstanceID, award.CompletionCommandID = instance, instance+"/complete"
	state, err := json.Marshal(map[string]any{
		"owner": award.AccountID + "/" + award.CharacterID, "activity": kind, "activity_hash": hash,
		"pending": []completionAwardCommand{{ID: award.CompletionCommandID, Type: "activity.complete", IssuedAtUnixMilli: at.UnixMilli()}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = store.CommitGameState(t.Context(), instance, 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	return award
}

func TestNightfallCompletionUsesCommittedLaunchCommandAndTimestamp(t *testing.T) {
	for _, candidate := range []struct {
		name, kind string
		hash       uint32
		issued     int64
		callerHash uint32
		command    string
		wantError  bool
	}{
		{"ordinary", "will-of-crota", 0xfbfdf053, nightfallTestBoundary.UnixMilli(), 0, "", false},
		{"heroic", "will-of-crota", 0x440b2150, nightfallTestBoundary.UnixMilli(), 0, "", false},
		{"hunger-pangs", "undying-mind-taken", 0xf9988d64, nightfallTestBoundary.UnixMilli(), 0, "", false},
		{"sword-quest", "sunless-cell", 0x8529c59a, nightfallTestBoundary.UnixMilli(), 0, "", false},
		{"wrong-kind", "devils-lair", 0xcc01ce03, nightfallTestBoundary.UnixMilli(), 0, "", false},
		{"unknown", "will-of-crota", 1, nightfallTestBoundary.UnixMilli(), 0, "", false},
		{"missing-command", "will-of-crota", 0xcc01ce03, nightfallTestBoundary.UnixMilli(), 0, "absent", false},
		{"historical-zero", "will-of-crota", 0xcc01ce03, 0, 0, "", false},
		{"caller-only", "will-of-crota", 0, nightfallTestBoundary.UnixMilli(), 0xcc01ce03, "", true},
	} {
		t.Run(candidate.name, func(t *testing.T) {
			store, base, _ := nightfallAwardFixture(t)
			award := stageNightfallCompletion(t, store, base, "ineligible", candidate.kind, candidate.hash, time.UnixMilli(candidate.issued))
			if candidate.command != "" {
				award.CompletionCommandID = candidate.command
			}
			award.ActivityHash = candidate.callerHash
			award.CompletedAtUnixMilli = nightfallTestBoundary.AddDate(0, 0, 7).UnixMilli()
			receipt, applied, err := store.ApplyActivityAward(t.Context(), award)
			if candidate.wantError {
				if err == nil {
					t.Fatal("caller invented admitted Nightfall launch")
				}
				return
			}
			for _, bundle := range receipt.Weekly {
				if bundle.PolicySlot == investment.NightfallVanguardReputationSlot {
					t.Fatal("unearned Nightfall entitlement", receipt)
				}
			}
			if err != nil || !applied || weeklyProgressionValues(t, store, base.CharacterID, 17) != [3]int32{} {
				t.Fatalf("ordinary completion lost or reputation invented: %+v %v", receipt, err)
			}
		})
	}
}

func TestNightfallCompletionSharedAliasClaimCharacterScopeAndExactReset(t *testing.T) {
	store, base, _ := nightfallAwardFixture(t)
	created, err := store.CreateCharacter(t.Context(), CreateCharacterInput{AccountID: base.AccountID, Class: "hunter"})
	if err != nil {
		t.Fatal(err)
	}
	for index, candidate := range []struct {
		character string
		kind      string
		hash      uint32
		at        time.Time
		claimed   bool
	}{
		{base.CharacterID, "will-of-crota", 0xcc01ce03, nightfallTestBoundary, true},
		{base.CharacterID, "dust-palace-taken", 0x494032b9, nightfallTestBoundary, false},
		{created.Character.ID, "sunless-cell", 0xab4b382b, nightfallTestBoundary, true},
		{base.CharacterID, "winters-run-taken", 0xaa934392, nightfallTestBoundary.AddDate(0, 0, 7).Add(-time.Millisecond), false},
		{base.CharacterID, "blighted-chalice", 0x75aaf5c8, nightfallTestBoundary.AddDate(0, 0, 7), true},
		{base.CharacterID, "fallen-saber", 0xb70aca6c, nightfallTestBoundary, false},
	} {
		award := base
		award.CharacterID = candidate.character
		award = stageNightfallCompletion(t, store, award, fmt.Sprint("clear-", index), candidate.kind, candidate.hash, candidate.at)
		award.CompletedAtUnixMilli = candidate.at.AddDate(0, 0, 14).UnixMilli()
		receipt, applied, err := store.ApplyActivityAward(t.Context(), award)
		if err != nil || !applied || len(receipt.Weekly) != 1 || receipt.Weekly[0].Claimed != candidate.claimed || receipt.CompletedAtUnixMilli != candidate.at.UnixMilli() {
			t.Fatalf("completion %d: %+v %v", index, receipt, err)
		}
		if len(receipt.Items) != 0 || len(receipt.Stacks) != 0 || len(receipt.AccountWeekly) != 0 {
			t.Fatal("reputation entitlement minted loot or account allowance", receipt)
		}
		wantGrants := 0
		if candidate.claimed {
			wantGrants = 1
		}
		if len(receipt.Progressions) != wantGrants {
			t.Fatal("lockout changed progression grant count", receipt)
		}
	}
	if values := weeklyProgressionValues(t, store, base.CharacterID, 17); values != [3]int32{1000, 1000, 1000} {
		t.Fatal("alias or delayed-period duplicate", values)
	}
	if values := weeklyProgressionValues(t, store, created.Character.ID, 17); values != [3]int32{500, 500, 500} {
		t.Fatal("character claim leaked", values)
	}
}

func TestNightfallCompletionRollbackReopenAndRetryKeepsEarnedWeek(t *testing.T) {
	store, base, path := nightfallAwardFixture(t)
	award := stageNightfallCompletion(t, store, base, "rollback-retry", "echo-chamber", 0xbc7afc7a, nightfallTestBoundary)
	bad := award
	bad.Items = []GrantItemInput{{CharacterID: "foreign"}}
	if _, _, err := store.ApplyActivityAward(t.Context(), bad); err == nil {
		t.Fatal("invalid item accepted")
	}
	if values := weeklyProgressionValues(t, store, base.CharacterID, 17); values != [3]int32{} {
		t.Fatal("reputation escaped rollback", values)
	}
	receipt, applied, err := store.ApplyActivityAward(t.Context(), award)
	if err != nil || !applied || !receipt.Weekly[0].Claimed {
		t.Fatalf("rollback consumed weekly claim: %+v %v", receipt, err)
	}
	store.Close()
	reopened, err := openBackendStore(t, t.Context(), path, "")
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	award.CompletedAtUnixMilli = nightfallTestBoundary.AddDate(0, 0, 7).UnixMilli()
	award.CompletionCommandID = "different"
	retry, applied, err := reopened.ApplyActivityAward(t.Context(), award)
	if err != nil || applied || !reflect.DeepEqual(retry, receipt) {
		t.Fatalf("receipt changed on reopen retry: %+v %v", retry, err)
	}
	if values := weeklyProgressionValues(t, reopened, base.CharacterID, 17); values != [3]int32{500, 500, 500} {
		t.Fatal("retry regranted reputation", values)
	}
}

func TestNightfallCompletionConcurrentClaimsAreCharacterScoped(t *testing.T) {
	store, base, _ := nightfallAwardFixture(t)
	var awards []ActivityAward
	for index := range 4 {
		awards = append(awards, stageNightfallCompletion(t, store, base, fmt.Sprint("parallel-", index), "shield-brothers", 0x152bedd1, nightfallTestBoundary))
	}
	var group sync.WaitGroup
	results := make(chan ActivityAward, len(awards))
	failures := make(chan error, len(awards))
	for _, award := range awards {
		group.Add(1)
		go func() {
			defer group.Done()
			receipt, _, err := store.ApplyActivityAward(t.Context(), award)
			if err != nil {
				failures <- err
			} else {
				results <- receipt
			}
		}()
	}
	group.Wait()
	close(results)
	close(failures)
	for err := range failures {
		t.Fatal(err)
	}
	claims := 0
	for receipt := range results {
		if receipt.Weekly[0].Claimed {
			claims++
		}
	}
	if claims != 1 || weeklyProgressionValues(t, store, base.CharacterID, 17) != [3]int32{500, 500, 500} {
		t.Fatal("concurrent weekly reputation claims", claims)
	}
}
