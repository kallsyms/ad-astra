package db

import (
	"context"
	"encoding/json"
	"time"
)

// Early BAP creation assigned these four real item kinds to the wrong buckets.
// Repair only that prototype's exact pairs, preserving the item instances and
// ownership. Imported/seeded characters and subsequent valid equipment are
// unaffected. The predicates make the repair repeatable on either backend.
func (s *Store) repairLegacyStarterBuckets(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	query := `SELECT i.id,i.character_id,i.bucket,i.raw_bap_kind,i.container,c.progression_json FROM items i JOIN characters c ON c.id=i.character_id WHERE (i.bucket='ship' AND i.raw_bap_kind=33597) OR (i.bucket='emblem' AND i.raw_bap_kind=36208) OR (i.bucket='shader' AND i.raw_bap_kind=37238) OR (i.bucket='emote' AND i.raw_bap_kind=38749)`
	if s.db.postgres {
		query += " FOR UPDATE OF i"
	}
	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return err
	}
	type repair struct{ id, cid, bucket, container string }
	var repairs []repair
	for rows.Next() {
		var r repair
		var old, profile string
		var kind int
		if err = rows.Scan(&r.id, &r.cid, &old, &kind, &r.container, &profile); err != nil {
			rows.Close()
			return err
		}
		var p struct {
			CreatedBy string `json:"created_by"`
			Version   int    `json:"starter_inventory_version"`
		}
		if json.Unmarshal([]byte(profile), &p) != nil || p.CreatedBy != "bap-0x01f5" || p.Version != 1 {
			continue
		}
		r.bucket = map[string]string{"ship": "emblem", "emblem": "shader", "shader": "emote", "emote": "quest"}[old]
		repairs = append(repairs, r)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	// Clear all affected slot references first: the legacy slots overlap the
	// corrected slots, so repairing them one by one would displace each other.
	for _, r := range repairs {
		if _, err = tx.ExecContext(ctx, `DELETE FROM character_equipment WHERE character_id=? AND item_id=?`, r.cid, r.id); err != nil {
			return err
		}
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	for _, r := range repairs {
		if r.container == "equipped" {
			result, e := tx.ExecContext(ctx, `INSERT INTO character_equipment(character_id,bucket,item_id,created_at,updated_at) VALUES(?,?,?,?,?) ON CONFLICT(character_id,bucket) DO NOTHING`, r.cid, r.bucket, r.id, now, now)
			if e != nil {
				return e
			}
			n, e := result.RowsAffected()
			if e != nil {
				return e
			}
			if n == 0 {
				r.container = "inventory"
			} // Keep a later correctly equipped item.
		}
		if _, err = tx.ExecContext(ctx, `UPDATE items SET bucket=?,container=?,updated_at=? WHERE id=?`, r.bucket, r.container, now, r.id); err != nil {
			return err
		}
	}
	return tx.Commit()
}
