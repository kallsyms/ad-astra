package db

import (
	"context"
	"database/sql"

	"github.com/kallsyms/ad-astra/v2/internal/persistence"
)

const gameMigrationLock int64 = 1144083249

func (s *Store) migrate(ctx context.Context) error {
	step := func(name string, apply func(context.Context, *transaction) error) persistence.Migration {
		return persistence.Migration{Name: name, Apply: func(ctx context.Context, tx *sql.Tx) error {
			wrapped := &transaction{Tx: tx, ctx: ctx, postgres: s.db.postgres}
			return apply(ctx, wrapped)
		}}
	}
	return persistence.Migrate(ctx, s.db.DB, s.db.postgres, gameMigrationLock, "schema_migrations", []persistence.Migration{
		step("adopt-game-schema", adoptGameSchemaTx),
		step("recover-runtime-key-watermarks", initializeRuntimeKeysTx),
		step("unique-account-identities", repairAccountIdentitiesTx),
		step("legacy-equipment-buckets", func(ctx context.Context, tx *transaction) error {
			// The alternate subclass is inventory, not a second gameplay slot.
			for _, statement := range []string{
				`DELETE FROM character_equipment WHERE bucket='class_ability'`,
				`UPDATE items SET container='inventory' WHERE bucket='class_ability' AND container='equipped'`,
			} {
				if _, err := tx.ExecContext(ctx, statement); err != nil {
					return err
				}
			}
			return repairLegacyStarterBucketsTx(ctx, tx)
		}),
		step("imported-character-history", repairAllImportedHistoryTx),
		step("legacy-demo-inventory", func(ctx context.Context, tx *transaction) error {
			// This legacy repair calls today's grant/rebuild helpers before
			// recover-inventory-order-counter and vendor-purchase-receipts run.
			if _, err := tx.ExecContext(ctx, vendorPurchasesSchema); err != nil {
				return err
			}
			if err := initializeReferenceOrdersTx(ctx, tx); err != nil {
				return err
			}
			return materializeLegacyDemoInventoriesTx(ctx, tx)
		}),
		step("missing-created-character-history", initializeMissingCharacterHistoryTx),
		step("missing-legacy-demo-baselines", initializeLegacyDemoBaselinesTx),
		step("recover-inventory-order-counter", initializeReferenceOrdersTx),
		step("per-login-bap-keys", func(ctx context.Context, tx *transaction) error {
			_, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS login_session_keys (
             token_hash TEXT PRIMARY KEY REFERENCES login_sessions(token_hash) ON DELETE CASCADE,
             key_hex TEXT NOT NULL CHECK(length(key_hex)=32),
             mac_key_hex TEXT NOT NULL CHECK(length(mac_key_hex)=32))`)
			return err
		}),
		step("explicit-account-parent-key", removeAccountParentDefaultTx),
		step("vendor-purchase-receipts", func(ctx context.Context, tx *transaction) error {
			_, err := tx.ExecContext(ctx, vendorPurchasesSchema)
			return err
		}),
		step("weekly-activity-award-claims", func(ctx context.Context, tx *transaction) error {
			if _, err := tx.ExecContext(ctx, weeklyAwardClaimsSchema); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx, pendingStackAwardsSchema)
			return err
		}),
		step("durable-activity-checkpoints", func(ctx context.Context, tx *transaction) error {
			_, err := tx.ExecContext(ctx, activityCheckpointsSchema)
			return err
		}),
		step("account-weekly-activity-allowances", func(ctx context.Context, tx *transaction) error {
			_, err := tx.ExecContext(ctx, accountWeeklyAwardsSchema)
			return err
		}),
		step("quest-progression-receipts", func(ctx context.Context, tx *transaction) error {
			if err := persistence.EnsureColumn(ctx, tx.Tx, "quest_progress", "policy_version", "TEXT NOT NULL DEFAULT ''"); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, questAcquisitionsSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, questVendorRequestsSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, questFactsSchema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, nativeActivityResultsSchema); err != nil {
				return err
			}
			return nil
		}),
		// An earlier local progression fixture already recorded the preceding
		// migration before native purchase support was added. Upgrade that exact
		// state without editing its receipt or recreating earned inventory.
		step("quest-vendor-purchase-decisions", func(ctx context.Context, tx *transaction) error {
			_, err := tx.ExecContext(ctx, questPurchasesSchema)
			return err
		}),
		step("item-talent-upgrade-decisions", func(ctx context.Context, tx *transaction) error {
			_, err := tx.ExecContext(ctx, talentUpgradesSchema)
			return err
		}),
		step("quest-world-loot-decisions", func(ctx context.Context, tx *transaction) error {
			for _, schema := range []string{questLootCountersSchema, questLootAllocationsSchema, questLootPickupsSchema} {
				if _, err := tx.ExecContext(ctx, schema); err != nil {
					return err
				}
			}
			return nil
		}),
		// Existing stores have already adopted their schema. Adding this table
		// only to gameSchema initializes fresh stores but never upgrades them.
		step("durable-game-participants", func(ctx context.Context, tx *transaction) error {
			_, err := tx.ExecContext(ctx, gameParticipantsSchema)
			return err
		}),
		// Demo seeds and legacy fixtures stored equipped items only by container.
		// Equipment readers (subclass XP, quest conditions, slot occupancy) also
		// require the slot row. Backfill only unambiguous slots: a bucket holding
		// several equipped items is left for an explicit repair.
		step("equipped-container-slot-rows", func(ctx context.Context, tx *transaction) error {
			_, err := tx.ExecContext(ctx, `
INSERT INTO character_equipment (character_id, bucket, item_id, created_at, updated_at)
SELECT i.character_id, i.bucket, i.id, i.updated_at, i.updated_at FROM items i
WHERE i.container = 'equipped' AND i.character_id IS NOT NULL
	AND NOT EXISTS (SELECT 1 FROM character_equipment e
		WHERE (e.character_id = i.character_id AND e.bucket = i.bucket) OR e.item_id = i.id)
	AND NOT EXISTS (SELECT 1 FROM items o
		WHERE o.character_id = i.character_id AND o.bucket = i.bucket AND o.container = 'equipped' AND o.id <> i.id)`)
			return err
		}),
		step("quest-combat-occurrence-receipts", backfillQuestCombatOccurrencesTx),
		step("secondary-lookup-indexes", createSecondaryIndexesTx),
		step("postgres-runtime-key-sequences", initializePostgresRuntimeKeySequencesTx),
		step("login-client-build", func(ctx context.Context, tx *transaction) error {
			return persistence.EnsureColumn(ctx, tx.Tx, "login_sessions", "client_build", "TEXT NOT NULL DEFAULT ''")
		}),
		step("native-platform-offers", func(ctx context.Context, tx *transaction) error {
			_, err := tx.ExecContext(ctx, platformOffersSchema)
			return err
		}),
	})
}

var secondaryLookupIndexes = []string{
	`CREATE INDEX IF NOT EXISTS idx_items_owner_character_container ON items(owner_account_id, character_id, container)`,
	`CREATE INDEX IF NOT EXISTS idx_characters_account_id ON characters(account_id)`,
	`CREATE INDEX IF NOT EXISTS idx_character_equipment_item_id ON character_equipment(item_id)`,
	`CREATE INDEX IF NOT EXISTS idx_bounty_claims_runtime_key_hex ON bounty_claims(runtime_key_hex)`,
	`CREATE INDEX IF NOT EXISTS idx_quest_reward_claims_runtime_key_hex ON quest_reward_claims(runtime_key_hex)`,
	`CREATE INDEX IF NOT EXISTS idx_quest_fact_receipts_event_id ON quest_fact_receipts(event_id)`,
	`CREATE INDEX IF NOT EXISTS idx_activity_pending_rewards_character_id ON activity_pending_rewards(character_id)`,
	`CREATE INDEX IF NOT EXISTS idx_activity_pending_stack_awards_character_id ON activity_pending_stack_awards(character_id)`,
	`CREATE INDEX IF NOT EXISTS idx_quest_progress_character_id ON quest_progress(character_id)`,
	`CREATE INDEX IF NOT EXISTS idx_quest_loot_allocations_character_instance_lifetime ON quest_loot_allocations(character_id, instance_id, lifetime_id)`,
	`CREATE INDEX IF NOT EXISTS idx_api_authorizations_expiry ON api_authorizations(expiry)`,
	`CREATE INDEX IF NOT EXISTS idx_accounts_lower_display_name ON accounts(lower(display_name))`,
}

func createSecondaryIndexesTx(ctx context.Context, tx *transaction) error {
	for _, statement := range secondaryLookupIndexes {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}

func adoptGameSchemaTx(ctx context.Context, tx *transaction) error {
	for _, statement := range gameSchema(tx.postgres) {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	// These are the documented pre-versioning shape differences. CREATE IF NOT
	// EXISTS alone does not upgrade an old table. Ownerless events stay NULL.
	if err := persistence.EnsureColumn(ctx, tx.Tx, "accounts", "parent_key_hex", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return err
	}
	if err := persistence.EnsureColumn(ctx, tx.Tx, "debug_events", "owner_account_id", "TEXT REFERENCES accounts(id)"); err != nil {
		return err
	}
	if err := persistence.EnsureColumn(ctx, tx.Tx, "quest_progress", "policy_version", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return err
	}
	triggers := sqliteTriggers
	if tx.postgres {
		triggers = postgresTriggers
		// Preserve historical text; change only the default for future rows.
		if _, err := tx.ExecContext(ctx, `ALTER TABLE game_instances ALTER COLUMN updated_at SET DEFAULT `+postgresTimestampDefault); err != nil {
			return err
		}
	}
	for _, statement := range triggers {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}

const postgresTimestampDefault = `(to_char(CURRENT_TIMESTAMP AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"'))`

// BIGINT has integer affinity in SQLite and preserves unsigned protocol values
// within signed 64-bit SQL range on PostgreSQL. Only generated row IDs require
// different declarations; SQLite must retain the true INTEGER rowid alias.
func gameSchema(postgres bool) []string {
	identity := "INTEGER PRIMARY KEY AUTOINCREMENT"
	timestampDefault := "(strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))"
	if postgres {
		identity = "BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY"
		timestampDefault = postgresTimestampDefault
	}
	statements := []string{
		`CREATE TABLE IF NOT EXISTS accounts (
		id TEXT PRIMARY KEY,
		display_name TEXT NOT NULL,
		parent_key_hex TEXT NOT NULL,
		selected_character_id TEXT,
		service_token_hex TEXT NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
		`CREATE TABLE IF NOT EXISTS characters (
		id TEXT PRIMARY KEY,
		account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
		runtime_key_hex TEXT NOT NULL UNIQUE,
		class TEXT NOT NULL CHECK(class IN ('titan','hunter','warlock')),
		race TEXT NOT NULL DEFAULT '',
		gender TEXT NOT NULL DEFAULT '',
		level BIGINT NOT NULL DEFAULT 1,
		light BIGINT NOT NULL DEFAULT 0,
		power BIGINT NOT NULL DEFAULT 0,
		appearance_json TEXT NOT NULL DEFAULT '{}',
		progression_json TEXT NOT NULL DEFAULT '{}',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
		`CREATE TABLE IF NOT EXISTS containers (
		id TEXT PRIMARY KEY,
		account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
		character_id TEXT REFERENCES characters(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		kind TEXT NOT NULL CHECK(kind IN ('equipped','inventory','backpack','vault','postmaster','lost_items')),
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
		`CREATE TABLE IF NOT EXISTS items (
		id TEXT PRIMARY KEY,
		owner_account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
		character_id TEXT REFERENCES characters(id) ON DELETE SET NULL,
		runtime_key_hex TEXT NOT NULL UNIQUE,
		public_hash BIGINT NOT NULL DEFAULT 0,
		raw_bap_kind BIGINT NOT NULL,
		name TEXT NOT NULL,
		bucket TEXT NOT NULL,
		container TEXT NOT NULL CHECK(container IN ('equipped','inventory','backpack','vault','postmaster','lost_items')),
		power_level BIGINT NOT NULL DEFAULT 0,
		stack_count BIGINT NOT NULL DEFAULT 1,
		locked BIGINT NOT NULL DEFAULT 0 CHECK(locked IN (0,1)),
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
		`CREATE TABLE IF NOT EXISTS item_plugs (
		id ` + identity + `,
		item_id TEXT NOT NULL REFERENCES items(id) ON DELETE CASCADE,
		socket BIGINT NOT NULL,
		plug_hash BIGINT NOT NULL,
		enabled BIGINT NOT NULL DEFAULT 1 CHECK(enabled IN (0,1)),
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		UNIQUE(item_id, socket)
	)`,
		`CREATE TABLE IF NOT EXISTS selected_item_references (
		character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
		runtime_key_hex TEXT NOT NULL REFERENCES items(runtime_key_hex) ON DELETE CASCADE,
		raw_bap_kind BIGINT NOT NULL,
		slot BIGINT NOT NULL,
		selected_count BIGINT NOT NULL DEFAULT 0,
		meta0 BIGINT,
		meta1 BIGINT,
		meta2 BIGINT,
		source TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		PRIMARY KEY(character_id, runtime_key_hex)
	)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_selected_item_references_character_slot
		ON selected_item_references(character_id, slot)`,
		`CREATE TABLE IF NOT EXISTS character_equipment (
		character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
		bucket TEXT NOT NULL,
		item_id TEXT NOT NULL REFERENCES items(id) ON DELETE CASCADE,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		PRIMARY KEY(character_id, bucket)
	)`,
		`CREATE TABLE IF NOT EXISTS activity_sessions (
		id TEXT PRIMARY KEY,
		account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
		character_id TEXT REFERENCES characters(id) ON DELETE SET NULL,
		kind TEXT NOT NULL CHECK(kind IN ('main','activity')),
		selected_account_token_hex TEXT NOT NULL DEFAULT '',
		tower_phase TEXT NOT NULL DEFAULT 'boot',
		activity_endpoint TEXT NOT NULL DEFAULT '',
		next_app_sequence BIGINT NOT NULL DEFAULT 1,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
		`CREATE TABLE IF NOT EXISTS resource_sequences (
		session_id TEXT NOT NULL REFERENCES activity_sessions(id) ON DELETE CASCADE,
		parent_type BIGINT NOT NULL,
		parent_key_hex TEXT NOT NULL,
		next_sequence BIGINT NOT NULL,
		PRIMARY KEY(session_id, parent_type, parent_key_hex)
	)`,
		`CREATE TABLE IF NOT EXISTS debug_events (
		id ` + identity + `,
		owner_account_id TEXT REFERENCES accounts(id),
		type TEXT NOT NULL,
		status TEXT NOT NULL CHECK(status IN ('queued','sent','failed')),
		session_id TEXT NOT NULL DEFAULT '',
		payload_json TEXT NOT NULL DEFAULT '{}',
		result_json TEXT NOT NULL DEFAULT '{}',
		created_at TEXT NOT NULL,
		dispatched_at TEXT NOT NULL DEFAULT ''
	)`,
		`CREATE TABLE IF NOT EXISTS game_instances (
		id TEXT PRIMARY KEY,
		revision BIGINT NOT NULL,
		state_json TEXT NOT NULL,
		updated_at TEXT NOT NULL DEFAULT ` + timestampDefault + `
	)`,
		gameParticipantsSchema,
		`CREATE TABLE IF NOT EXISTS game_events (
		instance_id TEXT NOT NULL REFERENCES game_instances(id) ON DELETE CASCADE,
		revision BIGINT NOT NULL,
		event_json TEXT NOT NULL,
		PRIMARY KEY(instance_id, revision)
	)`,
		`CREATE TABLE IF NOT EXISTS game_event_receipts (
		instance_id TEXT NOT NULL REFERENCES game_instances(id) ON DELETE CASCADE,
		event_id TEXT NOT NULL,
		revision BIGINT NOT NULL,
		PRIMARY KEY(instance_id,event_id)
	)`,
		`CREATE TABLE IF NOT EXISTS quest_progress (
		runtime_key_hex TEXT PRIMARY KEY REFERENCES items(runtime_key_hex) ON DELETE CASCADE,
		character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
		definition_json TEXT NOT NULL,
		values_json TEXT NOT NULL,
		revision BIGINT NOT NULL CHECK(revision > 0),
		updated_at TEXT NOT NULL,
		policy_version TEXT NOT NULL DEFAULT ''
	)`,
		`CREATE TABLE IF NOT EXISTS quest_progress_events (
		runtime_key_hex TEXT NOT NULL REFERENCES quest_progress(runtime_key_hex) ON DELETE CASCADE,
		event_id TEXT NOT NULL,
		request_json TEXT NOT NULL,
		PRIMARY KEY(runtime_key_hex, event_id)
	)`,
		`CREATE TABLE IF NOT EXISTS reward_progressions (
		character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
		slot BIGINT NOT NULL CHECK(slot >= 0 AND slot < 127),
		value0 BIGINT NOT NULL CHECK(value0 >= 0 AND value0 <= 2147483647),
		value1 BIGINT NOT NULL CHECK(value1 >= 0 AND value1 <= 2147483647),
		value2 BIGINT NOT NULL CHECK(value2 >= 0 AND value2 <= 2147483647),
		PRIMARY KEY(character_id,slot)
	)`,
		`CREATE TABLE IF NOT EXISTS bounty_claims (
		character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
		runtime_key_hex TEXT NOT NULL,
		receipt_json TEXT NOT NULL,
		PRIMARY KEY(character_id,runtime_key_hex)
	)`,
		`CREATE TABLE IF NOT EXISTS reward_progression_layouts (
 character_id TEXT PRIMARY KEY REFERENCES characters(id) ON DELETE CASCADE,
 entry_count BIGINT NOT NULL CHECK(entry_count > 0 AND entry_count <= 127)
 )`,
		`CREATE TABLE IF NOT EXISTS activity_awards (
		instance_id TEXT NOT NULL REFERENCES game_instances(id),
		event_id TEXT NOT NULL,
		character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
		receipt_json TEXT NOT NULL,
		PRIMARY KEY(instance_id,event_id,character_id)
	)`,
		`CREATE TABLE IF NOT EXISTS activity_pending_rewards (
        runtime_key_hex TEXT PRIMARY KEY REFERENCES items(runtime_key_hex),
        instance_id TEXT NOT NULL,
        event_id TEXT NOT NULL,
        character_id TEXT NOT NULL,
        FOREIGN KEY(instance_id,event_id,character_id) REFERENCES activity_awards(instance_id,event_id,character_id) ON DELETE CASCADE
    )`,
		`CREATE TABLE IF NOT EXISTS rpcn_identities (
 issuer TEXT NOT NULL, user_id TEXT NOT NULL, account_id TEXT NOT NULL REFERENCES accounts(id),
 PRIMARY KEY(issuer,user_id), UNIQUE(issuer,account_id))`,
		`CREATE TABLE IF NOT EXISTS login_sessions (
 token_hash TEXT PRIMARY KEY, account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 expires_ms BIGINT NOT NULL)`,
		`CREATE INDEX IF NOT EXISTS login_sessions_expiry ON login_sessions(expires_ms)`,
		`CREATE TABLE IF NOT EXISTS api_item_state(item_id TEXT PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE, tracked BIGINT NOT NULL DEFAULT 0)`,
		`CREATE TABLE IF NOT EXISTS bungie_imports(membership_type BIGINT NOT NULL, membership_id TEXT NOT NULL, source_character_id TEXT NOT NULL, account_id TEXT NOT NULL REFERENCES accounts(id), character_id TEXT NOT NULL, snapshot_json TEXT NOT NULL, result_json TEXT NOT NULL, created_at TEXT NOT NULL, PRIMARY KEY(membership_type,membership_id,source_character_id))`,
		`CREATE TABLE IF NOT EXISTS api_authorizations(state TEXT PRIMARY KEY,cookie TEXT NOT NULL,verifier TEXT NOT NULL,expiry BIGINT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS api_imported_items(item_id TEXT PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE, source_json TEXT NOT NULL, equip_required_level BIGINT NOT NULL DEFAULT 0)`,
		`CREATE TABLE IF NOT EXISTS item_talent_state(item_id TEXT PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE, state_json TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS item_visual_state(item_id TEXT PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE, state_json TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS bungie_account_imports (
 membership_type BIGINT NOT NULL, membership_id TEXT NOT NULL,
 account_id TEXT NOT NULL REFERENCES accounts(id), result_json TEXT NOT NULL DEFAULT '{}',
 snapshot_json TEXT NOT NULL DEFAULT '{}', PRIMARY KEY(membership_type,membership_id), UNIQUE(account_id))`,
		`CREATE TABLE IF NOT EXISTS account_currencies (
 account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 public_hash BIGINT NOT NULL, value BIGINT NOT NULL CHECK(value>=0 AND value<=2147483647),
 PRIMARY KEY(account_id,public_hash))`,
		`CREATE TABLE IF NOT EXISTS bungie_item_receipts (
 membership_type BIGINT NOT NULL, membership_id TEXT NOT NULL, source_item_id TEXT NOT NULL,
 runtime_key_hex TEXT NOT NULL, PRIMARY KEY(membership_type,membership_id,source_item_id))`,
		`CREATE TABLE IF NOT EXISTS imported_progressions (
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 public_hash BIGINT NOT NULL, source_json TEXT NOT NULL, PRIMARY KEY(character_id,public_hash))`,
		`CREATE TABLE IF NOT EXISTS imported_quest_history (
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 public_hash BIGINT NOT NULL, source_json TEXT NOT NULL, PRIMARY KEY(character_id,public_hash))`,
		`CREATE TABLE IF NOT EXISTS imported_activity_access (
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 public_hash BIGINT NOT NULL, source_json TEXT NOT NULL, PRIMARY KEY(character_id,public_hash))`,
		`CREATE TABLE IF NOT EXISTS account_preferences(account_id TEXT PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE, state_hex TEXT NOT NULL, helmet_mode BIGINT CHECK(helmet_mode IN (1,2)))`,
		vendorPurchasesSchema,
		`CREATE TABLE IF NOT EXISTS quest_reward_claims (
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 step_hash BIGINT NOT NULL,
 runtime_key_hex TEXT NOT NULL,
 receipt_json TEXT NOT NULL,
 PRIMARY KEY(character_id,step_hash)
 )`,
		`CREATE TABLE IF NOT EXISTS account_announcements (
 account_id TEXT PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
 revision TEXT NOT NULL
 )`,
		`CREATE TABLE IF NOT EXISTS account_history (
 account_id TEXT PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
 state_hex TEXT NOT NULL CHECK(length(state_hex)=5120)
 )`,
		platformOffersSchema,
		`CREATE TABLE IF NOT EXISTS account_offers (
 account_id TEXT PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
 state_hex TEXT NOT NULL CHECK(length(state_hex)=512)
 )`,
		`CREATE TABLE IF NOT EXISTS runtime_key_high_water (
		resource_type BIGINT PRIMARY KEY CHECK(resource_type IN (2,6)),
		last_key BIGINT NOT NULL CHECK(
			(resource_type=2 AND last_key BETWEEN 2305843009213693952 AND 3458764513820540927) OR
			(resource_type=6 AND last_key BETWEEN 6917529027641081856 AND 8070450532247928831))
	)`,
		questAcquisitionsSchema,
		questVendorRequestsSchema,
		questFactsSchema,
		nativeActivityResultsSchema,
		questPurchasesSchema,
		talentUpgradesSchema,
		questLootCountersSchema,
		questLootAllocationsSchema,
		questLootPickupsSchema,
	}
	if postgres {
		statements = append(statements, postgresRuntimeKeySequences...)
	}
	return statements
}

var sqliteTriggers = []string{
	`CREATE TRIGGER IF NOT EXISTS quest_progress_identity_changed
	AFTER UPDATE OF character_id, raw_bap_kind, public_hash ON items
	WHEN OLD.character_id IS NOT NEW.character_id OR OLD.raw_bap_kind != NEW.raw_bap_kind
		OR OLD.public_hash != NEW.public_hash
	BEGIN DELETE FROM quest_progress WHERE runtime_key_hex = OLD.runtime_key_hex; END`,
	`CREATE TRIGGER IF NOT EXISTS pending_activity_reward_update
    BEFORE UPDATE ON items
    WHEN EXISTS(SELECT 1 FROM activity_pending_rewards WHERE runtime_key_hex=OLD.runtime_key_hex)
    BEGIN SELECT RAISE(ABORT, 'activity reward is pending results return'); END`,
	`CREATE TRIGGER IF NOT EXISTS pending_activity_reward_delete
    BEFORE DELETE ON items
    WHEN EXISTS(SELECT 1 FROM activity_pending_rewards WHERE runtime_key_hex=OLD.runtime_key_hex)
    BEGIN SELECT RAISE(ABORT, 'activity reward is pending results return'); END`,
}
