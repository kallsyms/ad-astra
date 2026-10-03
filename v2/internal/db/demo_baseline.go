package db

import (
	"context"
	"encoding/hex"
	"encoding/json"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Only an absent key is missing. Explicit null means no trusted native baseline
// to the investment reader; even invalid present values belong to their owner,
// not to a migration trying to repair them by restoring seed data.
func initializeDemoNativeValues(profile string, intro bool) (string, error) {
	var values map[string]json.RawMessage
	if err := json.Unmarshal([]byte(profile), &values); err != nil {
		return "", err
	}
	if values == nil {
		return profile, nil
	}
	if _, present := values[investment.NativeValuesProgressionKey]; present {
		return profile, nil
	}
	encoded, err := json.Marshal(investment.DemoNativeValues(intro))
	if err != nil {
		return "", err
	}
	values[investment.NativeValuesProgressionKey] = encoded
	encoded, err = json.Marshal(values)
	return string(encoded), err
}

// Row absence, rather than decoded content, identifies a missing account
// baseline. Existing empty, zero and custom arrays must never be reseeded.
func initializeDemoAccountBaselinesTx(ctx context.Context, tx *transaction, accountID string, intro bool) error {
	if _, err := tx.ExecContext(ctx, `INSERT INTO account_history(account_id,state_hex) VALUES(?,?) ON CONFLICT(account_id) DO NOTHING`, accountID, hex.EncodeToString(investment.DemoAccountHistory(intro))); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO account_offers(account_id,state_hex) VALUES(?,?) ON CONFLICT(account_id) DO NOTHING`, accountID, hex.EncodeToString(investment.DemoAccountOffers(intro)))
	return err
}

// This additive migration is independent of inventory_state_version: earlier
// inventory materialization omitted these baselines. It never grants items or
// rewrites character history, progression counters, or reward receipts.
func initializeLegacyDemoBaselinesTx(ctx context.Context, tx *transaction) error {
	characters, err := legacyCharactersTx(ctx, tx)
	if err != nil {
		return err
	}
	counts := make(map[string]int)
	for _, character := range characters {
		counts[character.AccountID]++
	}
	for _, character := range characters {
		var appearance struct {
			Source string `json:"source"`
		}
		if json.Unmarshal([]byte(character.AppearanceJSON), &appearance) != nil || appearance.Source != "titan-light8" {
			continue
		}
		var profile map[string]json.RawMessage
		if err := json.Unmarshal([]byte(character.ProgressionJSON), &profile); err != nil {
			return err
		}
		if profile == nil {
			continue
		}
		if _, created := profile["created_by"]; created {
			continue
		}
		// Imported account/character receipts outlive their source profile and even
		// deleted characters. A stale demo appearance marker cannot override them.
		var imports int
		if err := tx.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM bungie_imports WHERE account_id=?) + (SELECT count(*) FROM bungie_account_imports WHERE account_id=?)`, character.AccountID, character.AccountID).Scan(&imports); err != nil {
			return err
		}
		if imports != 0 {
			continue
		}
		var intro bool
		if raw, present := profile["guardian_intro"]; present {
			// Unlike a missing legacy flag, malformed or null provenance cannot select
			// an account baseline safely.
			if string(raw) == "null" || json.Unmarshal(raw, &intro) != nil {
				continue
			}
		}
		next, err := initializeDemoNativeValues(character.ProgressionJSON, intro)
		if err != nil {
			return err
		}
		if next != character.ProgressionJSON {
			if _, err := tx.ExecContext(ctx, `UPDATE characters SET progression_json=? WHERE id=?`, next, character.ID); err != nil {
				return err
			}
		}
		// Multiple characters can disagree about which demo history the account
		// owned. Do not resolve that ambiguity from selection or iteration order.
		if counts[character.AccountID] == 1 {
			if err := initializeDemoAccountBaselinesTx(ctx, tx, character.AccountID, intro); err != nil {
				return err
			}
		}
	}
	return nil
}
