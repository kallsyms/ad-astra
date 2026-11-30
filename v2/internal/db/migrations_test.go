package db

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/persistence"
)

// Existing downgrade fixtures must also recreate the old, unused version table.
// Leaving current migration records while deleting schema is corruption, not a
// legacy database, and must not trigger automatic repair on every startup.
func makeGameStoreUnversioned(t *testing.T, store *Store) {
	t.Helper()
	for _, statement := range []string{
		`DROP TABLE schema_migrations`,
		`CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL DEFAULT 'legacy-unused')`,
	} {
		if _, err := store.db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMigrationFailureRollsBackSchemaDataAndHistory(t *testing.T) {
	ctx := context.Background()
	s, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "rollback.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	first := persistence.Migration{Name: "first", Apply: func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `CREATE TABLE migration_probe(value BIGINT NOT NULL)`)
		return err
	}}
	run := func(steps ...persistence.Migration) error {
		return persistence.Migrate(ctx, s.db.DB, s.db.postgres, gameMigrationLock, "probe_migrations", steps)
	}
	if err := run(first); err != nil {
		t.Fatal(err)
	}
	want := errors.New("injected migration failure")
	second := persistence.Migration{Name: "second", Apply: func(ctx context.Context, tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `ALTER TABLE migration_probe ADD COLUMN extra TEXT`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO migration_probe(value,extra) VALUES(42,'uncommitted')`); err != nil {
			return err
		}
		return want
	}}
	if err := run(first, second); !errors.Is(err, want) {
		t.Fatalf("expected injected failure, got %v", err)
	}
	var version, count int
	if err := s.db.QueryRow(`SELECT max(version) FROM probe_migrations`).Scan(&version); err != nil || version != 1 {
		t.Fatalf("failed version recorded: %d %v", version, err)
	}
	if err := s.db.QueryRow(`SELECT count(*) FROM migration_probe`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("failed data retained: %d %v", count, err)
	}
	if rows, err := s.db.QueryContext(ctx, `SELECT extra FROM migration_probe`); err == nil {
		rows.Close()
		t.Fatal("failed DDL retained")
	}
	// The identical migration can retry; both its DDL and insertion rolled back.
	second.Apply = func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `ALTER TABLE migration_probe ADD COLUMN extra TEXT`)
		return err
	}
	if err := run(first, second); err != nil {
		t.Fatal(err)
	}
	if err := run(first); err == nil || !strings.Contains(err.Error(), "newer than supported") {
		t.Fatalf("future history accepted: %v", err)
	}
	if _, err := s.db.Exec(`DELETE FROM probe_migrations WHERE version=1`); err != nil {
		t.Fatal(err)
	}
	if err := run(first, second); err == nil || !strings.Contains(err.Error(), "unsupported") {
		t.Fatalf("gapped history accepted: %v", err)
	}
}

func TestConcurrentStartupMigratesLegacyStateOnce(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "startup.sqlite")
	s, err := openBackendStore(t, ctx, path, "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	makeGameStoreUnversioned(t, s)
	// Reconstruct only the old demo's missing materialization marker. The first
	// migration must enrich it once; both callers must see the same item IDs.
	if _, err := s.db.Exec(`UPDATE characters SET progression_json='{}' WHERE id='titan-light8'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`INSERT INTO game_instances(id,revision,state_json,updated_at) VALUES('historic',1,'{}','2025-01-02 03:04:05.123456+05:30')`); err != nil {
		t.Fatal(err)
	}
	beforeItems, err := s.ListItems(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	var stores [2]*Store
	var failures [2]error
	var wg sync.WaitGroup
	for i := range stores {
		wg.Add(1)
		go func() {
			defer wg.Done()
			stores[i], failures[i] = openBackendStore(t, ctx, path, "none")
		}()
	}
	wg.Wait()
	for _, store := range stores {
		if store != nil {
			defer store.Close()
		}
	}
	for i := range stores {
		if failures[i] != nil {
			t.Fatal(failures[i])
		}
	}
	// A deliberately non-idempotent step proves that the migration lock/history
	// prevent execution twice, not merely that repair predicates tolerate it.
	for i, store := range stores {
		wg.Add(1)
		go func() {
			defer wg.Done()
			failures[i] = persistence.Migrate(ctx, store.db.DB, store.db.postgres, gameMigrationLock, "once_migrations", []persistence.Migration{
				{Name: "insert-once", Apply: func(ctx context.Context, tx *sql.Tx) error {
					if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS once_probe(id BIGINT PRIMARY KEY)`); err != nil {
						return err
					}
					_, err := tx.ExecContext(ctx, `INSERT INTO once_probe(id) VALUES(1)`)
					return err
				}},
			})
		}()
	}
	wg.Wait()
	for _, err := range failures {
		if err != nil {
			t.Fatal(err)
		}
	}
	s = stores[0]
	items, err := s.ListItems(ctx)
	if err != nil || !reflect.DeepEqual(items, beforeItems) {
		t.Fatalf("adoption changed inventory: %v", err)
	}
	var stamp string
	if err := s.db.QueryRow(`SELECT updated_at FROM game_instances WHERE id='historic'`).Scan(&stamp); err != nil || stamp != "2025-01-02 03:04:05.123456+05:30" {
		t.Fatalf("historic timestamp changed: %q %v", stamp, err)
	}
	if _, err := s.db.Exec(`INSERT INTO game_instances(id,revision,state_json) VALUES('default-clock',1,'{}')`); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRow(`SELECT updated_at FROM game_instances WHERE id='default-clock'`).Scan(&stamp); err != nil {
		t.Fatal(err)
	}
	parsed, err := time.Parse(time.RFC3339Nano, stamp)
	if err != nil || !strings.HasSuffix(stamp, "Z") || time.Since(parsed).Abs() > time.Minute {
		t.Fatalf("default timestamp is not compatible UTC: %q %v", stamp, err)
	}
	const historyMigrationName = "missing-created-character-history"
	var applied string
	if err := s.db.QueryRow(`SELECT applied_at FROM schema_migrations WHERE name=?`, historyMigrationName).Scan(&applied); err != nil {
		t.Fatal(err)
	}
	// Sentinel late data qualifies for the old scan but is not part of adoption.
	// Reopening must not rerun a completed repair or rewrite migration history.
	if _, err := s.db.Exec(`UPDATE characters SET progression_json='{"created_by":"bap-0x01f5"}' WHERE id='titan-light8'`); err != nil {
		t.Fatal(err)
	}
	reopened, err := openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	character, err := reopened.Character(ctx, "titan-light8")
	if err != nil || character.ProgressionJSON != `{"created_by":"bap-0x01f5"}` {
		t.Fatalf("completed legacy repair reran: %+v %v", character, err)
	}
	var after string
	if err := reopened.db.QueryRow(`SELECT applied_at FROM schema_migrations WHERE name=?`, historyMigrationName).Scan(&after); err != nil || after != applied {
		t.Fatalf("migration record rewritten: %q %v", after, err)
	}
}

func TestStartupRejectsAmbiguousLegacyHistory(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "ambiguous.sqlite")
	s, err := openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	makeGameStoreUnversioned(t, s)
	if _, err := s.db.Exec(`INSERT INTO schema_migrations(version) VALUES(1)`); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if reopened, err := openBackendStore(t, ctx, path, "none"); err == nil {
		reopened.Close()
		t.Fatal("ambiguous unnamed history accepted")
	} else if !strings.Contains(err.Error(), "unnamed migration history") {
		t.Fatal(err)
	}
}
