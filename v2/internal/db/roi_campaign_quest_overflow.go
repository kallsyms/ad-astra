package db

import (
	"context"
	"errors"
)

// Guaranteed quest equipment uses the existing character-owned Postmaster
// container when its carried bucket is full. Savepoint rollback removes any
// partial grant/reference work while preserving the one allocated identity.
func insertQuestRewardWithOverflowTx(ctx context.Context, tx *transaction, item GrantItemInput, overflow bool, now string) error {
	if !overflow {
		return insertItemTx(ctx, tx, item, now)
	}
	if _, err := tx.ExecContext(ctx, "SAVEPOINT quest_guaranteed_item_delivery"); err != nil {
		return err
	}
	err := insertItemTx(ctx, tx, item, now)
	if errors.Is(err, ErrInventoryCapacity) {
		if _, err := tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT quest_guaranteed_item_delivery"); err != nil {
			return err
		}
		item.Container = "postmaster"
		err = insertItemTx(ctx, tx, item, now)
	}
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "RELEASE SAVEPOINT quest_guaranteed_item_delivery")
	return err
}
