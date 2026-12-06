package db

import (
	"context"
	"database/sql"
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
