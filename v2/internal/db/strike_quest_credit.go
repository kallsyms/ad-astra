package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// StrikeQuestReceipt persists even an empty decision. A delivery retry cannot
// credit a quest acquired later or resurrect a retired quest instance.
type StrikeQuestReceipt struct {
	InstanceID          string             `json:"instance_id"`
	CommandID           string             `json:"command_id"`
	Credit              string             `json:"credit"`
	CharacterID         string             `json:"character_id"`
	RuntimeKeys         []string           `json:"runtime_keys"`
	RetiredKeys         []string           `json:"retired_keys,omitempty"`
	GrantedKeys         []string           `json:"granted_keys,omitempty"`
	Claims              []QuestRewardClaim `json:"claims,omitempty"`
	NativeValuesUpdated bool               `json:"native_values_updated,omitempty"`
}

func (s *Store) ApplyStrikeQuestCredit(ctx context.Context, account, character, instanceID string, command game.Command) (StrikeQuestReceipt, bool, error) {
	return retryReceipt(ctx, func(ctx context.Context) (StrikeQuestReceipt, bool, error) {
		return s.applyStrikeQuestCredit(ctx, account, character, instanceID, command)
	})
}

func (s *Store) applyStrikeQuestCredit(ctx context.Context, account, character, instanceID string, command game.Command) (StrikeQuestReceipt, bool, error) {
	fail := func(err error) (StrikeQuestReceipt, bool, error) { return StrikeQuestReceipt{}, false, err }
	policy, ok := investment.StrikeQuestCreditByName(command.Objective)
	if !ok || command.Type != "strike.quest.credit" || command.ID == "" || account == "" || character == "" || instanceID == "" || s.accountID != "" && s.accountID != account {
		return fail(fmt.Errorf("invalid strike quest credit"))
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback()
	var raw string
	if _, err = lockQuestCharacterTx(ctx, tx, account, character); err != nil {
		return fail(err)
	}
	if err = tx.QueryRowContext(ctx, `SELECT state_json FROM game_instances WHERE id=?`, instanceID).Scan(&raw); err != nil {
		return fail(err)
	}
	var snapshot game.Snapshot
	if err = json.Unmarshal([]byte(raw), &snapshot); err != nil {
		return fail(err)
	}
	participant, err := gameParticipantTx(ctx, tx, instanceID, snapshot.Owner, account, character, true)
	if err != nil {
		return fail(err)
	}
	if !participant || !policy.AllowsActivity(snapshot.Activity, snapshot.ActivityHash) {
		return fail(fmt.Errorf("strike quest activity mismatch"))
	}
	if policy.RequiresCompletion && snapshot.State["completed"] != true {
		return fail(fmt.Errorf("strike quest requires completed encounter state"))
	}
	// Script command IDs are unique within a game instance, not across runs.
	// Quest event receipts outlive that instance and need the same scope.
	eventID := fmt.Sprintf("strike-quest/%x", sha256.Sum256([]byte(instanceID+"\x00"+command.ID)))
	var receipt StrikeQuestReceipt
	err = tx.QueryRowContext(ctx, `SELECT receipt_json FROM activity_awards WHERE instance_id=? AND event_id=? AND character_id=?`, instanceID, eventID, character).Scan(&raw)
	if err == nil {
		if err = json.Unmarshal([]byte(raw), &receipt); err != nil {
			return fail(err)
		}
		if receipt.CommandID != command.ID || receipt.Credit != command.Objective || receipt.CharacterID != character || receipt.InstanceID != instanceID {
			return fail(fmt.Errorf("strike quest receipt identity mismatch"))
		}
		return receipt, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fail(err)
	}
	pending := false
	for _, candidate := range snapshot.Pending {
		pending = pending || candidate == command
	}
	if !pending {
		return fail(fmt.Errorf("strike quest requires a persisted outbox command"))
	}
	rows, err := tx.QueryContext(ctx, `SELECT i.runtime_key_hex FROM items i JOIN selected_item_references r ON r.runtime_key_hex=i.runtime_key_hex AND r.character_id=i.character_id AND r.raw_bap_kind=i.raw_bap_kind WHERE i.owner_account_id=? AND i.character_id=? AND i.bucket='quest' AND i.raw_bap_kind=? ORDER BY i.runtime_key_hex`, account, character, policy.RawKind)
	if err != nil {
		return fail(err)
	}
	receipt = StrikeQuestReceipt{InstanceID: instanceID, CommandID: command.ID, Credit: command.Objective, CharacterID: character, RuntimeKeys: []string{}}
	for rows.Next() {
		var key string
		if err = rows.Scan(&key); err != nil {
			break
		}
		receipt.RuntimeKeys = append(receipt.RuntimeKeys, key)
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		return fail(err)
	}
	definition, defined := investment.QuestByRawKind(policy.RawKind)
	if !defined {
		return fail(fmt.Errorf("strike quest definition unavailable"))
	}
	var changes []QuestObjectiveChange
	for _, hash := range policy.Objectives {
		found := false
		for _, objective := range definition.Objectives {
			if objective.Hash == hash {
				changes = append(changes, QuestObjectiveChange{Hash: hash, Value: objective.Target})
				found = true
				break
			}
		}
		if !found {
			return fail(fmt.Errorf("strike objective missing from quest definition"))
		}
	}
	for _, key := range receipt.RuntimeKeys {
		if _, _, err = s.applyQuestProgressTx(ctx, tx, QuestProgressMutation{CharacterID: character, RuntimeKeyHex: key, EventID: eventID, Mode: "set", Objectives: changes}); err != nil {
			return fail(err)
		}
		var claimed string
		err = tx.QueryRowContext(ctx, `SELECT receipt_json FROM quest_reward_claims WHERE character_id=? AND runtime_key_hex=?`, character, key).Scan(&claimed)
		if err == nil {
			var claim QuestRewardClaim
			if err = json.Unmarshal([]byte(claimed), &claim); err != nil {
				return fail(err)
			}
			receipt.Claims = append(receipt.Claims, claim)
			receipt.NativeValuesUpdated = receipt.NativeValuesUpdated || claim.NativeValuesUpdated
			for _, acquisition := range claim.Acquisitions {
				receipt.GrantedKeys = append(receipt.GrantedKeys, acquisition.RuntimeKeyHex)
			}
			receipt.RetiredKeys = append(receipt.RetiredKeys, claim.RetiredKeys...)
			receipt.GrantedKeys = append(receipt.GrantedKeys, claim.GrantedItems...)
			if claim.SuccessorKey != "" {
				receipt.GrantedKeys = append(receipt.GrantedKeys, claim.SuccessorKey)
			}
		} else if !errors.Is(err, sql.ErrNoRows) {
			return fail(err)
		}
	}
	encoded, err := json.Marshal(receipt)
	if err != nil {
		return fail(err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO activity_awards(instance_id,event_id,character_id,receipt_json) VALUES(?,?,?,?)`, instanceID, eventID, character, string(encoded)); err != nil {
		return fail(err)
	}
	if err = tx.Commit(); err != nil {
		return fail(err)
	}
	return receipt, true, nil
}
