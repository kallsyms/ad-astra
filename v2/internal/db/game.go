package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

func (s *Store) LoadGameState(ctx context.Context, id string) ([]byte, error) {
	var data []byte
	err := s.db.QueryRowContext(ctx, "SELECT state_json FROM game_instances WHERE id = ?", id).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return data, err
}
func (s *Store) CommitGameState(ctx context.Context, id string, revision uint64, state, event []byte, processedIDs ...string) error {
	return retryWrite(ctx, func(ctx context.Context) error {
		return s.commitGameStateAttempt(ctx, id, revision, state, event, processedIDs...)
	})
}

func (s *Store) commitGameStateAttempt(ctx context.Context, id string, revision uint64, state, event []byte, processedIDs ...string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	combat, err := questCombatRequestFromEvent(id, state, event)
	if err != nil {
		return err
	}
	if combat != nil {
		if _, err := lockQuestCharacterTx(ctx, tx, combat.AccountID, combat.CharacterID); err != nil {
			return err
		}
		if revision == 0 {
			return fmt.Errorf("quest combat requires an already admitted activity")
		}
		previous, err := questCombatInstanceTx(ctx, tx, *combat)
		if err != nil {
			return err
		}
		// A shared runtime retains the original host's scoped store. Only that
		// runtime may atomically commit an admitted guest's server-stamped fact;
		// ordinary private store APIs retain their account ownership fence.
		if s.accountID != "" && s.accountID != combat.AccountID {
			ownerAccount, _, _ := strings.Cut(previous.Owner, "/")
			if ownerAccount != s.accountID {
				return fmt.Errorf("quest combat source account ownership mismatch")
			}
		}
		var next struct {
			Activity string `json:"activity"`
			Hash     uint32 `json:"activity_hash"`
		}
		if err := json.Unmarshal(state, &next); err != nil {
			return err
		}
		if previous.Activity != next.Activity || previous.ActivityHash != next.Hash {
			return fmt.Errorf("quest combat cannot replace its admitted activity definition")
		}
	}
	var result sql.Result
	if revision == 0 {
		result, err = tx.ExecContext(ctx, "INSERT INTO game_instances(id,revision,state_json) VALUES(?,1,?) ON CONFLICT(id) DO NOTHING", id, string(state))
	} else {
		result, err = tx.ExecContext(ctx, "UPDATE game_instances SET revision = ?, state_json = ?, updated_at = ? WHERE id = ? AND revision = ?", revision+1, string(state), time.Now().UTC().Format(time.RFC3339Nano), id, revision)
	}
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("game instance revision conflict: %s", id)
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO game_events(instance_id,revision,event_json) VALUES(?,?,?)", id, revision+1, string(event)); err != nil {
		return err
	}
	// The first commit of a legacy snapshot migrates its full event history.
	// Keep each insert below 999 bind parameters, with three per receipt.
	const receiptsPerInsert = 256
	for batch := range slices.Chunk(processedIDs, receiptsPerInsert) {
		args := make([]any, 0, 3*len(batch))
		for _, eventID := range batch {
			args = append(args, id, eventID, revision+1)
		}
		values := "(?,?,?)" + strings.Repeat(",(?,?,?)", len(batch)-1)
		if _, err = tx.ExecContext(ctx, "INSERT INTO game_event_receipts(instance_id,event_id,revision) VALUES "+values+" ON CONFLICT(instance_id,event_id) DO NOTHING", args...); err != nil {
			return err
		}
	}
	if combat != nil {
		if _, _, err := applyQuestCombatFactTx(ctx, tx, *combat, true); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Limit the lookup to the caller's revision: a stale VM must still fail its
// compare-and-swap instead of treating another writer's event as its own.
func (s *Store) GameEventSeen(ctx context.Context, id, eventID string, revision uint64) (bool, error) {
	var found int
	err := s.db.QueryRowContext(ctx, `SELECT 1 FROM game_event_receipts WHERE instance_id=? AND event_id=? AND revision<=?`, id, eventID, revision).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
