package db

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

var roiRaidFragmentWeeklySlots = [...]string{
	"wrath-normal-aksis-fragments-first",
	"wrath-normal-aksis-fragments-second",
	"wrath-normal-aksis-fragments-third",
}

// The character lock serializes distinct clears and retryReceipt retains the
// first decision for an instance. Qualify the host as well as guests using the
// persisted earned command before giving either a flag or a fragment.
func qualifyROIRaidCompletionTx(ctx context.Context, tx *transaction, award *ActivityAward, pending []completionAwardCommand) error {
	authorized := false
	for _, command := range pending {
		if command.ID == award.CompletionCommandID && command.Type == "activity.complete" &&
			command.Objective == "wrath-of-the-machine" && command.IssuedAtUnixMilli > 0 {
			award.CompletedAtUnixMilli = command.IssuedAtUnixMilli
			authorized = true
			break
		}
	}
	if !authorized {
		return fmt.Errorf("normal Wrath completion requires its earned outbox command")
	}
	period := DestinyWeeklyReset(time.UnixMilli(award.CompletedAtUnixMilli)).Unix()
	slots := roiRaidFragmentWeeklySlots
	rows, err := tx.QueryContext(ctx, `SELECT policy_slot, period_start FROM weekly_award_claims
WHERE character_id=? AND policy_slot IN (?,?,?) AND period_start>=?`,
		award.CharacterID, slots[0], slots[1], slots[2], period)
	if err != nil {
		return err
	}
	defer rows.Close()
	claimed := map[string]bool{}
	for rows.Next() {
		var slot string
		var at int64
		if err := rows.Scan(&slot, &at); err != nil {
			return err
		}
		if at > period {
			return nil // A delayed old completion cannot reopen a newer week.
		}
		claimed[slot] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i, slot := range slots {
		if !claimed[slot] {
			award.QueueStacksOnOverflow = true
			award.Weekly = append(award.Weekly, WeeklyAward{PolicySlot: slot,
				Stacks: []StackAward{{ItemHash: investment.ROIRaidFragmentHash, Quantity: len(slots) - i}}})
			break
		}
	}
	return nil
}

// This Orbis-only flag has no legacy history slot. Persist its earned value
// under the same transaction as rewards without modifying the legacy vector.
func completeROIRaidHistoryTx(ctx context.Context, tx *transaction, character string) error {
	var encoded string
	if err := tx.QueryRowContext(ctx, "SELECT progression_json FROM characters WHERE id=?", character).Scan(&encoded); err != nil {
		return err
	}
	profile := make(map[string]json.RawMessage)
	if err := json.Unmarshal([]byte(encoded), &profile); err != nil {
		return err
	}
	if string(profile[investment.ROIRaidNormalCompletedKey]) == "true" {
		return nil
	}
	if profile == nil {
		profile = make(map[string]json.RawMessage)
	}
	profile[investment.ROIRaidNormalCompletedKey] = json.RawMessage("true")
	data, err := json.Marshal(profile)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE characters SET progression_json=? WHERE id=?", string(data), character)
	return err
}
