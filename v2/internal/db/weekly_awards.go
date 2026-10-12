package db

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const weeklyAwardClaimsSchema = `CREATE TABLE IF NOT EXISTS weekly_award_claims (
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 policy_slot TEXT NOT NULL,
 period_start BIGINT NOT NULL,
 PRIMARY KEY(character_id,policy_slot)
)`

// WeeklyAward offers an independently gated reward bundle. PolicySlot includes
// the activity, encounter and difficulty when those have separate lockouts.
// Claimed is an output recorded in the immutable ActivityAward receipt.
type WeeklyAward struct {
	PolicySlot   string                     `json:"policy_slot"`
	Stacks       []StackAward               `json:"stacks"`
	Progressions []ActivityProgressionAward `json:"progressions,omitempty"`
	Claimed      bool                       `json:"claimed,omitempty"`
}

// DestinyWeeklyReset is the original Destiny Tuesday 09:00 UTC boundary. It is
// fixed in UTC; local daylight-saving changes do not move the reset.
func DestinyWeeklyReset(at time.Time) time.Time {
	at = at.UTC()
	days := (int(at.Weekday()) - int(time.Tuesday) + 7) % 7
	boundary := time.Date(at.Year(), at.Month(), at.Day()-days, 9, 0, 0, 0, time.UTC)
	if at.Before(boundary) {
		boundary = boundary.AddDate(0, 0, -7)
	}
	return boundary
}

// Caller owns the character mutation lock. Retaining the latest period bounds
// storage and rejects delayed awards from older weeks without rolling it back.
// Empty/locked-out decisions still receive an immutable outer award receipt.
func claimWeeklyAwardsTx(ctx context.Context, tx *transaction, award *ActivityAward) error {
	if len(award.Weekly) == 0 {
		return nil
	}
	if len(award.Weekly) > 8 || award.CompletedAtUnixMilli <= 0 {
		return fmt.Errorf("invalid weekly award")
	}
	period := DestinyWeeklyReset(time.UnixMilli(award.CompletedAtUnixMilli)).Unix()
	seen := make(map[string]bool)
	award.Weekly = append([]WeeklyAward(nil), award.Weekly...)
	for i := range award.Weekly {
		bundle := &award.Weekly[i]
		if bundle.PolicySlot == "" || len(bundle.PolicySlot) > 128 || seen[bundle.PolicySlot] || (len(bundle.Stacks) == 0 && len(bundle.Progressions) == 0) {
			return fmt.Errorf("invalid weekly award slot")
		}
		for _, progression := range bundle.Progressions {
			if progression.Slot < 0 || progression.Slot >= len(investment.ProgressionDefinitions()) || progression.Amount <= 0 {
				return fmt.Errorf("invalid weekly progression award")
			}
		}
		seen[bundle.PolicySlot] = true
		result, err := tx.ExecContext(ctx, `INSERT INTO weekly_award_claims(character_id,policy_slot,period_start) VALUES(?,?,?)
ON CONFLICT(character_id,policy_slot) DO UPDATE SET period_start=excluded.period_start
WHERE weekly_award_claims.period_start<excluded.period_start`, award.CharacterID, bundle.PolicySlot, period)
		if err != nil {
			return err
		}
		changed, err := result.RowsAffected()
		if err != nil {
			return err
		}
		bundle.Claimed = changed == 1
		if bundle.Claimed {
			award.Stacks = append(award.Stacks, bundle.Stacks...)
			award.Progressions = append(award.Progressions, bundle.Progressions...)
		}
	}
	return nil
}
