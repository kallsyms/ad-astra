package db

var migrations = []string{
	`CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
	)`,
	`CREATE TABLE IF NOT EXISTS accounts (
		id TEXT PRIMARY KEY,
		display_name TEXT NOT NULL,
		parent_key_hex TEXT NOT NULL DEFAULT '4000000007bad13f',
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
		level INTEGER NOT NULL DEFAULT 1,
		light INTEGER NOT NULL DEFAULT 0,
		power INTEGER NOT NULL DEFAULT 0,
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
		public_hash INTEGER NOT NULL DEFAULT 0,
		raw_bap_kind INTEGER NOT NULL,
		name TEXT NOT NULL,
		bucket TEXT NOT NULL,
		container TEXT NOT NULL CHECK(container IN ('equipped','inventory','backpack','vault','postmaster','lost_items')),
		power_level INTEGER NOT NULL DEFAULT 0,
		stack_count INTEGER NOT NULL DEFAULT 1,
		locked INTEGER NOT NULL DEFAULT 0 CHECK(locked IN (0,1)),
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS item_plugs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		item_id TEXT NOT NULL REFERENCES items(id) ON DELETE CASCADE,
		socket INTEGER NOT NULL,
		plug_hash INTEGER NOT NULL,
		enabled INTEGER NOT NULL DEFAULT 1 CHECK(enabled IN (0,1)),
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		UNIQUE(item_id, socket)
	)`,
	`CREATE TABLE IF NOT EXISTS selected_item_references (
		character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
		runtime_key_hex TEXT NOT NULL REFERENCES items(runtime_key_hex) ON DELETE CASCADE,
		raw_bap_kind INTEGER NOT NULL,
		slot INTEGER NOT NULL,
		selected_count INTEGER NOT NULL DEFAULT 0,
		meta0 INTEGER,
		meta1 INTEGER,
		meta2 INTEGER,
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
		next_app_sequence INTEGER NOT NULL DEFAULT 1,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS resource_sequences (
		session_id TEXT NOT NULL REFERENCES activity_sessions(id) ON DELETE CASCADE,
		parent_type INTEGER NOT NULL,
		parent_key_hex TEXT NOT NULL,
		next_sequence INTEGER NOT NULL,
		PRIMARY KEY(session_id, parent_type, parent_key_hex)
	)`,
	`CREATE TABLE IF NOT EXISTS debug_events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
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
		revision INTEGER NOT NULL,
		state_json TEXT NOT NULL,
		updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
	)`,
	`CREATE TABLE IF NOT EXISTS game_events (
		instance_id TEXT NOT NULL REFERENCES game_instances(id) ON DELETE CASCADE,
		revision INTEGER NOT NULL,
		event_json TEXT NOT NULL,
		PRIMARY KEY(instance_id, revision)
	)`,
	`CREATE TABLE IF NOT EXISTS game_event_receipts (
		instance_id TEXT NOT NULL REFERENCES game_instances(id) ON DELETE CASCADE,
		event_id TEXT NOT NULL,
		revision INTEGER NOT NULL,
		PRIMARY KEY(instance_id,event_id)
	)`,
	`CREATE TABLE IF NOT EXISTS quest_progress (
		runtime_key_hex TEXT PRIMARY KEY REFERENCES items(runtime_key_hex) ON DELETE CASCADE,
		character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
		definition_json TEXT NOT NULL,
		values_json TEXT NOT NULL,
		revision INTEGER NOT NULL CHECK(revision > 0),
		updated_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS quest_progress_events (
		runtime_key_hex TEXT NOT NULL REFERENCES quest_progress(runtime_key_hex) ON DELETE CASCADE,
		event_id TEXT NOT NULL,
		request_json TEXT NOT NULL,
		PRIMARY KEY(runtime_key_hex, event_id)
	)`,
	`CREATE TRIGGER IF NOT EXISTS quest_progress_identity_changed
	AFTER UPDATE OF character_id, raw_bap_kind, public_hash ON items
	WHEN OLD.character_id IS NOT NEW.character_id OR OLD.raw_bap_kind != NEW.raw_bap_kind
		OR OLD.public_hash != NEW.public_hash
	BEGIN DELETE FROM quest_progress WHERE runtime_key_hex = OLD.runtime_key_hex; END`,
	`CREATE TABLE IF NOT EXISTS reward_progressions (
		character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
		slot INTEGER NOT NULL CHECK(slot >= 0 AND slot < 127),
		value0 INTEGER NOT NULL CHECK(value0 >= 0 AND value0 <= 2147483647),
		value1 INTEGER NOT NULL CHECK(value1 >= 0 AND value1 <= 2147483647),
		value2 INTEGER NOT NULL CHECK(value2 >= 0 AND value2 <= 2147483647),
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
 entry_count INTEGER NOT NULL CHECK(entry_count > 0 AND entry_count <= 127)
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
	`CREATE TRIGGER IF NOT EXISTS pending_activity_reward_update
    BEFORE UPDATE ON items
    WHEN EXISTS(SELECT 1 FROM activity_pending_rewards WHERE runtime_key_hex=OLD.runtime_key_hex)
    BEGIN SELECT RAISE(ABORT, 'activity reward is pending results return'); END`,
	`CREATE TRIGGER IF NOT EXISTS pending_activity_reward_delete
    BEFORE DELETE ON items
    WHEN EXISTS(SELECT 1 FROM activity_pending_rewards WHERE runtime_key_hex=OLD.runtime_key_hex)
    BEGIN SELECT RAISE(ABORT, 'activity reward is pending results return'); END`,
	`CREATE TABLE IF NOT EXISTS rpcn_identities (
 issuer TEXT NOT NULL, user_id TEXT NOT NULL, account_id TEXT NOT NULL REFERENCES accounts(id),
 PRIMARY KEY(issuer,user_id), UNIQUE(issuer,account_id))`,
	`CREATE TABLE IF NOT EXISTS login_sessions (
 token_hash TEXT PRIMARY KEY, account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 expires_ms INTEGER NOT NULL)`,
	`CREATE INDEX IF NOT EXISTS login_sessions_expiry ON login_sessions(expires_ms)`,
	`CREATE TABLE IF NOT EXISTS api_item_state(item_id TEXT PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE, tracked INTEGER NOT NULL DEFAULT 0)`,
	`CREATE TABLE IF NOT EXISTS bungie_imports(membership_type INTEGER NOT NULL, membership_id TEXT NOT NULL, source_character_id TEXT NOT NULL, account_id TEXT NOT NULL REFERENCES accounts(id), character_id TEXT NOT NULL, snapshot_json TEXT NOT NULL, result_json TEXT NOT NULL, created_at TEXT NOT NULL, PRIMARY KEY(membership_type,membership_id,source_character_id))`,
	`CREATE TABLE IF NOT EXISTS api_authorizations(state TEXT PRIMARY KEY,cookie TEXT NOT NULL,verifier TEXT NOT NULL,expiry INTEGER NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS api_imported_items(item_id TEXT PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE, source_json TEXT NOT NULL, equip_required_level INTEGER NOT NULL DEFAULT 0)`,
	`CREATE TABLE IF NOT EXISTS item_talent_state(item_id TEXT PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE, state_json TEXT NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS item_visual_state(item_id TEXT PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE, state_json TEXT NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS bungie_account_imports (
 membership_type INTEGER NOT NULL, membership_id TEXT NOT NULL,
 account_id TEXT NOT NULL REFERENCES accounts(id), result_json TEXT NOT NULL DEFAULT '{}',
 snapshot_json TEXT NOT NULL DEFAULT '{}', PRIMARY KEY(membership_type,membership_id), UNIQUE(account_id))`,
	`CREATE TABLE IF NOT EXISTS account_currencies (
 account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 public_hash INTEGER NOT NULL, value BIGINT NOT NULL CHECK(value>=0 AND value<=2147483647),
 PRIMARY KEY(account_id,public_hash))`,
	`CREATE TABLE IF NOT EXISTS bungie_item_receipts (
 membership_type INTEGER NOT NULL, membership_id TEXT NOT NULL, source_item_id TEXT NOT NULL,
 runtime_key_hex TEXT NOT NULL, PRIMARY KEY(membership_type,membership_id,source_item_id))`,
	`CREATE TABLE IF NOT EXISTS imported_progressions (
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 public_hash INTEGER NOT NULL, source_json TEXT NOT NULL, PRIMARY KEY(character_id,public_hash))`,
	`CREATE TABLE IF NOT EXISTS imported_quest_history (
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 public_hash INTEGER NOT NULL, source_json TEXT NOT NULL, PRIMARY KEY(character_id,public_hash))`,
	`CREATE TABLE IF NOT EXISTS imported_activity_access (
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 public_hash INTEGER NOT NULL, source_json TEXT NOT NULL, PRIMARY KEY(character_id,public_hash))`,
	`CREATE TABLE IF NOT EXISTS account_preferences(account_id TEXT PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE, state_hex TEXT NOT NULL, helmet_mode INTEGER CHECK(helmet_mode IN (1,2)))`,
	// The legacy class_ability bucket represents the unequipped alternate subclass.
	// It is not a second gameplay equipment slot.
	`DELETE FROM character_equipment WHERE bucket='class_ability'`,
	`UPDATE items SET container='inventory' WHERE bucket='class_ability' AND container='equipped'`,
	`CREATE TABLE IF NOT EXISTS quest_reward_claims (
 character_id TEXT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 step_hash INTEGER NOT NULL,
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
	`CREATE TABLE IF NOT EXISTS account_offers (
 account_id TEXT PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
 state_hex TEXT NOT NULL CHECK(length(state_hex)=512)
 )`,
	`CREATE TABLE IF NOT EXISTS runtime_key_high_water (
		resource_type INTEGER PRIMARY KEY CHECK(resource_type IN (2,6)),
		last_key INTEGER NOT NULL CHECK(
			(resource_type=2 AND last_key BETWEEN 2305843009213693952 AND 3458764513820540927) OR
			(resource_type=6 AND last_key BETWEEN 6917529027641081856 AND 8070450532247928831))
	)`,
}
