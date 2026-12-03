package db

import (
	"context"
	"fmt"
	"strings"
)

// Durable state in foreign-key order. Live connections, login credentials and
// queued debug commands deliberately do not survive an offline database move.
var durableTables = []string{"runtime_key_high_water", "accounts", "characters", "character_inventory_state", "containers", "items", "item_plugs", "selected_item_references", "character_equipment", "game_instances", "game_participants", "game_events", "game_event_receipts", "quest_progress", "quest_progress_events", "reward_progressions", "bounty_claims", "quest_reward_claims", "quest_acquisitions", "quest_vendor_requests", "quest_fact_receipts", "native_activity_results", "quest_purchase_requests", "item_talent_upgrades", "quest_loot_counters", "quest_loot_allocations", "quest_loot_pickups", "vendor_purchases", "reward_progression_layouts", "activity_awards", "activity_pending_rewards", "weekly_award_claims", "account_weekly_award_counts", "activity_checkpoints", "activity_pending_stack_awards", "rpcn_identities", "api_item_state", "bungie_imports", "api_imported_items", "item_talent_state", "item_visual_state", "bungie_account_imports", "account_currencies", "account_preferences", "account_announcements", "account_history", "account_offers", "platform_offers", "bungie_item_receipts", "imported_progressions", "imported_quest_history", "imported_activity_access"}

// CopyTo copies an offline source into an empty destination transactionally.
// Callers must stop source writers for the duration of the copy.
func (s *Store) CopyTo(ctx context.Context, destination *Store) (map[string]int, error) {
	return retryValue(ctx, func(ctx context.Context) (map[string]int, error) {
		return s.copyToAttempt(ctx, destination)
	})
}

func (s *Store) copyToAttempt(ctx context.Context, destination *Store) (map[string]int, error) {
	tx, err := destination.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	for _, table := range durableTables {
		var count int
		if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM "+table).Scan(&count); err != nil {
			return nil, err
		}
		if count != 0 {
			return nil, fmt.Errorf("destination table %s is not empty", table)
		}
	}
	counts := map[string]int{}
	for _, table := range durableTables {
		rows, err := s.db.QueryContext(ctx, "SELECT * FROM "+table)
		if err != nil {
			return nil, err
		}
		columns, err := rows.Columns()
		if err != nil {
			rows.Close()
			return nil, err
		}
		// Column names come only from our own schema, never from a CLI query.
		quoted := make([]string, len(columns))
		marks := make([]string, len(columns))
		for i, column := range columns {
			quoted[i] = `"` + strings.ReplaceAll(column, `"`, `""`) + `"`
			marks[i] = "?"
		}
		insert := "INSERT INTO " + table + " (" + strings.Join(quoted, ",") + ") VALUES (" + strings.Join(marks, ",") + ")"
		for rows.Next() {
			values := make([]any, len(columns))
			pointers := make([]any, len(columns))
			for i := range values {
				pointers[i] = &values[i]
			}
			if err = rows.Scan(pointers...); err != nil {
				rows.Close()
				return nil, err
			}
			if _, err = tx.ExecContext(ctx, insert, values...); err != nil {
				rows.Close()
				return nil, fmt.Errorf("copy %s: %w", table, err)
			}
			counts[table]++
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}
	}
	if s.db.postgres {
		// PostgreSQL advances runtime keys in native sequences without updating
		// runtime_key_high_water on every allocation. Export sequence watermarks
		// so copying PostgreSQL -> SQLite or PostgreSQL -> PostgreSQL preserves
		// exact allocation boundaries.
		for _, space := range []runtimeKeySpace{characterRuntimeKeys, itemRuntimeKeys} {
			last, isCalled, err := readRuntimeKeySequenceState(ctx, s.db, space)
			if err != nil {
				return nil, fmt.Errorf("read source runtime key sequence type %d: %w", space.resourceType, err)
			}
			if !isCalled {
				continue
			}
			if err := upsertRuntimeKeyHighWaterTx(ctx, tx, space.resourceType, last); err != nil {
				return nil, fmt.Errorf("copy runtime_key_high_water type %d: %w", space.resourceType, err)
			}
		}
		var watermarkCount int
		if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM runtime_key_high_water`).Scan(&watermarkCount); err != nil {
			return nil, err
		}
		counts["runtime_key_high_water"] = watermarkCount
	}
	if destination.db.postgres {
		if err = syncPostgresRuntimeKeySequencesFromTableTx(ctx, tx); err != nil {
			return nil, fmt.Errorf("sync destination runtime key sequences: %w", err)
		}
		if _, err = tx.ExecContext(ctx, `SELECT setval(pg_get_serial_sequence('item_plugs','id'),coalesce((SELECT max(id)+1 FROM item_plugs),1),false)`); err != nil {
			return nil, err
		}
	}
	return counts, tx.Commit()
}
