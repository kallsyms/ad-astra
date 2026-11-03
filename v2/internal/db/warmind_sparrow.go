package db

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// GrantWarmindSparrow records the witnessed vehicle-grid objective atomically.
// The character-level receipt survives replay and dismantling. Existing vehicle
// ownership/equipment is preserved; a first vehicle is equipped only if empty.
func (s *Store) GrantWarmindSparrow(ctx context.Context, instanceID, accountID, characterID string) (bool, error) {
	return retryValue(ctx, func(ctx context.Context) (bool, error) {
		return s.grantWarmindSparrowAttempt(ctx, instanceID, accountID, characterID)
	})
}

func (s *Store) grantWarmindSparrowAttempt(ctx context.Context, instanceID, accountID, characterID string) (bool, error) {
	if s.accountID != "" && s.accountID != accountID {
		return false, fmt.Errorf("sparrow account scope mismatch")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE characters SET updated_at=updated_at WHERE id=? AND account_id=?`, characterID, accountID)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		return false, fmt.Errorf("sparrow character ownership mismatch")
	}
	var encoded string
	if err = tx.QueryRowContext(ctx, `SELECT state_json FROM game_instances WHERE id=?`, instanceID).Scan(&encoded); err != nil {
		return false, err
	}
	var instance struct {
		Owner    string `json:"owner"`
		Activity string `json:"activity"`
	}
	if err = json.Unmarshal([]byte(encoded), &instance); err != nil || instance.Activity != "warmind" {
		return false, fmt.Errorf("sparrow requires owned Warmind instance")
	}
	participant, err := gameParticipantTx(ctx, tx, instanceID, instance.Owner, accountID, characterID, true)
	if err != nil {
		return false, err
	}
	if !participant {
		return false, fmt.Errorf("sparrow requires owned Warmind instance")
	}
	var raw string
	if err = tx.QueryRowContext(ctx, `SELECT progression_json FROM characters WHERE id=?`, characterID).Scan(&raw); err != nil {
		return false, err
	}
	var profile map[string]json.RawMessage
	if err = json.Unmarshal([]byte(raw), &profile); err != nil {
		return false, err
	}
	if profile == nil {
		profile = make(map[string]json.RawMessage)
	}
	var complete bool
	if value := profile["warmind_sparrow_granted"]; len(value) > 0 {
		if err = json.Unmarshal(value, &complete); err != nil {
			return false, err
		}
	}
	if complete {
		return false, nil
	}
	def, ok := investment.APIItemByHash(investment.WarmindSparrowItemHash)
	if !ok {
		return false, fmt.Errorf("sparrow definition unavailable")
	}
	bucket := investment.BucketName(def.BucketHash)
	var owned, equipped int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM items WHERE character_id=? AND bucket=?`, characterID, bucket).Scan(&owned); err != nil {
		return false, err
	}
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM character_equipment WHERE character_id=? AND bucket=?`, characterID, bucket).Scan(&equipped); err != nil {
		return false, err
	}
	history, err := investment.WarmindSparrowLinkHistory()
	if err != nil {
		return false, err
	}
	receipt := ActivityAward{InstanceID: instanceID, EventID: "sparrow-link", AccountID: accountID, CharacterID: characterID, CompletedHistory: history}
	if owned == 0 {
		hash := sha256.Sum256([]byte(accountID + "/" + characterID + "/warmind-sparrow"))
		key := fmt.Sprintf("%016x", binary.BigEndian.Uint64(hash[:8])&0x0fffffffffffffff|0x6000000000000000)
		item := GrantItemInput{OwnerAccountID: accountID, CharacterID: characterID, RuntimeKeyHex: key, PublicHash: int64(def.Hash), RawBAPKind: int(def.RawKind), Name: def.Name, Bucket: bucket, Container: "backpack", StackCount: 1}
		if equipped == 0 {
			item.Container = "equipped"
		}
		now := time.Now().UTC().Format(time.RFC3339Nano)
		if err = grantItemTx(ctx, tx, item, now); err != nil {
			return false, err
		}
		if equipped == 0 {
			if _, err = tx.ExecContext(ctx, `INSERT INTO character_equipment(character_id,bucket,item_id,created_at,updated_at) VALUES(?,?,?,?,?)`, characterID, bucket, key, now, now); err != nil {
				return false, err
			}
		}
		if err = rebuildCharacterReferencesTx(ctx, tx, characterID, now); err != nil {
			return false, err
		}
		receipt.Items = []GrantItemInput{item}
	}
	// Preserve bucket discovery and any other fields updated by the grant.
	if err := tx.QueryRowContext(ctx, `SELECT progression_json FROM characters WHERE id=?`, characterID).Scan(&raw); err != nil {
		return false, err
	}
	if err := json.Unmarshal([]byte(raw), &profile); err != nil {
		return false, err
	}
	profile["warmind_sparrow_granted"] = json.RawMessage(`true`)
	data, err := json.Marshal(profile)
	if err != nil {
		return false, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE characters SET progression_json=? WHERE id=?`, string(data), characterID); err != nil {
		return false, err
	}
	if err = completeNativeHistoryTx(ctx, tx, characterID, receipt.CompletedHistory); err != nil {
		return false, err
	}
	data, err = json.Marshal(receipt)
	if err != nil {
		return false, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO activity_awards(instance_id,event_id,character_id,receipt_json) VALUES(?,?,?,?)`, instanceID, receipt.EventID, characterID, string(data)); err != nil {
		return false, err
	}
	return true, tx.Commit()
}
