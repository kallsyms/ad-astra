package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/persistence"
)

const platformOffersSchema = `CREATE TABLE IF NOT EXISTS platform_offers (
 account_id TEXT PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
 observed_at_ns BIGINT NOT NULL,
 grants_json TEXT NOT NULL
)`

const selectPlatformOfferKeys = `SELECT observed_at_ns,grants_json FROM platform_offers WHERE account_id=?`

// A grant's deadline is the earlier of its provider row's inactive date and
// the verified response's expiration. Only public keys and deadlines persist.
type PlatformOfferGrants map[uint32]time.Time

func (grants PlatformOfferGrants) active(now time.Time) ([]uint32, time.Time) {
	if grants == nil {
		return nil, time.Time{}
	}
	keys := make([]uint32, 0, len(grants))
	var next time.Time
	for key, expiry := range grants {
		if expiry.After(now) {
			keys = append(keys, key)
			if next.IsZero() || expiry.Before(next) {
				next = expiry
			}
		}
	}
	slices.Sort(keys)
	return keys, next
}

// Valid accepts only complete snapshots of independently qualified purchases.
func (grants PlatformOfferGrants) Valid() bool {
	if grants == nil {
		return false
	}
	for key, expiry := range grants {
		if key != investment.OrbisRiseOfIronOffer && key != investment.OrbisTakenKingOffer || expiry.IsZero() {
			return false
		}
	}
	return true
}

func readOfferGrants(row persistence.Scanner) (PlatformOfferGrants, int64, error) {
	var raw string
	var observed int64
	if err := row.Scan(&observed, &raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, 0, nil
		}
		return nil, 0, err
	}
	var grants PlatformOfferGrants
	if err := json.Unmarshal([]byte(raw), &grants); err != nil || !grants.Valid() {
		return nil, 0, fmt.Errorf("invalid persisted platform offer grants")
	}
	return grants, observed, nil
}

func readPlatformOfferKeys(row persistence.Scanner) ([]uint32, error) {
	grants, _, err := readOfferGrants(row)
	keys, _ := grants.active(time.Now())
	return keys, err
}

func (s *Store) PlatformOfferCache(ctx context.Context) ([]uint32, time.Time, error) {
	if s.accountID == "" {
		return nil, time.Time{}, fmt.Errorf("platform offers require an account")
	}
	grants, _, err := readOfferGrants(s.db.QueryRowContext(ctx, selectPlatformOfferKeys, s.accountID))
	keys, expiry := grants.active(time.Now())
	return keys, expiry, err
}

func (s *Store) PlatformOffers(ctx context.Context) ([]uint32, error) {
	keys, _, err := s.PlatformOfferCache(ctx)
	return keys, err
}

// ReconcilePlatformOffers takes a complete, verified provider snapshot. A new
// grant additionally requires the native client to report the corresponding key.
// An omitted client key alone cannot revoke a still-authorized prior observation.
func (s *Store) ReconcilePlatformOffers(ctx context.Context, observedAt time.Time, reported []uint32, provider PlatformOfferGrants) error {
	if s.accountID == "" || observedAt.IsZero() || !provider.Valid() {
		return fmt.Errorf("invalid platform offer observation")
	}
	return retryWrite(ctx, func(ctx context.Context) error {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		// Serialize refreshes for one account across game connections and processes.
		if err := lockAccountTx(ctx, tx, s.accountID); err != nil {
			return err
		}
		previous, latest, err := readOfferGrants(tx.QueryRowContext(ctx, selectPlatformOfferKeys, s.accountID))
		if err != nil {
			return err
		}
		if latest >= observedAt.UnixNano() {
			return nil
		}
		grants := PlatformOfferGrants{}
		for key, expiry := range provider {
			if _, known := previous[key]; known || slices.Contains(reported, key) {
				grants[key] = expiry
			}
		}
		raw, err := json.Marshal(grants)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO platform_offers(account_id,observed_at_ns,grants_json) VALUES(?,?,?)
			ON CONFLICT(account_id) DO UPDATE SET observed_at_ns=excluded.observed_at_ns,grants_json=excluded.grants_json`,
			s.accountID, observedAt.UnixNano(), string(raw)); err != nil {
			return err
		}
		return tx.Commit()
	})
}
