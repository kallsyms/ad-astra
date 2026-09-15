package db

import (
	"context"
	"encoding/json"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Earlier game-created characters did not persist an initial history at all.
// Backfill only that missing baseline; never reset existing/imported progress.
func (s *Store) initializeMissingCharacterHistory(ctx context.Context) error {
	chars, err := s.ListCharacters(ctx)
	if err != nil {
		return err
	}
	for _, c := range chars {
		var p map[string]any
		if err = json.Unmarshal([]byte(c.ProgressionJSON), &p); err != nil {
			return err
		}
		if p["created_by"] != "bap-0x01f5" || p["native_history"] != nil {
			continue
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		err = func() error {
			defer tx.Rollback()
			if _, err := tx.ExecContext(ctx, `UPDATE characters SET progression_json=progression_json WHERE id=?`, c.ID); err != nil {
				return err
			}
			var raw string
			if err := tx.QueryRowContext(ctx, `SELECT progression_json FROM characters WHERE id=?`, c.ID).Scan(&raw); err != nil {
				return err
			}
			p = nil
			if err := json.Unmarshal([]byte(raw), &p); err != nil {
				return err
			}
			if p["created_by"] != "bap-0x01f5" || p["native_history"] != nil {
				return tx.Commit()
			}
			history := investment.NewCharacterHistory()
			if p["guardian_intro"] != true {
				history[investment.HistoryInitialRestoration] = investment.HistoryFalse
			}
			p["native_history"] = history
			b, err := json.Marshal(p)
			if err != nil {
				return err
			}
			if _, err = tx.ExecContext(ctx, `UPDATE characters SET progression_json=? WHERE id=?`, string(b), c.ID); err != nil {
				return err
			}
			return tx.Commit()
		}()
		if err != nil {
			return err
		}
	}
	return nil
}
