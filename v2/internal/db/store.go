package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

type Account struct {
	ID                  string `json:"id"`
	DisplayName         string `json:"display_name"`
	ParentKeyHex        string `json:"parent_key_hex"`
	SelectedCharacterID string `json:"selected_character_id"`
	ServiceTokenHex     string `json:"service_token_hex"`
	CreatedAt           string `json:"created_at"`
	UpdatedAt           string `json:"updated_at"`
}

type Character struct {
	ID              string `json:"id"`
	AccountID       string `json:"account_id"`
	RuntimeKeyHex   string `json:"runtime_key_hex"`
	Class           string `json:"class"`
	Race            string `json:"race"`
	Gender          string `json:"gender"`
	Level           int    `json:"level"`
	Light           int    `json:"light"`
	Power           int    `json:"power"`
	AppearanceJSON  string `json:"appearance_json"`
	ProgressionJSON string `json:"progression_json"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

type Item struct {
	ID             string `json:"id"`
	OwnerAccountID string `json:"owner_account_id"`
	CharacterID    string `json:"character_id"`
	RuntimeKeyHex  string `json:"runtime_key_hex"`
	PublicHash     int64  `json:"public_hash"`
	RawBAPKind     int    `json:"raw_bap_kind"`
	Name           string `json:"name"`
	Bucket         string `json:"bucket"`
	Container      string `json:"container"`
	PowerLevel     int    `json:"power_level"`
	StackCount     int    `json:"stack_count"`
	Locked         bool   `json:"locked"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

type ItemPlug struct {
	ID        int64  `json:"id"`
	ItemID    string `json:"item_id"`
	Socket    int    `json:"socket"`
	PlugHash  int64  `json:"plug_hash"`
	Enabled   bool   `json:"enabled"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type DebugEvent struct {
	ID         int64  `json:"id"`
	Type       string `json:"type"`
	Status     string `json:"status"`
	SessionID  string `json:"session_id"`
	Payload    string `json:"payload"`
	Result     string `json:"result"`
	CreatedAt  string `json:"created_at"`
	Dispatched string `json:"dispatched_at"`
}

type ActivitySession struct {
	ID                      string `json:"id"`
	AccountID               string `json:"account_id"`
	CharacterID             string `json:"character_id"`
	Kind                    string `json:"kind"`
	SelectedAccountTokenHex string `json:"selected_account_token_hex"`
	TowerPhase              string `json:"tower_phase"`
	ActivityEndpoint        string `json:"activity_endpoint"`
	NextAppSequence         uint32 `json:"next_app_sequence"`
	CreatedAt               string `json:"created_at"`
	UpdatedAt               string `json:"updated_at"`
}

type ActivitySessionInput struct {
	ID                      string
	AccountID               string
	CharacterID             string
	Kind                    string
	SelectedAccountTokenHex string
	TowerPhase              string
	ActivityEndpoint        string
	NextAppSequence         uint32
}

type GrantItemInput struct {
	OwnerAccountID string           `json:"owner_account_id"`
	CharacterID    string           `json:"character_id"`
	RuntimeKeyHex  string           `json:"runtime_key_hex"`
	PublicHash     int64            `json:"public_hash"`
	RawBAPKind     int              `json:"raw_bap_kind"`
	Name           string           `json:"name"`
	Bucket         string           `json:"bucket"`
	Container      string           `json:"container"`
	PowerLevel     int              `json:"power_level"`
	StackCount     int              `json:"stack_count"`
	Locked         bool             `json:"locked"`
	Plugs          []GrantPlugInput `json:"plugs"`
}

type GrantPlugInput struct {
	Socket   int   `json:"socket"`
	PlugHash int64 `json:"plug_hash"`
	Enabled  bool  `json:"enabled"`
}

func Open(ctx context.Context, path string, seed string) (*Store, error) {
	if path == "" {
		return nil, errors.New("db path is required")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	database, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	store := &Store{db: database}
	if err := store.configure(ctx); err != nil {
		_ = database.Close()
		return nil, err
	}
	if err := store.migrate(ctx); err != nil {
		_ = database.Close()
		return nil, err
	}
	if seed != "none" {
		if err := store.SeedDefault(ctx); err != nil {
			_ = database.Close()
			return nil, err
		}
	}
	return store, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) DB() *sql.DB {
	return s.db
}

func (s *Store) configure(ctx context.Context) error {
	pragmas := []string{
		`PRAGMA journal_mode=WAL`,
		`PRAGMA foreign_keys=ON`,
		`PRAGMA busy_timeout=5000`,
	}
	for _, stmt := range pragmas {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) migrate(ctx context.Context) error {
	for i, stmt := range migrations {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
	}
	if err := s.ensureColumn(ctx, "accounts", "parent_key_hex", `ALTER TABLE accounts ADD COLUMN parent_key_hex TEXT NOT NULL DEFAULT '4000000007bad13f'`); err != nil {
		return err
	}
	return nil
}

func (s *Store) ensureColumn(ctx context.Context, table, column, alter string) error {
	rows, err := s.db.QueryContext(ctx, `PRAGMA table_info(`+table+`)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, typ string
		var notNull int
		var defaultValue any
		var pk int
		if err := rows.Scan(&cid, &name, &typ, &notNull, &defaultValue, &pk); err != nil {
			return err
		}
		if name == column {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, alter)
	return err
}

func (s *Store) SeedDefault(ctx context.Context) error {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM accounts`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
INSERT INTO accounts (id, display_name, parent_key_hex, selected_character_id, service_token_hex, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
		"local-account", "User_1", "4000000007bad13f", "titan-light8", "0000f1376a2dc728", now, now); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
INSERT INTO characters (
	id, account_id, runtime_key_hex, class, race, gender, level, light, power,
	appearance_json, progression_json, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"titan-light8", "local-account", "200000000ef35ec8", "titan", "exo", "masculine", 2, 8, 8,
		`{"source":"titan-light8"}`, `{"first_run_cinematics_played":true}`, now, now); err != nil {
		return err
	}
	for _, container := range []struct {
		id   string
		name string
		kind string
	}{
		{"equipped-primary", "Equipped Primary", "equipped"},
		{"backpack", "Backpack", "inventory"},
		{"vault", "Vault", "vault"},
		{"postmaster", "Postmaster", "postmaster"},
	} {
		if _, err := tx.ExecContext(ctx, `
INSERT INTO containers (id, account_id, character_id, name, kind, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
			container.id, "local-account", "titan-light8", container.name, container.kind, now, now); err != nil {
			return err
		}
	}
	items := []GrantItemInput{
		{
			OwnerAccountID: "local-account",
			CharacterID:    "titan-light8",
			RuntimeKeyHex:  "60000019d4484597",
			PublicHash:     0x6873ae9c,
			RawBAPKind:     0x8e17,
			Name:           "MARSHAL-A",
			Bucket:         "primary",
			Container:      "equipped",
			PowerLevel:     8,
			StackCount:     1,
		},
		{
			OwnerAccountID: "local-account",
			CharacterID:    "titan-light8",
			RuntimeKeyHex:  "60000019d4579372",
			PublicHash:     0x1cba8a98,
			RawBAPKind:     0x8e0e,
			Name:           "KHVOSTOV 7G-02",
			Bucket:         "primary",
			Container:      "backpack",
			PowerLevel:     8,
			StackCount:     1,
		},
	}
	for _, item := range items {
		if err := grantItemTx(ctx, tx, item, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ListAccounts(ctx context.Context) ([]Account, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, display_name, parent_key_hex, coalesce(selected_character_id, ''), service_token_hex, created_at, updated_at
FROM accounts
ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Account
	for rows.Next() {
		var account Account
		if err := rows.Scan(&account.ID, &account.DisplayName, &account.ParentKeyHex, &account.SelectedCharacterID, &account.ServiceTokenHex, &account.CreatedAt, &account.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, account)
	}
	return out, rows.Err()
}

func (s *Store) ListCharacters(ctx context.Context) ([]Character, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, account_id, runtime_key_hex, class, race, gender, level, light, power,
       appearance_json, progression_json, created_at, updated_at
FROM characters
ORDER BY account_id, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Character
	for rows.Next() {
		var character Character
		if err := rows.Scan(
			&character.ID, &character.AccountID, &character.RuntimeKeyHex, &character.Class,
			&character.Race, &character.Gender, &character.Level, &character.Light, &character.Power,
			&character.AppearanceJSON, &character.ProgressionJSON, &character.CreatedAt, &character.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, character)
	}
	return out, rows.Err()
}

func (s *Store) ListItems(ctx context.Context) ([]Item, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, owner_account_id, coalesce(character_id, ''), runtime_key_hex, public_hash,
       raw_bap_kind, name, bucket, container, power_level, stack_count, locked, created_at, updated_at
FROM items
ORDER BY owner_account_id, character_id, bucket, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Item
	for rows.Next() {
		var item Item
		if err := rows.Scan(
			&item.ID, &item.OwnerAccountID, &item.CharacterID, &item.RuntimeKeyHex,
			&item.PublicHash, &item.RawBAPKind, &item.Name, &item.Bucket, &item.Container,
			&item.PowerLevel, &item.StackCount, &item.Locked, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) SelectedAccount(ctx context.Context) (Account, Character, error) {
	var account Account
	err := s.db.QueryRowContext(ctx, `
SELECT id, display_name, parent_key_hex, selected_character_id, service_token_hex, created_at, updated_at
FROM accounts
ORDER BY id
LIMIT 1`).Scan(&account.ID, &account.DisplayName, &account.ParentKeyHex, &account.SelectedCharacterID, &account.ServiceTokenHex, &account.CreatedAt, &account.UpdatedAt)
	if err != nil {
		return Account{}, Character{}, err
	}
	characterID := account.SelectedCharacterID
	if characterID == "" {
		return account, Character{}, sql.ErrNoRows
	}
	character, err := s.Character(ctx, characterID)
	return account, character, err
}

func (s *Store) Character(ctx context.Context, id string) (Character, error) {
	var character Character
	err := s.db.QueryRowContext(ctx, `
SELECT id, account_id, runtime_key_hex, class, race, gender, level, light, power,
       appearance_json, progression_json, created_at, updated_at
FROM characters
WHERE id = ?`, id).Scan(
		&character.ID, &character.AccountID, &character.RuntimeKeyHex, &character.Class,
		&character.Race, &character.Gender, &character.Level, &character.Light, &character.Power,
		&character.AppearanceJSON, &character.ProgressionJSON, &character.CreatedAt, &character.UpdatedAt,
	)
	return character, err
}

func (s *Store) ItemsForCharacter(ctx context.Context, characterID string) ([]Item, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, owner_account_id, coalesce(character_id, ''), runtime_key_hex, public_hash,
       raw_bap_kind, name, bucket, container, power_level, stack_count, locked, created_at, updated_at
FROM items
WHERE character_id = ? OR container IN ('vault', 'postmaster')
ORDER BY container, bucket, id`, characterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Item
	for rows.Next() {
		var item Item
		if err := rows.Scan(
			&item.ID, &item.OwnerAccountID, &item.CharacterID, &item.RuntimeKeyHex,
			&item.PublicHash, &item.RawBAPKind, &item.Name, &item.Bucket, &item.Container,
			&item.PowerLevel, &item.StackCount, &item.Locked, &item.CreatedAt, &item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) SelectCharacter(ctx context.Context, characterID string) error {
	character, err := s.Character(ctx, characterID)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err = s.db.ExecContext(ctx, `
UPDATE accounts SET selected_character_id = ?, updated_at = ? WHERE id = ?`,
		character.ID, now, character.AccountID)
	return err
}

func (s *Store) GrantItem(ctx context.Context, item GrantItemInput) (Item, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Item{}, err
	}
	defer tx.Rollback()
	if err := grantItemTx(ctx, tx, item, now); err != nil {
		return Item{}, err
	}
	if err := tx.Commit(); err != nil {
		return Item{}, err
	}
	return s.ItemByRuntimeKey(ctx, item.RuntimeKeyHex)
}

func grantItemTx(ctx context.Context, tx *sql.Tx, item GrantItemInput, now string) error {
	if item.StackCount == 0 {
		item.StackCount = 1
	}
	id := item.RuntimeKeyHex
	if item.Name == "" {
		item.Name = fmt.Sprintf("item-%s", item.RuntimeKeyHex)
	}
	if _, err := tx.ExecContext(ctx, `
INSERT INTO items (
	id, owner_account_id, character_id, runtime_key_hex, public_hash, raw_bap_kind,
	name, bucket, container, power_level, stack_count, locked, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
	owner_account_id = excluded.owner_account_id,
	character_id = excluded.character_id,
	public_hash = excluded.public_hash,
	raw_bap_kind = excluded.raw_bap_kind,
	name = excluded.name,
	bucket = excluded.bucket,
	container = excluded.container,
	power_level = excluded.power_level,
	stack_count = excluded.stack_count,
	locked = excluded.locked,
	updated_at = excluded.updated_at`,
		id, item.OwnerAccountID, nullEmpty(item.CharacterID), item.RuntimeKeyHex, item.PublicHash, item.RawBAPKind,
		item.Name, item.Bucket, item.Container, item.PowerLevel, item.StackCount, item.Locked, now, now,
	); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM item_plugs WHERE item_id = ?`, id); err != nil {
		return err
	}
	for _, plug := range item.Plugs {
		if _, err := tx.ExecContext(ctx, `
INSERT INTO item_plugs (item_id, socket, plug_hash, enabled, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?)`,
			id, plug.Socket, plug.PlugHash, plug.Enabled, now, now); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) ItemByRuntimeKey(ctx context.Context, runtimeKeyHex string) (Item, error) {
	var item Item
	err := s.db.QueryRowContext(ctx, `
SELECT id, owner_account_id, coalesce(character_id, ''), runtime_key_hex, public_hash,
       raw_bap_kind, name, bucket, container, power_level, stack_count, locked, created_at, updated_at
FROM items
WHERE runtime_key_hex = ?`, runtimeKeyHex).Scan(
		&item.ID, &item.OwnerAccountID, &item.CharacterID, &item.RuntimeKeyHex,
		&item.PublicHash, &item.RawBAPKind, &item.Name, &item.Bucket, &item.Container,
		&item.PowerLevel, &item.StackCount, &item.Locked, &item.CreatedAt, &item.UpdatedAt,
	)
	return item, err
}

func (s *Store) EquipItem(ctx context.Context, characterID string, runtimeKeyHex string, bucket string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `
UPDATE items SET container = 'backpack', updated_at = ?
WHERE character_id = ? AND bucket = ? AND container = 'equipped'`,
		now, characterID, bucket); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
UPDATE items SET character_id = ?, bucket = ?, container = 'equipped', updated_at = ?
WHERE runtime_key_hex = ?`,
		characterID, bucket, now, runtimeKeyHex); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
INSERT INTO character_equipment (character_id, bucket, item_id, created_at, updated_at)
VALUES (?, ?, (SELECT id FROM items WHERE runtime_key_hex = ?), ?, ?)
ON CONFLICT(character_id, bucket) DO UPDATE SET
	item_id = excluded.item_id,
	updated_at = excluded.updated_at`,
		characterID, bucket, runtimeKeyHex, now, now); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) MoveItem(ctx context.Context, runtimeKeyHex string, container string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.ExecContext(ctx, `
UPDATE items SET container = ?, updated_at = ? WHERE runtime_key_hex = ?`,
		container, now, runtimeKeyHex)
	return err
}

func (s *Store) UpsertActivitySession(ctx context.Context, input ActivitySessionInput) (ActivitySession, error) {
	if input.ID == "" {
		return ActivitySession{}, errors.New("activity session id is required")
	}
	if input.Kind == "" {
		input.Kind = "main"
	}
	if input.TowerPhase == "" {
		input.TowerPhase = "boot"
	}
	if input.NextAppSequence == 0 {
		input.NextAppSequence = 1
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.ExecContext(ctx, `
INSERT INTO activity_sessions (
	id, account_id, character_id, kind, selected_account_token_hex, tower_phase,
	activity_endpoint, next_app_sequence, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
	account_id = excluded.account_id,
	character_id = excluded.character_id,
	kind = excluded.kind,
	selected_account_token_hex = excluded.selected_account_token_hex,
	tower_phase = excluded.tower_phase,
	activity_endpoint = excluded.activity_endpoint,
	next_app_sequence = excluded.next_app_sequence,
	updated_at = excluded.updated_at`,
		input.ID, input.AccountID, nullEmpty(input.CharacterID), input.Kind, input.SelectedAccountTokenHex,
		input.TowerPhase, input.ActivityEndpoint, input.NextAppSequence, now, now)
	if err != nil {
		return ActivitySession{}, err
	}
	if _, err := s.db.ExecContext(ctx, `
DELETE FROM resource_sequences WHERE session_id = ?`, input.ID); err != nil {
		return ActivitySession{}, err
	}
	return s.ActivitySession(ctx, input.ID)
}

func (s *Store) ActivitySession(ctx context.Context, id string) (ActivitySession, error) {
	var session ActivitySession
	err := s.db.QueryRowContext(ctx, `
SELECT id, account_id, coalesce(character_id, ''), kind, selected_account_token_hex,
       tower_phase, activity_endpoint, next_app_sequence, created_at, updated_at
FROM activity_sessions
WHERE id = ?`, id).Scan(
		&session.ID, &session.AccountID, &session.CharacterID, &session.Kind,
		&session.SelectedAccountTokenHex, &session.TowerPhase, &session.ActivityEndpoint,
		&session.NextAppSequence, &session.CreatedAt, &session.UpdatedAt,
	)
	return session, err
}

func (s *Store) UpdateActivitySessionRuntime(ctx context.Context, id string, tokenHex string, towerPhase string, endpoint string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.ExecContext(ctx, `
UPDATE activity_sessions
SET selected_account_token_hex = coalesce(nullif(?, ''), selected_account_token_hex),
    tower_phase = coalesce(nullif(?, ''), tower_phase),
    activity_endpoint = coalesce(nullif(?, ''), activity_endpoint),
    updated_at = ?
WHERE id = ?`, tokenHex, towerPhase, endpoint, now, id)
	return err
}

func (s *Store) NextAppSequence(ctx context.Context, sessionID string, seed uint32) (uint32, error) {
	if seed == 0 {
		seed = 1
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `
UPDATE activity_sessions
SET next_app_sequence = ?
WHERE id = ? AND next_app_sequence <= 0`, seed, sessionID); err != nil {
		return 0, err
	}
	var current uint32
	if err := tx.QueryRowContext(ctx, `
SELECT next_app_sequence FROM activity_sessions WHERE id = ?`, sessionID).Scan(&current); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `
UPDATE activity_sessions SET next_app_sequence = ?, updated_at = ? WHERE id = ?`,
		current+1, time.Now().UTC().Format(time.RFC3339Nano), sessionID); err != nil {
		return 0, err
	}
	return current, tx.Commit()
}

func (s *Store) NextResourceSequence(ctx context.Context, sessionID string, parentType uint32, parentKeyHex string, seed uint32) (uint32, error) {
	if seed == 0 {
		seed = 1
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `
INSERT OR IGNORE INTO resource_sequences (session_id, parent_type, parent_key_hex, next_sequence)
VALUES (?, ?, ?, ?)`, sessionID, parentType, parentKeyHex, seed); err != nil {
		return 0, err
	}
	var current uint32
	if err := tx.QueryRowContext(ctx, `
SELECT next_sequence FROM resource_sequences
WHERE session_id = ? AND parent_type = ? AND parent_key_hex = ?`,
		sessionID, parentType, parentKeyHex).Scan(&current); err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `
UPDATE resource_sequences
SET next_sequence = ?
WHERE session_id = ? AND parent_type = ? AND parent_key_hex = ?`,
		current+1, sessionID, parentType, parentKeyHex); err != nil {
		return 0, err
	}
	return current, tx.Commit()
}

func (s *Store) InsertDebugEvent(ctx context.Context, eventType, sessionID, payload string) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	res, err := s.db.ExecContext(ctx, `
INSERT INTO debug_events (type, status, session_id, payload_json, created_at)
VALUES (?, 'queued', ?, ?, ?)`,
		eventType, sessionID, payload, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) MarkDebugEvent(ctx context.Context, id int64, status, result string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.ExecContext(ctx, `
UPDATE debug_events SET status = ?, result_json = ?, dispatched_at = ? WHERE id = ?`,
		status, result, now, id)
	return err
}

func nullEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}
