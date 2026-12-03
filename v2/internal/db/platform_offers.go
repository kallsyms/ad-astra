package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/persistence"
)

const platformOffersSchema = `CREATE TABLE IF NOT EXISTS platform_offers (
 account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 client_build TEXT NOT NULL,
 offer_keys_json TEXT NOT NULL,
 PRIMARY KEY(account_id,client_build)
)`

const selectPlatformOfferKeys = `SELECT offer_keys_json FROM platform_offers WHERE account_id=? AND client_build=?`

// PlatformOffers keeps the native platform report separate from legacy offer
// cache enums. Nil means no report; an empty, nonnil slice means a report has
// arrived without a positive offer observation. Credentials are neither persisted nor included in receipt identity.
func (s *Store) PlatformOffers(ctx context.Context, build bapwire.ClientBuild) ([]uint32, error) {
	if s.accountID == "" || build != bapwire.ClientBuildOrbis56578 {
		return nil, fmt.Errorf("platform offers require an account and supported build")
	}
	return readPlatformOfferKeys(s.db.QueryRowContext(ctx, selectPlatformOfferKeys, s.accountID, string(build)))
}

func readPlatformOfferKeys(row persistence.Scanner) ([]uint32, error) {
	var raw string
	if err := row.Scan(&raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	var keys []uint32
	if err := json.Unmarshal([]byte(raw), &keys); err != nil || keys == nil {
		return nil, fmt.Errorf("invalid persisted platform offer report")
	}
	if err := validatePlatformOfferKeys(keys); err != nil {
		return nil, err
	}
	return keys, nil
}

func validatePlatformOfferKeys(keys []uint32) error {
	if len(keys) > 64 || !slices.IsSorted(keys) {
		return fmt.Errorf("invalid platform offer report")
	}
	for index, key := range keys {
		_, known := investment.OrbisPlatformOffer(key)
		if !known || investment.OrbisSessionFeatureOffer(key) || index > 0 && key == keys[index-1] {
			return fmt.Errorf("invalid platform offer report")
		}
	}
	return nil
}

// RecordPlatformOffers commits source-qualified positive native observations.
// The caller authenticates the session and independently authorizes reported
// keys against the platform subject before calling. Absence is not a proven revocation;
// previous positive observations remain. Replays preserve the same row.
func (s *Store) RecordPlatformOffers(ctx context.Context, build bapwire.ClientBuild, keys []uint32) ([]uint32, bool, error) {
	if s.accountID == "" || build != bapwire.ClientBuildOrbis56578 {
		return nil, false, fmt.Errorf("platform offers require an account and supported build")
	}
	keys = slices.Clone(keys)
	if keys == nil {
		keys = []uint32{}
	}
	slices.Sort(keys)
	if err := validatePlatformOfferKeys(keys); err != nil {
		return nil, false, err
	}
	result, err := retryValue(ctx, func(ctx context.Context) (platformOffersMutation, error) {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return platformOffersMutation{}, err
		}
		defer tx.Rollback()
		owner, err := tx.ExecContext(ctx, `UPDATE accounts SET updated_at=updated_at WHERE id=?`, s.accountID)
		if err != nil {
			return platformOffersMutation{}, err
		}
		if count, err := owner.RowsAffected(); err != nil || count != 1 {
			return platformOffersMutation{}, fmt.Errorf("platform offer owner unavailable")
		}
		var previous string
		err = tx.QueryRowContext(ctx, `SELECT offer_keys_json FROM platform_offers WHERE account_id=? AND client_build=?`, s.accountID, string(build)).Scan(&previous)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return platformOffersMutation{}, err
		}
		var stored []uint32
		if previous != "" {
			if err := json.Unmarshal([]byte(previous), &stored); err != nil || stored == nil {
				return platformOffersMutation{}, fmt.Errorf("invalid persisted platform offer report")
			}
			if err := validatePlatformOfferKeys(stored); err != nil {
				return platformOffersMutation{}, err
			}
		}
		merged := slices.Clone(keys)
		for _, key := range stored {
			if !slices.Contains(merged, key) {
				merged = append(merged, key)
			}
		}
		slices.Sort(merged)
		encoded, err := json.Marshal(merged)
		if err != nil {
			return platformOffersMutation{}, err
		}
		changed := previous != string(encoded)
		if changed {
			if _, err := tx.ExecContext(ctx, `INSERT INTO platform_offers(account_id,client_build,offer_keys_json) VALUES(?,?,?) ON CONFLICT(account_id,client_build) DO UPDATE SET offer_keys_json=excluded.offer_keys_json`, s.accountID, string(build), string(encoded)); err != nil {
				return platformOffersMutation{}, err
			}
		}
		if err := tx.Commit(); err != nil {
			return platformOffersMutation{}, err
		}
		return platformOffersMutation{merged, changed}, nil
	})
	return result.keys, result.changed, err
}

type platformOffersMutation struct {
	keys    []uint32
	changed bool
}
