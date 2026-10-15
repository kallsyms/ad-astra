package db

import (
	"context"
	"fmt"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// The caller owns the character lock and original source-event receipt. A
// component is earned only while the original core is carried; replaying an
// earlier completion after acquiring a core never revisits this decision.
func applyRelicComponentRewardTx(ctx context.Context, tx *transaction, account, cid string, componentKind uint16, result *QuestVendorActionResult) error {
	var runtime uint16
	switch componentKind {
	case 37367:
		runtime = 5094 // Ionized Shell Harmonics from the Archive.
	case 37368:
		runtime = 5095 // Dismantled legendary or exotic heavy weapon.
	case 37369:
		runtime = 5096 // Earth patrol Warsat.
	case 37370:
		runtime = 5097 // Moon patrol Warsat.
	case 37371:
		runtime = 5098 // Mars patrol Warsat.
	default:
		return fmt.Errorf("unsupported relic component")
	}
	character, err := questCharacterTx(ctx, tx, account, cid, false)
	if err != nil {
		return err
	}
	flag, err := relicHistoryFlag(runtime)
	if err != nil {
		return err
	}
	value, available, err := questNativeFlagValueTx(ctx, tx, account, character, flag)
	if err != nil {
		return err
	}
	if !available || value == 3 {
		return nil
	}
	items, err := ownedQuestRelicsTx(ctx, tx, account, cid)
	if err != nil {
		return err
	}
	if len(items[37366]) != 1 || len(items[componentKind]) != 0 {
		return nil
	}
	// These source-defined auxiliary awards occupy BUCKET_TEMPORARY, not five
	// permanent mission-item slots. Its installed capacity is one and the
	// public definition is FIFO. Preserve all earned repair history while
	// replacing the previous temporary notice in the same source transaction.
	layout, known := investment.InventoryLayout(investment.BucketHash("temporary"))
	if !known || layout.Capacity != 1 || layout.Shared {
		return fmt.Errorf("unqualified temporary relic bucket")
	}
	rows, err := tx.QueryContext(ctx, `SELECT runtime_key_hex FROM items WHERE owner_account_id=? AND character_id=? AND bucket='temporary' AND container IN ('inventory','backpack')`, account, cid)
	if err != nil {
		return err
	}
	var retired []string
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			rows.Close()
			return err
		}
		retired = append(retired, key)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, key := range retired {
		if _, err := tx.ExecContext(ctx, `DELETE FROM items WHERE runtime_key_hex=? AND owner_account_id=? AND character_id=?`, key, account, cid); err != nil {
			return err
		}
	}
	key, err := grantQuestRelicTx(ctx, tx, account, cid, componentKind)
	if err != nil {
		return err
	}
	if err := applyQuestNativeFlagsTx(ctx, tx, account, cid, []investment.QuestNativeFlag{flag}); err != nil {
		return err
	}
	result.GrantedKeys = append(result.GrantedKeys, key)
	result.RetiredKeys = append(result.RetiredKeys, retired...)
	return nil
}
