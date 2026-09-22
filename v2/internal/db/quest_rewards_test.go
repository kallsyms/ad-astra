package db

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func rewardQuest(t *testing.T, s *Store, kind uint16) (string, string, string, QuestProgressMutation) {
	t.Helper()
	ctx := context.Background()
	a, c, e := s.SelectedAccount(ctx)
	if e != nil {
		t.Fatal(e)
	}
	d, ok := investment.APIItemByRawKind(kind)
	if !ok {
		t.Fatal("definition")
	}
	key := fmt.Sprintf("60000019ee00%04x", kind)
	_, e = s.GrantItem(ctx, GrantItemInput{OwnerAccountID: a.ID, CharacterID: c.ID, RuntimeKeyHex: key, PublicHash: int64(d.Hash), RawBAPKind: int(kind), Name: d.Name, Bucket: "quest", Container: "inventory", StackCount: 1})
	if e != nil {
		t.Fatal(e)
	}
	q, ok := investment.QuestByRawKind(kind)
	if !ok {
		t.Fatalf("no objectives for %d", kind)
	}
	m := QuestProgressMutation{CharacterID: c.ID, RuntimeKeyHex: key, EventID: "complete", Mode: "set"}
	for _, o := range q.Objectives {
		m.Objectives = append(m.Objectives, QuestObjectiveChange{Hash: o.Hash, Value: o.Target})
	}
	return a.ID, c.ID, key, m
}
func TestQuestMarksAdvanceAtomicallyAndSurviveReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "quests.sqlite")
	s, e := openBackendStore(t, ctx, path, "tower-solo-gold")
	if e != nil {
		t.Fatal(e)
	}
	account, cid, key, m := rewardQuest(t, s, 38889)
	if _, e = s.db.ExecContext(ctx, `INSERT INTO account_currencies(account_id,public_hash,value) VALUES(?,?,190)`, account, legendaryMarksHash); e != nil {
		t.Fatal(e)
	}
	if p, ok, e := s.ApplyQuestProgress(ctx, m); e != nil || !ok || !p.ObjectivesComplete {
		t.Fatalf("complete %+v %v %v", p, ok, e)
	}
	claims, e := s.ListQuestRewardClaims(ctx, cid)
	if e != nil || len(claims) != 1 || claims[0].Marks != 10 || claims[0].SuccessorKey == "" {
		t.Fatalf("claims %+v %v", claims, e)
	}
	if _, e = s.ItemByRuntimeKey(ctx, key); e == nil {
		t.Fatal("retired step remains")
	}
	s.Close()
	s, e = openBackendStore(t, ctx, path, "")
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if _, applied, e := s.ApplyQuestProgress(ctx, m); e != nil || applied {
		t.Fatalf("retry %v %v", applied, e)
	}
	m.Objectives[0].Value = 0
	if _, _, e = s.ApplyQuestProgress(ctx, m); e == nil {
		t.Fatal("mutated retry accepted")
	}
	var balance int
	if e = s.db.QueryRowContext(ctx, `SELECT value FROM account_currencies WHERE account_id=? AND public_hash=?`, account, legendaryMarksHash).Scan(&balance); e != nil || balance != 200 {
		t.Fatalf("balance %d %v", balance, e)
	}
}
func TestQuestRewardsAllReportedSteps(t *testing.T) {
	for _, kind := range []uint16{38889, 39050, 39055, 39057, 39004, 39024, 39017, 38929, 38927, 38928, 39124, 39125, 39129, 39130, 39090, 38705} {
		t.Run(fmt.Sprint(kind), func(t *testing.T) {
			ctx := context.Background()
			s, e := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "q.sqlite"), "tower-solo-gold")
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			account, cid, key, m := rewardQuest(t, s, kind)
			policy, _ := investment.QuestRewardByKind(kind)
			if _, _, e = s.ClaimQuestReward(ctx, account, cid, key, kind, 0, policy.VendorTurnIn); e == nil {
				t.Fatal("incomplete quest accepted")
			}
			_, _, e = s.ApplyQuestProgress(ctx, m)
			if e != nil {
				t.Fatal(e)
			}
			if !policy.VendorTurnIn {
				claims, e := s.ListQuestRewardClaims(ctx, cid)
				if e != nil || len(claims) != 1 {
					t.Fatal(claims, e)
				}
				return
			}
			choice := uint32(0)
			for _, r := range policy.Choices {
				d, _ := investment.APIItemByHash(r.Hash)
				if d.ClassType != 0 && d.ClassType != 3 {
					continue
				}
				choice = r.Hash
				for n, cost := range r.Costs {
					d, _ := investment.APIItemByHash(cost.Hash)
					_, e = s.GrantItem(ctx, GrantItemInput{OwnerAccountID: account, CharacterID: cid, RuntimeKeyHex: fmt.Sprintf("600000199999%04x", n), RawBAPKind: int(d.RawKind), PublicHash: int64(d.Hash), Bucket: investment.BucketName(d.BucketHash), Container: "backpack", StackCount: cost.Quantity})
					if e != nil {
						t.Fatal(e)
					}
				}
				break
			}
			if _, _, e = s.ClaimQuestReward(ctx, "wrong-account", cid, key, kind, choice, true); e == nil {
				t.Fatal("foreign claim")
			}
			c, applied, e := s.ClaimQuestReward(ctx, account, cid, key, kind, choice, true)
			if e != nil || !applied || len(c.GrantedItems) == 0 {
				t.Fatalf("claim %+v %v %v", c, applied, e)
			}
			if _, applied, e = s.ClaimQuestReward(ctx, account, cid, key, kind, choice, true); e != nil || applied {
				t.Fatalf("retry %v %v", applied, e)
			}
		})
	}
}

func TestVendorQuestRequestsCompleteOnlyBoundStep(t *testing.T) {
	for _, entry := range []struct {
		kind                uint16
		vendor, event, sale int
	}{{38929, 9, 12, 143}, {38927, 30, 12, 45}, {38928, 10, 24, 127}, {39124, 39, 9, -1}, {39125, 38, 12, 19}, {39129, 39, 14, 16}, {39130, 38, 5, 18}, {39090, 30, 7, 16}, {38705, 21, 3, 95}} {
		t.Run(fmt.Sprint(entry.kind), func(t *testing.T) {
			ctx := context.Background()
			s, e := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "q.sqlite"), "tower-solo-gold")
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			account, cid, _, _ := rewardQuest(t, s, entry.kind)
			if _, _, e = s.CompleteVendorQuestReward(ctx, account, cid, entry.vendor, entry.event, 1, entry.sale); e == nil {
				t.Fatal("wrong action accepted")
			}
			if entry.kind == 38705 {
				policy, binding, _ := investment.QuestRewardByVendorEvent(entry.vendor, entry.event, 0, entry.sale)
				for _, r := range policy.Choices {
					if r.Hash == binding.ChoiceHash {
						for n, cost := range r.Costs {
							d, _ := investment.APIItemByHash(cost.Hash)
							_, e = s.GrantItem(ctx, GrantItemInput{OwnerAccountID: account, CharacterID: cid, RuntimeKeyHex: fmt.Sprintf("600000195555%04x", n), RawBAPKind: int(d.RawKind), PublicHash: int64(d.Hash), Bucket: investment.BucketName(d.BucketHash), Container: "backpack", StackCount: cost.Quantity})
							if e != nil {
								t.Fatal(e)
							}
						}
					}
				}
			}
			c, applied, e := s.CompleteVendorQuestReward(ctx, account, cid, entry.vendor, entry.event, 0, entry.sale)
			if e != nil || !applied || len(c.GrantedItems) == 0 {
				t.Fatalf("vendor %+v %v %v", c, applied, e)
			}
			if _, applied, e = s.CompleteVendorQuestReward(ctx, account, cid, entry.vendor, entry.event, 0, entry.sale); e != nil || applied {
				t.Fatal("vendor retry", applied, e)
			}
		})
	}
}

func TestVendorRewardFailureRollsBackInteractionAndCosts(t *testing.T) {
	ctx := context.Background()
	s, e := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "q.sqlite"), "tower-solo-gold")
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	account, cid, key, _ := rewardQuest(t, s, 38928)
	// Cayde offers all classes. A Titan cannot claim a Hunter cloak, even though
	// the native sale index exists and belongs to the correct quest event.
	if _, _, e = s.CompleteVendorQuestReward(ctx, account, cid, 10, 24, 0, 125); e == nil {
		t.Fatal("wrong class accepted")
	}
	progress, e := s.ListQuestProgress(ctx, cid)
	if e != nil || len(progress) != 0 {
		t.Fatal("failed interaction persisted", progress, e)
	}
	if _, e = s.ItemByRuntimeKey(ctx, key); e != nil {
		t.Fatal("failure consumed quest", e)
	}
	_, _, _, _ = rewardQuest(t, s, 38705)
	if _, _, e = s.CompleteVendorQuestReward(ctx, account, cid, 21, 3, 0, 95); e == nil {
		t.Fatal("free sword")
	}
	claims, _ := s.ListQuestRewardClaims(ctx, cid)
	if len(claims) != 0 {
		t.Fatal("failed reward claimed")
	}
}

func TestImportedCompletedQuestCannotMintReward(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "q.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	account, cid, key, _ := rewardQuest(t, s, 39090)
	policy, _ := investment.QuestRewardByKind(39090)
	if _, err = s.db.ExecContext(ctx, `INSERT INTO imported_quest_history(character_id,public_hash,source_json) VALUES(?,?,?)`, cid, policy.QuestHash, `{"completed":true}`); err != nil {
		t.Fatal(err)
	}
	if _, _, err = s.CompleteVendorQuestReward(ctx, account, cid, 30, 7, 0, 16); err == nil {
		t.Fatal("imported completion granted again")
	}
	if _, err = s.ItemByRuntimeKey(ctx, key); err != nil {
		t.Fatal("failed claim removed the quest", err)
	}
	claims, err := s.ListQuestRewardClaims(ctx, cid)
	if err != nil || len(claims) != 0 {
		t.Fatal(claims, err)
	}
}

func TestQuestSuccessorCollisionRollsBackCompletion(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "collision.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	account, cid, original, mutation := rewardQuest(t, s, 38889)
	policy, _ := investment.QuestRewardByKind(38889)
	key := questRewardKey(cid, policy.StepHash, "successor")
	material, err := s.GrantItem(ctx, GrantItemInput{OwnerAccountID: account, CharacterID: cid, RuntimeKeyHex: key, PublicHash: 1738186005, RawBAPKind: 33640, Bucket: "material", Container: "backpack", StackCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, applied, err := s.ApplyQuestProgress(ctx, mutation); err == nil || applied {
		t.Fatalf("collision accepted: applied=%v err=%v", applied, err)
	}
	after, err := s.ItemByRuntimeKey(ctx, key)
	if err != nil || after.RawBAPKind != material.RawBAPKind || after.Bucket != material.Bucket {
		t.Fatalf("occupied item changed: %+v %v", after, err)
	}
	if _, err := s.ItemByRuntimeKey(ctx, original); err != nil {
		t.Fatalf("original quest lost: %v", err)
	}
	claims, err := s.ListQuestRewardClaims(ctx, cid)
	if err != nil || len(claims) != 0 {
		t.Fatalf("failed completion retained receipt: %+v %v", claims, err)
	}
}
