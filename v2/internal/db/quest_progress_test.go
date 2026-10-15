package db

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
)

func questStore(t *testing.T) (*Store, string, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "quests.sqlite")
	s, err := openBackendStore(t, context.Background(), path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	_, c, err := s.SelectedAccount(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	for i, kind := range []int{0x9738, 0x96f3, 0x97c2} {
		key := fmt.Sprintf("60000019f000000%d", i)
		_, err := s.GrantItem(context.Background(), GrantItemInput{RuntimeKeyHex: key, CharacterID: c.ID, OwnerAccountID: c.AccountID,
			RawBAPKind: kind, Bucket: "quest", Container: "inventory", SelectedRef: &SelectedItemReferenceInput{Slot: 280 + i, NextItemOrder: 300}})
		if err != nil {
			t.Fatal(err)
		}
	}
	return s, path, c.ID
}
func change(c, key, event, mode string, values ...QuestObjectiveChange) QuestProgressMutation {
	return QuestProgressMutation{CharacterID: c, RuntimeKeyHex: key, EventID: event, Mode: mode, Objectives: values}
}

func TestQuestProgressPersistenceAndIdempotentPartialUpdates(t *testing.T) {
	s, path, c := questStore(t)
	ctx := context.Background()
	key := "60000019f0000000"
	xp := missionQuestXP(t, s, c)
	initial := change(c, key, "initialize", "set", QuestObjectiveChange{2634200877, 9}, QuestObjectiveChange{2392690548, 500})
	p, applied, err := s.ApplyQuestProgress(ctx, initial)
	if err != nil || !applied || p.Values != [8]int32{9, 500} || p.ObjectivesComplete {
		t.Fatalf("initial %+v %v", p, err)
	}
	inc := change(c, key, "pickup-1", "increment", QuestObjectiveChange{2634200877, 1})
	p, applied, err = s.ApplyQuestProgress(ctx, inc)
	if err != nil || !applied || p.Values != [8]int32{10, 500} || !p.ObjectivesComplete {
		t.Fatalf("increment %+v %v", p, err)
	}
	beforeClaim := assertQuestStepAdvanced(t, s, c, key, 0x9738, [8]int32{10, 500}, 0x9739, 2055602674)
	if beforeClaim.ProgressRequests["initialize"] == "" || beforeClaim.ProgressRequests["pickup-1"] == "" {
		t.Fatal("retirement lost an older or completing request", beforeClaim)
	}
	// Retirement retains the latest completed snapshot for older event retries.
	p, applied, err = s.ApplyQuestProgress(ctx, initial)
	if err != nil || applied || p.Values[0] != 10 || p.Revision != 2 {
		t.Fatalf("retry %+v %v", p, err)
	}
	initial.Objectives[0].Value = 8
	if _, _, err = s.ApplyQuestProgress(ctx, initial); err == nil {
		t.Fatal("accepted conflicting event ID")
	}
	initial.Objectives[0].Value = 9
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	afterClaim := assertQuestStepAdvanced(t, reopened, c, key, 0x9738, [8]int32{10, 500}, 0x9739, 2055602674)
	if !reflect.DeepEqual(beforeClaim, afterClaim) {
		t.Fatal("restart changed the completed-step receipt", beforeClaim, afterClaim)
	}
	before, err := reopened.ListQuestProgress(ctx, c)
	if err != nil || len(before) != 1 {
		t.Fatalf("reopen successor %+v %v", before, err)
	}
	for _, retry := range []QuestProgressMutation{initial, inc} {
		p, applied, err = reopened.ApplyQuestProgress(ctx, retry)
		if err != nil || applied || !reflect.DeepEqual(p, beforeClaim.CompletedProgress) {
			t.Fatalf("retry after restart %+v %v %v", p, applied, err)
		}
	}
	after, err := reopened.ListQuestProgress(ctx, c)
	retriedClaim := assertQuestStepAdvanced(t, reopened, c, key, 0x9738, [8]int32{10, 500}, 0x9739, 2055602674)
	if err != nil || !reflect.DeepEqual(before, after) || !reflect.DeepEqual(beforeClaim, retriedClaim) || !reflect.DeepEqual(xp, missionQuestXP(t, reopened, c)) {
		t.Fatal("restart retries changed successor, receipt or XP", err)
	}
}

func TestQuestProgressDifferentDefinitionsAndConcurrentAwards(t *testing.T) {
	s, _, c := questStore(t)
	ctx := context.Background()
	for i, h := range []uint32{34968766, 472255096} {
		key := fmt.Sprintf("60000019f000000%d", i+1)
		if _, _, err := s.ApplyQuestProgress(ctx, change(c, key, "init", "set", QuestObjectiveChange{h, 0})); err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		for n := 0; n < 25; n++ {
			wg.Add(1)
			go func(n int) {
				defer wg.Done()
				// Each distinct award is delivered twice concurrently.
				for retry := 0; retry < 2; retry++ {
					if _, _, err := s.ApplyQuestProgress(ctx, change(c, key, fmt.Sprint(n), "increment", QuestObjectiveChange{h, 1})); err != nil {
						t.Error(err)
					}
				}
			}(n)
		}
		wg.Wait()
	}
	states, err := s.ListQuestProgress(ctx, c)
	if err != nil || len(states) != 2 {
		t.Fatalf("%+v %v", states, err)
	}
	for _, p := range states {
		if p.Values[0] != 25 || p.Revision != 26 || p.ObjectivesComplete {
			t.Fatalf("lost/doubled update %+v", p)
		}
	}
	p, _, err := s.ApplyQuestProgress(ctx, change(c, "60000019f0000001", "overflow", "increment", QuestObjectiveChange{34968766, 2147483647}))
	if err != nil || p.Values[0] != 50 || !p.ObjectivesComplete {
		t.Fatalf("clamp %+v %v", p, err)
	}
}

func TestQuestProgressRejectsInvalidAndCleansUpIdentity(t *testing.T) {
	s, _, c := questStore(t)
	ctx := context.Background()
	key := "60000019f0000000"
	bad := []QuestProgressMutation{
		change(c, key, "partial", "set", QuestObjectiveChange{2634200877, 9}),
		change(c, key, "increment-first", "increment", QuestObjectiveChange{2634200877, 1}),
		change("warlock-light1", key, "wrong-owner", "set", QuestObjectiveChange{2634200877, 9}, QuestObjectiveChange{2392690548, 500}),
		change(c, key, "negative", "set", QuestObjectiveChange{2634200877, -1}, QuestObjectiveChange{2392690548, 500}),
		change(c, key, "unknown", "set", QuestObjectiveChange{1, 0}, QuestObjectiveChange{2392690548, 500}),
		change(c, key, "duplicate", "set", QuestObjectiveChange{2634200877, 9}, QuestObjectiveChange{2634200877, 500}),
	}
	for _, req := range bad {
		if _, _, err := s.ApplyQuestProgress(ctx, req); err == nil {
			t.Fatalf("accepted %+v", req)
		}
	}
	all, _ := s.ListQuestProgress(ctx, c)
	if len(all) != 0 {
		t.Fatal("invalid requests persisted")
	}
	initial := change(c, key, "init", "set", QuestObjectiveChange{2634200877, 9}, QuestObjectiveChange{2392690548, 500})
	if _, _, err := s.ApplyQuestProgress(ctx, initial); err != nil {
		t.Fatal(err)
	}
	revision := int64(0)
	req := change(c, key, "stale-set", "set", QuestObjectiveChange{2634200877, 1})
	req.ExpectedRevision = &revision
	if _, _, err := s.ApplyQuestProgress(ctx, req); err == nil {
		t.Fatal("accepted stale revision")
	}
	// Deleting/regranting a quest cannot inherit old progress or receipts.
	if _, err := s.DeleteItemByRuntimeKey(ctx, key); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := s.DB().QueryRow(`SELECT count(*) FROM quest_progress_events`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("orphan receipts %d %v", count, err)
	}
	all, _ = s.ListQuestProgress(ctx, c)
	if len(all) != 0 {
		t.Fatal("deleted quest retained")
	}
	// Changing the identity in place is also a new quest instance.
	other := "60000019f0000001"
	if _, _, err := s.ApplyQuestProgress(ctx, change(c, other, "init", "set", QuestObjectiveChange{34968766, 10})); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB().Exec(`UPDATE items SET raw_bap_kind=? WHERE runtime_key_hex=?`, 0x97c2, other); err != nil {
		t.Fatal(err)
	}
	all, _ = s.ListQuestProgress(ctx, c)
	if len(all) != 0 {
		t.Fatal("new kind inherited progress")
	}
}

func TestQuestProgressSevenObjectivesRemainPositional(t *testing.T) {
	s, _, c := questStore(t)
	ctx := context.Background()
	_, character, _ := s.SelectedAccount(ctx)
	key := "60000019f0000007"
	_, err := s.GrantItem(ctx, GrantItemInput{OwnerAccountID: character.AccountID, CharacterID: c, RuntimeKeyHex: key, RawBAPKind: 39283, Bucket: "quest", Container: "inventory", SelectedRef: &SelectedItemReferenceInput{Slot: 290}})
	if err != nil {
		t.Fatal(err)
	}
	hashes := []uint32{2149114975, 1257735856, 1403749996, 3191477892, 3506393963, 816818597, 3668388899}
	changes := []QuestObjectiveChange{}
	// Reverse request order: order on the wire must still come from definition.
	for i := len(hashes) - 1; i >= 0; i-- {
		changes = append(changes, QuestObjectiveChange{hashes[i], int32(i % 2)})
	}
	p, _, err := s.ApplyQuestProgress(ctx, change(c, key, "init", "set", changes...))
	if err != nil || p.Values != [8]int32{0, 1, 0, 1, 0, 1, 0, 0} {
		t.Fatalf("seven objectives %+v %v", p, err)
	}
	p, _, err = s.ApplyQuestProgress(ctx, change(c, key, "last", "increment", QuestObjectiveChange{hashes[6], 1}))
	if err != nil || p.Values != [8]int32{0, 1, 0, 1, 0, 1, 1, 0} {
		t.Fatalf("last slot %+v %v", p, err)
	}
}

func TestQuestObjectiveChangeRequiresExplicitJSONValue(t *testing.T) {
	for _, input := range []string{`{"objective_hash":1}`, `{"value":1}`, `{"objective_hash":1,"value":null}`, `{"objective_hash":1,"value":0,"typo":1}`} {
		var c QuestObjectiveChange
		if err := json.Unmarshal([]byte(input), &c); err == nil {
			t.Fatalf("accepted %s", input)
		}
	}
	var c QuestObjectiveChange
	if err := json.Unmarshal([]byte(`{"objective_hash":1,"value":0}`), &c); err != nil {
		t.Fatal(err)
	}
}
