package db

import (
	"context"
	"encoding/json"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Earlier game-created characters did not persist an initial history at all.
// Backfill only that missing baseline; never reset existing/imported progress.

func initializeMissingCharacterHistoryTx(ctx context.Context, tx *transaction) error {
	chars, err := legacyCharactersTx(ctx, tx)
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
		history := investment.NewCharacterHistory()
		if p["guardian_intro"] != true {
			history[investment.HistoryInitialRestoration] = investment.HistoryFalse
		}
		p["native_history"] = history
		encoded, err := json.Marshal(p)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE characters SET progression_json=? WHERE id=?`, string(encoded), c.ID); err != nil {
			return err
		}
	}
	return nil
}

// Snapshot repair inputs through the migration transaction, never through the
// Store's pool (which would deadlock SQLite's single connection).
func legacyCharactersTx(ctx context.Context, tx *transaction) ([]Character, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id,account_id,appearance_json,progression_json FROM characters ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var characters []Character
	for rows.Next() {
		var c Character
		if err := rows.Scan(&c.ID, &c.AccountID, &c.AppearanceJSON, &c.ProgressionJSON); err != nil {
			return nil, err
		}
		characters = append(characters, c)
	}
	return characters, rows.Err()
}
