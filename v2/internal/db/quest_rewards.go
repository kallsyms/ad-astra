package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const legendaryMarksHash = investment.LegendaryMarksHash
const legendaryMarksCap = investment.LegendaryMarksCap
const questGlimmerHash, questGlimmerCap = 3159615086, 25000

type QuestCurrencyCost struct {
	Hash     uint32 `json:"hash"`
	Quantity int    `json:"quantity"`
}

type QuestRewardClaim struct {
	CompletedProgress   QuestProgress             `json:"completed_progress"`
	CompletionRequest   string                    `json:"completion_request,omitempty"`
	CharacterID         string                    `json:"character_id"`
	RuntimeKeyHex       string                    `json:"runtime_key_hex"`
	StepHash            uint32                    `json:"step_hash"`
	ChoiceHash          uint32                    `json:"choice_hash,omitempty"`
	SuccessorKey        string                    `json:"successor_key,omitempty"`
	GrantedItems        []string                  `json:"granted_items,omitempty"`
	RetiredKeys         []string                  `json:"retired_keys,omitempty"`
	Marks               int                       `json:"marks,omitempty"`
	Glimmer             int                       `json:"glimmer,omitempty"`
	ClaimedAt           string                    `json:"claimed_at"`
	DefinitionVersion   string                    `json:"definition_version,omitempty"`
	Acquisitions        []QuestAcquisitionReceipt `json:"acquisitions,omitempty"`
	NativeValuesUpdated bool                      `json:"native_values_updated,omitempty"`
	ProgressRequests    map[string]string         `json:"progress_requests,omitempty"`
	CurrencyCosts       []QuestCurrencyCost       `json:"currency_costs,omitempty"`
	SubclassXP          *SubclassXPAward          `json:"subclass_xp,omitempty"`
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
	transition, known := investment.QuestStepTransitionByKind(kind)
	if !known {
		return QuestRewardClaim{}, false, fmt.Errorf("quest transition policy unavailable")
	}
	return claimQuestStepTx(ctx, tx, accountID, cid, key, transition, choice, vendorTurnIn)
}

func claimQuestStepTx(ctx context.Context, tx *transaction, accountID, cid, key string, transition investment.QuestStepTransition, choice uint32, vendorTurnIn bool) (QuestRewardClaim, bool, error) {
	fail := func(e error) (QuestRewardClaim, bool, error) { return QuestRewardClaim{}, false, e }
	kind := transition.RawKind
	if transition.DefinitionVersion == "" || vendorTurnIn && transition.Trigger != investment.QuestTransitionVendor ||
		!vendorTurnIn && transition.Trigger != investment.QuestTransitionAutomatic {
		return fail(fmt.Errorf("quest reward trigger mismatch"))
	}
	policy := investment.QuestRewardPolicy{RawKind: kind, StepHash: transition.StepHash, QuestHash: transition.QuestHash, VendorTurnIn: vendorTurnIn}
	if transition.Reward != nil {
		policy = *transition.Reward
		if policy.RawKind != kind || policy.StepHash != transition.StepHash || policy.QuestHash != transition.QuestHash || policy.VendorTurnIn != vendorTurnIn {
			return fail(fmt.Errorf("quest reward policy identity mismatch"))
		}
	}
	step, parent, declared := investment.QuestChainStepByKind(kind)
	if !declared || step.PublicHash != transition.StepHash || step.SuccessorHash != transition.SuccessorHash || parent != transition.QuestHash {
		return fail(fmt.Errorf("quest transition does not match its declared chain"))
	}
	character, e := lockQuestCharacterTx(ctx, tx, accountID, cid)
	if e != nil {
		return fail(e)
	}
	class := character.Class
	existing, found, e := loadJSONReceiptTx[QuestRewardClaim](
		ctx, tx,
		`SELECT receipt_json FROM quest_reward_claims WHERE character_id=? AND step_hash=?`,
		cid, policy.StepHash,
	)
	if e != nil {
		return fail(e)
	}
	if found {
		if existing.RuntimeKeyHex != key || existing.ChoiceHash != choice {
			return fail(fmt.Errorf("quest step already redeemed"))
		}
		return existing, false, nil
	}
	if err := requireUnambiguousQuestParentTx(ctx, tx, accountID, cid, transition.QuestHash); err != nil {
		return fail(err)
	}
	predicate, eligibilityErr := questEligibilityTx(ctx, tx, accountID, cid, character, transition.Eligibility, 0)
	if eligibilityErr != nil {
		return fail(eligibilityErr)
	}
	if !predicate.known || !predicate.matches {
		return fail(fmt.Errorf("quest transition prerequisites not met"))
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
	if e = validateQuestPolicyVersion(p, transition); e != nil {
		return fail(e)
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
	if policy.Cinematic != nil {
		// The earned quest claim authorizes its later cinematic reward. The
		// native film's prepared whole-write/retirement transaction delivers
		// the retained item decision; mission or film admission cannot do so.
		rewards = nil
	}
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
	retiredKeys := []string{key}
	var currencyCosts []QuestCurrencyCost
	for _, r := range rewards {
		d, ok := investment.APIItemByHash(r.Hash)
		if !ok || d.ClassType < 0 || d.ClassType > 3 || (d.ClassType != 3 && []string{"titan", "hunter", "warlock"}[d.ClassType] != class) {
			return fail(fmt.Errorf("quest reward class mismatch"))
		}
		for _, cost := range r.Costs {
			consumed, consumeErr := consumeQuestCostTx(ctx, tx, accountID, cid, cost)
			if consumeErr != nil {
				return fail(consumeErr)
			}
			retiredKeys = append(retiredKeys, consumed...)
			if definition, known := investment.APIItemByHash(cost.Hash); known && definition.TypeName == "Currency" {
				currencyCosts = append(currencyCosts, QuestCurrencyCost{Hash: cost.Hash, Quantity: cost.Quantity})
			}
		}
	}
	progressRequests, e := questProgressRequestsTx(ctx, tx, key)
	if e != nil {
		return fail(e)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	claim := QuestRewardClaim{CharacterID: cid, RuntimeKeyHex: key, StepHash: policy.StepHash, ChoiceHash: choice, ClaimedAt: now, CompletedProgress: p, RetiredKeys: retiredKeys, DefinitionVersion: transition.DefinitionVersion, ProgressRequests: progressRequests, CurrencyCosts: currencyCosts}
	if policy.Glimmer < 0 || policy.Glimmer > questGlimmerCap {
		return fail(fmt.Errorf("invalid quest Glimmer policy"))
	}
	if policy.Glimmer > 0 {
		claim.Glimmer, e = grantCappedAccountCurrencyTx(ctx, tx, accountID, questGlimmerHash, policy.Glimmer, questGlimmerCap)
		if e != nil {
			return fail(e)
		}
	}
	if policy.Marks > 0 {
		claim.Marks, e = grantCappedAccountCurrencyTx(ctx, tx, accountID, legendaryMarksHash, policy.Marks, legendaryMarksCap)
		if e != nil {
			return fail(e)
		}
	}
	// Remove before allocating the successor so a full quest inventory can still
	// advance. Transaction rollback restores the old step on any grant failure.
	if _, e = tx.ExecContext(ctx, `DELETE FROM items WHERE runtime_key_hex=?`, key); e != nil {
		return fail(e)
	}
	for _, r := range rewards {
		d, _ := investment.APIItemByHash(r.Hash)
		allocated, allocationErr := nextItemRuntimeKeyTx(ctx, tx)
		if allocationErr != nil {
			return fail(allocationErr)
		}
		rewardKey := fmt.Sprintf("%016x", allocated)
		if e = insertQuestRewardWithOverflowTx(ctx, tx, backpackGrant(d, accountID, cid, rewardKey, r.Quantity, r.ItemLevel), r.PostmasterOverflow, now); e != nil {
			return fail(e)
		}
		if e = applyQuestRewardTalentsTx(ctx, tx, rewardKey, r); e != nil {
			return fail(e)
		}
		claim.GrantedItems = append(claim.GrantedItems, rewardKey)
	}
	if step.SuccessorHash != 0 {
		next, ok := investment.APIItemByHash(step.SuccessorHash)
		if !ok {
			return fail(fmt.Errorf("inactive quest successor"))
		}
		nextStep, nextParent, known := investment.QuestChainStepByKind(next.RawKind)
		if !known || nextParent != parent || nextStep.PublicHash != step.SuccessorHash {
			return fail(fmt.Errorf("quest successor chain mismatch"))
		}
		claim.SuccessorKey, e = insertQuestStepTx(ctx, tx, accountID, cid, nextStep, parent, now)
		if e != nil {
			return fail(e)
		}
	}
	if e = completeQuestFlagsTx(ctx, tx, cid, transition.CompletionFlags); e != nil {
		return fail(e)
	}
	if e = applyQuestNativeFlagsTx(ctx, tx, accountID, cid, transition.NativeFlags); e != nil {
		return fail(e)
	}
	valuesUpdated, valuesErr := applyQuestNativeValuesTx(ctx, tx, cid, transition.NativeValues)
	e = valuesErr
	_, successorStageKnown := investment.QuestStageByKind(nextRawKind(step.SuccessorHash))
	baselineKnown, baselineErr := questNativeValuesKnownTx(ctx, tx, cid)
	if baselineErr != nil {
		return fail(baselineErr)
	}
	claim.NativeValuesUpdated = valuesUpdated || successorStageKnown && baselineKnown
	if e != nil {
		return fail(e)
	}
	if _, known := investment.OrbisQuestScalarByParentHash(parent); known {
		orbisValuesUpdated, err := applyROICampaignQuestStageTx(ctx, tx, cid, parent, step.SuccessorHash, step.SuccessorHash == 0)
		if err != nil {
			return fail(err)
		}
		claim.NativeValuesUpdated = claim.NativeValuesUpdated || orbisValuesUpdated
	}
	if e = saveJSONReceiptTx(ctx, tx, claim, `INSERT INTO quest_reward_claims(character_id,step_hash,runtime_key_hex,receipt_json) VALUES(?,?,?,?)`, cid, policy.StepHash, key); e != nil {
		return fail(e)
	}
	// Cross-parent grants must be named by the source policy. They run after
	// the completed-step receipt exists so their prerequisites see this completion.
	for _, id := range transition.Acquisitions {
		acquisition, known := investment.QuestAcquisitionByID(id)
		if !known || len(acquisition.VendorBindings) != 0 || acquisition.Reacquire != investment.QuestReacquireNever {
			return fail(fmt.Errorf("invalid trusted quest acquisition"))
		}
		receipt, _, err := acquireQuestTx(ctx, tx, accountID, cid, acquisition, "")
		if err != nil {
			return fail(err)
		}
		claim.Acquisitions = append(claim.Acquisitions, receipt)
		claim.NativeValuesUpdated = claim.NativeValuesUpdated || receipt.NativeValuesUpdated
	}
	if len(claim.Acquisitions) != 0 {
		if e = updateJSONReceiptTx(ctx, tx, claim, `UPDATE quest_reward_claims SET receipt_json=? WHERE character_id=? AND step_hash=?`, cid, claim.StepHash); e != nil {
			return fail(e)
		}
	}
	return claim, true, nil
}
func consumeQuestCostTx(ctx context.Context, tx *transaction, account, cid string, cost investment.QuestRewardItem) ([]string, error) {
	if cost.Quantity <= 0 {
		return nil, fmt.Errorf("invalid quest cost")
	}
	definition, known := investment.APIItemByHash(cost.Hash)
	if !known || cost.RawKind != 0 && definition.RawKind != cost.RawKind {
		return nil, fmt.Errorf("quest cost source identity mismatch")
	}
	if definition.TypeName == "Currency" {
		if cost.Quantity > definition.MaxStack {
			return nil, fmt.Errorf("invalid quest account currency cost")
		}
		changed, err := tx.ExecContext(ctx, `UPDATE account_currencies SET value=value-? WHERE account_id=? AND public_hash=? AND value>=?`, cost.Quantity, account, cost.Hash, cost.Quantity)
		if err != nil {
			return nil, err
		}
		count, err := changed.RowsAffected()
		if err != nil {
			return nil, err
		}
		if count != 1 {
			return nil, fmt.Errorf("insufficient quest account currency %d", cost.Hash)
		}
		return nil, nil
	}
	rows, e := tx.QueryContext(ctx, `SELECT runtime_key_hex,stack_count FROM items WHERE owner_account_id=? AND character_id=? AND public_hash=? AND container IN ('inventory','backpack') AND locked=0 AND stack_count>0 AND runtime_key_hex NOT IN (SELECT runtime_key_hex FROM activity_pending_rewards) ORDER BY runtime_key_hex`, account, cid, cost.Hash)
	if e != nil {
		return nil, e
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
			return nil, e
		}
		stacks = append(stacks, s)
		total += s.n
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return nil, e
	}
	if total < cost.Quantity {
		return nil, fmt.Errorf("insufficient quest cost %d", cost.Hash)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	remaining := cost.Quantity
	var retired []string
	mutated := false
	for _, s := range stacks {
		if remaining == 0 {
			break
		}
		n := min(s.n, remaining)
		remaining -= n
		if n == s.n {
			_, e = tx.ExecContext(ctx, `DELETE FROM items WHERE runtime_key_hex=?`, s.k)
			retired = append(retired, s.k)
		} else {
			_, e = tx.ExecContext(ctx, `UPDATE items SET stack_count=stack_count-?, updated_at=? WHERE runtime_key_hex=?`, n, now, s.k)
		}
		if e != nil {
			return nil, e
		}
		mutated = true
	}
	if mutated {
		if e = rebuildCharacterReferencesTx(ctx, tx, cid, now); e != nil {
			return nil, e
		}
	}
	return retired, nil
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
	return s.completeVendorQuestRewardAttempt(ctx, account, cid, vendor, event, action, sale)
}

func (s *Store) completeVendorQuestRewardAttempt(ctx context.Context, account, cid string, vendor, event, action, sale int) (QuestRewardClaim, bool, error) {
	if _, _, known := investment.QuestRewardByVendorEvent(vendor, event, action, sale); !known {
		return QuestRewardClaim{}, false, fmt.Errorf("unsupported quest vendor event")
	}
	result, applied, err := s.ApplyQuestVendorAction(ctx, account, cid, vendor, event, action, sale)
	if err != nil {
		return QuestRewardClaim{}, false, err
	}
	if result.Claim == nil {
		return QuestRewardClaim{}, false, fmt.Errorf("vendor action is not a quest step completion")
	}
	return *result.Claim, applied, nil
}

func nextRawKind(hash uint32) uint16 {
	if definition, known := investment.APIItemByHash(hash); known {
		return definition.RawKind
	}
	return 0
}

func questProgressRequestsTx(ctx context.Context, tx *transaction, key string) (map[string]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT event_id,request_json FROM quest_progress_events WHERE runtime_key_hex=?`, key)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var requests map[string]string
	for rows.Next() {
		var event, request string
		if err := rows.Scan(&event, &request); err != nil {
			return nil, err
		}
		if requests == nil {
			requests = map[string]string{}
		}
		requests[event] = request
	}
	return requests, rows.Err()
}

func applyQuestRewardTalentsTx(ctx context.Context, tx *transaction, key string, reward investment.QuestRewardItem) error {
	if reward.RequiredLevel == nil && reward.QualityLevel == nil {
		return nil
	}
	if reward.RequiredLevel != nil && (*reward.RequiredLevel < 0 || *reward.RequiredLevel > 40) || reward.QualityLevel != nil && (*reward.QualityLevel < 0 || *reward.QualityLevel > 32767) {
		return fmt.Errorf("invalid quest reward level or quality")
	}
	var raw string
	if err := tx.QueryRowContext(ctx, `SELECT state_json FROM item_talent_state WHERE item_id=?`, key).Scan(&raw); err != nil {
		return err
	}
	var state investment.TalentState
	if err := json.Unmarshal([]byte(raw), &state); err != nil {
		return err
	}
	if reward.RequiredLevel != nil {
		state.RequiredLevel = *reward.RequiredLevel
	}
	if reward.QualityLevel != nil {
		state.QualityLevel = *reward.QualityLevel
	}
	encoded, err := json.Marshal(state)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE item_talent_state SET state_json=? WHERE item_id=?`, string(encoded), key)
	return err
}
