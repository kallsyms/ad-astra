package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/kallsyms/ad-astra/v2/internal/persistence"
)

type runtimeKeySpace struct {
	resourceType int
	first        uint64
	step         uint64
	last         uint64
}

// Starting suffixes and the character stride are retained server allocation
// policy, not recovered retail identity subfields. The client transports and
// compares the full keys; imports and durable watermarks remain authoritative.
// Captures use different account suffixes, and projection also works with newly
// allocated identities. Uniqueness, type domains and references are required;
// this evidence does not justify deleting migration aliases or changing stride.
var (
	characterRuntimeKeys = runtimeKeySpace{2, 0x200000000ef38648, 0x100, 0x2fffffffffffffff}
	itemRuntimeKeys      = runtimeKeySpace{6, 0x60000019d457b198, 1, 0x6fffffffffffffff}
)

// Account-scoped explicit keys cannot jump near the end of the shared type-6
// namespace and exhaust server allocation for other accounts.
const maxScopedExplicitItemRuntimeKey uint64 = 0x6fefffffffffffff

// checkScopedExplicitItemRuntimeKeyTx rejects an account-scoped explicit key
// only when it would raise the shared allocation boundary into the reserved
// tail. Server-hashed identities (first weapons, mission rewards) are spread
// across the whole namespace and legitimately move the boundary there, so keys
// at or below it, including re-grants of existing items, stay allowed.
func checkScopedExplicitItemRuntimeKeyTx(ctx context.Context, tx *transaction, key uint64) error {
	if key <= maxScopedExplicitItemRuntimeKey {
		return nil
	}
	boundary, err := runtimeKeyBoundaryTx(ctx, tx, itemRuntimeKeys)
	if err != nil {
		return err
	}
	if key <= boundary {
		return nil
	}
	return errors.New("explicit runtime item key is reserved near end of namespace")
}

// runtimeKeyBoundaryTx returns the highest key already reserved in space, or 0
// before any reservation.
func runtimeKeyBoundaryTx(ctx context.Context, tx *transaction, space runtimeKeySpace) (uint64, error) {
	if tx.postgres {
		last, isCalled, err := readRuntimeKeySequenceState(ctx, tx, space)
		if err != nil || !isCalled {
			return 0, err
		}
		return last, nil
	}
	var last int64
	err := tx.QueryRowContext(ctx, `SELECT last_key FROM runtime_key_high_water WHERE resource_type=?`, space.resourceType).Scan(&last)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return uint64(last), err
}

// Domain-specific transaction advisory lock keys paired with
// hashtext(current_schema()) on PostgreSQL so normal concurrent nextval() calls
// take shared locks (non-blocking) while rare explicit-key setval() jumps take
// an exclusive lock and can never rewind a concurrent nextval().
const (
	runtimeKeyCharacterLockKey int32 = 1144083252
	runtimeKeyItemLockKey      int32 = 1144083256
)

var postgresRuntimeKeySequences = []string{
	runtimeKeySequenceDDL(characterRuntimeKeys),
	runtimeKeySequenceDDL(itemRuntimeKeys),
}

func runtimeKeySequenceDDL(space runtimeKeySpace) string {
	seqName, _, err := runtimeKeySequenceSpec(space.resourceType)
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf(
		`CREATE SEQUENCE IF NOT EXISTS %s AS BIGINT INCREMENT BY %d MINVALUE %d MAXVALUE %d START WITH %d NO CYCLE`,
		seqName, space.step, space.first, space.last, space.first,
	)
}

func runtimeKeySequenceSpec(resourceType int) (string, int32, error) {
	switch resourceType {
	case 2:
		return "runtime_key_seq_character", runtimeKeyCharacterLockKey, nil
	case 6:
		return "runtime_key_seq_item", runtimeKeyItemLockKey, nil
	default:
		return "", 0, fmt.Errorf("unsupported runtime key resource type %d", resourceType)
	}
}

func isSequenceLimitExceeded(err error) bool {
	var state interface{ SQLState() string }
	return errors.As(err, &state) && state.SQLState() == "2200H"
}

type runtimeKeyRowQuerier interface {
	QueryRowContext(context.Context, string, ...any) persistence.Scanner
}

func readRuntimeKeySequenceState(ctx context.Context, q runtimeKeyRowQuerier, space runtimeKeySpace) (uint64, bool, error) {
	seqName, _, err := runtimeKeySequenceSpec(space.resourceType)
	if err != nil {
		return 0, false, err
	}
	var last int64
	var isCalled bool
	if err := q.QueryRowContext(ctx, `SELECT last_value, is_called FROM `+seqName).Scan(&last, &isCalled); err != nil {
		return 0, false, err
	}
	return uint64(last), isCalled, nil
}

func upsertRuntimeKeyHighWaterTx(ctx context.Context, tx *transaction, resourceType int, key uint64) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO runtime_key_high_water(resource_type,last_key) VALUES(?,?)
ON CONFLICT(resource_type) DO UPDATE SET last_key=CASE
WHEN runtime_key_high_water.last_key < excluded.last_key THEN excluded.last_key
ELSE runtime_key_high_water.last_key END`, resourceType, int64(key))
	return err
}

// advanceRuntimeKeySequenceTx monotonically advances a PostgreSQL sequence so
// future allocations never reuse target. Explicit keys below space.first are
// already below START WITH and require no sequence write. The fast-path read
// avoids locking when the sequence has already passed target (the common path
// immediately after nextval). Rare forward jumps acquire an exclusive
// transaction advisory lock so setval cannot rewind past a concurrent nextval.
func advanceRuntimeKeySequenceTx(ctx context.Context, tx *transaction, space runtimeKeySpace, target uint64) error {
	if target < space.first {
		return nil
	}
	if target > space.last {
		return fmt.Errorf("invalid type %d runtime key %016x", space.resourceType, target)
	}
	seqName, lockKey, err := runtimeKeySequenceSpec(space.resourceType)
	if err != nil {
		return err
	}
	last, isCalled, err := readRuntimeKeySequenceState(ctx, tx, space)
	if err != nil {
		return err
	}
	if isCalled && last >= target {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(CAST(? AS integer), hashtext(COALESCE(CAST(current_schema() AS text), '')))`, lockKey); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx,
		`SELECT setval('`+seqName+`', GREATEST((SELECT CASE WHEN is_called THEN last_value ELSE 0 END FROM `+seqName+`), CAST(? AS bigint)), true)`,
		int64(target))
	return err
}

func nextRuntimeKeySequenceTx(ctx context.Context, tx *transaction, space runtimeKeySpace) (uint64, error) {
	seqName, lockKey, err := runtimeKeySequenceSpec(space.resourceType)
	if err != nil {
		return 0, err
	}
	var key int64
	err = tx.QueryRowContext(ctx,
		`WITH _lock AS MATERIALIZED (SELECT pg_advisory_xact_lock_shared(CAST(? AS integer), hashtext(COALESCE(CAST(current_schema() AS text), '')))) SELECT nextval('`+seqName+`') FROM _lock`,
		lockKey).Scan(&key)
	if err != nil {
		if isSequenceLimitExceeded(err) {
			return 0, fmt.Errorf("type %d runtime key space exhausted", space.resourceType)
		}
		return 0, err
	}
	if key < 0 || uint64(key) > space.last {
		return 0, fmt.Errorf("type %d runtime key space exhausted", space.resourceType)
	}
	return uint64(key), nil
}

// Runtime identity belongs to the database, not to the lifetime of its current
// rows. On SQLite the watermark lives in runtime_key_high_water and commits
// with the mutation; on PostgreSQL it lives in native sequences so concurrent
// writers allocate without locking a shared table row. Explicit imports/upserts
// may retain their supplied identities; they only move this allocation boundary
// forward. All values fit in a signed SQL BIGINT.
func observeRuntimeKeyTx(ctx context.Context, tx *transaction, space runtimeKeySpace, text string) error {
	key, err := strconv.ParseUint(text, 16, 64)
	if err != nil || key>>60 != uint64(space.resourceType) {
		return fmt.Errorf("invalid type %d runtime key %q", space.resourceType, text)
	}
	if tx.postgres {
		return advanceRuntimeKeySequenceTx(ctx, tx, space, key)
	}
	return upsertRuntimeKeyHighWaterTx(ctx, tx, space.resourceType, key)
}

func allocateRuntimeKeyTx(ctx context.Context, tx *transaction, space runtimeKeySpace, minimum uint64) (uint64, error) {
	minimum = max(minimum, space.first)
	if minimum > space.last {
		return 0, fmt.Errorf("type %d runtime key space exhausted", space.resourceType)
	}
	if tx.postgres {
		return allocateRuntimeKeyPostgresTx(ctx, tx, space, minimum)
	}
	var key uint64
	err := tx.QueryRowContext(ctx, `INSERT INTO runtime_key_high_water(resource_type,last_key) VALUES(?,?)
ON CONFLICT(resource_type) DO UPDATE SET last_key=CASE
WHEN runtime_key_high_water.last_key < ? THEN ? ELSE runtime_key_high_water.last_key+? END
WHERE runtime_key_high_water.last_key <= ? RETURNING last_key`,
		space.resourceType, minimum, minimum-space.step, minimum, space.step, space.last-space.step).Scan(&key)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("type %d runtime key space exhausted", space.resourceType)
	}
	return key, err
}

func allocateRuntimeKeyPostgresTx(ctx context.Context, tx *transaction, space runtimeKeySpace, minimum uint64) (uint64, error) {
	if minimum > space.first {
		target := space.first
		if minimum-space.first > space.step {
			target = minimum - space.step
		}
		last, isCalled, err := readRuntimeKeySequenceState(ctx, tx, space)
		if err != nil {
			return 0, err
		}
		if !isCalled || last < target {
			if err := advanceRuntimeKeySequenceTx(ctx, tx, space, target); err != nil {
				return 0, err
			}
		}
	}
	key, err := nextRuntimeKeySequenceTx(ctx, tx, space)
	if err != nil {
		return 0, err
	}
	if key < minimum {
		return nextRuntimeKeySequenceTx(ctx, tx, space)
	}
	return key, nil
}

func previewRuntimeKey(ctx context.Context, db *database, space runtimeKeySpace) (uint64, error) {
	if db.postgres {
		seqName, _, err := runtimeKeySequenceSpec(space.resourceType)
		if err != nil {
			return 0, err
		}
		var next int64
		query := fmt.Sprintf(`SELECT CASE WHEN is_called THEN last_value + %d ELSE last_value END FROM %s`, space.step, seqName)
		if err := db.QueryRowContext(ctx, query).Scan(&next); err != nil {
			return 0, err
		}
		if next < 0 || uint64(next) > space.last {
			return 0, fmt.Errorf("type %d runtime key space exhausted", space.resourceType)
		}
		return uint64(next), nil
	}
	var last uint64
	err := db.QueryRowContext(ctx, `SELECT last_key FROM runtime_key_high_water WHERE resource_type=?`, space.resourceType).Scan(&last)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	if last >= space.last || space.last-last < space.step {
		return 0, fmt.Errorf("type %d runtime key space exhausted", space.resourceType)
	}
	return max(space.first, last+space.step), nil
}

func initializePostgresRuntimeKeySequencesTx(ctx context.Context, tx *transaction) error {
	if !tx.postgres {
		return nil
	}
	for _, statement := range postgresRuntimeKeySequences {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return syncPostgresRuntimeKeySequencesFromTableTx(ctx, tx)
}

func syncPostgresRuntimeKeySequencesFromTableTx(ctx context.Context, tx *transaction) error {
	for _, space := range []runtimeKeySpace{characterRuntimeKeys, itemRuntimeKeys} {
		var last int64
		err := tx.QueryRowContext(ctx, `SELECT last_key FROM runtime_key_high_water WHERE resource_type=?`, space.resourceType).Scan(&last)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		if last > 0 {
			if err := advanceRuntimeKeySequenceTx(ctx, tx, space, uint64(last)); err != nil {
				return err
			}
		}
	}
	return nil
}

func nextCharacterRuntimeKeyTx(ctx context.Context, tx *transaction) (uint64, error) {
	return allocateRuntimeKeyTx(ctx, tx, characterRuntimeKeys, characterRuntimeKeys.first)
}

func nextItemRuntimeKeyTx(ctx context.Context, tx *transaction) (uint64, error) {
	return allocateRuntimeKeyTx(ctx, tx, itemRuntimeKeys, itemRuntimeKeys.first)
}

// Recover the boundary from legacy rows before startup repairs can delete any.
// Later imports/upserts observe their keys in their own write transaction.
// Already-deleted legacy identities without a retained row/receipt cannot be
// reconstructed by this migration.
func initializeRuntimeKeysTx(ctx context.Context, tx *transaction) error {
	if _, err := tx.ExecContext(ctx, vendorPurchasesSchema); err != nil {
		return err
	}
	for _, source := range []struct {
		space runtimeKeySpace
		query string
		keys  func(string) []string
	}{
		{characterRuntimeKeys, `SELECT runtime_key_hex FROM characters
UNION SELECT substr(character_id,11) FROM bungie_imports WHERE character_id LIKE 'character-%'`, nil},
		{itemRuntimeKeys, `SELECT runtime_key_hex FROM items
UNION SELECT runtime_key_hex FROM bounty_claims
UNION SELECT runtime_key_hex FROM quest_reward_claims
UNION SELECT consumed_key FROM vendor_purchases
UNION SELECT granted_key FROM vendor_purchases
UNION SELECT runtime_key_hex FROM bungie_item_receipts`, nil},
		{itemRuntimeKeys, `SELECT receipt_json FROM quest_reward_claims`, legacyQuestRewardKeys},
		{itemRuntimeKeys, `SELECT receipt_json FROM activity_awards`, legacyActivityRewardKeys},
		{itemRuntimeKeys, `SELECT progression_json FROM characters`, legacyMissionGrantKeys},
	} {
		rows, err := tx.QueryContext(ctx, source.query)
		if err != nil {
			return err
		}
		var highest uint64
		for rows.Next() {
			var text string
			if err := rows.Scan(&text); err != nil {
				rows.Close()
				return err
			}
			keys := []string{text}
			if source.keys != nil {
				keys = source.keys(text)
			}
			for _, text := range keys {
				key, err := strconv.ParseUint(text, 16, 64)
				if err == nil && key>>60 == uint64(source.space.resourceType) {
					highest = max(highest, key)
				}
			}
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		if highest != 0 {
			if err := observeRuntimeKeyTx(ctx, tx, source.space, fmt.Sprintf("%016x", highest)); err != nil {
				return err
			}
		}
	}
	return nil
}

// These durable receipts can outlive their awarded inventory. Read only known
// identity fields, never arbitrary hex-looking text. Sparse older records simply
// contribute the fields they have; malformed legacy JSON is left untouched.
func legacyQuestRewardKeys(raw string) []string {
	var claim QuestRewardClaim
	if json.Unmarshal([]byte(raw), &claim) != nil {
		return nil
	}
	return append(claim.GrantedItems, claim.RuntimeKeyHex, claim.SuccessorKey)
}

func legacyActivityRewardKeys(raw string) []string {
	var award ActivityAward
	if json.Unmarshal([]byte(raw), &award) != nil {
		return nil
	}
	keys := make([]string, 0, len(award.Items))
	for _, item := range award.Items {
		keys = append(keys, item.RuntimeKeyHex)
	}
	return keys
}

func legacyMissionGrantKeys(raw string) []string {
	var profile struct {
		MissionItemGrants map[string]bool `json:"mission_item_grants"`
	}
	if json.Unmarshal([]byte(raw), &profile) != nil {
		return nil
	}
	keys := make([]string, 0, len(profile.MissionItemGrants))
	for key, granted := range profile.MissionItemGrants {
		if granted {
			keys = append(keys, key)
		}
	}
	return keys
}
