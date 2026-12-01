package db

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

var ErrStrikeHoardKeyUnavailable = errors.New("strike Hoard requires an owned Skeleton Key")

const wretchedEyeHoardEvent = "strike-hoard/wretched-eye"

type StrikeHoardReceipt struct {
	ActivityAward
	KeyHash     uint32   `json:"key_hash"`
	RetiredKeys []string `json:"retired_keys,omitempty"`
	GrantedKeys []string `json:"granted_keys"`
}

// ClaimWretchedEyeHoard is called only after a qualified native collectible
// report. The completed mission receipt, key debit, item allocation and Hoard
// receipt are checked or committed under the same character transaction.
func (s *Store) ClaimWretchedEyeHoard(ctx context.Context, account, character, instanceID string) (StrikeHoardReceipt, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (StrikeHoardReceipt, bool, error) {
		return s.claimWretchedEyeHoardAttempt(ctx, account, character, instanceID)
	})
}

func (s *Store) claimWretchedEyeHoardAttempt(ctx context.Context, account, character, instanceID string) (StrikeHoardReceipt, bool, error) {
	fail := func(err error) (StrikeHoardReceipt, bool, error) { return StrikeHoardReceipt{}, false, err }
	if account == "" || character == "" || instanceID == "" || s.accountID != "" && s.accountID != account {
		return fail(fmt.Errorf("strike Hoard identity mismatch"))
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback()
	guardian, err := lockQuestCharacterTx(ctx, tx, account, character)
	if err != nil {
		return fail(err)
	}
	var raw string
	if err := tx.QueryRowContext(ctx, `SELECT state_json FROM game_instances WHERE id=?`, instanceID).Scan(&raw); err != nil {
		return fail(err)
	}
	var instance struct {
		Owner        string `json:"owner"`
		Activity     string `json:"activity"`
		ActivityHash uint32 `json:"activity_hash"`
		State        struct {
			Completed bool `json:"completed"`
		} `json:"state"`
	}
	if err := json.Unmarshal([]byte(raw), &instance); err != nil {
		return fail(err)
	}
	// This first implementation follows the existing encounter-chest award
	// owner's scope. It does not claim fireteam-wide Hoard reward sharing.
	if instance.Owner != account+"/"+character || instance.Activity != "wretched-eye" ||
		instance.ActivityHash != 3101766066 || !instance.State.Completed {
		return fail(fmt.Errorf("strike Hoard lacks the owned completed ordinary strike"))
	}
	prior, found, err := loadJSONReceiptTx[StrikeHoardReceipt](ctx, tx,
		`SELECT receipt_json FROM activity_awards WHERE instance_id=? AND event_id=? AND character_id=?`,
		instanceID, wretchedEyeHoardEvent, character)
	if err != nil {
		return fail(err)
	}
	if found {
		return prior, false, nil
	}
	completion, complete, err := loadJSONReceiptTx[ActivityAward](ctx, tx,
		`SELECT receipt_json FROM activity_awards WHERE instance_id=? AND event_id=? AND character_id=?`,
		instanceID, "mission-complete", character)
	if err != nil {
		return fail(err)
	}
	if !complete || completion.AccountID != account || completion.ActivityHash != instance.ActivityHash {
		return fail(fmt.Errorf("strike Hoard requires the committed mission award"))
	}
	var keys int
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(stack_count),0) FROM items WHERE owner_account_id=? AND character_id=? AND public_hash=? AND locked=0 AND stack_count>0 AND container IN ('backpack','inventory') AND runtime_key_hex NOT IN (SELECT runtime_key_hex FROM activity_pending_rewards)`,
		account, character, investment.ROISkeletonKeyHash).Scan(&keys); err != nil {
		return fail(err)
	}
	if keys == 0 {
		return fail(ErrStrikeHoardKeyUnavailable)
	}
	retired, err := consumeQuestCostTx(ctx, tx, account, character,
		investment.QuestRewardItem{Hash: investment.ROISkeletonKeyHash, Quantity: 1})
	if err != nil {
		return fail(err)
	}
	reward, err := investment.WretchedEyeHoardReward(instanceID, character, guardian.Class)
	if err != nil {
		return fail(err)
	}
	key, err := nextItemRuntimeKeyTx(ctx, tx)
	if err != nil {
		return fail(err)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	item := backpackGrant(reward, account, character, fmt.Sprintf("%016x", key), 1, guardian.Level)
	// A native level50/quality0 item is a bounded preservation recipe from the
	// installed public item sources. Retail adaptive Light/RNG is unrecovered.
	item.NativeCreation = &investment.ItemCreationParameters{ItemLevel: 50, RequiredLevel: 40}
	if err := insertItemTx(ctx, tx, item, now); err != nil {
		return fail(err)
	}
	receipt := StrikeHoardReceipt{ActivityAward: ActivityAward{
		InstanceID: instanceID, EventID: wretchedEyeHoardEvent, AccountID: account, CharacterID: character,
		ActivityHash: instance.ActivityHash, Items: []GrantItemInput{item},
	}, KeyHash: investment.ROISkeletonKeyHash, RetiredKeys: retired, GrantedKeys: []string{item.RuntimeKeyHex}}
	encoded, err := json.Marshal(receipt)
	if err != nil {
		return fail(err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO activity_awards(instance_id,event_id,character_id,receipt_json) VALUES(?,?,?,?)`,
		instanceID, wretchedEyeHoardEvent, character, string(encoded)); err != nil {
		return fail(err)
	}
	if err := tx.Commit(); err != nil {
		return fail(err)
	}
	return receipt, true, nil
}

func (s *Store) WretchedEyeHoardReceipt(ctx context.Context, instanceID, characterID string) (StrikeHoardReceipt, bool, error) {
	award, found, err := s.ActivityAwardReceipt(ctx, instanceID, wretchedEyeHoardEvent, characterID)
	if err != nil || !found {
		return StrikeHoardReceipt{}, false, err
	}
	var raw string
	if err := s.db.QueryRowContext(ctx, `SELECT receipt_json FROM activity_awards WHERE instance_id=? AND event_id=? AND character_id=?`,
		instanceID, wretchedEyeHoardEvent, award.CharacterID).Scan(&raw); err != nil {
		return StrikeHoardReceipt{}, false, err
	}
	var receipt StrikeHoardReceipt
	err = json.Unmarshal([]byte(raw), &receipt)
	return receipt, err == nil, err
}
