package db

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func missionQuestStore(t *testing.T) (*Store, string, string, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "mission-quest.sqlite")
	s, err := openBackendStore(t, context.Background(), path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	a, c, err := s.SelectedAccount(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return s, a.ID, c.ID, path
}

func completeQuestMission(t *testing.T, s *Store, account, cid, id, kind string) {
	t.Helper()
	ctx := context.Background()
	state, _ := json.Marshal(map[string]string{"owner": account + "/" + cid, "activity": kind})
	if err := s.CommitGameState(ctx, id, 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.ApplyActivityAward(ctx, ActivityAward{InstanceID: id, EventID: "mission-complete", AccountID: account, CharacterID: cid}); err != nil {
		t.Fatal(err)
	}
}

func initializeMissionQuest(t *testing.T, s *Store, cid, key string, kind uint16) {
	t.Helper()
	definition, _ := investment.QuestByRawKind(kind)
	input := QuestProgressMutation{CharacterID: cid, RuntimeKeyHex: key, EventID: "baseline", Mode: "set"}
	for _, objective := range definition.Objectives {
		input.Objectives = append(input.Objectives, QuestObjectiveChange{Hash: objective.Hash, Value: 0})
	}
	if _, _, err := s.ApplyQuestProgress(context.Background(), input); err != nil {
		t.Fatal(err)
	}
}

func missionQuestXP(t *testing.T, s *Store, cid string) map[int][3]int32 {
	t.Helper()
	rows, err := s.ListRewardProgressions(context.Background(), cid)
	if err != nil {
		t.Fatal(err)
	}
	values := map[int][3]int32{}
	for _, row := range rows {
		if row.Slot == 3 || row.Slot == 5 {
			values[row.Slot] = row.Values
		}
	}
	return values
}

func TestMissionQuestRestorationReplacementAndRetry(t *testing.T) {
	ctx := context.Background()
	s, account, cid, path := missionQuestStore(t)
	_, _, key, _ := rewardQuest(t, s, 0x98b5)
	completeQuestMission(t, s, account, cid, "restoration-one", "restoration")
	before := missionQuestXP(t, s, cid)
	result, applied, err := s.ApplyMissionQuestProgress(ctx, account, cid, "restoration-one")
	if err != nil || !applied || result.Outcome != "step-advanced" || result.XP != 500 || result.Claim == nil || !result.Progress.ObjectivesComplete {
		t.Fatalf("result=%+v applied=%v err=%v", result, applied, err)
	}
	if _, err := s.ItemByRuntimeKey(ctx, key); err == nil {
		t.Fatal("old quest still exists")
	}
	next, err := s.ItemByRuntimeKey(ctx, result.Claim.SuccessorKey)
	if err != nil || next.RawBAPKind != 0x98b6 || next.CharacterID != cid {
		t.Fatal(next, err)
	}
	for slot, values := range missionQuestXP(t, s, cid) {
		for n, value := range values {
			if value != before[slot][n]+500 {
				t.Fatalf("slot%d XP=%v before=%v", slot, values, before[slot])
			}
		}
	}
	progress, err := s.ListQuestProgress(ctx, cid)
	if err != nil || len(progress) != 1 || progress[0].Definition.RawKind != 0x98b6 || progress[0].Values != [8]int32{} {
		t.Fatal(progress, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = openBackendStore(t, ctx, path, "")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	beforeRetry := missionQuestXP(t, s, cid)
	retry, applied, err := s.ApplyMissionQuestProgress(ctx, account, cid, "restoration-one")
	if err != nil || applied || !reflect.DeepEqual(result, retry) || !reflect.DeepEqual(beforeRetry, missionQuestXP(t, s, cid)) {
		t.Fatal("restart retry changed receipt or XP", applied, err)
	}
	// Another completed instance cannot award this step again, even if a
	// different runtime identity of the same step is reacquired.
	d, _ := investment.APIItemByRawKind(0x98b5)
	if _, err := s.GrantItem(ctx, GrantItemInput{OwnerAccountID: account, CharacterID: cid, RuntimeKeyHex: "60000019fe000001", RawBAPKind: int(d.RawKind), PublicHash: int64(d.Hash), Bucket: "quest", Container: "inventory"}); err != nil {
		t.Fatal(err)
	}
	completeQuestMission(t, s, account, cid, "restoration-two", "restoration")
	beforeRetry = missionQuestXP(t, s, cid)
	again, _, err := s.ApplyMissionQuestProgress(ctx, account, cid, "restoration-two")
	if err != nil || again.Outcome != "already-claimed" || !reflect.DeepEqual(beforeRetry, missionQuestXP(t, s, cid)) {
		t.Fatal(again, err)
	}
}

func TestMissionQuestRequiresBothSecretsObjectives(t *testing.T) {
	for _, order := range [][2]string{{"dark-within", "warmind"}, {"warmind", "dark-within"}} {
		t.Run(order[0]+"-first", func(t *testing.T) {
			ctx := context.Background()
			s, account, cid, _ := missionQuestStore(t)
			_, _, key, _ := rewardQuest(t, s, 0x98b7)
			initializeMissionQuest(t, s, cid, key, 0x98b7)
			for n, kind := range order {
				completeQuestMission(t, s, account, cid, kind, kind)
				before := missionQuestXP(t, s, cid)
				result, _, err := s.ApplyMissionQuestProgress(ctx, account, cid, kind)
				if err != nil {
					t.Fatal(err)
				}
				if n == 0 {
					want := [8]int32{1, 0}
					if kind == "warmind" {
						want = [8]int32{0, 1}
					}
					if result.Outcome != "objective-updated" || result.Progress.Values != want || result.Claim != nil || !reflect.DeepEqual(before, missionQuestXP(t, s, cid)) {
						t.Fatal(result)
					}
					// Retry cannot reset or double count this objective.
					if _, applied, err := s.ApplyMissionQuestProgress(ctx, account, cid, kind); err != nil || applied {
						t.Fatal(applied, err)
					}
				} else {
					if result.Outcome != "step-advanced" || result.XP != 500 || result.Progress.Values != [8]int32{1, 1} {
						t.Fatal(result)
					}
					next, err := s.ItemByRuntimeKey(ctx, result.Claim.SuccessorKey)
					if err != nil || next.RawBAPKind != 0x98b8 {
						t.Fatal(next, err)
					}
				}
			}
		})
	}
}

func TestMissionQuestBaselineAndNoOwnershipDecisions(t *testing.T) {
	ctx := context.Background()
	s, account, cid, _ := missionQuestStore(t)
	completeQuestMission(t, s, account, cid, "before-acquisition", "warmind")
	result, _, err := s.ApplyMissionQuestProgress(ctx, account, cid, "before-acquisition")
	if err != nil || result.Outcome != "quest-not-owned" {
		t.Fatal(result, err)
	}
	_, _, key, _ := rewardQuest(t, s, 0x98b7)
	if retry, applied, err := s.ApplyMissionQuestProgress(ctx, account, cid, "before-acquisition"); err != nil || applied || retry.Outcome != "quest-not-owned" {
		t.Fatal("old completion credited newly acquired quest", retry, err)
	}
	completeQuestMission(t, s, account, cid, "no-baseline", "warmind")
	if _, _, err := s.ApplyMissionQuestProgress(ctx, account, cid, "no-baseline"); !errors.Is(err, ErrMissionQuestBaseline) {
		t.Fatalf("expected typed baseline error, got%v", err)
	}
	initializeMissionQuest(t, s, cid, key, 0x98b7)
	result, applied, err := s.ApplyMissionQuestProgress(ctx, account, cid, "no-baseline")
	if err != nil || !applied || result.Progress.Values != [8]int32{0, 1} {
		t.Fatal(result, applied, err)
	}
}

func TestMissionQuestRejectsUncompletedAndForeignInstances(t *testing.T) {
	ctx := context.Background()
	s, account, cid, _ := missionQuestStore(t)
	state, _ := json.Marshal(map[string]string{"owner": account + "/" + cid, "activity": "restoration"})
	if err := s.CommitGameState(ctx, "incomplete", 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.ApplyMissionQuestProgress(ctx, account, cid, "incomplete"); err == nil {
		t.Fatal("unfinished mission advanced quest")
	}
	completeQuestMission(t, s, account, cid, "completed", "restoration")
	for _, identity := range [][2]string{{"foreign-account", cid}, {account, "foreign-character"}} {
		if _, _, err := s.ApplyMissionQuestProgress(ctx, identity[0], identity[1], "completed"); err == nil {
			t.Fatal("foreign identity accepted")
		}
	}
}

func TestMissionQuestImportedCompletionDoesNotAward(t *testing.T) {
	ctx := context.Background()
	s, account, cid, _ := missionQuestStore(t)
	_, _, key, _ := rewardQuest(t, s, 0x98b5)
	completeQuestMission(t, s, account, cid, "imported", "restoration")
	if _, err := s.db.ExecContext(ctx, `INSERT INTO imported_quest_history(character_id,public_hash,source_json) VALUES(?,?,?)`, cid, 447067225, `{"completed":true}`); err != nil {
		t.Fatal(err)
	}
	before := missionQuestXP(t, s, cid)
	result, _, err := s.ApplyMissionQuestProgress(ctx, account, cid, "imported")
	if err != nil || result.Outcome != "imported-complete" || !reflect.DeepEqual(before, missionQuestXP(t, s, cid)) {
		t.Fatal(result, err)
	}
	if _, err := s.ItemByRuntimeKey(ctx, key); err != nil {
		t.Fatal("rejected claim retired imported quest", err)
	}
}

func TestMissionQuestLateFailureRollsBackReplacementAndXP(t *testing.T) {
	ctx := context.Background()
	s, account, cid, _ := missionQuestStore(t)
	_, _, key, _ := rewardQuest(t, s, 0x98b5)
	initializeMissionQuest(t, s, cid, key, 0x98b5)
	completeQuestMission(t, s, account, cid, "overflow", "restoration")
	if _, err := s.db.ExecContext(ctx, `UPDATE reward_progressions SET value0=? WHERE character_id=? AND slot=5`, math.MaxInt32, cid); err != nil {
		t.Fatal(err)
	}
	before := missionQuestXP(t, s, cid)
	if _, _, err := s.ApplyMissionQuestProgress(ctx, account, cid, "overflow"); err == nil {
		t.Fatal("overflow accepted")
	}
	if !reflect.DeepEqual(before, missionQuestXP(t, s, cid)) {
		t.Fatal("earlier XP slot escaped rollback")
	}
	if _, err := s.ItemByRuntimeKey(ctx, key); err != nil {
		t.Fatal("retirement escaped rollback", err)
	}
	progress, err := s.ListQuestProgress(ctx, cid)
	if err != nil || len(progress) != 1 || progress[0].Values != [8]int32{} {
		t.Fatal("counters or successor escaped rollback", progress, err)
	}
	for _, table := range []string{"quest_reward_claims", "activity_awards"} {
		query := fmt.Sprintf("SELECT count(*) FROM %s WHERE character_id=?", table)
		if table == "activity_awards" {
			query += " AND event_id='mission-quest-progress'"
		}
		var count int
		if err := s.db.QueryRowContext(ctx, query, cid).Scan(&count); err != nil || count != 0 {
			t.Fatal("failed transaction left receipt", table, count, err)
		}
	}
}

func TestMissionQuestConcurrentRetriesAwardOnce(t *testing.T) {
	ctx := context.Background()
	s, account, cid, _ := missionQuestStore(t)
	rewardQuest(t, s, 0x98b5)
	completeQuestMission(t, s, account, cid, "concurrent", "restoration")
	before := missionQuestXP(t, s, cid)
	var workers sync.WaitGroup
	for range 4 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			if _, _, err := s.ApplyMissionQuestProgress(ctx, account, cid, "concurrent"); err != nil {
				t.Error(err)
			}
		}()
	}
	workers.Wait()
	for slot, values := range missionQuestXP(t, s, cid) {
		for n, value := range values {
			if value != before[slot][n]+500 {
				t.Fatal("concurrent retry duplicated XP", slot, values)
			}
		}
	}
	claims, err := s.ListQuestRewardClaims(ctx, cid)
	if err != nil || len(claims) != 1 {
		t.Fatal("concurrent retry duplicated claim", claims, err)
	}
}
