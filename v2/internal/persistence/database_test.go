package persistence

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/jmoiron/sqlx"
)

func TestExistingCopySourceUnderstandsSQLiteConnectionStrings(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "source database.sqlite")
	if err := os.WriteFile(filename, nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{filename, filename + "?mode=rw", "file:" + (&url.URL{Path: filename}).EscapedPath() + "?mode=ro"} {
		if err := ExistingSource(source); err != nil {
			t.Fatalf("existing source %q rejected: %v", source, err)
		}
	}
	missing := filepath.Join(t.TempDir(), "missing.sqlite")
	for _, source := range []string{missing, "file:" + missing + "?mode=rw", ":memory:", "file::memory:", "file:named?mode=memory"} {
		if err := ExistingSource(source); err == nil {
			t.Fatalf("invalid durable source accepted: %q", source)
		}
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatal("source validation created database", err)
	}
}

func TestSQLiteFileURIAndMemoryStores(t *testing.T) {
	ctx := context.Background()
	for _, prefix := range []string{"file:", "file://"} {
		t.Run(prefix, func(t *testing.T) {
			filename := filepath.Join(t.TempDir(), "new directory", "saved.sqlite")
			// Escaped spaces exercise URI decoding for directory creation while
			// preserving the original URI passed to the driver.
			path := prefix + (&url.URL{Path: filename}).EscapedPath()
			db, err := Open(ctx, path, 0700)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(`CREATE TABLE saved(value TEXT NOT NULL)`); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(`INSERT INTO saved(value) VALUES('kept')`); err != nil {
				t.Fatal(err)
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			db, err = Open(ctx, path, 0700)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			var value string
			if err := db.QueryRow(`SELECT value FROM saved`).Scan(&value); err != nil || value != "kept" {
				t.Fatalf("URI reopen lost data: %q %v", value, err)
			}
		})
	}
	for _, path := range []string{":memory:", "file::memory:", "file:named-memory?mode=memory&cache=shared"} {
		t.Run(path, func(t *testing.T) {
			db, err := Open(ctx, path, 0700)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(`CREATE TABLE transient(value BIGINT)`); err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec(`INSERT INTO transient(value) VALUES(42)`); err != nil {
				t.Fatal(err)
			}
			var value int
			if err := db.QueryRow(`SELECT value FROM transient`).Scan(&value); err != nil || value != 42 {
				t.Fatalf("memory write/read: %d %v", value, err)
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			db, err = Open(ctx, path, 0700)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if err := db.QueryRow(`SELECT value FROM transient`).Scan(&value); err == nil {
				t.Fatal("closed in-memory database unexpectedly persisted")
			}
		})
	}
}

func TestSQLiteConcurrentOpenAndReplacementConnections(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "fresh.sqlite")
	var databases [2]*sqlx.DB
	var failures [2]error
	var wg sync.WaitGroup
	for i := range databases {
		wg.Add(1)
		go func() {
			defer wg.Done()
			databases[i], failures[i] = Open(ctx, path, 0700)
		}()
	}
	wg.Wait()
	for _, db := range databases {
		if db != nil {
			defer db.Close()
		}
	}
	for i, db := range databases {
		if failures[i] != nil {
			t.Fatal(failures[i])
		}
		// Discard the connection configured at Open. Every later checkout must
		// still enforce ownership foreign keys and honor lock contention.
		db.SetMaxIdleConns(0)
		var foreignKeys, busy int
		var journal string
		if err := db.QueryRow(`PRAGMA foreign_keys`).Scan(&foreignKeys); err != nil || foreignKeys != 1 {
			t.Fatalf("replacement lost foreign keys: %d %v", foreignKeys, err)
		}
		if err := db.QueryRow(`PRAGMA busy_timeout`).Scan(&busy); err != nil || busy != 5000 {
			t.Fatalf("replacement lost busy timeout: %d %v", busy, err)
		}
		if err := db.QueryRow(`PRAGMA journal_mode`).Scan(&journal); err != nil || journal != "wal" {
			t.Fatalf("replacement lost WAL: %q %v", journal, err)
		}
	}
}

func TestTxOptionsIsolationPolicy(t *testing.T) {
	sqliteReadOnly := &sql.TxOptions{ReadOnly: true}
	if got := txOptions(false, nil); got != nil {
		t.Fatalf("sqlite nil options = %+v, want nil", got)
	}
	if got := txOptions(false, sqliteReadOnly); got != sqliteReadOnly || got.Isolation != sql.LevelDefault {
		t.Fatalf("sqlite read-only options mutated: %+v", got)
	}

	pgDefault := txOptions(true, nil)
	if pgDefault == nil || pgDefault.ReadOnly || pgDefault.Isolation != sql.LevelSerializable {
		t.Fatalf("postgres write default = %+v, want read-write LevelSerializable", pgDefault)
	}

	callerWrite := &sql.TxOptions{Isolation: sql.LevelReadCommitted}
	pgWrite := txOptions(true, callerWrite)
	if pgWrite.ReadOnly || pgWrite.Isolation != sql.LevelSerializable {
		t.Fatalf("postgres write = %+v, want LevelSerializable", pgWrite)
	}
	if callerWrite.Isolation != sql.LevelReadCommitted {
		t.Fatalf("txOptions mutated caller write options: %+v", callerWrite)
	}

	callerRead := &sql.TxOptions{ReadOnly: true}
	pgRead := txOptions(true, callerRead)
	if !pgRead.ReadOnly || pgRead.Isolation != sql.LevelRepeatableRead {
		t.Fatalf("postgres read-only = %+v, want ReadOnly LevelRepeatableRead", pgRead)
	}
	if callerRead.Isolation != sql.LevelDefault {
		t.Fatalf("txOptions mutated caller read-only options: %+v", callerRead)
	}
}
