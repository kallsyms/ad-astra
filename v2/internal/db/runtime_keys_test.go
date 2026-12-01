package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func setRuntimeKeyWatermarkForTest(t *testing.T, ctx context.Context, s *Store, space runtimeKeySpace, lastKey uint64) {
	t.Helper()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := observeRuntimeKeyTx(ctx, tx, space, fmt.Sprintf("%016x", lastKey)); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func runtimeKeyTestItem() GrantItemInput {
	return GrantItemInput{OwnerAccountID: "local-account", RawBAPKind: 0x8d70, Bucket: "shader", Container: "vault", StackCount: 1}
}

func TestRuntimeKeysSurviveDeletionAndReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "identities.sqlite")
	s, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { s.Close() }()
	first, err := s.GrantItem(ctx, runtimeKeyTestItem())
	if err != nil {
		t.Fatal(err)
	}
	if deleted, err := s.DeleteItemByRuntimeKey(ctx, first.RuntimeKeyHex); err != nil || !deleted {
		t.Fatalf("delete grant: %v %v", deleted, err)
	}
	second, err := s.GrantItem(ctx, runtimeKeyTestItem())
	if err != nil || second.RuntimeKeyHex <= first.RuntimeKeyHex {
		t.Fatalf("grant after deletion: %+v %v", second, err)
	}
	created, err := s.CreateCharacter(ctx, CreateCharacterInput{Class: "hunter"})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range created.Items {
		if _, err := s.DeleteItemByRuntimeKey(ctx, item.RuntimeKeyHex); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM characters WHERE id=?`, created.Character.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	next, err := s.CreateCharacter(ctx, CreateCharacterInput{Class: "hunter"})
	if err != nil || next.Character.RuntimeKeyHex <= created.Character.RuntimeKeyHex {
		t.Fatalf("recreated character reused identity: %+v %v", next.Character, err)
	}
	for _, item := range next.Items {
		for _, old := range created.Items {
			if item.RuntimeKeyHex <= old.RuntimeKeyHex {
				t.Fatalf("new starter %s did not advance past deleted %s", item.RuntimeKeyHex, old.RuntimeKeyHex)
			}
		}
	}
}

func TestRuntimeKeyPreviewRollbackAndExplicitUpsert(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t, ctx)
	defer s.Close()
	preview, err := s.NextItemRuntimeKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if got, err := s.NextItemRuntimeKey(ctx); err != nil || got != preview {
			t.Fatalf("preview consumed identity: %s %v", got, err)
		}
	}
	bad := runtimeKeyTestItem()
	bad.Container = "invalid-container"
	if _, err := s.GrantItem(ctx, bad); err == nil {
		t.Fatal("invalid grant succeeded")
	}
	afterRollback, err := s.NextItemRuntimeKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !s.db.postgres {
		if afterRollback != preview {
			t.Fatalf("rolled-back grant consumed identity: %s", afterRollback)
		}
	} else if afterRollback < preview {
		// PostgreSQL native sequences are intentionally non-transactional so
		// concurrent nextval() calls stay lock-free; a rolled-back grant may
		// leave a monotonic gap, never rewind.
		t.Fatalf("rolled-back grant rewound sequence: got %s < %s", afterRollback, preview)
	}
	item, err := s.GrantItem(ctx, runtimeKeyTestItem())
	if err != nil || item.RuntimeKeyHex != afterRollback {
		t.Fatalf("valid grant did not use preview: %+v %v (want %s)", item, err, afterRollback)
	}
	explicit := runtimeKeyTestItem()
	explicit.RuntimeKeyHex = "6abc000000000010"
	if _, err := s.GrantItem(ctx, explicit); err != nil {
		t.Fatal(err)
	}
	explicit.StackCount = 7
	if got, err := s.GrantItem(ctx, explicit); err != nil || got.StackCount != 7 {
		t.Fatalf("explicit upsert changed semantics: %+v %v", got, err)
	}
	// A lower explicit identity remains legal but cannot rewind allocation.
	explicit.RuntimeKeyHex = "6000000000000001"
	if _, err := s.GrantItem(ctx, explicit); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeleteItemByRuntimeKey(ctx, "6abc000000000010"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.NextItemRuntimeKey(ctx); err != nil || got != "6abc000000000011" {
		t.Fatalf("explicit deleted grant forgotten: %s %v", got, err)
	}
}

func TestRuntimeKeyAllocationAcrossStores(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "concurrent.sqlite")
	a, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	const workers = 24
	results := make(chan Item, workers)
	var wg sync.WaitGroup
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s := a
			if i%2 != 0 {
				s = b
			}
			// Account-scoped grants read ownership before allocating. This also
			// exercises SQLite's cross-connection transaction lock boundary.
			view := &Store{db: s.db, accountID: "local-account"}
			input := runtimeKeyTestItem()
			input.CharacterID = "titan-light8"
			item, err := view.GrantItem(ctx, input)
			if err != nil {
				t.Error(err)
				return
			}
			results <- item
		}()
	}
	wg.Wait()
	close(results)
	seen := map[string]bool{}
	for item := range results {
		if seen[item.RuntimeKeyHex] {
			t.Errorf("duplicate allocated identity %s", item.RuntimeKeyHex)
		}
		seen[item.RuntimeKeyHex] = true
		if _, err := b.ItemByRuntimeKey(ctx, item.RuntimeKeyHex); err != nil {
			t.Errorf("grant not visible across stores: %v", err)
		}
	}
	if len(seen) != workers {
		t.Fatalf("committed %d distinct grants, want %d", len(seen), workers)
	}
}

func TestRuntimeKeyStalePreparedMutationsAreAtomic(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t, ctx)
	defer s.Close()
	prepared := runtimeKeyTestItem()
	prepared.RuntimeKeyIsPreview = true
	var err error
	prepared.RuntimeKeyHex, err = s.NextItemRuntimeKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	winnerInput := runtimeKeyTestItem()
	winnerInput.StackCount = 9
	winner, err := s.GrantItem(ctx, winnerInput)
	if err != nil || winner.RuntimeKeyHex != prepared.RuntimeKeyHex {
		t.Fatalf("concurrent grant: %+v %v", winner, err)
	}
	if _, err := s.GrantItem(ctx, prepared); err == nil {
		t.Fatal("stale prepared grant overwrote another grant")
	}
	if got, err := s.ItemByRuntimeKey(ctx, winner.RuntimeKeyHex); err != nil || got.StackCount != 9 {
		t.Fatalf("failed prepared grant changed the winner: %+v %v", got, err)
	}
	if _, err := s.DeleteItemByRuntimeKey(ctx, winner.RuntimeKeyHex); err != nil {
		t.Fatal(err)
	}
	// Even if the competing grant has since disappeared, its identity cannot
	// be resurrected by an old prepared quest/decryption replacement.
	oldInput := runtimeKeyTestItem()
	oldInput.CharacterID = "titan-light8"
	old, err := s.GrantItem(ctx, oldInput)
	if err != nil {
		t.Fatal(err)
	}
	prepared.CharacterID = old.CharacterID
	if _, err := s.ReplaceDebugItem(ctx, old.CharacterID, old.RuntimeKeyHex, &prepared); err == nil {
		t.Fatal("stale replacement reused an allocated-then-deleted identity")
	}
	if _, err := s.ItemByRuntimeKey(ctx, old.RuntimeKeyHex); err != nil {
		t.Fatal("stale replacement consumed the original item", err)
	}
	prepared.RuntimeKeyHex, err = s.NextItemRuntimeKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.ReplaceDebugItem(ctx, old.CharacterID, old.RuntimeKeyHex, &prepared); err != nil || got.RuntimeKeyHex != prepared.RuntimeKeyHex {
		t.Fatalf("fresh prepared replacement failed: %+v %v", got, err)
	}
}

func TestRuntimeKeyMigrationRetainsLegacyRowsAndReceipts(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "legacy.sqlite")
	s, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { s.Close() }()
	input := runtimeKeyTestItem()
	input.RuntimeKeyHex = "6b00000000000010"
	if _, err := s.GrantItem(ctx, input); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE characters SET runtime_key_hex='2b00000000000010' WHERE id='titan-light8'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO bungie_item_receipts(membership_type,membership_id,source_item_id,runtime_key_hex) VALUES(2,'old','deleted','6c00000000000010')`); err != nil {
		t.Fatal(err)
	}
	makeGameStoreUnversioned(t, s)
	// A pre-migration database has no allocation history table.
	if _, err := s.db.ExecContext(ctx, `DROP TABLE runtime_key_high_water`); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM items`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM characters`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM bungie_item_receipts`); err != nil {
		t.Fatal(err)
	}
	if got, err := s.NextItemRuntimeKey(ctx); err != nil || got != "6c00000000000011" {
		t.Fatalf("legacy receipt identity not retained: %s %v", got, err)
	}
	created, err := s.CreateCharacter(ctx, CreateCharacterInput{Class: "titan"})
	if err != nil || created.Character.RuntimeKeyHex != "2b00000000000110" {
		t.Fatalf("legacy character boundary not retained: %+v %v", created.Character, err)
	}
}

func TestRuntimeKeyExhaustionDoesNotCrossNamespace(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t, ctx)
	defer s.Close()
	input := runtimeKeyTestItem()
	input.RuntimeKeyHex = "6fffffffffffffff"
	if _, err := s.GrantItem(ctx, input); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeleteItemByRuntimeKey(ctx, input.RuntimeKeyHex); err != nil {
		t.Fatal(err)
	}
	if _, err := s.NextItemRuntimeKey(ctx); err == nil {
		t.Fatal("preview crossed item namespace")
	}
	if _, err := s.GrantItem(ctx, runtimeKeyTestItem()); err == nil {
		t.Fatal("grant crossed item namespace")
	}
}

func TestRuntimeKeyMigrationRecoversDeletedRewardReceipts(t *testing.T) {
	for _, tc := range []struct {
		name      string
		raw       string
		insert    string
		selectRaw string
		want      string
	}{
		{"quest successor", `{"successor_key":"6e00000000000010","note":"6fffffffffffffff"}`,
			`INSERT INTO quest_reward_claims(character_id,step_hash,runtime_key_hex,receipt_json) VALUES('titan-light8',1,'6000000000000001',?)`,
			`SELECT receipt_json FROM quest_reward_claims WHERE step_hash=1`, "6e00000000000011"},
		{"quest reward", `{"granted_items":["6e00000000000020"],"note":"6fffffffffffffff"}`,
			`INSERT INTO quest_reward_claims(character_id,step_hash,runtime_key_hex,receipt_json) VALUES('titan-light8',1,'6000000000000001',?)`,
			`SELECT receipt_json FROM quest_reward_claims WHERE step_hash=1`, "6e00000000000021"},
		{"activity reward", `{"items":[{"runtime_key_hex":"6e00000000000030"}],"note":"6fffffffffffffff"}`,
			`INSERT INTO activity_awards(instance_id,event_id,character_id,receipt_json) VALUES('legacy','award','titan-light8',?)`,
			`SELECT receipt_json FROM activity_awards WHERE instance_id='legacy'`, "6e00000000000031"},
		{"mission grant", `{"mission_item_grants":{"6e00000000000040":true,"6ffffffffffffffe":false},"note":"6fffffffffffffff"}`,
			`UPDATE characters SET progression_json=? WHERE id='titan-light8'`,
			`SELECT progression_json FROM characters WHERE id='titan-light8'`, "6e00000000000041"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "legacy-reward.sqlite")
			s, err := openBackendStore(t, ctx, path, "tower-solo-gold")
			if err != nil {
				t.Fatal(err)
			}
			defer func() { s.Close() }()
			if _, err := s.db.ExecContext(ctx, `INSERT INTO game_instances(id,revision,state_json) VALUES('legacy',1,'{}')`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, tc.insert, tc.raw); err != nil {
				t.Fatal(err)
			}
			makeGameStoreUnversioned(t, s)
			if _, err := s.db.ExecContext(ctx, `DROP TABLE runtime_key_high_water`); err != nil {
				t.Fatal(err)
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			s, err = openBackendStore(t, ctx, path, "none")
			if err != nil {
				t.Fatal(err)
			}
			if got, err := s.NextItemRuntimeKey(ctx); err != nil || got != tc.want {
				t.Fatalf("forgot sparse retained receipt: %s %v, want %s", got, err, tc.want)
			}
			// Character startup repairs legitimately enrich progression. Reward
			// receipt rows themselves must remain byte-for-byte unchanged.
			if tc.name != "mission grant" {
				var raw string
				if err := s.db.QueryRowContext(ctx, tc.selectRaw).Scan(&raw); err != nil || raw != tc.raw {
					t.Fatalf("migration changed receipt: %s %v", raw, err)
				}
			}
		})
	}
}

func TestCharacterRuntimeKeyExhaustion(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "character-exhaustion.sqlite")
	s, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { s.Close() }()
	makeGameStoreUnversioned(t, s)
	// Import a legacy character at the end of the type-2 namespace.
	if _, err := s.db.ExecContext(ctx, `UPDATE characters SET runtime_key_hex='2fffffffffffffff' WHERE id='titan-light8'`); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateCharacter(ctx, CreateCharacterInput{Class: "hunter"}); err == nil {
		t.Fatal("created character across resource namespace boundary")
	}
}

func TestStarterAllocationExhaustionRollsBackCharacter(t *testing.T) {
	ctx := context.Background()
	s := openTestStore(t, ctx)
	defer s.Close()
	input := runtimeKeyTestItem()
	input.RuntimeKeyHex = "6ffffffffffffffd"
	if _, err := s.GrantItem(ctx, input); err != nil {
		t.Fatal(err)
	}
	preview, err := s.NextItemRuntimeKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateCharacter(ctx, CreateCharacterInput{Class: "hunter"}); err == nil {
		t.Fatal("created character with only part of its starter inventory")
	}
	if !s.db.postgres {
		if got, err := s.NextItemRuntimeKey(ctx); err != nil || got != preview {
			t.Fatalf("partial starter grant consumed identities: %s %v", got, err)
		}
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM characters`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("partial character persisted: %d %v", count, err)
	}
	var hunterItems int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM items WHERE character_id <> 'titan-light8'`).Scan(&hunterItems); err != nil || hunterItems != 0 {
		t.Fatalf("partial starter items persisted: %d %v", hunterItems, err)
	}
}

func TestRuntimeKeyHistorySurvivesOfflineCopy(t *testing.T) {
	ctx := context.Background()
	source, err := Open(ctx, filepath.Join(t.TempDir(), "source.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	input := runtimeKeyTestItem()
	input.RuntimeKeyHex = "6d00000000000010"
	if _, err := source.GrantItem(ctx, input); err != nil {
		t.Fatal(err)
	}
	if _, err := source.DeleteItemByRuntimeKey(ctx, input.RuntimeKeyHex); err != nil {
		t.Fatal(err)
	}
	target, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "target.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	if _, err := source.CopyTo(ctx, target); err != nil {
		t.Fatal(err)
	}
	for label, s := range map[string]*Store{"source": source, "copy": target} {
		got, err := s.GrantItem(ctx, runtimeKeyTestItem())
		if err != nil || got.RuntimeKeyHex != "6d00000000000011" {
			t.Fatalf("%s lost deleted identity: %+v %v", label, got, err)
		}
	}
	// Round-trip back into SQLite after advancing the target (including a
	// PostgreSQL target whose live allocations only touch native sequences).
	roundtrip, err := Open(ctx, filepath.Join(t.TempDir(), "roundtrip.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer roundtrip.Close()
	if _, err := target.CopyTo(ctx, roundtrip); err != nil {
		t.Fatal(err)
	}
	got, err := roundtrip.GrantItem(ctx, runtimeKeyTestItem())
	if err != nil || got.RuntimeKeyHex != "6d00000000000012" {
		t.Fatalf("roundtrip lost target watermark: %+v %v", got, err)
	}
}

func TestPostgresRuntimeKeySequenceHelpers(t *testing.T) {
	charSeq, charLock, err := runtimeKeySequenceSpec(characterRuntimeKeys.resourceType)
	if err != nil || charSeq != "runtime_key_seq_character" || charLock == 0 {
		t.Fatalf("character sequence spec = (%q, %d, %v)", charSeq, charLock, err)
	}
	itemSeq, itemLock, err := runtimeKeySequenceSpec(itemRuntimeKeys.resourceType)
	if err != nil || itemSeq != "runtime_key_seq_item" || itemLock == 0 {
		t.Fatalf("item sequence spec = (%q, %d, %v)", itemSeq, itemLock, err)
	}
	if charLock == itemLock {
		t.Fatalf("character and item sequence lock keys collide: %d", charLock)
	}
	for _, badType := range []int{0, 1, 3, 7, -1} {
		if _, _, err := runtimeKeySequenceSpec(badType); err == nil {
			t.Fatalf("unsupported resource type %d accepted", badType)
		}
	}

	if !isSequenceLimitExceeded(&pgconn.PgError{Code: "2200H"}) {
		t.Fatal("2200H not recognized as sequence limit exceeded")
	}
	if !isSequenceLimitExceeded(fmt.Errorf("wrapped: %w", &pgconn.PgError{Code: "2200H"})) {
		t.Fatal("wrapped 2200H not recognized as sequence limit exceeded")
	}
	for _, other := range []error{
		nil,
		errors.New("plain error"),
		&pgconn.PgError{Code: "40001"},
		&pgconn.PgError{Code: "23505"},
	} {
		if isSequenceLimitExceeded(other) {
			t.Fatalf("non-2200H error %v misclassified as sequence exhaustion", other)
		}
	}
}

func TestPostgresSequencesAndTransactionIsolation(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "pg-seq.sqlite")
	s, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { s.Close() }()
	if !s.db.postgres {
		t.Skip("PostgreSQL-only sequence and isolation verification")
	}

	// Verify isolation levels on live PostgreSQL connections.
	readTx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	var readIso string
	if err := readTx.QueryRowContext(ctx, `SHOW transaction_isolation`).Scan(&readIso); err != nil {
		readTx.Rollback()
		t.Fatal(err)
	}
	readTx.Rollback()
	if readIso != "repeatable read" {
		t.Fatalf("read-only transaction_isolation = %q, want %q", readIso, "repeatable read")
	}

	writeTx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var writeIso string
	if err := writeTx.QueryRowContext(ctx, `SHOW transaction_isolation`).Scan(&writeIso); err != nil {
		writeTx.Rollback()
		t.Fatal(err)
	}
	writeTx.Rollback()
	if writeIso != "serializable" {
		t.Fatalf("read-write transaction_isolation = %q, want %q", writeIso, "serializable")
	}

	// Simulate upgrading an existing PostgreSQL database that only had
	// runtime_key_high_water and had not yet applied postgres-runtime-key-sequences.
	for _, stmt := range []string{
		`DROP SEQUENCE runtime_key_seq_character`,
		`DROP SEQUENCE runtime_key_seq_item`,
		`ALTER TABLE login_sessions DROP COLUMN client_build`,
		`DELETE FROM schema_migrations WHERE version >= (SELECT version FROM schema_migrations WHERE name='postgres-runtime-key-sequences')`,
		`INSERT INTO runtime_key_high_water(resource_type,last_key) VALUES(2, 3170534137668829200) ON CONFLICT(resource_type) DO UPDATE SET last_key=excluded.last_key`,
		`INSERT INTO runtime_key_high_water(resource_type,last_key) VALUES(6, 7854277723482161168) ON CONFLICT(resource_type) DO UPDATE SET last_key=excluded.last_key`,
	} {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.NextItemRuntimeKey(ctx); err != nil || got != fmt.Sprintf("%016x", uint64(7854277723482161169)) {
		t.Fatalf("migrated item sequence next = %q (%v)", got, err)
	}
	created, err := s.CreateCharacter(ctx, CreateCharacterInput{Class: "titan"})
	if err != nil || created.Character.RuntimeKeyHex != fmt.Sprintf("%016x", uint64(3170534137668829200+256)) {
		t.Fatalf("migrated character sequence next = %+v (%v)", created.Character, err)
	}
}

func TestScopedGrantsSurviveHashedIdentityAboveExplicitKeyCap(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "cap.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	scoped, err := s.WithAccount(ctx, "local-account")
	if err != nil {
		t.Fatal(err)
	}

	// Server-hashed identities (first weapon, mission rewards) may land in the
	// reserved tail and move the shared boundary there.
	hashed := runtimeKeyTestItem()
	hashed.RuntimeKeyHex = fmt.Sprintf("%016x", maxScopedExplicitItemRuntimeKey+0x1000)
	if _, err := s.GrantItem(ctx, hashed); err != nil {
		t.Fatal(err)
	}

	preview, err := scoped.NextItemRuntimeKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	allocated := runtimeKeyTestItem()
	allocated.RuntimeKeyHex, allocated.RuntimeKeyIsPreview = preview, true
	if _, err := scoped.GrantItem(ctx, allocated); err != nil {
		t.Fatalf("server-allocated preview key above cap was rejected: %v", err)
	}

	regrant := runtimeKeyTestItem()
	regrant.RuntimeKeyHex = hashed.RuntimeKeyHex
	if _, err := scoped.GrantItem(ctx, regrant); err != nil {
		t.Fatalf("explicit key at or below the boundary was rejected: %v", err)
	}

	jump := runtimeKeyTestItem()
	jump.RuntimeKeyHex = fmt.Sprintf("%016x", itemRuntimeKeys.last-1)
	if _, err := scoped.GrantItem(ctx, jump); err == nil {
		t.Fatal("scoped explicit key raised the boundary into the reserved tail")
	}
}
