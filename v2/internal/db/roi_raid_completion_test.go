package db

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestROIRaidCompletionEarnsWeeklyFragmentsAndHistoryOnce(t *testing.T) {
	ctx := t.Context()
	store, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "wrath.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	legacy := investment.NewCharacterHistory()
	legacy[1363] = investment.HistoryFalse
	if _, err = store.UpdateCharacterProgression(ctx, character.ID, map[string]any{"native_history": legacy}); err != nil {
		t.Fatal(err)
	}

	seed := func(id, owner, commandID string, completed bool, at time.Time) {
		t.Helper()
		snapshot := game.Snapshot{ID: id, Owner: owner, Activity: "wrath-of-the-machine", ActivityHash: investment.ROIRaidNormalHash,
			State:   map[string]any{"completed": completed},
			Pending: []game.Command{{ID: commandID, Type: "activity.complete", Objective: "wrath-of-the-machine", IssuedAtUnixMilli: at.UnixMilli()}}}
		body, err := json.Marshal(snapshot)
		if err != nil {
			t.Fatal(err)
		}
		if err := store.CommitGameState(ctx, id, 0, body, []byte(`{}`)); err != nil {
			t.Fatal(err)
		}
	}
	base := ActivityAward{EventID: "mission-complete", AccountID: account.ID, CharacterID: character.ID, CompletionCommandID: "earned"}
	reset := time.Date(2026, time.December, 8, 9, 0, 0, 0, time.UTC)
	for _, name := range []string{"missing-command", "incomplete"} {
		award := base
		award.InstanceID = name
		cmd := "earned"
		if name == "missing-command" {
			cmd = "other"
		}
		seed(name, account.ID+"/"+character.ID, cmd, name != "incomplete", reset.Add(-time.Hour))
		if _, _, err := store.ApplyActivityAward(ctx, award); err == nil {
			t.Fatalf("%s granted completion", name)
		}
	}
	for i, expectation := range []struct {
		earned time.Time
		amount int
	}{
		{reset.Add(-4 * time.Second), 3},
		{reset.Add(-3 * time.Second), 2},
		{reset.Add(-2 * time.Second), 1},
		{reset.Add(-time.Second), 0},
		{reset, 3},
		{reset.Add(-time.Second), 0},
	} {
		award := base
		award.InstanceID = fmt.Sprintf("clear-%d", i)
		seed(award.InstanceID, account.ID+"/"+character.ID, "earned", true, expectation.earned)
		receipt, applied, err := store.ApplyActivityAward(ctx, award)
		if err != nil || !applied || receipt.CompletedAtUnixMilli != expectation.earned.UnixMilli() ||
			receipt.ActivityHash != investment.ROIRaidNormalHash || len(receipt.Items) != 0 || len(receipt.Progressions) != 0 ||
			len(receipt.CompletedHistory) != 0 || receipt.DeferItemsUntilReturn {
			t.Fatalf("clear %d did not commit qualified completion: %+v %v", i, receipt, err)
		}
		var want []StackAward
		if expectation.amount > 0 {
			want = []StackAward{{ItemHash: investment.ROIRaidFragmentHash, Quantity: expectation.amount}}
		}
		if !reflect.DeepEqual(receipt.Stacks, want) {
			t.Fatalf("clear %d fragment payout = %+v, want %+v", i, receipt.Stacks, want)
		}

		award.CompletedAtUnixMilli = reset.AddDate(0, 0, 14).UnixMilli()
		retry, applied, err := store.ApplyActivityAward(ctx, award)
		if err != nil || applied || !reflect.DeepEqual(retry, receipt) {
			t.Fatalf("clear %d retry changed its receipt: %+v %v", i, retry, err)
		}
	}
	if err = store.DeliverPendingStackAwards(ctx, character.ID); err != nil {
		t.Fatal(err)
	}
	items, err := store.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	quantity := 0
	for _, item := range items {
		if item.PublicHash == int64(investment.ROIRaidFragmentHash) {
			if item.Bucket != "material" {
				t.Fatal("fragment inventory bucket", item.Bucket)
			}
			quantity += item.StackCount
		}
	}
	if quantity != 9 {
		t.Fatalf("fragment inventory quantity = %d, want 9", quantity)
	}
	character, err = store.Character(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	var profile map[string]json.RawMessage
	if err := json.Unmarshal([]byte(character.ProgressionJSON), &profile); err != nil {
		t.Fatal(err)
	}
	if string(profile[investment.ROIRaidNormalCompletedKey]) != "true" {
		t.Fatal("durable Normal completion flag missing")
	}
	history, err := investment.StoredCharacterHistory(character.ProgressionJSON)
	if err != nil || !reflect.DeepEqual(history, legacy) {
		t.Fatalf("Orbis completion changed the legacy history, err=%v", err)
	}
}
