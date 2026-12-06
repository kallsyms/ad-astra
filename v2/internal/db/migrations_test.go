package db

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"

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

func TestOrbisStartupPreservesAndRejectsPS3Store(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "ps3.sqlite")
	store, err := openBackendStore(t, ctx, path, "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	const legacy = "adopt-game-schema"
	if _, err := store.db.ExecContext(ctx, `UPDATE schema_migrations SET name=? WHERE version=1`, legacy); err != nil {
		t.Fatal(err)
	}
	if reopened, err := openBackendStore(t, ctx, path, "none"); err == nil {
		reopened.Close()
		t.Fatal("accepted PS3 migration history")
	} else if !strings.Contains(err.Error(), "unsupported schema_migrations") {
		t.Fatal(err)
	}
	var name string
	if err := store.db.QueryRowContext(ctx, `SELECT name FROM schema_migrations WHERE version=1`).Scan(&name); err != nil || name != legacy {
		t.Fatalf("legacy history changed: %q, %v", name, err)
	}
}
