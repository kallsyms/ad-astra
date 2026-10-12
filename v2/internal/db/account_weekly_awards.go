package db

import (
	"context"
	"fmt"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

const accountWeeklyAwardsSchema = `CREATE TABLE IF NOT EXISTS account_weekly_award_counts (
 account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 policy_slot TEXT NOT NULL,
 period_start BIGINT NOT NULL,
 claim_count BIGINT NOT NULL CHECK(claim_count>0),
 PRIMARY KEY(account_id,policy_slot)
)`

// AccountWeeklyAward counts independently gated completions across characters.
// PolicySlot versions the allowance; character WeeklyAward claims stay separate.
// Claimed, ClaimIndex and Credited are outputs frozen in the outer receipt.
type AccountWeeklyAward struct {
	PolicySlot string `json:"policy_slot"`
	Limit      int    `json:"limit"`
	Currency   uint32 `json:"currency"`
	Quantity   int    `json:"quantity"`
	Cap        int    `json:"cap"`
	Claimed    bool   `json:"claimed,omitempty"`
	ClaimIndex int    `json:"claim_index,omitempty"`
	Credited   int    `json:"credited"`
}

func claimAccountWeeklyAwardsTx(ctx context.Context, tx *transaction, award *ActivityAward) error {
	if len(award.AccountWeekly) == 0 {
		return nil
	}
	if len(award.AccountWeekly) > 8 || award.CompletedAtUnixMilli <= 0 {
		return fmt.Errorf("invalid account weekly award")
	}
	period := DestinyWeeklyReset(time.UnixMilli(award.CompletedAtUnixMilli)).Unix()
	seen := make(map[string]bool)
	award.AccountWeekly = append([]AccountWeeklyAward(nil), award.AccountWeekly...)
	for i := range award.AccountWeekly {
		bundle := &award.AccountWeekly[i]
		if bundle.PolicySlot == "" || len(bundle.PolicySlot) > 128 || seen[bundle.PolicySlot] || bundle.Limit < 1 || bundle.Limit > 100 {
			return fmt.Errorf("invalid account weekly award slot")
		}
		if err := validateCappedAccountCurrency(bundle.Currency, bundle.Quantity, bundle.Cap); err != nil {
			return err
		}
		seen[bundle.PolicySlot] = true
		bundle.Claimed, bundle.ClaimIndex, bundle.Credited = false, 0, 0
		result, err := tx.ExecContext(ctx, `INSERT INTO account_weekly_award_counts(account_id,policy_slot,period_start,claim_count) VALUES(?,?,?,1)
ON CONFLICT(account_id,policy_slot) DO UPDATE SET
 period_start=excluded.period_start,
 claim_count=CASE WHEN account_weekly_award_counts.period_start<excluded.period_start THEN 1 ELSE account_weekly_award_counts.claim_count+1 END
WHERE account_weekly_award_counts.period_start<excluded.period_start
 OR (account_weekly_award_counts.period_start=excluded.period_start AND account_weekly_award_counts.claim_count<?)`, award.AccountID, bundle.PolicySlot, period, bundle.Limit)
		if err != nil {
			return err
		}
		changed, err := result.RowsAffected()
		if err != nil {
			return err
		}
		bundle.Claimed = changed == 1
		if !bundle.Claimed {
			continue
		}
		if err = tx.QueryRowContext(ctx, `SELECT claim_count FROM account_weekly_award_counts WHERE account_id=? AND policy_slot=?`, award.AccountID, bundle.PolicySlot).Scan(&bundle.ClaimIndex); err != nil {
			return err
		}
		bundle.Credited, err = grantCappedAccountCurrencyTx(ctx, tx, award.AccountID, bundle.Currency, bundle.Quantity, bundle.Cap)
		if err != nil {
			return err
		}
	}
	return nil
}

// Lock the particular balance before reading it. Different characters and
// quest rewards can share this currency without read/overwrite lost updates.
// Over-cap imported balances are retained; overflow is never a deferred grant.
func grantCappedAccountCurrencyTx(ctx context.Context, tx *transaction, accountID string, hash uint32, quantity, cap int) (int, error) {
	if err := validateCappedAccountCurrency(hash, quantity, cap); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO account_currencies(account_id,public_hash,value) VALUES(?,?,0) ON CONFLICT(account_id,public_hash) DO NOTHING`, accountID, hash); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE account_currencies SET value=value WHERE account_id=? AND public_hash=?`, accountID, hash); err != nil {
		return 0, err
	}
	var before int
	if err := tx.QueryRowContext(ctx, `SELECT value FROM account_currencies WHERE account_id=? AND public_hash=?`, accountID, hash).Scan(&before); err != nil {
		return 0, err
	}
	credited := min(quantity, max(0, cap-before))
	if _, err := tx.ExecContext(ctx, `UPDATE account_currencies SET value=value+? WHERE account_id=? AND public_hash=?`, credited, accountID, hash); err != nil {
		return 0, err
	}
	return credited, nil
}

func validateCappedAccountCurrency(hash uint32, quantity, cap int) error {
	definition, ok := investment.APIItemByHash(hash)
	if !ok || definition.TypeName != "Currency" || cap < 1 || cap > definition.MaxStack || quantity < 1 || quantity > cap {
		return fmt.Errorf("invalid capped account currency award")
	}
	return nil
}
