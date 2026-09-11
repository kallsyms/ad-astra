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
}
