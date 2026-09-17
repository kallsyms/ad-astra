package db

import (
	"context"
	"encoding/json"
	"sort"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Reconcile supported equipment discovery, explicit activity completions and
// the narrow Tower access prerequisite. Never infer progress from level.
// The version marker makes startup repair one-shot. Per-flag receipts allow
// retries to add newly exported facts without reasserting earlier repairs.
func repairImportedHistoryTx(ctx context.Context, tx *transaction, cid string, refresh bool) error {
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
	var creator string
	if err := json.Unmarshal(p["created_by"], &creator); err != nil {
		return err
	}
	var version int
	if v := p["import_history_version"]; len(v) != 0 {
		if err := json.Unmarshal(v, &version); err != nil {
			return err
		}
	}
	if creator != "bungie-import" || (version >= 1 && !refresh) {
		return nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT DISTINCT bucket FROM items WHERE character_id=? AND container<>'vault'`, cid)
	if err != nil {
		return err
	}
	var slots []int
	for rows.Next() {
		var bucket string
		if err = rows.Scan(&bucket); err != nil {
			rows.Close()
			return err
		}
		if flag, ok := investment.InventoryDiscoveryFlag(investment.BucketHash(bucket)); ok {
			slots = append(slots, flag.SourceSlot)
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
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
		if flag, ok := investment.ActivityCompletionFlag(activity.Hash); ok && activity.Completed {
			slots = append(slots, flag.SourceSlot)
		}
		if flag, ok := investment.ImportedActivityAccessFlag(activity.Hash, activity.CanLead); ok {
			slots = append(slots, flag.SourceSlot)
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
	sort.Ints(applied)
	if err = completeNativeHistoryTx(ctx, tx, cid, additions); err != nil {
		return err
	}
	if err = tx.QueryRowContext(ctx, `SELECT progression_json FROM characters WHERE id=?`, cid).Scan(&raw); err != nil {
		return err
	}
	if err = json.Unmarshal([]byte(raw), &p); err != nil {
		return err
	}
	p["import_history_version"] = json.RawMessage("1")
	p["import_history_applied"], err = json.Marshal(applied)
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

func (s *Store) repairImportedHistory(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT c.id FROM characters c JOIN bungie_imports b ON b.character_id=c.id ORDER BY c.id`)
	if err != nil {
		return err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err = repairImportedHistoryTx(ctx, tx, id, false); err != nil {
			return err
		}
	}
	return tx.Commit()
}
