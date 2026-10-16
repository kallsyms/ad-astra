package db

import (
	"context"
	"encoding/json"
	"fmt"
)

// backfillQuestCombatOccurrencesTx freezes pre-upgrade native kills under the
// same occurrence identity used for new reports. Copy the original decision,
// including EMPTY, without consulting today's quest ownership or loot policy.
func backfillQuestCombatOccurrencesTx(ctx context.Context, tx *transaction) error {
	type receipt struct {
		characterID, eventID, requestJSON, receiptJSON string
	}
	const batchSize = 128
	var characterCursor, eventCursor string
	for {
		rows, err := tx.QueryContext(ctx, `SELECT character_id,event_id,request_json,receipt_json
FROM quest_fact_receipts WHERE event_id LIKE 'native-combat/%'
AND (character_id > ? OR (character_id = ? AND event_id > ?))
ORDER BY character_id,event_id LIMIT ?`, characterCursor, characterCursor, eventCursor, batchSize)
		if err != nil {
			return err
		}
		var batch []receipt
		for rows.Next() {
			var r receipt
			if err := rows.Scan(&r.characterID, &r.eventID, &r.requestJSON, &r.receiptJSON); err != nil {
				rows.Close()
				return err
			}
			batch = append(batch, r)
		}
		err = rows.Err()
		closeErr := rows.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		// Close the read cursor before writes on the transaction's connection.
		for _, r := range batch {
			var request QuestCombatFactRequest
			if err := json.Unmarshal([]byte(r.requestJSON), &request); err != nil {
				return fmt.Errorf("decode quest combat receipt %s/%s: %w", r.characterID, r.eventID, err)
			}
			if request.CharacterID != r.characterID || questCombatEventIdentity(request) != r.eventID {
				return fmt.Errorf("quest combat receipt identity mismatch: %s/%s", r.characterID, r.eventID)
			}
			occurrence := questCombatOccurrenceIdentity(request)
			if occurrence == "" {
				// Older receipts without native source evidence cannot safely be
				// associated with an occurrence. Retain their per-event identity.
				continue
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO quest_fact_receipts
(character_id,event_id,request_json,receipt_json) VALUES(?,?,?,?)
ON CONFLICT(character_id,event_id) DO NOTHING`, r.characterID, occurrence, r.requestJSON, r.receiptJSON); err != nil {
				return err
			}
		}
		if len(batch) < batchSize {
			return nil
		}
		last := batch[len(batch)-1]
		characterCursor, eventCursor = last.characterID, last.eventID
	}
}
