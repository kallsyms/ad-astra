package db

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// ErrInventoryCapacity distinguishes a recoverable full bucket from malformed
// loot or database failures. Only the former may defer an earned decision.
var ErrInventoryCapacity = errors.New("inventory exceeds capacity")

const pendingStackAwardsSchema = `CREATE TABLE IF NOT EXISTS activity_pending_stack_awards (
 instance_id TEXT NOT NULL,
 event_id TEXT NOT NULL,
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 PRIMARY KEY(instance_id,event_id,character_id),
 FOREIGN KEY(instance_id,event_id,character_id) REFERENCES activity_awards(instance_id,event_id,character_id)
)`

func grantOrQueueStacksTx(ctx context.Context, tx *transaction, award ActivityAward, now string) (bool, error) {
	if !award.QueueStacksOnOverflow {
		return false, grantStacksTx(ctx, tx, award.AccountID, award.CharacterID, award.Stacks, now)
	}
	if _, err := tx.ExecContext(ctx, "SAVEPOINT activity_stack_delivery"); err != nil {
		return false, err
	}
	err := grantStacksTx(ctx, tx, award.AccountID, award.CharacterID, award.Stacks, now)
	if err != nil {
		if !errors.Is(err, ErrInventoryCapacity) {
			return false, err
		}
		if _, err = tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT activity_stack_delivery"); err != nil {
			return false, err
		}
		if _, err = tx.ExecContext(ctx, "RELEASE SAVEPOINT activity_stack_delivery"); err != nil {
			return false, err
		}
		return true, nil
	}
	_, err = tx.ExecContext(ctx, "RELEASE SAVEPOINT activity_stack_delivery")
	return false, err
}

// DeliverPendingStackAwards retries retained loot after inventory changes or
// login. Full buckets retain the original decision without blocking gameplay;
// no weekly claim is repeated and no fresh random decision is made. The same
// inventory grant/reference allocator used by immediate awards performs delivery.
func (s *Store) DeliverPendingStackAwards(ctx context.Context, characterID string) error {
	rows, err := s.db.QueryContext(ctx, `SELECT p.instance_id,p.event_id FROM activity_pending_stack_awards p
JOIN characters c ON c.id=p.character_id WHERE p.character_id=? AND (?='' OR c.account_id=?) ORDER BY p.instance_id,p.event_id`, characterID, s.accountID, s.accountID)
	if err != nil {
		return err
	}
	type identity struct{ instance, event string }
	var pending []identity
	for rows.Next() {
		var id identity
		if err = rows.Scan(&id.instance, &id.event); err != nil {
			rows.Close()
			return err
		}
		pending = append(pending, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, id := range pending {
		err = retryWrite(ctx, func(ctx context.Context) error {
			return s.deliverPendingStackAward(ctx, characterID, id.instance, id.event)
		})
		if err != nil && !errors.Is(err, ErrInventoryCapacity) {
			return err
		}
	}
	return nil
}

func (s *Store) deliverPendingStackAward(ctx context.Context, characterID, instanceID, eventID string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var owner string
	if err = tx.QueryRowContext(ctx, `SELECT account_id FROM characters WHERE id=? AND (?='' OR account_id=?)`, characterID, s.accountID, s.accountID).Scan(&owner); err != nil {
		return fmt.Errorf("pending award character ownership mismatch")
	}
	if _, err = lockQuestCharacterTx(ctx, tx, owner, characterID); err != nil {
		return fmt.Errorf("pending award character ownership mismatch")
	}
	var count int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM activity_pending_stack_awards WHERE instance_id=? AND event_id=? AND character_id=?`, instanceID, eventID, characterID).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		return nil
	}
	var raw string
	if err = tx.QueryRowContext(ctx, `SELECT receipt_json FROM activity_awards WHERE instance_id=? AND event_id=? AND character_id=?`, instanceID, eventID, characterID).Scan(&raw); err != nil {
		return err
	}
	var award ActivityAward
	if err = json.Unmarshal([]byte(raw), &award); err != nil {
		return err
	}
	if award.CharacterID != characterID || !award.QueueStacksOnOverflow || len(award.Stacks) == 0 {
		return fmt.Errorf("invalid pending stack award receipt")
	}
	if err = grantStacksTx(ctx, tx, award.AccountID, characterID, award.Stacks, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM activity_pending_stack_awards WHERE instance_id=? AND event_id=? AND character_id=?`, instanceID, eventID, characterID); err != nil {
		return err
	}
	return tx.Commit()
}
