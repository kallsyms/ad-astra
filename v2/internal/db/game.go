package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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
func (s *Store) CommitGameState(ctx context.Context, id string, revision uint64, state, event []byte) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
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
	return tx.Commit()
}
