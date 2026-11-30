// Package persistence provides connection and migration mechanics shared by the
// game and account stores. Domain schemas, credentials and migration-lock identities
// remain with their respective stores.
package persistence

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

func Open(ctx context.Context, path string, directoryMode fs.FileMode) (*sqlx.DB, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("database path is required")
	}
	driver := "sqlite"
	if strings.HasPrefix(path, "postgres://") || strings.HasPrefix(path, "postgresql://") {
		driver = "pgx"
	} else {
		filename, query, err := sqliteLocation(path)
		if err != nil {
			return nil, err
		}
		if filename != ":memory:" && query.Get("mode") != "memory" {
			if err := os.MkdirAll(filepath.Dir(filename), directoryMode); err != nil {
				return nil, err
			}
		}
		// Apply these to every physical connection, including replacements. An
		// immediate transaction serializes read/allocate/write across Store handles.
		query.Set("_txlock", "immediate")
		query.Add("_pragma", "busy_timeout(5000)")
		query.Add("_pragma", "foreign_keys(ON)")
		query.Add("_pragma", "journal_mode(WAL)")
		path = strings.SplitN(path, "?", 2)[0] + "?" + query.Encode()
	}
	db, err := sqlx.Open(driver, path)
	if err != nil {
		return nil, err
	}
	db.MapperFunc(strings.ToLower)
	if driver == "sqlite" {
		db.SetMaxOpenConns(1)
	} else {
		db.SetMaxOpenConns(16)
		db.SetMaxIdleConns(16)
		db.SetConnMaxIdleTime(5 * time.Minute)
	}
	if driver == "sqlite" {
		err = pingSQLite(ctx, db)
	} else {
		err = db.PingContext(ctx)
	}
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// Initial journal-mode setup can return SQLITE_BUSY immediately when another
// process opens the same fresh file, even with busy_timeout installed. Retry
// only connection setup, before any application transaction can have committed.
func pingSQLite(ctx context.Context, db *sqlx.DB) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	for {
		err := db.PingContext(ctx)
		var busy *sqlite.Error
		if !errors.As(err, &busy) || busy.Code()&0xff != sqlite3.SQLITE_BUSY && busy.Code()&0xff != sqlite3.SQLITE_LOCKED {
			return err
		}
		timer := time.NewTimer(20 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return fmt.Errorf("initialize SQLite connection: %w", errors.Join(err, ctx.Err()))
		case <-timer.C:
		}
	}
}

func Bind(query string, postgres bool) string {
	if postgres {
		return sqlx.Rebind(sqlx.DOLLAR, query)
	}
	return query
}

// BeginTx uses PostgreSQL predicate conflict detection (SERIALIZABLE) for
// read-write transactions instead of a domain-wide mutex, preserving phantom
// and write-skew invariants (such as shared character-limit enforcement across
// character creation and Bungie import, concurrent initial seeding, and first
// RPCN identity creation) without global locks. Callers must retry the complete
// mutation with Retry, including reads and commit.
//
// Read-only transactions on PostgreSQL use REPEATABLE READ snapshot isolation:
// they observe a single consistent MVCC snapshot across all reads while
// acquiring zero SIREAD predicate locks and never triggering or suffering
// serialization failures (40001). SQLite retains its native immediate
// single-writer transaction.
func BeginTx(ctx context.Context, db *sql.DB, postgres bool, options *sql.TxOptions) (*sql.Tx, error) {
	return db.BeginTx(ctx, txOptions(postgres, options))
}

func txOptions(postgres bool, options *sql.TxOptions) *sql.TxOptions {
	if !postgres {
		return options
	}
	copied := sql.TxOptions{}
	if options != nil {
		copied = *options
	}
	if copied.ReadOnly {
		copied.Isolation = sql.LevelRepeatableRead
	} else {
		copied.Isolation = sql.LevelSerializable
	}
	return &copied
}

// ExistingSource checks an offline copy source without creating it. URI parsing
// is shared with Open; in-memory stores cannot be durable copy sources.
func ExistingSource(path string) error {
	if strings.HasPrefix(path, "postgres://") || strings.HasPrefix(path, "postgresql://") {
		return nil
	}
	filename, query, err := sqliteLocation(path)
	if err != nil {
		return err
	}
	if filename == ":memory:" || query.Get("mode") == "memory" {
		return fmt.Errorf("copy source must be a persistent database")
	}
	info, err := os.Stat(filename)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("copy source must be a regular database file")
	}
	return nil
}

func sqliteLocation(path string) (string, url.Values, error) {
	parts := strings.SplitN(path, "?", 2)
	query := url.Values{}
	if len(parts) == 2 {
		var err error
		query, err = url.ParseQuery(parts[1])
		if err != nil {
			return "", nil, err
		}
	}
	filename := parts[0]
	if strings.HasPrefix(filename, "file:") {
		uri, err := url.Parse(filename)
		if err != nil {
			return "", nil, err
		}
		if uri.Host != "" && uri.Host != "localhost" {
			return "", nil, fmt.Errorf("unsupported SQLite URI host %q", uri.Host)
		}
		filename = uri.Path
		if uri.Opaque != "" {
			filename, err = url.PathUnescape(uri.Opaque)
			if err != nil {
				return "", nil, err
			}
		}
	}
	if filename == "" {
		return "", nil, fmt.Errorf("database path is required")
	}
	return filename, query, nil
}
