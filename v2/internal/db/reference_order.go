package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

const maxItemOrder = 1<<31 - 1

const referenceOrderSchema = `CREATE TABLE IF NOT EXISTS character_inventory_state (
 character_id TEXT PRIMARY KEY REFERENCES characters(id) ON DELETE CASCADE,
 next_item_order BIGINT NOT NULL CHECK(next_item_order >= 0 AND next_item_order <= 2147483647)
)`

// The counter belongs to the character, including when its inventory is empty.
// Explicit imported orders advance this boundary but never move it backwards.
func observeItemOrderTx(ctx context.Context, tx *transaction, cid string, next int) error {
	if next < 0 || next > maxItemOrder {
		return fmt.Errorf("invalid next item order %d", next)
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO character_inventory_state(character_id,next_item_order) VALUES(?,?)
ON CONFLICT(character_id) DO UPDATE SET next_item_order=CASE
WHEN character_inventory_state.next_item_order < excluded.next_item_order THEN excluded.next_item_order
ELSE character_inventory_state.next_item_order END`, cid, next)
	return err
}

func allocateItemOrderTx(ctx context.Context, tx *transaction, cid string) (int, error) {
	var next int
	err := tx.QueryRowContext(ctx, `INSERT INTO character_inventory_state(character_id,next_item_order) VALUES(?,1)
ON CONFLICT(character_id) DO UPDATE SET next_item_order=character_inventory_state.next_item_order+1
WHERE character_inventory_state.next_item_order < ? RETURNING next_item_order`, cid, maxItemOrder).Scan(&next)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, errors.New("inventory item order exhausted")
	}
	return next - 1, err
}

// NextItemOrder reads the counter keyed by cid. The Store's account scope only
// authorizes that character; counters are not shared across its account.
func (s *Store) NextItemOrder(ctx context.Context, cid string) (int, error) {
	var next int
	err := s.db.QueryRowContext(ctx, `SELECT coalesce(s.next_item_order,0) FROM characters c
LEFT JOIN character_inventory_state s ON s.character_id=c.id
WHERE c.id=? AND (?='' OR c.account_id=?)`, cid, s.accountID, s.accountID).Scan(&next)
	return next, err
}

func selectedItemReferenceTx(ctx context.Context, tx *transaction, cid, key string) (SelectedItemReference, error) {
	ref := SelectedItemReference{CharacterID: cid, RuntimeKeyHex: key}
	var order sql.NullInt64
	err := tx.QueryRowContext(ctx, `SELECT r.slot,r.raw_bap_kind,r.meta1,s.next_item_order
FROM selected_item_references r JOIN character_inventory_state s ON s.character_id=r.character_id
WHERE r.character_id=? AND r.runtime_key_hex=?`, cid, key).Scan(&ref.Slot, &ref.RawBAPKind, &order, &ref.NextItemOrder)
	ref.ItemOrder = nullableIntPtr(order)
	return ref, err
}

// Recover legacy headers before reference rebuilds discard them. Receipts may
// retain an order after its item was consumed/deleted. Irretrievably deleted
// legacy history cannot be reconstructed; future deletions keep this row.
func initializeReferenceOrdersTx(ctx context.Context, tx *transaction) error {
	if _, err := tx.ExecContext(ctx, referenceOrderSchema); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT character_id,selected_count,meta1 FROM selected_item_references`)
	if err != nil {
		return err
	}
	limits := map[string]int{}
	type missingOrder struct{ character, key string }
	var missing []missingOrder
	for rows.Next() {
		var cid string
		var next int
		var order sql.NullInt64
		if err := rows.Scan(&cid, &next, &order); err != nil {
			rows.Close()
			return err
		}
		if order.Valid {
			next = max(next, int(order.Int64)+1)
		}
		limits[cid] = max(limits[cid], next)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, table := range []string{"activity_awards", "bounty_claims"} {
		rows, err := tx.QueryContext(ctx, `SELECT character_id,receipt_json FROM `+table)
		if err != nil {
			return err
		}
		for rows.Next() {
			var cid, raw string
			if err := rows.Scan(&cid, &raw); err != nil {
				rows.Close()
				return err
			}
			var receipt struct {
				Next  int              `json:"selected_count"`
				Items []GrantItemInput `json:"items"`
			}
			if err := json.Unmarshal([]byte(raw), &receipt); err != nil {
				rows.Close()
				return fmt.Errorf("recover inventory order from %s: %w", table, err)
			}
			next := receipt.Next
			for _, item := range receipt.Items {
				if ref := item.SelectedRef; ref != nil {
					next = max(next, ref.NextItemOrder)
					if ref.ItemOrder != nil {
						next = max(next, *ref.ItemOrder+1)
					}
				}
			}
			limits[cid] = max(limits[cid], next)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
	}
	for cid, next := range limits {
		if err := observeItemOrderTx(ctx, tx, cid, next); err != nil {
			return err
		}
	}
	// Older partial references omitted order entirely. Assign each once in
	// stable slot order; later rebuilds and restarts preserve that assignment.
	rows, err = tx.QueryContext(ctx, `SELECT character_id,runtime_key_hex FROM selected_item_references WHERE meta1 IS NULL ORDER BY character_id,slot`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var m missingOrder
		if err := rows.Scan(&m.character, &m.key); err != nil {
			rows.Close()
			return err
		}
		missing = append(missing, m)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, m := range missing {
		order, err := allocateItemOrderTx(ctx, tx, m.character)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE selected_item_references SET meta1=? WHERE character_id=? AND runtime_key_hex=?`, order, m.character, m.key); err != nil {
			return err
		}
	}
	return nil
}
