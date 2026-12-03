package db

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/persistence"
)

const MaxCharactersPerAccount = 3

var ErrCharacterLimit = errors.New("account already has three characters; delete a character before creating or importing another")

type Store struct {
	db               *database
	accountID        string // connection-local view; shares the underlying DB
	clientBuild      bapwire.ClientBuild
	clientBuildBound bool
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

type ItemDye struct {
	// PaletteLookupIndex keys instance overrides and selects configured native
	// palette-cache slots (0071efe8). Slots apply in order; each palette carries
	// its own material category, separate from this lookup index.
	PaletteLookupIndex int `json:"channel"`
	Color              int `json:"color"` // Native palette-table index paired with the lookup index.
}
type Item struct {
	Dyes           []ItemDye `json:"dyes,omitempty"`
	ID             string    `json:"id"`
	OwnerAccountID string    `json:"owner_account_id"`
	CharacterID    string    `json:"character_id"`
	RuntimeKeyHex  string    `json:"runtime_key_hex"`
	PublicHash     int64     `json:"public_hash"`
	RawBAPKind     int       `json:"raw_bap_kind"`
	Name           string    `json:"name"`
	Bucket         string    `json:"bucket"`
	Container      string    `json:"container"`
	PowerLevel     int       `json:"power_level"`
	StackCount     int       `json:"stack_count"`
	Locked         bool      `json:"locked"`
	CreatedAt      string    `json:"created_at"`
	UpdatedAt      string    `json:"updated_at"`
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

// SelectedItemReference retains historical SQL/JSON keys selected_count and
// meta1 for compatibility. Their Go names describe the native inventory-wide
// next-order counter and this entry's assigned order (0109ccac).
type SelectedItemReference struct {
	CharacterID   string `json:"character_id"`
	RuntimeKeyHex string `json:"runtime_key_hex"`
	RawBAPKind    int    `json:"raw_bap_kind"`
	Slot          int    `json:"slot"`
	NextItemOrder int    `json:"selected_count"`
	Meta0         *int   `json:"meta0,omitempty"`
	ItemOrder     *int   `json:"meta1,omitempty"`
	Meta2         *int   `json:"meta2,omitempty"`
	Source        string `json:"source"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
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
	// Internal prepared mutations must reserve their preview under the write
	// transaction, rather than treating it as an explicit upsert identity.
	RuntimeKeyIsPreview bool                        `json:"-"`
	OwnerAccountID      string                      `json:"owner_account_id"`
	CharacterID         string                      `json:"character_id"`
	RuntimeKeyHex       string                      `json:"runtime_key_hex"`
	PublicHash          int64                       `json:"public_hash"`
	RawBAPKind          int                         `json:"raw_bap_kind"`
	Name                string                      `json:"name"`
	Bucket              string                      `json:"bucket"`
	Container           string                      `json:"container"`
	PowerLevel          int                         `json:"power_level"`
	StackCount          int                         `json:"stack_count"`
	Locked              bool                        `json:"locked"`
	Plugs               []GrantPlugInput            `json:"plugs"`
	SelectedRef         *SelectedItemReferenceInput `json:"selected_reference,omitempty"`
	// NativeCreation is an internal authored recipe, independent of PowerLevel.
	// It initializes new talent state without replacing saved same-kind state.
	NativeCreation *investment.ItemCreationParameters `json:"-"`
}

type GrantPlugInput struct {
	Socket   int   `json:"socket"`
	PlugHash int64 `json:"plug_hash"`
	Enabled  bool  `json:"enabled"`
}

// SelectedItemReferenceInput uses the same legacy JSON keys as persisted
// references; renaming the Go members does not migrate stored receipts.
type SelectedItemReferenceInput struct {
	CharacterID   string `json:"character_id"`
	RuntimeKeyHex string `json:"runtime_key_hex"`
	RawBAPKind    int    `json:"raw_bap_kind"`
	Slot          int    `json:"slot"`
	NextItemOrder int    `json:"selected_count"`
	Meta0         *int   `json:"meta0,omitempty"`
	ItemOrder     *int   `json:"meta1,omitempty"`
	Meta2         *int   `json:"meta2,omitempty"`
	Source        string `json:"source"`
}

type CreateCharacterInput struct {
	AccountID      string `json:"account_id"`
	Class          string `json:"class"`
	Race           string `json:"race"`
	Gender         string `json:"gender"`
	AppearanceJSON string `json:"appearance_json"`
	// Only an ordinary native creation selects the qualified fresh native
	// scalar baseline. API/default/PS3 and imported characters retain their
	// existing behavior.
	OrbisNativeDefaults bool `json:"-"`
}

type CreatedCharacter struct {
	Character Character `json:"character"`
	Items     []Item    `json:"items"`
}

type starterLoadoutTemplate struct {
	RawBAPKind     int
	PublicHash     int64
	Name           string
	Bucket         string
	Container      string
	PowerLevel     int
	NativeCreation investment.ItemCreationParameters
}

// Independent retail Titan and Warlock create bursts agree on these native
// armor/Ghost roles. Hunter uses the same authored role policy with its own item
// IDs; no retained retail Hunter create burst independently confirms that class.
// Unspecified roles intentionally retain zero creation parameters. Stored API
// PowerLevel is separate from this native initialization recipe.
var starterLoadoutTemplates = []starterLoadoutTemplate{
	{RawBAPKind: 0x82c9, Name: "Starter Subclass", Bucket: "subclass", Container: "equipped"},
	{RawBAPKind: 0x82c8, Name: "Starter Class Kit", Bucket: "class_ability", Container: "inventory"},
	{RawBAPKind: 0x8188, Name: "Starter Helmet", Bucket: "helmet", Container: "equipped",
		NativeCreation: investment.ItemCreationParameters{ItemLevel: 1, RequiredLevel: 1}},
	{RawBAPKind: 0x8182, Name: "Starter Gauntlets", Bucket: "gauntlets", Container: "equipped",
		NativeCreation: investment.ItemCreationParameters{ItemLevel: 1, RequiredLevel: 1}},
	{RawBAPKind: 0x8184, Name: "Starter Chest Armor", Bucket: "chest", Container: "equipped",
		NativeCreation: investment.ItemCreationParameters{ItemLevel: 1, RequiredLevel: 1}},
	{RawBAPKind: 0x818a, Name: "Starter Leg Armor", Bucket: "legs", Container: "equipped",
		NativeCreation: investment.ItemCreationParameters{ItemLevel: 1, RequiredLevel: 1}},
	{RawBAPKind: 0x8186, Name: "Starter Class Item", Bucket: "class_item", Container: "equipped",
		NativeCreation: investment.ItemCreationParameters{ItemLevel: 1, RequiredLevel: 1}},
	{RawBAPKind: 0x835e, Name: "Starter Ghost", Bucket: "ghost", Container: "equipped",
		NativeCreation: investment.ItemCreationParameters{ItemLevel: 1}},
	{RawBAPKind: 0x833d, Name: "Starter Emblem", Bucket: "emblem", Container: "equipped"},
	{RawBAPKind: 0x8d70, Name: "Default Shader", Bucket: "shader", Container: "equipped"},
	{RawBAPKind: 0x9176, Name: "Point", Bucket: "emote", Container: "equipped"},
	{RawBAPKind: 0x975d, Name: "Escape the Cosmodrome", Bucket: "quest", Container: "inventory"},
}

func Open(ctx context.Context, path string, seed string) (*Store, error) {
	if path == "" {
		return nil, errors.New("db path is required")
	}
	// Empty/default configuration must never create demo accounts or characters.
	// Reject typos instead of silently treating them as a request for demo data.
	switch seed {
	case "", "none":
		seed = "none"
	case "tower-solo-gold", "d1-showcase", "guardian-intro":
	default:
		return nil, fmt.Errorf("unknown database seed %q", seed)
	}
	database, err := persistence.Open(ctx, path, 0755)
	if err != nil {
		return nil, err
	}
	store := &Store{db: wrapDatabase(database.DB, database.DriverName() == "pgx")}
	if err := store.migrate(ctx); err != nil {
		_ = database.Close()
		return nil, err
	}
	if seed != "none" {
		if err := store.seedDefault(ctx, seed == "guardian-intro"); err != nil {
			_ = database.Close()
			return nil, err
		}
		if seed == "d1-showcase" {
			if err := store.SeedShowcase(ctx); err != nil {
				_ = database.Close()
				return nil, err
			}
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

func (s *Store) DB() *database {
	return s.db
}

func (s *Store) SeedDefault(ctx context.Context) error {
	return s.seedDefault(ctx, false)
}

func (s *Store) seedDefault(ctx context.Context, intro bool) error {
	return retryWrite(ctx, func(ctx context.Context) error {
		return s.seedDefaultAttempt(ctx, intro)
	})
}

func (s *Store) seedDefaultAttempt(ctx context.Context, intro bool) error {
	characterID, level, light := "titan-light8", 2, 8
	progression := `{"first_run_cinematics_played":true}`
	if intro {
		characterID, level, light = "titan-intro", 1, 0
		progression = `{"guardian_intro":true,"first_run_cinematics_played":false}`
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var count int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM accounts`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	if _, err := tx.ExecContext(ctx, `
INSERT INTO accounts (id, display_name, parent_key_hex, selected_character_id, service_token_hex, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?) ON CONFLICT(id) DO NOTHING`,
		"local-account", "User_1", "4000000007bad13f", characterID, "0000f1376a2dc728", now, now); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
INSERT INTO characters (
	id, account_id, runtime_key_hex, class, race, gender, level, light, power,
	appearance_json, progression_json, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		characterID, "local-account", "200000000ef35ec8", "titan", "exo", "masculine", level, light, light,
		`{"source":"titan-light8"}`, progression, now, now); err != nil {
		return err
	}
	if err := observeRuntimeKeyTx(ctx, tx, characterRuntimeKeys, "200000000ef35ec8"); err != nil {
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
			container.id, "local-account", characterID, container.name, container.kind, now, now); err != nil {
			return err
		}
	}

	seed := investment.DemoInventory(intro)
	if err := initializeDemoAccountBaselinesTx(ctx, tx, "local-account", intro); err != nil {
		return err
	}
	for _, i := range seed.Items {
		d, ok := investment.APIItemByRawKind(i.Kind)
		if !ok {
			return fmt.Errorf("missing demo item")
		}
		container := "backpack"
		if i.Equipped {
			container = "equipped"
		}
		zero := 0
		item := GrantItemInput{OwnerAccountID: "local-account", CharacterID: characterID, RuntimeKeyHex: i.Key, PublicHash: int64(d.Hash), RawBAPKind: int(i.Kind), Name: d.Name, Bucket: i.Bucket, Container: container, PowerLevel: i.Talents.ItemLevel, StackCount: i.Count, SelectedRef: &SelectedItemReferenceInput{Slot: i.Slot, Meta0: &i.Count, ItemOrder: &i.Order, Meta2: &zero, Source: "explicit-demo-seed"}}
		if err := grantItemWithPoliciesTx(ctx, tx, item, now, false, true, grantDeliveryBaseline); err != nil {
			return err
		}
		if i.Equipped {
			if err := recordEquippedItemTx(ctx, tx, characterID, i.Bucket, i.Key, now); err != nil {
				return err
			}
		}
		state, err := json.Marshal(i.Talents)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE item_talent_state SET state_json=? WHERE item_id=?`, string(state), i.Key); err != nil {
			return err
		}
	}
	if err := rebuildCharacterReferencesTx(ctx, tx, characterID, now); err != nil {
		return err
	}
	var profile map[string]any
	if err := json.Unmarshal([]byte(progression), &profile); err != nil {
		return err
	}
	profile["inventory_state_version"] = 1
	profile["initial_progressions"] = seed.Progressions
	profile["native_history"] = seed.History
	profile["grimoire_score"] = seed.GrimoireScore
	profile[investment.UnlockFlagProgressionKey] = map[int]uint8{}
	encoded, err := json.Marshal(profile)
	if err != nil {
		return err
	}
	progression, err = initializeDemoNativeValues(string(encoded), intro)
	if err != nil {
		return err
	}
	appearance, err := json.Marshal(map[string]any{"source": "titan-light8", "schema_8080181a_hex": seed.Appearance})
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE characters SET progression_json=?,appearance_json=? WHERE id=?`, progression, string(appearance), characterID); err != nil {
		return err
	}
	currency := 50
	if intro {
		currency = 0
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO account_currencies(account_id,public_hash,value) VALUES(?,?,?)`, "local-account", 3159615086, currency); err != nil {
		return err
	}
	return tx.Commit()
}

type showcaseSeedItem struct {
	runtimeKeyHex string
	publicHash    int64
	rawBAPKind    int
	name          string
	bucket        string
	selectedSlot  int
	itemOrder     int
}

var showcaseSeedItems = []showcaseSeedItem{
	// The capture already occupies primary slots 93 and 94 with Khvostov and
	// Marshal-A. Rewrite those two captured instances in place so the selected
	// summary remains coherent, then append the remaining primaries only in the
	// eight free captured primary slots.
	{runtimeKeyHex: "60000019d4579372", publicHash: 0xe7fb8eef, rawBAPKind: 0x88ad, name: "Fatebringer", bucket: "primary", selectedSlot: -1},
	{runtimeKeyHex: "60000019d4484597", publicHash: 0x14a65049, rawBAPKind: 0x881d, name: "Vex Mythoclast", bucket: "primary", selectedSlot: -1},
	{runtimeKeyHex: "60000019d6000003", publicHash: 0xbca036d4, rawBAPKind: 0x881f, name: "Thorn", bucket: "primary", selectedSlot: 95, itemOrder: 99},
	{runtimeKeyHex: "60000019d6000004", publicHash: 0xbca036d5, rawBAPKind: 0x881e, name: "The Last Word", bucket: "primary", selectedSlot: 96, itemOrder: 100},
	{runtimeKeyHex: "60000019d6000005", publicHash: 0xbca036d7, rawBAPKind: 0x8820, name: "Hawkmoon", bucket: "primary", selectedSlot: 97, itemOrder: 101},
	{runtimeKeyHex: "60000019d6000006", publicHash: 0x071f2861, rawBAPKind: 0x8819, name: "SUROS Regime", bucket: "primary", selectedSlot: 98, itemOrder: 102},
	{runtimeKeyHex: "60000019d6000007", publicHash: 0x0819179b, rawBAPKind: 0x8824, name: "Red Death", bucket: "primary", selectedSlot: 99, itemOrder: 103},
	{runtimeKeyHex: "60000019d6000008", publicHash: 0xdbdb7b0d, rawBAPKind: 0x93ce, name: "Touch of Malice", bucket: "primary", selectedSlot: 100, itemOrder: 104},
	{runtimeKeyHex: "60000019d6000009", publicHash: 0xf433a99f, rawBAPKind: 0x93cc, name: "No Time to Explain", bucket: "primary", selectedSlot: 101, itemOrder: 105},
	{runtimeKeyHex: "60000019d600000a", publicHash: 0x8017554b, rawBAPKind: 0x88b3, name: "Vision of Confluence", bucket: "primary", selectedSlot: 102, itemOrder: 106},
	{runtimeKeyHex: "60000019d600000b", publicHash: 0xb9e3450c, rawBAPKind: 0x882b, name: "Ice Breaker", bucket: "special", selectedSlot: 103, itemOrder: 107},
	{runtimeKeyHex: "60000019d600000c", publicHash: 0x216a1adf, rawBAPKind: 0x8b28, name: "Black Hammer", bucket: "special", selectedSlot: 104, itemOrder: 108},
	{runtimeKeyHex: "60000019d600000d", publicHash: 0x4bf4be3f, rawBAPKind: 0x8825, name: "Gjallarhorn", bucket: "heavy", selectedSlot: 113, itemOrder: 109},
	{runtimeKeyHex: "60000019d600000e", publicHash: 0xb38d8c45, rawBAPKind: 0x93d2, name: "Sleeper Simulant", bucket: "heavy", selectedSlot: 114, itemOrder: 110},

	// This seven-row quest page mixes destination introductions with major D1
	// campaign/expansion finales. Every identity below has rendered in prior
	// live quest-list probes; zero tails remain explicitly unknown.
	{runtimeKeyHex: "60000019d6000010", publicHash: 0x986ee4a3, rawBAPKind: 0x98c1, name: "Against the Hive / The Dark Beyond", bucket: "quest", selectedSlot: -1},
	{runtimeKeyHex: "60000019d6000011", publicHash: 0x077b61aa, rawBAPKind: 0x98dc, name: "Fruit of the Garden / A Stranger's Call", bucket: "quest", selectedSlot: -1},
	{runtimeKeyHex: "60000019d6000012", publicHash: 0xaaf54adb, rawBAPKind: 0x98e5, name: "Fruit of the Garden / Talk to Ikora", bucket: "quest", selectedSlot: -1},
	{runtimeKeyHex: "60000019d6000013", publicHash: 0x12d665fe, rawBAPKind: 0x98af, name: "The Dark Below / The Wakening", bucket: "quest", selectedSlot: -1},
	{runtimeKeyHex: "60000019d6000014", publicHash: 0xfc66feb3, rawBAPKind: 0x98d8, name: "House of Wolves / Queen's Ransom", bucket: "quest", selectedSlot: -1},
	{runtimeKeyHex: "60000019d6000015", publicHash: 0x46a22710, rawBAPKind: 0x98e6, name: "Fruit of the Garden / The Black Garden", bucket: "quest", selectedSlot: -1},
	{runtimeKeyHex: "60000019d6000016", publicHash: 0x3b110443, rawBAPKind: 0x980e, name: "The Taken King / Regicide", bucket: "quest", selectedSlot: -1},
}

// SeedShowcase adds a deliberately separate, idempotent demonstration loadout
// on top of tower-solo-gold. A persisted marker prevents reopening the DB
// from regranting, moving or resetting a player's items.
func (s *Store) SeedShowcase(ctx context.Context) error {
	return retryWrite(ctx, func(ctx context.Context) error {
		return s.seedShowcaseAttempt(ctx)
	})
}

func (s *Store) seedShowcaseAttempt(ctx context.Context) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err = tx.ExecContext(ctx, `UPDATE characters SET progression_json=progression_json WHERE id='titan-light8'`); err != nil {
		return err
	}
	var raw string
	if err = tx.QueryRowContext(ctx, `SELECT progression_json FROM characters WHERE id='titan-light8'`).Scan(&raw); err != nil {
		return err
	}
	var profile map[string]any
	if err = json.Unmarshal([]byte(raw), &profile); err != nil {
		return err
	}
	if profile["showcase_seed_version"] != nil {
		return tx.Commit()
	}
	meta0 := 1
	meta2 := 0
	for _, spec := range showcaseSeedItems {
		item := GrantItemInput{
			OwnerAccountID: "local-account",
			CharacterID:    "titan-light8",
			RuntimeKeyHex:  spec.runtimeKeyHex,
			PublicHash:     spec.publicHash,
			RawBAPKind:     spec.rawBAPKind,
			Name:           spec.name,
			Bucket:         spec.bucket,
			Container:      "backpack",
			PowerLevel:     170,
			StackCount:     1,
		}
		if spec.selectedSlot >= 0 {
			item.SelectedRef = &SelectedItemReferenceInput{
				CharacterID:   "titan-light8",
				RuntimeKeyHex: spec.runtimeKeyHex,
				RawBAPKind:    spec.rawBAPKind,
				Slot:          spec.selectedSlot,
				Meta0:         &meta0,
				ItemOrder:     &spec.itemOrder,
				Meta2:         &meta2,
				Source:        "d1-showcase",
			}
		}
		if err := grantItemTx(ctx, tx, item, now); err != nil {
			return fmt.Errorf("seed showcase item %q: %w", spec.name, err)
		}
	}
	profile["showcase_seed_version"] = 1
	encoded, err := json.Marshal(profile)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE characters SET progression_json=? WHERE id='titan-light8'`, string(encoded)); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) EnsureDefaultAccount(ctx context.Context) (Account, error) {
	if s.accountID != "" {
		return s.Account(ctx, s.accountID)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.ExecContext(ctx, `
INSERT INTO accounts (id, display_name, parent_key_hex, selected_character_id, service_token_hex, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO NOTHING`,
		"local-account", "User_1", "4000000007bad13f", "", "0000f1376a2dc728", now, now)
	if err != nil {
		return Account{}, err
	}
	return s.Account(ctx, "local-account")
}

func (s *Store) ListAccounts(ctx context.Context) ([]Account, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, display_name, parent_key_hex, coalesce(selected_character_id, ''), service_token_hex, created_at, updated_at
FROM accounts
WHERE (? = '' OR id = ?)
ORDER BY id`, s.accountID, s.accountID)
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

func (s *Store) Account(ctx context.Context, id string) (Account, error) {
	var account Account
	err := s.db.QueryRowContext(ctx, `
SELECT id, display_name, parent_key_hex, coalesce(selected_character_id, ''), service_token_hex, created_at, updated_at
FROM accounts
WHERE id = ? AND (?='' OR id=?)`, id, s.accountID, s.accountID).Scan(
		&account.ID, &account.DisplayName, &account.ParentKeyHex, &account.SelectedCharacterID,
		&account.ServiceTokenHex, &account.CreatedAt, &account.UpdatedAt,
	)
	return account, err
}

func (s *Store) AccountByDisplayName(ctx context.Context, displayName string) (Account, error) {
	var account Account
	err := s.db.QueryRowContext(ctx, `
SELECT id, display_name, parent_key_hex, coalesce(selected_character_id, ''), service_token_hex, created_at, updated_at
FROM accounts
WHERE lower(display_name) = lower(?) AND (?='' OR id=?)
ORDER BY id
LIMIT 1`, displayName, s.accountID, s.accountID).Scan(
		&account.ID, &account.DisplayName, &account.ParentKeyHex, &account.SelectedCharacterID,
		&account.ServiceTokenHex, &account.CreatedAt, &account.UpdatedAt,
	)
	return account, err
}

func (s *Store) AccountsByDisplayName(ctx context.Context, displayName string) ([]Account, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, display_name, parent_key_hex, coalesce(selected_character_id, ''), service_token_hex, created_at, updated_at
FROM accounts
WHERE lower(display_name) = lower(?) AND (?='' OR id=?)
ORDER BY id`, displayName, s.accountID, s.accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Account
	for rows.Next() {
		var account Account
		if err := rows.Scan(
			&account.ID, &account.DisplayName, &account.ParentKeyHex, &account.SelectedCharacterID,
			&account.ServiceTokenHex, &account.CreatedAt, &account.UpdatedAt,
		); err != nil {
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
WHERE (? = '' OR account_id = ?)
ORDER BY account_id, id`, s.accountID, s.accountID)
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
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	for i := range out {
		if err := s.projectActivityCheckpoints(ctx, &out[i], time.Now()); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (s *Store) ListItems(ctx context.Context) ([]Item, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, owner_account_id, coalesce(character_id, ''), runtime_key_hex, public_hash,
       raw_bap_kind, name, bucket, container, power_level, stack_count, locked, created_at, updated_at,
       (SELECT state_json FROM item_visual_state WHERE item_id=items.id)
FROM items
WHERE (? = '' OR owner_account_id = ?)
ORDER BY owner_account_id, character_id, bucket, id`, s.accountID, s.accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Item
	for rows.Next() {
		var item Item
		var visual sql.NullString
		if err := rows.Scan(
			&item.ID, &item.OwnerAccountID, &item.CharacterID, &item.RuntimeKeyHex,
			&item.PublicHash, &item.RawBAPKind, &item.Name, &item.Bucket, &item.Container,
			&item.PowerLevel, &item.StackCount, &item.Locked, &item.CreatedAt, &item.UpdatedAt, &visual,
		); err != nil {
			return nil, err
		}
		if visual.Valid {
			if err := json.Unmarshal([]byte(visual.String), &item.Dyes); err != nil {
				return nil, err
			}
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) SelectedAccount(ctx context.Context) (Account, Character, error) {
	account, err := s.CurrentAccount(ctx)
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

type rowQuery interface {
	QueryRowContext(context.Context, string, ...any) persistence.Scanner
}

func (s *Store) Character(ctx context.Context, id string) (Character, error) {
	character, err := s.readCharacter(ctx, s.db, id)
	if err == nil {
		err = s.projectActivityCheckpoints(ctx, &character, time.Now())
	}
	return character, err
}

func (s *Store) CharacterByRuntimeKey(ctx context.Context, runtimeKeyHex string) (Character, error) {
	var character Character
	err := s.db.QueryRowContext(ctx, `
SELECT id, account_id, runtime_key_hex, class, race, gender, level, light, power,
       appearance_json, progression_json, created_at, updated_at
FROM characters
WHERE runtime_key_hex = ? AND (? = '' OR account_id = ?)`, strings.ToLower(runtimeKeyHex), s.accountID, s.accountID).Scan(
		&character.ID, &character.AccountID, &character.RuntimeKeyHex, &character.Class,
		&character.Race, &character.Gender, &character.Level, &character.Light, &character.Power,
		&character.AppearanceJSON, &character.ProgressionJSON, &character.CreatedAt, &character.UpdatedAt,
	)
	if err == nil {
		err = s.projectActivityCheckpoints(ctx, &character, time.Now())
	}
	return character, err
}

func (s *Store) readCharacter(ctx context.Context, q rowQuery, id string) (Character, error) {
	var character Character
	err := q.QueryRowContext(ctx, `
SELECT id, account_id, runtime_key_hex, class, race, gender, level, light, power,
       appearance_json, progression_json, created_at, updated_at
FROM characters
WHERE id = ? AND (? = '' OR account_id = ?)`, id, s.accountID, s.accountID).Scan(
		&character.ID, &character.AccountID, &character.RuntimeKeyHex, &character.Class,
		&character.Race, &character.Gender, &character.Level, &character.Light, &character.Power,
		&character.AppearanceJSON, &character.ProgressionJSON, &character.CreatedAt, &character.UpdatedAt,
	)
	return character, err
}

func (s *Store) UpdateCharacterProgression(ctx context.Context, characterID string, patch map[string]any) (Character, error) {
	return retryValue(ctx, func(ctx context.Context) (Character, error) {
		return s.updateCharacterProgressionAttempt(ctx, characterID, patch)
	})
}

func (s *Store) updateCharacterProgressionAttempt(ctx context.Context, characterID string, patch map[string]any) (Character, error) {
	if characterID == "" {
		return Character{}, errors.New("character id is required")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Character{}, err
	}
	defer tx.Rollback()
	character, err := s.readCharacter(ctx, tx, characterID)
	if err != nil {
		return Character{}, err
	}
	progression := character.ProgressionJSON
	current := map[string]json.RawMessage{}
	if progression != "" {
		if err := json.Unmarshal([]byte(progression), &current); err != nil {
			return Character{}, fmt.Errorf("progression_json for %s: %w", characterID, err)
		}
	}
	if current == nil {
		current = map[string]json.RawMessage{}
	}
	for key, value := range patch {
		if key == "" {
			continue
		}
		if value == nil {
			delete(current, key)
			continue
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return Character{}, err
		}
		current[key] = encoded
	}
	encoded, err := json.Marshal(current)
	if err != nil {
		return Character{}, err
	}
	if _, err := investment.CharacterNativeValues(string(encoded)); err != nil {
		return Character{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := tx.ExecContext(ctx, `
UPDATE characters SET progression_json = ?, updated_at = ? WHERE id = ?`,
		string(encoded), now, characterID); err != nil {
		return Character{}, err
	}
	if err := tx.Commit(); err != nil {
		return Character{}, err
	}
	character.ProgressionJSON, character.UpdatedAt = string(encoded), now
	return character, nil
}

func (s *Store) ItemsForCharacter(ctx context.Context, characterID string) ([]Item, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, owner_account_id, coalesce(character_id, ''), runtime_key_hex, public_hash,
       raw_bap_kind, name, bucket, container, power_level, stack_count, locked, created_at, updated_at,
       (SELECT state_json FROM item_visual_state WHERE item_id=items.id)
FROM items
WHERE (character_id = ? OR container = 'vault') AND owner_account_id=(SELECT account_id FROM characters WHERE id=?) AND (?='' OR owner_account_id=?)
ORDER BY container, bucket, id`, characterID, characterID, s.accountID, s.accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Item
	for rows.Next() {
		var item Item
		var visual sql.NullString
		if err := rows.Scan(
			&item.ID, &item.OwnerAccountID, &item.CharacterID, &item.RuntimeKeyHex,
			&item.PublicHash, &item.RawBAPKind, &item.Name, &item.Bucket, &item.Container,
			&item.PowerLevel, &item.StackCount, &item.Locked, &item.CreatedAt, &item.UpdatedAt, &visual,
		); err != nil {
			return nil, err
		}
		if visual.Valid {
			if err := json.Unmarshal([]byte(visual.String), &item.Dyes); err != nil {
				return nil, err
			}
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) SelectCharacter(ctx context.Context, characterID string) error {
	return retryWrite(ctx, func(ctx context.Context) error {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		var accountID string
		if err := tx.QueryRowContext(ctx, `SELECT account_id FROM characters WHERE id = ? AND (? = '' OR account_id = ?)`, characterID, s.accountID, s.accountID).Scan(&accountID); err != nil {
			return err
		}
		if _, err := lockQuestCharacterTx(ctx, tx, accountID, characterID); err != nil {
			return err
		}
		now := time.Now().UTC().Format(time.RFC3339Nano)
		if _, err := tx.ExecContext(ctx, `
UPDATE accounts SET selected_character_id = ?, updated_at = ? WHERE id = ?`,
			characterID, now, accountID); err != nil {
			return err
		}
		return tx.Commit()
	})
}

func (s *Store) CreateCharacter(ctx context.Context, input CreateCharacterInput) (CreatedCharacter, error) {
	return retryValue(ctx, func(ctx context.Context) (CreatedCharacter, error) {
		return s.createCharacterAttempt(ctx, input)
	})
}

func (s *Store) createCharacterAttempt(ctx context.Context, input CreateCharacterInput) (CreatedCharacter, error) {
	input.Class = normalizeClass(input.Class)
	input.Race = normalizeRace(input.Race)
	input.Gender = normalizeGender(input.Gender)
	if input.Class == "" {
		return CreatedCharacter{}, errors.New("character class is required")
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return CreatedCharacter{}, err
	}
	defer tx.Rollback()

	characterID, err := s.createCharacterTx(ctx, tx, input, now)
	if err != nil {
		return CreatedCharacter{}, err
	}
	if err := tx.Commit(); err != nil {
		return CreatedCharacter{}, err
	}

	character, err := s.Character(ctx, characterID)
	if err != nil {
		return CreatedCharacter{}, err
	}
	items, err := s.ItemsForCharacter(ctx, characterID)
	if err != nil {
		return CreatedCharacter{}, err
	}
	return CreatedCharacter{Character: character, Items: items}, nil
}

func (s *Store) createCharacterTx(ctx context.Context, tx *transaction, input CreateCharacterInput, now string) (string, error) {
	accountID := input.AccountID
	if s.accountID != "" {
		if accountID != "" && accountID != s.accountID {
			return "", errors.New("character account differs from connection account")
		}
		accountID = s.accountID
	}
	if accountID == "" {
		var err error
		accountID, err = singleAccountID(ctx, tx)
		if err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				return "", err
			}
			if err := ensureDefaultAccountTx(ctx, tx, now); err != nil {
				return "", err
			}
			accountID = "local-account"
		}
	}
	// Lock the account before characters to keep canonical accounts -> characters
	// lock order on PostgreSQL; runtime-key allocation uses native sequences.
	if err := lockAccountTx(ctx, tx, accountID); err != nil {
		return "", err
	}
	var characterCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM characters WHERE account_id=?`, accountID).Scan(&characterCount); err != nil {
		return "", err
	}
	if characterCount >= MaxCharactersPerAccount {
		return "", ErrCharacterLimit
	}
	if input.AppearanceJSON == "" {
		input.AppearanceJSON = "{}"
	}
	if !json.Valid([]byte(input.AppearanceJSON)) {
		return "", errors.New("appearance_json must be valid JSON")
	}
	var appearanceErr error
	input.AppearanceJSON, appearanceErr = accountHelmetAppearanceTx(ctx, tx, accountID, input.AppearanceJSON)
	if appearanceErr != nil {
		return "", appearanceErr
	}

	runtimeKey, err := nextCharacterRuntimeKeyTx(ctx, tx)
	if err != nil {
		return "", err
	}
	runtimeKeyHex := fmt.Sprintf("%016x", runtimeKey)
	characterID := fmt.Sprintf("character-%s", runtimeKeyHex)
	progressionFields := map[string]any{
		"created_by": "bap-0x01f5", "default_subclass": defaultSubclass(input.Class),
		"guardian_intro": true, "starter_inventory_version": 1, "first_run_cinematics_played": false,
		"native_history": investment.NewCharacterHistory(),
		// Pristine c5a064 clears the selected character's 1024 scalar entries.
		// Existing and imported characters are deliberately not backfilled.
		investment.NativeValuesProgressionKey: make([]int32, investment.NativeValueEntryCount),
	}
	if input.OrbisNativeDefaults {
		progressionFields["orbis_native_values"] = investment.NewOrbisCharacterNativeValues()
		progressionFields["orbis_native_values_origin"] = investment.OrbisNativeScalarDefaultsVersion
	}
	progression, err := json.Marshal(progressionFields)
	if err != nil {
		return "", err
	}
	progressionJSON := string(progression)

	if _, err := tx.ExecContext(ctx, `
INSERT INTO characters (
	id, account_id, runtime_key_hex, class, race, gender, level, light, power,
	appearance_json, progression_json, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		characterID, accountID, runtimeKeyHex, input.Class, input.Race, input.Gender, 1, 0, 0,
		input.AppearanceJSON, progressionJSON, now, now); err != nil {
		return "", err
	}

	for _, container := range []struct {
		id   string
		name string
		kind string
	}{
		{"equipped", "Equipped", "equipped"},
		{"backpack", "Backpack", "inventory"},
		{"vault", "Vault", "vault"},
		{"postmaster", "Postmaster", "postmaster"},
	} {
		if _, err := tx.ExecContext(ctx, `
INSERT INTO containers (id, account_id, character_id, name, kind, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
			fmt.Sprintf("%s-%s", characterID, container.id), accountID, characterID, container.name, container.kind, now, now); err != nil {
			return "", err
		}
	}

	for _, template := range starterLoadoutForClass(input.Class) {
		// Preserve the established local starter allocation range.
		itemKey, err := allocateRuntimeKeyTx(ctx, tx, itemRuntimeKeys, 0x6001000000000000)
		if err != nil {
			return "", err
		}
		item := GrantItemInput{
			OwnerAccountID: accountID,
			CharacterID:    characterID,
			RuntimeKeyHex:  fmt.Sprintf("%016x", itemKey),
			PublicHash:     template.PublicHash,
			RawBAPKind:     template.RawBAPKind,
			Name:           classScopedStarterName(input.Class, template.Name, template.Bucket),
			Bucket:         template.Bucket,
			Container:      template.Container,
			PowerLevel:     template.PowerLevel,
			NativeCreation: &template.NativeCreation,
			StackCount:     1,
		}
		if err := grantItemWithPoliciesTx(ctx, tx, item, now, false, true, grantDeliveryBaseline); err != nil {
			return "", err
		}
		if item.Bucket == "quest" {
			definition, known := investment.QuestByRawKind(uint16(item.RawBAPKind))
			if !known {
				return "", fmt.Errorf("new starter quest objective definition unavailable")
			}
			if err := initializeNewQuestStepTx(ctx, tx, characterID, item.RuntimeKeyHex, definition, now); err != nil {
				return "", err
			}
		}
		if item.Container == "equipped" {
			if err := recordEquippedItemTx(ctx, tx, characterID, item.Bucket, item.RuntimeKeyHex, now); err != nil {
				return "", err
			}
		}
	}
	if err := rebuildCharacterReferencesTx(ctx, tx, characterID, now); err != nil {
		return "", err
	}

	if _, err := tx.ExecContext(ctx, `
UPDATE accounts SET selected_character_id = ?, updated_at = ? WHERE id = ?`,
		characterID, now, accountID); err != nil {
		return "", err
	}

	return characterID, nil
}

func ensureDefaultAccountTx(ctx context.Context, tx *transaction, now string) error {
	_, err := tx.ExecContext(ctx, `
INSERT INTO accounts (id, display_name, parent_key_hex, selected_character_id, service_token_hex, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO NOTHING`,
		"local-account", "User_1", "4000000007bad13f", "", "0000f1376a2dc728", now, now)
	return err
}

func (s *Store) GrantItem(ctx context.Context, item GrantItemInput) (Item, error) {
	return retryValue(ctx, func(ctx context.Context) (Item, error) {
		return s.grantItemAttempt(ctx, item)
	})
}

func (s *Store) grantItemAttempt(ctx context.Context, item GrantItemInput) (Item, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Item{}, err
	}
	defer tx.Rollback()
	if s.accountID != "" {
		if item.OwnerAccountID != "" && item.OwnerAccountID != s.accountID {
			return Item{}, errors.New("item owner differs from authenticated account")
		}
		item.OwnerAccountID = s.accountID
		if item.CharacterID != "" {
			if _, err := lockQuestCharacterTx(ctx, tx, s.accountID, item.CharacterID); err != nil {
				return Item{}, errors.New("item character is not owned")
			}
		} else {
			if item.Container != "vault" {
				return Item{}, errors.New("item character is not owned")
			}
			if err := lockAccountTx(ctx, tx, s.accountID); err != nil {
				return Item{}, err
			}
		}
	} else if tx.postgres && item.OwnerAccountID != "" {
		// Enforce canonical accounts -> characters lock order on PostgreSQL.
		if err := lockAccountTx(ctx, tx, item.OwnerAccountID); err != nil {
			return Item{}, err
		}
		if item.CharacterID != "" {
			var locked string
			if err := tx.QueryRowContext(ctx, `SELECT id FROM characters WHERE id=? FOR UPDATE`, item.CharacterID).Scan(&locked); err != nil {
				return Item{}, err
			}
		}
	}
	if item.RuntimeKeyHex != "" {
		key, err := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(item.RuntimeKeyHex), "0x"), 16, 64)
		if err != nil || key>>60 != 6 {
			return Item{}, errors.New("runtime item key must be a 64-bit item resource ID")
		}
		if s.accountID != "" && !item.RuntimeKeyIsPreview {
			if err := checkScopedExplicitItemRuntimeKeyTx(ctx, tx, key); err != nil {
				return Item{}, err
			}
		}
		item.RuntimeKeyHex = fmt.Sprintf("%016x", key)
	}
	if item.RuntimeKeyHex == "" {
		key, err := nextItemRuntimeKeyTx(ctx, tx)
		if err != nil {
			return Item{}, err
		}
		item.RuntimeKeyHex = fmt.Sprintf("%016x", key)
	}
	if err := grantItemWithReferencePolicyTx(ctx, tx, item, now, item.Container != "equipped", grantDeliveryImmediate); err != nil {
		return Item{}, err
	}
	if item.Container == "equipped" {
		if item.CharacterID == "" {
			return Item{}, errors.New("equipped item requires a character")
		}
		if err := setCharacterEquipmentTx(ctx, tx, item.CharacterID, item.RuntimeKeyHex, item.Bucket, now); err != nil {
			return Item{}, err
		}
		if err := rebuildCharacterReferencesTx(ctx, tx, item.CharacterID, now); err != nil {
			return Item{}, err
		}
		if err := s.updateCharacterLightTx(ctx, tx, item.CharacterID, now); err != nil {
			return Item{}, err
		}
	}
	result, err := s.readItemByRuntimeKey(ctx, tx, item.RuntimeKeyHex)
	if err != nil {
		return Item{}, err
	}
	if err := tx.Commit(); err != nil {
		return Item{}, err
	}
	return result, nil
}

// NextItemRuntimeKey previews an identity without reserving it. Mutation callers
// must still check/allocate inside their transaction; a preview can become stale.
func (s *Store) NextItemRuntimeKey(ctx context.Context) (string, error) {
	next, err := previewRuntimeKey(ctx, s.db, itemRuntimeKeys)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%016x", next), nil
}

// insertItemTx creates a new runtime item without adopting an existing identity.
func insertItemTx(ctx context.Context, tx *transaction, item GrantItemInput, now string) error {
	var occupied int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM items WHERE runtime_key_hex=?`, item.RuntimeKeyHex).Scan(&occupied); err != nil {
		return err
	}
	if occupied != 0 {
		return errors.New("runtime item key occupied")
	}
	return grantItemWithPoliciesTx(ctx, tx, item, now, true, false, grantDeliveryImmediate)
}

// backpackGrant is a new instance of a catalog item for a character's backpack.
func backpackGrant(definition investment.APIItemDefinition, account, character, runtimeKeyHex string, quantity, level int) GrantItemInput {
	return GrantItemInput{OwnerAccountID: account, CharacterID: character, RuntimeKeyHex: runtimeKeyHex,
		RawBAPKind: int(definition.RawKind), PublicHash: int64(definition.Hash), Name: definition.Name,
		Bucket: investment.BucketName(definition.BucketHash), Container: "backpack", StackCount: quantity, PowerLevel: level}
}

func grantItemTx(ctx context.Context, tx *transaction, item GrantItemInput, now string) error {
	return grantItemWithReferencePolicyTx(ctx, tx, item, now, true, grantDeliveryImmediate)
}

// Pending activity awards carry a results-page reference until Continue.
func grantItemWithReferencePolicyTx(ctx context.Context, tx *transaction, item GrantItemInput, now string, rebuild bool, delivery itemGrantDelivery) error {
	return grantItemWithPoliciesTx(ctx, tx, item, now, rebuild, true, delivery)
}

type itemGrantDelivery uint8

const (
	grantDeliveryImmediate itemGrantDelivery = iota
	grantDeliveryOnReturn
	grantDeliveryBaseline // Authored/imported initial state is not a new acquisition.
)

func grantItemWithPoliciesTx(ctx context.Context, tx *transaction, item GrantItemInput, now string, rebuild, replace bool, delivery itemGrantDelivery) error {
	if delivery != grantDeliveryImmediate && delivery != grantDeliveryOnReturn && delivery != grantDeliveryBaseline {
		return errors.New("unsupported item delivery policy")
	}
	if creation := item.NativeCreation; creation != nil && (creation.ItemLevel < 0 || creation.RequiredLevel < 0 || creation.QualityLevel < 0) {
		return errors.New("negative native item creation parameter")
	}
	if ref := item.SelectedRef; ref != nil {
		if ref.CharacterID != "" && ref.CharacterID != item.CharacterID || ref.RuntimeKeyHex != "" && ref.RuntimeKeyHex != item.RuntimeKeyHex {
			return errors.New("selected reference must identify the granted item and character")
		}
	}
	if item.RuntimeKeyIsPreview {
		key, err := nextItemRuntimeKeyTx(ctx, tx)
		if err != nil {
			return err
		}
		if item.RuntimeKeyHex != fmt.Sprintf("%016x", key) {
			return errors.New("runtime item key preview is stale; prepare the mutation again")
		}
	}
	if err := observeRuntimeKeyTx(ctx, tx, itemRuntimeKeys, item.RuntimeKeyHex); err != nil {
		return err
	}
	var existingOwner, existingCharacter, existingContainer, existingBucket string
	var existingKind, existingCount int
	err := tx.QueryRowContext(ctx, "SELECT owner_account_id,coalesce(character_id,''),container,bucket,raw_bap_kind,stack_count FROM items WHERE runtime_key_hex=?", item.RuntimeKeyHex).Scan(&existingOwner, &existingCharacter, &existingContainer, &existingBucket, &existingKind, &existingCount)
	if err == nil && existingOwner != item.OwnerAccountID {
		return errors.New("runtime item belongs to another account")
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	var retired int
	if err := tx.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM bounty_claims WHERE runtime_key_hex=?) + (SELECT COUNT(*) FROM quest_reward_claims WHERE runtime_key_hex=?) + (SELECT COUNT(*) FROM vendor_purchases WHERE consumed_key=?) + (SELECT COUNT(*) FROM quest_fact_receipts WHERE event_id=?)`, item.RuntimeKeyHex, item.RuntimeKeyHex, item.RuntimeKeyHex, "dismantle-item/"+item.RuntimeKeyHex).Scan(&retired); err != nil {
		return err
	}
	if retired != 0 {
		return fmt.Errorf("runtime key was redeemed and cannot be reused")
	}

	if item.StackCount == 0 {
		item.StackCount = 1
	}
	id := item.RuntimeKeyHex
	if item.Name == "" {
		item.Name = fmt.Sprintf("item-%s", item.RuntimeKeyHex)
	}
	query := `
INSERT INTO items (
	id, owner_account_id, character_id, runtime_key_hex, public_hash, raw_bap_kind,
	name, bucket, container, power_level, stack_count, locked, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	if replace {
		query += `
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
	updated_at = excluded.updated_at`
	}
	if _, err := tx.ExecContext(ctx, query,
		id, item.OwnerAccountID, nullEmpty(item.CharacterID), item.RuntimeKeyHex, item.PublicHash, item.RawBAPKind,
		item.Name, item.Bucket, item.Container, item.PowerLevel, item.StackCount, item.Locked, now, now,
	); err != nil {
		return err
	}
	// Replacing an identity can move it out of its old equipment slot. Keep
	// both characters' membership consistent with the committed item row.
	if existingOwner != "" && (existingCharacter != item.CharacterID || existingContainer != item.Container || existingBucket != item.Bucket) {
		if _, err := tx.ExecContext(ctx, `DELETE FROM character_equipment WHERE item_id=?`, id); err != nil {
			return err
		}
	}
	if existingCharacter != "" && existingCharacter != item.CharacterID {
		if err := rebuildCharacterReferencesTx(ctx, tx, existingCharacter, now); err != nil {
			return err
		}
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
	if item.SelectedRef != nil {
		ref := *item.SelectedRef
		if ref.CharacterID == "" {
			ref.CharacterID = item.CharacterID
		}
		if ref.RuntimeKeyHex == "" {
			ref.RuntimeKeyHex = item.RuntimeKeyHex
		}
		if ref.RawBAPKind == 0 {
			ref.RawBAPKind = item.RawBAPKind
		}
		// Quantity comes from the granted item. A stale explicit reference
		// quantity must not make the following rebuild touch its order twice.
		ref.Meta0 = &item.StackCount
		// Supplying a destination slot does not turn an absolute-state retry
		// into another acquisition. Stack growth still receives a fresh order.
		if ref.ItemOrder == nil && existingKind == item.RawBAPKind && item.StackCount <= existingCount {
			var order sql.NullInt64
			err := tx.QueryRowContext(ctx, `SELECT meta1 FROM selected_item_references
WHERE character_id=? AND runtime_key_hex=?`, ref.CharacterID, ref.RuntimeKeyHex).Scan(&order)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			ref.ItemOrder = nullableIntPtr(order)
		}
		if err := upsertSelectedItemReferenceTx(ctx, tx, ref, now); err != nil {
			return err
		}
	}

	// Normalize all game-created items, not just imports. Existing earned talent
	// state survives re-grants; the source definition supplies initial defaults.
	state := investment.InitialTalentState(uint16(item.RawBAPKind))
	state.ItemLevel = item.PowerLevel
	if creation := item.NativeCreation; creation != nil {
		state.ItemLevel = int(creation.ItemLevel)
		state.RequiredLevel = int(creation.RequiredLevel)
		state.QualityLevel = int(creation.QualityLevel)
	}
	encoded, err := json.Marshal(state)
	if err != nil {
		return err
	}
	talentQuery := `INSERT INTO item_talent_state(item_id,state_json) VALUES(?,?) ON CONFLICT(item_id) DO NOTHING`
	if existingOwner != "" && existingKind != item.RawBAPKind {
		talentQuery = `INSERT INTO item_talent_state(item_id,state_json) VALUES(?,?) ON CONFLICT(item_id) DO UPDATE SET state_json=excluded.state_json`
	}
	if _, err = tx.ExecContext(ctx, talentQuery, id, string(encoded)); err != nil {
		return err
	}
	if delivery == grantDeliveryImmediate {
		if err := discoverOwnedInventoryItemTx(ctx, tx, item.OwnerAccountID, item.CharacterID, id); err != nil {
			return err
		}
	}
	if rebuild && item.CharacterID != "" {
		return rebuildCharacterReferencesTx(ctx, tx, item.CharacterID, now)
	}
	return nil
}

func upsertSelectedItemReferenceTx(ctx context.Context, tx *transaction, ref SelectedItemReferenceInput, now string) error {
	if ref.CharacterID == "" {
		return errors.New("selected reference character id is required")
	}
	if ref.RuntimeKeyHex == "" {
		return errors.New("selected reference runtime key is required")
	}
	if ref.RawBAPKind == 0 {
		return errors.New("selected reference raw BAP kind is required")
	}
	if ref.Slot < 0 || ref.Slot >= investment.SelectedReferenceCapacity {
		return errors.New("selected reference slot out of range")
	}
	next := ref.NextItemOrder
	if ref.ItemOrder != nil {
		if *ref.ItemOrder < -maxItemOrder-1 || *ref.ItemOrder >= maxItemOrder {
			return errors.New("item order cannot be followed by a representable counter")
		}
		next = max(next, *ref.ItemOrder+1)
	}
	if err := observeItemOrderTx(ctx, tx, ref.CharacterID, next); err != nil {
		return err
	}
	if ref.ItemOrder == nil {
		order, err := allocateItemOrderTx(ctx, tx, ref.CharacterID)
		if err != nil {
			return err
		}
		ref.ItemOrder = &order
	}
	if _, err := tx.ExecContext(ctx, `
DELETE FROM selected_item_references
WHERE character_id = ? AND runtime_key_hex = ?`,
		ref.CharacterID, ref.RuntimeKeyHex); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `
INSERT INTO selected_item_references (
	character_id, runtime_key_hex, raw_bap_kind, slot, selected_count,
	meta0, meta1, meta2, source, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		ref.CharacterID, ref.RuntimeKeyHex, ref.RawBAPKind, ref.Slot, 0,
		nullableInt(ref.Meta0), nullableInt(ref.ItemOrder), nullableInt(ref.Meta2), ref.Source, now, now)
	return err
}

func (s *Store) ItemByRuntimeKey(ctx context.Context, runtimeKeyHex string) (Item, error) {
	return s.readItemByRuntimeKey(ctx, s.db, runtimeKeyHex)
}

func (s *Store) readItemByRuntimeKey(ctx context.Context, q rowQuery, runtimeKeyHex string) (Item, error) {
	var item Item
	err := q.QueryRowContext(ctx, `
SELECT id, owner_account_id, coalesce(character_id, ''), runtime_key_hex, public_hash,
       raw_bap_kind, name, bucket, container, power_level, stack_count, locked, created_at, updated_at
FROM items
WHERE runtime_key_hex = ? AND (?='' OR owner_account_id=?)`, runtimeKeyHex, s.accountID, s.accountID).Scan(
		&item.ID, &item.OwnerAccountID, &item.CharacterID, &item.RuntimeKeyHex,
		&item.PublicHash, &item.RawBAPKind, &item.Name, &item.Bucket, &item.Container,
		&item.PowerLevel, &item.StackCount, &item.Locked, &item.CreatedAt, &item.UpdatedAt,
	)
	return item, err
}

func (s *Store) SelectedItemReference(ctx context.Context, characterID string, runtimeKeyHex string) (SelectedItemReference, error) {
	var ref SelectedItemReference
	var meta0, itemOrder, meta2 sql.NullInt64
	err := s.db.QueryRowContext(ctx, `
SELECT character_id, runtime_key_hex, raw_bap_kind, slot,
       (SELECT next_item_order FROM character_inventory_state s WHERE s.character_id=selected_item_references.character_id),
       meta0, meta1, meta2, source, created_at, updated_at
FROM selected_item_references
WHERE character_id = ? AND runtime_key_hex = ?
AND (?='' OR character_id IN (SELECT id FROM characters WHERE account_id=?))`, characterID, runtimeKeyHex, s.accountID, s.accountID).Scan(
		&ref.CharacterID, &ref.RuntimeKeyHex, &ref.RawBAPKind, &ref.Slot, &ref.NextItemOrder,
		&meta0, &itemOrder, &meta2, &ref.Source, &ref.CreatedAt, &ref.UpdatedAt,
	)
	if err != nil {
		return SelectedItemReference{}, err
	}
	ref.Meta0 = nullableIntPtr(meta0)
	ref.ItemOrder = nullableIntPtr(itemOrder)
	ref.Meta2 = nullableIntPtr(meta2)
	return ref, nil
}

func (s *Store) ListSelectedItemReferences(ctx context.Context, characterID string) ([]SelectedItemReference, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT character_id, runtime_key_hex, raw_bap_kind, slot,
       (SELECT next_item_order FROM character_inventory_state s WHERE s.character_id=selected_item_references.character_id),
       meta0, meta1, meta2, source, created_at, updated_at
FROM selected_item_references
WHERE character_id = ? AND (?='' OR character_id IN (SELECT id FROM characters WHERE account_id=?))
ORDER BY slot`, characterID, s.accountID, s.accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SelectedItemReference
	for rows.Next() {
		var ref SelectedItemReference
		var meta0, itemOrder, meta2 sql.NullInt64
		if err := rows.Scan(
			&ref.CharacterID, &ref.RuntimeKeyHex, &ref.RawBAPKind, &ref.Slot, &ref.NextItemOrder,
			&meta0, &itemOrder, &meta2, &ref.Source, &ref.CreatedAt, &ref.UpdatedAt,
		); err != nil {
			return nil, err
		}
		ref.Meta0 = nullableIntPtr(meta0)
		ref.ItemOrder = nullableIntPtr(itemOrder)
		ref.Meta2 = nullableIntPtr(meta2)
		out = append(out, ref)
	}
	return out, rows.Err()
}

// recordEquippedItemTx makes an item already stored in the equipped container
// the character's slot occupant. Equipment readers require both the container
// and this row, so every path that creates an equipped item must call it.
func recordEquippedItemTx(ctx context.Context, tx *transaction, characterID, bucket, runtimeKeyHex, now string) error {
	_, err := tx.ExecContext(ctx, `
INSERT INTO character_equipment (character_id, bucket, item_id, created_at, updated_at)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(character_id, bucket) DO UPDATE SET
	item_id = excluded.item_id,
	updated_at = excluded.updated_at`,
		characterID, bucket, runtimeKeyHex, now, now)
	return err
}

// setCharacterEquipmentTx keeps the equipped item and bucket index together.
// Callers reconcile membership for both characters when changing ownership.
func setCharacterEquipmentTx(ctx context.Context, tx *transaction, characterID, runtimeKeyHex, bucket, now string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM character_equipment WHERE item_id=(SELECT id FROM items WHERE runtime_key_hex=?)`, runtimeKeyHex); err != nil {
		return err
	}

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
	return nil
}

func (s *Store) DeleteItemByRuntimeKey(ctx context.Context, runtimeKeyHex string) (bool, error) {
	return retryValue(ctx, func(ctx context.Context) (bool, error) {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return false, err
		}
		defer tx.Rollback()
		var ownerAccountID, characterID, container string
		err = tx.QueryRowContext(ctx, `
SELECT owner_account_id, coalesce(character_id, ''), container
FROM items
WHERE runtime_key_hex = ? AND (?='' OR owner_account_id=?)`, runtimeKeyHex, s.accountID, s.accountID).Scan(&ownerAccountID, &characterID, &container)
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if characterID != "" {
			if _, err := lockQuestCharacterTx(ctx, tx, ownerAccountID, characterID); err != nil {
				return false, err
			}
		} else if err := lockAccountTx(ctx, tx, ownerAccountID); err != nil {
			return false, err
		}
		res, err := tx.ExecContext(ctx, `DELETE FROM items WHERE runtime_key_hex = ? AND (?='' OR owner_account_id=?)`, runtimeKeyHex, s.accountID, s.accountID)
		if err != nil {
			return false, err
		}
		rows, err := res.RowsAffected()
		if err != nil {
			return false, err
		}
		if rows == 0 {
			return false, tx.Commit()
		}
		if characterID != "" {
			now := time.Now().UTC().Format(time.RFC3339Nano)
			if err := rebuildCharacterReferencesTx(ctx, tx, characterID, now); err != nil {
				return false, err
			}
			if container == "equipped" {
				if err := s.updateCharacterLightTx(ctx, tx, characterID, now); err != nil {
					return false, err
				}
			}
		}
		if err := tx.Commit(); err != nil {
			return false, err
		}
		return true, nil
	})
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
	return retryValue(ctx, func(ctx context.Context) (ActivitySession, error) {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return ActivitySession{}, err
		}
		defer tx.Rollback()
		now := time.Now().UTC().Format(time.RFC3339Nano)
		_, err = tx.ExecContext(ctx, `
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
		if _, err := tx.ExecContext(ctx, `
DELETE FROM resource_sequences WHERE session_id = ?`, input.ID); err != nil {
			return ActivitySession{}, err
		}
		session, err := s.readActivitySession(ctx, tx, input.ID)
		if err != nil {
			return ActivitySession{}, err
		}
		if err := tx.Commit(); err != nil {
			return ActivitySession{}, err
		}
		return session, nil
	})
}

func (s *Store) ActivitySession(ctx context.Context, id string) (ActivitySession, error) {
	return s.readActivitySession(ctx, s.db, id)
}

func (s *Store) readActivitySession(ctx context.Context, q rowQuery, id string) (ActivitySession, error) {
	var session ActivitySession
	err := q.QueryRowContext(ctx, `
SELECT id, account_id, coalesce(character_id, ''), kind, selected_account_token_hex,
       tower_phase, activity_endpoint, next_app_sequence, created_at, updated_at
FROM activity_sessions
WHERE id = ? AND (?='' OR account_id=?)`, id, s.accountID, s.accountID).Scan(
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
	return retryValue(ctx, func(ctx context.Context) (uint32, error) {
		return s.nextAppSequenceAttempt(ctx, sessionID, seed)
	})
}

func (s *Store) nextAppSequenceAttempt(ctx context.Context, sessionID string, seed uint32) (uint32, error) {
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
	var stored uint64
	if err := tx.QueryRowContext(ctx, `
SELECT next_app_sequence FROM activity_sessions WHERE id = ?`, sessionID).Scan(&stored); err != nil {
		return 0, err
	}
	if stored >= math.MaxUint32 {
		return 0, errors.New("activity session app sequence exhausted")
	}
	current := uint32(stored)
	if current < seed {
		current = seed
	}
	if current == math.MaxUint32 {
		return 0, errors.New("activity session app sequence exhausted")
	}
	if _, err := tx.ExecContext(ctx, `
UPDATE activity_sessions SET next_app_sequence = ?, updated_at = ? WHERE id = ?`,
		uint64(current)+1, time.Now().UTC().Format(time.RFC3339Nano), sessionID); err != nil {
		return 0, err
	}
	return current, tx.Commit()
}

func (s *Store) NextResourceSequence(ctx context.Context, sessionID string, parentType uint32, parentKeyHex string, seed uint32) (uint32, error) {
	if seed == 0 {
		seed = 1
	}
	// A single upsert serializes allocation on PostgreSQL as well as SQLite.
	// A read followed by an unlocked UPDATE could allocate the same revision
	// twice when independent publishers use this parent concurrently.
	var sequence uint32
	err := s.db.QueryRowContext(ctx, `INSERT INTO resource_sequences(session_id,parent_type,parent_key_hex,next_sequence)
 VALUES(?,?,?,?) ON CONFLICT(session_id,parent_type,parent_key_hex) DO UPDATE SET
 next_sequence=CASE WHEN resource_sequences.next_sequence < excluded.next_sequence THEN excluded.next_sequence ELSE resource_sequences.next_sequence+1 END
 RETURNING next_sequence-1`, sessionID, parentType, parentKeyHex, uint64(seed)+1).Scan(&sequence)
	return sequence, err
}

// InsertDebugEvent binds audit ownership to the scoped caller. A supplied session
// must belong to that account in the same statement; later session reassignment
// cannot transfer ownership of this event. Empty sessions target the account.
func (s *Store) InsertDebugEvent(ctx context.Context, eventType, sessionID, payload string) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	var id int64
	err := s.db.QueryRowContext(ctx, `
INSERT INTO debug_events (type, status, session_id, payload_json, created_at, owner_account_id)
SELECT ?, 'queued', ?, ?, ?, ?
WHERE ?='' OR ?='' OR EXISTS (SELECT 1 FROM activity_sessions WHERE id=? AND account_id=?)
RETURNING id`,
		eventType, sessionID, payload, now, nullEmpty(s.accountID), s.accountID, sessionID, sessionID, s.accountID).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (s *Store) MarkDebugEvent(ctx context.Context, id int64, status, result string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	resultRow, err := s.db.ExecContext(ctx, `
UPDATE debug_events SET status = ?, result_json = ?, dispatched_at = ?
WHERE id = ? AND (?='' OR owner_account_id=?)`,
		status, result, now, id, s.accountID, s.accountID)
	if err != nil {
		return err
	}
	count, err := resultRow.RowsAffected()
	if err == nil && count == 0 {
		return sql.ErrNoRows
	}
	return err
}

func nullEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func nullableInt(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableIntPtr(value sql.NullInt64) *int {
	if !value.Valid {
		return nil
	}
	out := int(value.Int64)
	return &out
}

func normalizeClass(value string) string {
	class, ok := investment.ParseClass(value)
	if !ok {
		return ""
	}
	return class.String()
}

func normalizeRace(value string) string {
	race, _ := investment.ParseRace(value)
	return race.String()
}

func normalizeGender(value string) string {
	gender, _ := investment.ParseGender(value)
	return gender.String()
}

func defaultSubclass(class string) string {
	switch class {
	case "titan":
		return "striker"
	case "hunter":
		return "gunslinger"
	case "warlock":
		return "voidwalker"
	default:
		return ""
	}
}

func classScopedStarterName(class string, baseName string, bucket string) string {
	if bucket == "subclass" {
		switch class {
		case "titan":
			return "Striker"
		case "hunter":
			return "Gunslinger"
		case "warlock":
			return "Voidwalker"
		}
	}
	return baseName
}

func AppearanceJSONFromRawCreatePayload(class, race, gender string, payload []byte) string {
	doc := map[string]string{
		"source":      "bap-0x01f5",
		"class":       class,
		"race":        race,
		"gender":      gender,
		"payload_hex": hex.EncodeToString(payload),
	}
	if appearance, err := appearanceFromCreateBody(payload); err == nil {
		doc["schema_8080181a_hex"] = hex.EncodeToString(appearance)
	}
	encoded, err := json.Marshal(doc)
	if err != nil {
		return "{}"
	}
	return string(encoded)
}
