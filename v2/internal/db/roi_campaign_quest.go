package db

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// The quest item and claim receipts are the durable campaign state. Update the
// separately qualified Orbis scalar baseline in the same transaction, never a
// similarly numbered PS3 source slot. Imported unknown vectors stay absent.
func applyROICampaignQuestStageTx(ctx context.Context, tx *transaction, cid string, parent, stepHash uint32, terminal bool) (bool, error) {
	slot, stage, known := investment.OrbisQuestStageByPublicHash(stepHash)
	if terminal {
		if stepHash != 0 {
			return false, fmt.Errorf("terminal Rise of Iron stage cannot name an active step")
		}
		slot, known = investment.OrbisQuestScalarByParentHash(parent)
		stage = -1
	}
	if !known {
		return false, nil
	}
	var raw string
	if err := tx.QueryRowContext(ctx, `SELECT progression_json FROM characters WHERE id=?`, cid).Scan(&raw); err != nil {
		return false, err
	}
	values, err := investment.OrbisCharacterNativeValues(raw)
	if err != nil || values == nil {
		return false, err
	}
	values[slot] = stage
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &fields); err != nil {
		return false, err
	}
	fields["orbis_native_values"], err = json.Marshal(values)
	if err != nil {
		return false, err
	}
	encoded, err := json.Marshal(fields)
	if err != nil {
		return false, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE characters SET progression_json=? WHERE id=?`, string(encoded), cid)
	return err == nil, err
}
