package db

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Apply each exported fact once. A later import may add facts but must
// preserve local changes to flags that were already imported.
func applyImportedHistoryTx(ctx context.Context, tx *transaction, cid string) error {
	query := `SELECT progression_json FROM characters WHERE id=?`
	if tx.postgres {
		query += " FOR UPDATE"
	}
	var raw string
	if err := tx.QueryRowContext(ctx, query, cid).Scan(&raw); err != nil {
		return err
	}
	var p map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT DISTINCT bucket FROM items WHERE character_id=? AND container<>'vault'`, cid)
	if err != nil {
		return err
	}
	var slots []int
	addFlag := func(flag investment.UnlockFlagDefinition) {
		if _, installed := investment.OrbisCharacterHistoryIndex(flag.PublicHash); installed {
			slots = append(slots, flag.SourceSlot)
		}
	}
	for rows.Next() {
		var bucket string
		if err = rows.Scan(&bucket); err != nil {
			rows.Close()
			return err
		}
		if flag, ok := investment.InventoryDiscoveryFlag(investment.BucketHash(bucket)); ok {
			addFlag(flag)
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	var nativeCompletions []uint32
	rows, err = tx.QueryContext(ctx, `SELECT source_json FROM imported_activity_access WHERE character_id=?`, cid)
	if err != nil {
		return err
	}
	for rows.Next() {
		var raw string
		if err = rows.Scan(&raw); err != nil {
			rows.Close()
			return err
		}
		var activity struct {
			Hash      uint32 `json:"activityHash"`
			Completed bool   `json:"isCompleted"`
			CanLead   bool   `json:"canLead"`
		}
		if err = json.Unmarshal([]byte(raw), &activity); err != nil {
			rows.Close()
			return err
		}
		if _, installed := investment.OrbisActivityIndex(activity.Hash); !installed {
			continue
		}
		if hash, known := investment.OrbisActivityCompletionFlag(activity.Hash); known && activity.Completed {
			if flag, shared := investment.DefinitionByPublicHash(hash); shared {
				addFlag(flag)
			} else {
				nativeCompletions = append(nativeCompletions, activity.Hash)
			}
		}
		if flag, ok := investment.ImportedActivityAccessFlag(activity.Hash, activity.CanLead); ok {
			addFlag(flag)
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	var applied []int
	if v := p["import_history_applied"]; len(v) != 0 {
		if err = json.Unmarshal(v, &applied); err != nil {
			return err
		}
	}
	seen := make(map[int]bool, len(applied))
	for _, slot := range applied {
		seen[slot] = true
	}
	var additions []int
	for _, slot := range slots {
		if !seen[slot] {
			seen[slot] = true
			additions = append(additions, slot)
			applied = append(applied, slot)
		}
	}
	slices.Sort(nativeCompletions)
	var priorCompletions []uint32
	if v := p["orbis_import_completed_activities"]; len(v) != 0 {
		if err := json.Unmarshal(v, &priorCompletions); err != nil {
			return err
		}
	}
	if len(additions) == 0 && slices.Equal(priorCompletions, nativeCompletions) {
		return nil
	}
	slices.Sort(applied)
	if err = completeNativeHistoryTx(ctx, tx, cid, additions); err != nil {
		return err
	}
	if err = tx.QueryRowContext(ctx, `SELECT progression_json FROM characters WHERE id=?`, cid).Scan(&raw); err != nil {
		return err
	}
	if err = json.Unmarshal([]byte(raw), &p); err != nil {
		return err
	}
	p["import_history_applied"], err = json.Marshal(applied)
	if err != nil {
		return err
	}
	p["orbis_import_completed_activities"], err = json.Marshal(nativeCompletions)
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(p)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE characters SET progression_json=? WHERE id=?`, string(encoded), cid)
	return err
}
