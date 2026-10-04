package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const legendaryMarksHash = 2534352370
const legendaryMarksCap = 200

type QuestRewardClaim struct {
	CompletedProgress QuestProgress `json:"completed_progress"`
	CompletionRequest string        `json:"completion_request,omitempty"`
	CharacterID       string        `json:"character_id"`
	RuntimeKeyHex     string        `json:"runtime_key_hex"`
	StepHash          uint32        `json:"step_hash"`
	ChoiceHash        uint32        `json:"choice_hash,omitempty"`
	SuccessorKey      string        `json:"successor_key,omitempty"`
	GrantedItems      []string      `json:"granted_items,omitempty"`
	Marks             int           `json:"marks,omitempty"`
	ClaimedAt         string        `json:"claimed_at"`
}

// ClaimQuestReward is called only after a validated gameplay/turn-in event.
// The inventory must own the exact step and its persisted objectives must be
// complete. Rewards, successor, costs and the once-per-character receipt commit
// together. Reacquiring a quest cannot farm its one-time rewards.
func (s *Store) ClaimQuestReward(ctx context.Context, accountID, characterID, key string, kind uint16, choice uint32, vendorTurnIn bool) (QuestRewardClaim, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (QuestRewardClaim, bool, error) {
		return s.claimQuestRewardAttempt(ctx, accountID, characterID, key, kind, choice, vendorTurnIn)
	})
}

func (s *Store) claimQuestRewardAttempt(ctx context.Context, accountID, characterID, key string, kind uint16, choice uint32, vendorTurnIn bool) (QuestRewardClaim, bool, error) {
	fail := func(e error) (QuestRewardClaim, bool, error) { return QuestRewardClaim{}, false, e }
	if s.accountID != "" && s.accountID != accountID {
		return fail(fmt.Errorf("quest account ownership mismatch"))
	}
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return fail(e)
	}
	defer tx.Rollback()
	claim, applied, e := claimQuestRewardTx(ctx, tx, accountID, characterID, key, kind, choice, vendorTurnIn)
	if e != nil {
		return fail(e)
	}
	if e = tx.Commit(); e != nil {
		return fail(e)
	}
	return claim, applied, nil
}

func claimQuestRewardTx(ctx context.Context, tx *transaction, accountID, cid, key string, kind uint16, choice uint32, vendorTurnIn bool) (QuestRewardClaim, bool, error) {
	fail := func(e error) (QuestRewardClaim, bool, error) { return QuestRewardClaim{}, false, e }
	policy, ok := investment.QuestRewardByKind(kind)
	if !ok || policy.VendorTurnIn != vendorTurnIn {
		return fail(fmt.Errorf("quest reward trigger mismatch"))
	}
	var owner, class string
	if e := tx.QueryRowContext(ctx, `SELECT account_id,class FROM characters WHERE id=?`, cid).Scan(&owner, &class); e != nil || owner != accountID {
		return fail(fmt.Errorf("quest character ownership mismatch"))
	}
	var data string
	e := tx.QueryRowContext(ctx, `SELECT receipt_json FROM quest_reward_claims WHERE character_id=? AND step_hash=?`, cid, policy.StepHash).Scan(&data)
	if e == nil {
		var c QuestRewardClaim
		if e = json.Unmarshal([]byte(data), &c); e != nil {
			return fail(e)
		}
		if c.RuntimeKeyHex != key || c.ChoiceHash != choice {
			return fail(fmt.Errorf("quest step already redeemed"))
		}
		return c, false, nil
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return fail(e)
	}
	var storedKind int
	var hash uint32
	if e = tx.QueryRowContext(ctx, `SELECT i.raw_bap_kind,i.public_hash FROM items i JOIN selected_item_references r ON r.runtime_key_hex=i.runtime_key_hex AND r.character_id=i.character_id AND r.raw_bap_kind=i.raw_bap_kind WHERE i.runtime_key_hex=? AND i.character_id=? AND i.owner_account_id=? AND i.bucket='quest'`, key, cid, accountID).Scan(&storedKind, &hash); e != nil || storedKind != int(kind) || (hash != 0 && hash != policy.StepHash) {
		return fail(fmt.Errorf("active owned quest step required"))
	}
	p, e := scanQuestProgress(tx.QueryRowContext(ctx, `SELECT `+questProgressColumns+` FROM quest_progress WHERE character_id=? AND runtime_key_hex=?`, cid, key))
	definition, known := investment.QuestByRawKind(kind)
	if e != nil || !known || !p.ObjectivesComplete || p.Definition.RawKind != kind || p.Definition.PublicHash != policy.StepHash {
		return fail(fmt.Errorf("quest objectives not complete"))
	}
	if len(definition.Objectives) != len(p.Definition.Objectives) {
		return fail(fmt.Errorf("quest definition mismatch"))
	}
	for i, o := range definition.Objectives {
		if o != p.Definition.Objectives[i] {
			return fail(fmt.Errorf("quest definition mismatch"))
		}
	}
	// Imported completion history is authoritative: don't mint old campaign
	// rewards simply because a stale imported step is still in inventory.
	var imported string
	e = tx.QueryRowContext(ctx, `SELECT source_json FROM imported_quest_history WHERE character_id=? AND public_hash=?`, cid, policy.QuestHash).Scan(&imported)
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		return fail(e)
	}
	if e == nil {
		var history struct {
			Completed bool `json:"completed"`
		}
		if e = json.Unmarshal([]byte(imported), &history); e != nil {
			return fail(e)
		}
		if history.Completed {
			return fail(fmt.Errorf("quest already completed before import"))
		}
	}
	rewards := append([]investment.QuestRewardItem{}, policy.Items...)
	if len(policy.Choices) > 0 {
		found := false
		for _, r := range policy.Choices {
			if r.Hash == choice {
				rewards = append(rewards, r)
				found = true
				break
			}
		}
		if !found {
			return fail(fmt.Errorf("a listed quest reward choice is required"))
		}
	} else if choice != 0 {
		return fail(fmt.Errorf("quest has no reward choice"))
	}
	for _, r := range rewards {
		d, ok := investment.APIItemByHash(r.Hash)
		if !ok || d.ClassType < 0 || d.ClassType > 3 || (d.ClassType != 3 && []string{"titan", "hunter", "warlock"}[d.ClassType] != class) {
			return fail(fmt.Errorf("quest reward class mismatch"))
		}
		for _, cost := range r.Costs {
			if e = consumeQuestCostTx(ctx, tx, accountID, cid, cost); e != nil {
				return fail(e)
			}
		}
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	claim := QuestRewardClaim{CharacterID: cid, RuntimeKeyHex: key, StepHash: policy.StepHash, ChoiceHash: choice, ClaimedAt: now, CompletedProgress: p}
	if policy.Marks > 0 {
		var before int
		e = tx.QueryRowContext(ctx, `SELECT value FROM account_currencies WHERE account_id=? AND public_hash=?`, accountID, legendaryMarksHash).Scan(&before)
		if e != nil && !errors.Is(e, sql.ErrNoRows) {
			return fail(e)
		}
		after := min(legendaryMarksCap, before+policy.Marks)
		claim.Marks = max(0, after-before)
		if _, e = tx.ExecContext(ctx, `INSERT INTO account_currencies(account_id,public_hash,value) VALUES(?,?,?) ON CONFLICT(account_id,public_hash) DO UPDATE SET value=excluded.value`, accountID, legendaryMarksHash, before+claim.Marks); e != nil {
			return fail(e)
		}
	}
	// Remove before allocating the successor so a full quest inventory can still
	// advance. Transaction rollback restores the old step on any grant failure.
	if _, e = tx.ExecContext(ctx, `DELETE FROM items WHERE runtime_key_hex=?`, key); e != nil {
		return fail(e)
	}
	for n, r := range rewards {
		d, _ := investment.APIItemByHash(r.Hash)
		rewardKey := questRewardKey(cid, policy.StepHash, fmt.Sprintf("reward/%d", n))
		if e = insertItemTx(ctx, tx, GrantItemInput{OwnerAccountID: accountID, CharacterID: cid, RuntimeKeyHex: rewardKey, RawBAPKind: int(d.RawKind), PublicHash: int64(d.Hash), Name: d.Name, Bucket: investment.BucketName(d.BucketHash), Container: "backpack", StackCount: r.Quantity, PowerLevel: r.ItemLevel}, now); e != nil {
			return fail(e)
		}
		claim.GrantedItems = append(claim.GrantedItems, rewardKey)
	}
	step, _, ok := investment.QuestChainStepByKind(kind)
	if !ok {
		return fail(fmt.Errorf("quest successor definition missing"))
	}
	if step.SuccessorHash != 0 {
		next, ok := investment.APIItemByHash(step.SuccessorHash)
		if !ok {
			return fail(fmt.Errorf("inactive quest successor"))
		}
		claim.SuccessorKey = questRewardKey(cid, policy.StepHash, "successor")
		if e = insertItemTx(ctx, tx, GrantItemInput{OwnerAccountID: accountID, CharacterID: cid, RuntimeKeyHex: claim.SuccessorKey, RawBAPKind: int(next.RawKind), PublicHash: int64(next.Hash), Name: next.Name, Bucket: "quest", Container: "inventory", StackCount: 1}, now); e != nil {
			return fail(e)
		}
		if q, ok := investment.QuestByRawKind(next.RawKind); ok {
			defs, _ := json.Marshal(q)
			values, _ := json.Marshal([8]int32{})
			if _, e = tx.ExecContext(ctx, `INSERT INTO quest_progress(character_id,runtime_key_hex,definition_json,values_json,revision,updated_at) VALUES(?,?,?,?,1,?)`, cid, claim.SuccessorKey, string(defs), string(values), now); e != nil {
				return fail(e)
			}
		}
	}
	encoded, _ := json.Marshal(claim)
	if _, e = tx.ExecContext(ctx, `INSERT INTO quest_reward_claims(character_id,step_hash,runtime_key_hex,receipt_json) VALUES(?,?,?,?)`, cid, policy.StepHash, key, string(encoded)); e != nil {
		return fail(e)
	}
	return claim, true, nil
}
func questRewardKey(cid string, step uint32, purpose string) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("quest/%s/%d/%s", cid, step, purpose)))
	h[0] = (h[0] & 15) | 0x60
	return fmt.Sprintf("%x", h[:8])
}
func consumeQuestCostTx(ctx context.Context, tx *transaction, account, cid string, cost investment.QuestRewardItem) error {
	if cost.Quantity <= 0 {
		return fmt.Errorf("invalid quest cost")
	}
	rows, e := tx.QueryContext(ctx, `SELECT runtime_key_hex,stack_count FROM items WHERE owner_account_id=? AND character_id=? AND public_hash=? AND container IN ('inventory','backpack') ORDER BY runtime_key_hex`, account, cid, cost.Hash)
	if e != nil {
		return e
	}
	type stack struct {
		k string
		n int
	}
	var stacks []stack
	total := 0
	for rows.Next() {
		var s stack
		if e = rows.Scan(&s.k, &s.n); e != nil {
			rows.Close()
			return e
		}
		stacks = append(stacks, s)
		total += s.n
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return e
	}
	if total < cost.Quantity {
		return fmt.Errorf("insufficient quest cost %d", cost.Hash)
	}
	remaining := cost.Quantity
	for _, s := range stacks {
		if remaining == 0 {
			break
		}
		n := min(s.n, remaining)
		remaining -= n
		if n == s.n {
			_, e = tx.ExecContext(ctx, `DELETE FROM items WHERE runtime_key_hex=?`, s.k)
		} else {
			_, e = tx.ExecContext(ctx, `UPDATE items SET stack_count=stack_count-? WHERE runtime_key_hex=?`, n, s.k)
		}
		if e != nil {
			return e
		}
	}
	return nil
}

func (s *Store) ListQuestRewardClaims(ctx context.Context, cid string) ([]QuestRewardClaim, error) {
	rows, e := s.db.QueryContext(ctx, `SELECT receipt_json FROM quest_reward_claims WHERE character_id=? AND (?='' OR character_id IN (SELECT id FROM characters WHERE account_id=?)) ORDER BY step_hash`, cid, s.accountID, s.accountID)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []QuestRewardClaim
	for rows.Next() {
		var data string
		var c QuestRewardClaim
		if e = rows.Scan(&data); e != nil {
			return nil, e
		}
		if e = json.Unmarshal([]byte(data), &c); e != nil {
			return nil, e
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CompleteVendorQuestReward accepts only package-bound event/action/sale tuples.
// Talking to the named vendor IS the final objective; it is completed here,
// atomically with its reward, rather than trusting a client-supplied counter.
func (s *Store) CompleteVendorQuestReward(ctx context.Context, account, cid string, vendor, event, action, sale int) (QuestRewardClaim, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (QuestRewardClaim, bool, error) {
		return s.completeVendorQuestRewardAttempt(ctx, account, cid, vendor, event, action, sale)
	})
}

func (s *Store) completeVendorQuestRewardAttempt(ctx context.Context, account, cid string, vendor, event, action, sale int) (QuestRewardClaim, bool, error) {
	fail := func(e error) (QuestRewardClaim, bool, error) { return QuestRewardClaim{}, false, e }
	policy, binding, ok := investment.QuestRewardByVendorEvent(vendor, event, action, sale)
	if !ok || (s.accountID != "" && s.accountID != account) {
		return fail(fmt.Errorf("unsupported quest vendor event"))
	}
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return fail(e)
	}
	defer tx.Rollback()
	var owner string
	if e = tx.QueryRowContext(ctx, `SELECT account_id FROM characters WHERE id=?`, cid).Scan(&owner); e != nil || owner != account {
		return fail(fmt.Errorf("quest character ownership mismatch"))
	}
	var data string
	e = tx.QueryRowContext(ctx, `SELECT receipt_json FROM quest_reward_claims WHERE character_id=? AND step_hash=?`, cid, policy.StepHash).Scan(&data)
	if e == nil {
		var c QuestRewardClaim
		if e = json.Unmarshal([]byte(data), &c); e != nil {
			return fail(e)
		}
		if c.ChoiceHash != binding.ChoiceHash {
			return fail(fmt.Errorf("quest already redeemed with another choice"))
		}
		return c, false, nil
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return fail(e)
	}
	rows, e := tx.QueryContext(ctx, `SELECT runtime_key_hex FROM items WHERE character_id=? AND owner_account_id=? AND raw_bap_kind=? AND bucket='quest'`, cid, account, policy.RawKind)
	if e != nil {
		return fail(e)
	}
	var keys []string
	for rows.Next() {
		var k string
		if e = rows.Scan(&k); e != nil {
			rows.Close()
			return fail(e)
		}
		keys = append(keys, k)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return fail(e)
	}
	if len(keys) != 1 {
		return fail(fmt.Errorf("one active vendor quest step required"))
	}
	q, ok := investment.QuestByRawKind(policy.RawKind)
	if !ok || len(q.Objectives) != 1 || q.Objectives[0].Target != 1 {
		return fail(fmt.Errorf("unsupported vendor objective"))
	}
	var values [8]int32
	values[0] = 1
	defs, _ := json.Marshal(q)
	counters, _ := json.Marshal(values)
	if _, e = tx.ExecContext(ctx, `INSERT INTO quest_progress(character_id,runtime_key_hex,definition_json,values_json,revision,updated_at) VALUES(?,?,?,?,1,?) ON CONFLICT(runtime_key_hex) DO UPDATE SET values_json=excluded.values_json,revision=quest_progress.revision+1,updated_at=excluded.updated_at`, cid, keys[0], string(defs), string(counters), time.Now().UTC().Format(time.RFC3339Nano)); e != nil {
		return fail(e)
	}
	c, applied, e := claimQuestRewardTx(ctx, tx, account, cid, keys[0], policy.RawKind, binding.ChoiceHash, true)
	if e != nil {
		return fail(e)
	}
	if flag, ok := investment.DefinitionByRuntimeID(binding.CompletionFlag); ok {
		if e = completeNativeHistoryTx(ctx, tx, cid, []int{flag.SourceSlot}); e != nil {
			return fail(e)
		}
	}
	if e = tx.Commit(); e != nil {
		return fail(e)
	}
	return c, applied, nil
}
