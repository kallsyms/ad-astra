package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// A missing earned counter means its persisted character baseline (zero for
// new accounts). Never seed rewards by reading a transport capture at runtime.
func initializeMissingRewardProgressionTx(ctx context.Context, tx *transaction, cid string, slot int) error {
	count := len(investment.ProgressionDefinitions())
	if slot < 0 || slot >= count {
		return fmt.Errorf("unknown reward progression slot %d", slot)
	}
	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM reward_progressions WHERE character_id=? AND slot=?`, cid, slot).Scan(&exists); err != nil {
		return err
	}
	if exists != 0 {
		return nil
	}
	var raw string
	if err := tx.QueryRowContext(ctx, `SELECT progression_json FROM characters WHERE id=?`, cid).Scan(&raw); err != nil {
		return err
	}
	var p struct {
		Initial   [][3]int32 `json:"initial_progressions"`
		CreatedBy string     `json:"created_by"`
	}
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return err
	}
	level, ok := investment.ProgressionByHash(investment.ProgressionCharacterLevel)
	if ok && slot == level.Slot && p.CreatedBy == "bungie-import" && slot >= len(p.Initial) {
		return fmt.Errorf("imported character level XP baseline is missing")
	}
	var v [3]int32
	if slot < len(p.Initial) {
		v = p.Initial[slot]
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO reward_progression_layouts(character_id,entry_count) VALUES(?,?) ON CONFLICT(character_id) DO NOTHING`, cid, count); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO reward_progressions(character_id,slot,value0,value1,value2) VALUES(?,?,?,?,?) ON CONFLICT(character_id,slot) DO NOTHING`, cid, slot, v[0], v[1], v[2])
	return err
}

// Rewards change the same character-level counter used by the client. Keep the
// roster/API cache in this transaction so reconnect cannot restore an old level.
func syncCharacterLevelTx(ctx context.Context, tx *transaction, cid string) error {
	d, ok := investment.ProgressionByHash(investment.ProgressionCharacterLevel)
	if !ok {
		return fmt.Errorf("character level definition unavailable")
	}
	var total int64
	err := tx.QueryRowContext(ctx, `SELECT value0 FROM reward_progressions WHERE character_id=? AND slot=?`, cid, d.Slot).Scan(&total)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	level, _, _ := d.Rank(total)
	level = min(40, max(1, level))
	_, err = tx.ExecContext(ctx, `UPDATE characters SET level=? WHERE id=?`, level, cid)
	return err
}

// Completion is persisted with the reward receipt. The legacy unlock override
// is updated too because it addresses these same native two-bit entries.
func completeNativeHistoryTx(ctx context.Context, tx *transaction, cid string, indices []int) error {
	if len(indices) == 0 {
		return nil
	}
	var raw string
	if err := tx.QueryRowContext(ctx, `SELECT progression_json FROM characters WHERE id=?`, cid).Scan(&raw); err != nil {
		return err
	}
	var profile map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &profile); err != nil {
		return err
	}
	var saved []uint8
	if v := profile["native_history"]; len(v) != 0 {
		if err := json.Unmarshal(v, &saved); err != nil {
			return err
		}
	}
	history := make([]uint8, investment.HistoryEntryCount)
	copy(history, saved)
	flags, err := investment.CharacterUnlockFlags(raw)
	if err != nil {
		return err
	}
	if flags == nil {
		flags = map[int]uint8{}
	}
	for _, index := range indices {
		if index < 0 || index >= len(history) {
			return fmt.Errorf("invalid completion history index")
		}
		history[index] = investment.HistoryTrue
		if index < investment.UnlockFlagCount {
			flags[index] = investment.LegacyHistoryTrue
		}
	}
	profile["native_history"], err = json.Marshal(history)
	if err != nil {
		return err
	}
	profile[investment.UnlockFlagProgressionKey], err = json.Marshal(flags)
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(profile)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE characters SET progression_json=? WHERE id=?`, string(encoded), cid)
	return err
}

// addRewardProgressionTx advances the three native accumulation windows from
// the persisted baseline. The caller owns reward policy, receipts and commit.
func addRewardProgressionTx(ctx context.Context, tx *transaction, cid string, slot int, amount int32) error {
	if amount <= 0 {
		return fmt.Errorf("invalid reward progression amount")
	}
	if err := initializeMissingRewardProgressionTx(ctx, tx, cid, slot); err != nil {
		return err
	}
	var values [3]int64
	if err := tx.QueryRowContext(ctx, `SELECT p.value0,p.value1,p.value2 FROM reward_progressions p JOIN reward_progression_layouts l ON l.character_id=p.character_id AND p.slot<l.entry_count WHERE p.character_id=? AND p.slot=?`, cid, slot).Scan(&values[0], &values[1], &values[2]); err != nil {
		return fmt.Errorf("reward progression %d requires a baseline: %w", slot, err)
	}
	for i := range values {
		if values[i] > math.MaxInt32-int64(amount) {
			return fmt.Errorf("reward progression overflow")
		}
		values[i] += int64(amount)
	}
	_, err := tx.ExecContext(ctx, `UPDATE reward_progressions SET value0=?,value1=?,value2=? WHERE character_id=? AND slot=?`, values[0], values[1], values[2], cid, slot)
	return err
}
